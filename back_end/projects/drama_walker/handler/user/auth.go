// Package userauth 是 RD006 登录接口的 HTTP 入口：校验参数、调用 service、写 cookie。
package userauth

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/glstr/futty_golang/back_end/projects/drama_walker/service/user"
)

func RegisterDevice(c *gin.Context) {
	var req struct {
		Fingerprint string `json:"fingerprint"`
		Country     string `json:"country"`
		OS          string `json:"os"`
		AppVer      string `json:"app_ver"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, "参数无效")
		return
	}
	d, err := usersvc.Default().RegisterDevice(req.Fingerprint, req.Country, req.OS, req.AppVer)
	if err != nil {
		fail(c, err.Error())
		return
	}
	ok(c, gin.H{
		"device_id":     d.DeviceID,
		"registered_at": d.RegisteredAt.Format(time.RFC3339),
		"country":       d.Country,
		"os":            d.OS,
		"app_ver":       d.AppVer,
	})
}

func GuestLogin(c *gin.Context) {
	var req struct {
		DeviceID string `json:"device_id"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, "参数无效")
		return
	}
	sess, err := usersvc.Default().GuestLogin(req.DeviceID)
	if err != nil {
		fail(c, err.Error())
		return
	}
	writeSession(c, sess)
}

func OAuthGoogle(c *gin.Context) { oauth(c, "google") }

func OAuthMeta(c *gin.Context) { oauth(c, "meta") }

func oauth(c *gin.Context, provider string) {
	var req struct {
		IDToken  string `json:"id_token"`
		DeviceID string `json:"device_id"`
		Token    string `json:"token"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, "参数无效")
		return
	}
	access := accessToken(c)
	if access == "" {
		access = strings.TrimSpace(req.Token)
	}
	sess, err := usersvc.Default().BindOAuth(provider, req.IDToken, req.DeviceID, access)
	if err != nil {
		failCode(c, oauthCode(err), err.Error())
		return
	}
	writeSession(c, sess)
}

func oauthCode(err error) int {
	switch {
	case errors.Is(err, usersvc.ErrGoogleNotConfigured):
		return 2001
	case errors.Is(err, usersvc.ErrGoogleToken):
		return 2002
	case errors.Is(err, usersvc.ErrTestTokenDisabled):
		return 2003
	}
	return 1
}

func Refresh(c *gin.Context) {
	var req struct {
		RefreshToken string `json:"refresh_token"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, "参数无效")
		return
	}
	sess, err := usersvc.Default().Refresh(req.RefreshToken)
	if err != nil {
		fail(c, err.Error())
		return
	}
	writeSession(c, sess)
}

func Me(c *gin.Context) {
	me, err := usersvc.LoadProfile(accessToken(c), c.GetHeader("X-Device-Id"))
	if err != nil {
		fail(c, "token 已过期")
		return
	}
	ok(c, gin.H{
		"user_id":        me.UserID,
		"username":       me.Username,
		"nickname":       me.Nickname,
		"account_type":   me.AccountType,
		"coins":          me.Coins,
		"vip":            me.VIP,
		"vip_expire_at":  me.VIPExpireAt,
		"device_id":      me.DeviceID,
		"avatar_url":     me.AvatarURL,
		"bindings":       me.Bindings,
		"notify_enabled": me.NotifyEnabled,
	})
}

func writeSession(c *gin.Context, sess usersvc.Session) {
	maxAge := int(sess.ExpireAt - time.Now().Unix())
	if maxAge < 0 {
		maxAge = 0
	}
	c.SetCookie("dw_token", sess.Token, maxAge, "/", "", false, true)
	ok(c, gin.H{
		"user_id":       sess.UserID,
		"device_id":     sess.DeviceID,
		"account_type":  sess.AccountType,
		"token":         sess.Token,
		"refresh_token": sess.RefreshToken,
		"expire_at":     sess.ExpireAt,
	})
}

func accessToken(c *gin.Context) string {
	cookie := ""
	if v, err := c.Cookie("dw_token"); err == nil {
		cookie = v
	}
	bearer := ""
	h := c.GetHeader("Authorization")
	if len(h) > 7 && strings.EqualFold(h[:7], "bearer ") {
		bearer = strings.TrimSpace(h[7:])
	}
	if bearer != "" && cookie != "" && bearer != cookie {
		return bearer
	}
	if cookie != "" {
		return cookie
	}
	return bearer
}

func ok(c *gin.Context, data gin.H) {
	body := gin.H{
		"code":       0,
		"msg":        "OK",
		"error_code": 0,
		"error_msg":  "OK",
		"data":       data,
	}
	for k, v := range data {
		body[k] = v
	}
	c.JSON(http.StatusOK, body)
}

func fail(c *gin.Context, msg string) {
	failCode(c, 1, msg)
}

func failCode(c *gin.Context, code int, msg string) {
	c.JSON(http.StatusOK, gin.H{
		"code":       code,
		"msg":        msg,
		"error_code": code,
		"error_msg":  msg,
		"data":       gin.H{},
	})
}
