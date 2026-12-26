package user

import (
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/glstr/futty_golang/back_end/application/snow_world/controller/middleware"
	"github.com/glstr/futty_golang/back_end/infra/context"
	"github.com/glstr/futty_golang/back_end/infra/logger"
	svc "github.com/glstr/futty_golang/back_end/projects/drama_walker/user/service"
)

func DeviceRegister(c *gin.Context) {
	ctx := context.GetContext()
	var req struct {
		Platform    string `json:"platform"`
		AppVer      string `json:"app_ver"`
		Fingerprint string `json:"fingerprint"`
	}
	var res struct {
		middleware.CommonResponse
		DeviceID string `json:"device_id"`
	}
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[GlstrDeviceRegister] ")
	defer done(c, ctx, &res)

	if err := c.ShouldBindJSON(&req); err != nil {
		res.ErrorCode, res.ErrorMsg = http.StatusBadRequest, "参数无效"
		return
	}
	d, err := svc.GetService().RegisterDevice(req.Platform, req.AppVer, req.Fingerprint)
	if err != nil {
		res.ErrorCode, res.ErrorMsg = mapErr(err)
		return
	}
	res.ErrorCode = 0
	res.ErrorMsg = "success"
	res.DeviceID = d.ID
}

func AuthRegister(c *gin.Context) {
	ctx := context.GetContext()
	var req struct {
		Username string `json:"username"`
		Password string `json:"password"`
		Nickname string `json:"nickname"`
	}
	var res struct {
		middleware.CommonResponse
		UserID   uint64 `json:"user_id"`
		Username string `json:"username"`
	}
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[GlstrAuthRegister] ")
	defer done(c, ctx, &res)

	if err := c.ShouldBindJSON(&req); err != nil {
		res.ErrorCode, res.ErrorMsg = http.StatusBadRequest, "参数无效"
		return
	}
	u, err := svc.GetService().Register(req.Username, req.Password, req.Nickname)
	if err != nil {
		res.ErrorCode, res.ErrorMsg = mapErr(err)
		return
	}
	res.ErrorCode = 0
	res.ErrorMsg = "success"
	res.UserID = u.ID
	res.Username = u.Username
}

func AuthLogin(c *gin.Context) {
	ctx := context.GetContext()
	var req struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	var res struct {
		middleware.CommonResponse
		Token    string `json:"token"`
		UserID   uint64 `json:"user_id"`
		Username string `json:"username"`
		ExpireAt int64  `json:"expire_at"`
	}
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[GlstrAuthLogin] ")
	defer done(c, ctx, &res)

	if err := c.ShouldBindJSON(&req); err != nil {
		res.ErrorCode, res.ErrorMsg = http.StatusBadRequest, "参数无效"
		return
	}
	token, u, exp, err := svc.GetService().Login(req.Username, req.Password)
	if err != nil {
		res.ErrorCode, res.ErrorMsg = mapErr(err)
		return
	}
	res.ErrorCode = 0
	res.ErrorMsg = "success"
	res.Token = token
	res.UserID = u.ID
	res.Username = u.Username
	res.ExpireAt = exp
}

func AuthLogout(c *gin.Context) {
	ctx := context.GetContext()
	var res middleware.CommonResponse
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[GlstrAuthLogout] ")
	defer done(c, ctx, &res)
	_ = svc.GetService().Logout(bearer(c))
	res.ErrorCode = 0
	res.ErrorMsg = "success"
}

func Me(c *gin.Context) {
	ctx := context.GetContext()
	var res struct {
		middleware.CommonResponse
		UserID      uint64 `json:"user_id"`
		Username    string `json:"username"`
		Nickname    string `json:"nickname"`
		AccountType string `json:"account_type"`
		Coins       int    `json:"coins"`
		VIP         bool   `json:"vip"`
		VIPExpireAt int64  `json:"vip_expire_at"`
		DeviceID    string `json:"device_id"`
	}
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[GlstrMe] ")
	defer done(c, ctx, &res)

	u, err := requireUser(c)
	if err != nil {
		res.ErrorCode, res.ErrorMsg = mapErr(err)
		return
	}
	me, err := svc.GetService().Me(u.ID, c.GetHeader("X-Device-Id"))
	if err != nil {
		res.ErrorCode, res.ErrorMsg = mapErr(err)
		return
	}
	res.ErrorCode = 0
	res.ErrorMsg = "success"
	res.UserID = me.UserID
	res.Username = me.Username
	res.Nickname = me.Nickname
	res.AccountType = me.AccountType
	res.Coins = me.Coins
	res.VIP = me.VIP
	res.VIPExpireAt = me.VIPExpireAt
	res.DeviceID = me.DeviceID
}

func HistoryList(c *gin.Context) {
	ctx := context.GetContext()
	var res struct {
		middleware.CommonResponse
		Items []svc.History `json:"items"`
	}
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[GlstrHistoryList] ")
	defer done(c, ctx, &res)

	items, err := svc.GetService().HistoryList(optionalUserID(c), c.GetHeader("X-Device-Id"))
	if err != nil {
		res.ErrorCode, res.ErrorMsg = mapErr(err)
		return
	}
	res.ErrorCode = 0
	res.ErrorMsg = "success"
	res.Items = items
}

func HistoryUpsert(c *gin.Context) {
	ctx := context.GetContext()
	var req struct {
		ContentType string `json:"content_type"`
		ContentID   string `json:"content_id"`
		UnitID      string `json:"unit_id"`
		Title       string `json:"title"`
		Progress    int    `json:"progress"`
	}
	var res middleware.CommonResponse
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[GlstrHistoryUpsert] ")
	defer done(c, ctx, &res)

	if err := c.ShouldBindJSON(&req); err != nil {
		res.ErrorCode, res.ErrorMsg = http.StatusBadRequest, "参数无效"
		return
	}
	err := svc.GetService().HistoryUpsert(optionalUserID(c), c.GetHeader("X-Device-Id"), svc.History{
		ContentType: req.ContentType,
		ContentID:   req.ContentID,
		UnitID:      req.UnitID,
		Title:       req.Title,
		Progress:    req.Progress,
	})
	if err != nil {
		res.ErrorCode, res.ErrorMsg = mapErr(err)
		return
	}
	res.ErrorCode = 0
	res.ErrorMsg = "success"
}

func FavoriteList(c *gin.Context) {
	ctx := context.GetContext()
	var res struct {
		middleware.CommonResponse
		Items []svc.Favorite `json:"items"`
	}
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[GlstrFavoriteList] ")
	defer done(c, ctx, &res)

	u, err := requireUser(c)
	if err != nil {
		res.ErrorCode, res.ErrorMsg = mapErr(err)
		return
	}
	items, err := svc.GetService().FavoriteList(u.ID)
	if err != nil {
		res.ErrorCode, res.ErrorMsg = mapErr(err)
		return
	}
	res.ErrorCode = 0
	res.ErrorMsg = "success"
	res.Items = items
}

func FavoriteAdd(c *gin.Context) {
	ctx := context.GetContext()
	var req struct {
		ContentType string `json:"content_type"`
		ContentID   string `json:"content_id"`
	}
	var res middleware.CommonResponse
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[GlstrFavoriteAdd] ")
	defer done(c, ctx, &res)

	u, err := requireUser(c)
	if err != nil {
		res.ErrorCode, res.ErrorMsg = mapErr(err)
		return
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		res.ErrorCode, res.ErrorMsg = http.StatusBadRequest, "参数无效"
		return
	}
	if err := svc.GetService().FavoriteAdd(u.ID, req.ContentType, req.ContentID); err != nil {
		res.ErrorCode, res.ErrorMsg = mapErr(err)
		return
	}
	res.ErrorCode = 0
	res.ErrorMsg = "success"
}

func FavoriteRemove(c *gin.Context) {
	ctx := context.GetContext()
	var req struct {
		ContentType string `json:"content_type"`
		ContentID   string `json:"content_id"`
	}
	var res middleware.CommonResponse
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[GlstrFavoriteRemove] ")
	defer done(c, ctx, &res)

	u, err := requireUser(c)
	if err != nil {
		res.ErrorCode, res.ErrorMsg = mapErr(err)
		return
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		res.ErrorCode, res.ErrorMsg = http.StatusBadRequest, "参数无效"
		return
	}
	if err := svc.GetService().FavoriteRemove(u.ID, req.ContentType, req.ContentID); err != nil {
		res.ErrorCode, res.ErrorMsg = mapErr(err)
		return
	}
	res.ErrorCode = 0
	res.ErrorMsg = "success"
}

func done(c *gin.Context, ctx *context.Context, body any) {
	logger.Notice("%s", ctx.LogBuffer.String())
	c.JSON(http.StatusOK, body)
	context.PutContext(ctx)
}

func bearer(c *gin.Context) string {
	h := c.GetHeader("Authorization")
	if len(h) > 7 && strings.EqualFold(h[:7], "bearer ") {
		return strings.TrimSpace(h[7:])
	}
	return ""
}

func requireUser(c *gin.Context) (*svc.User, error) {
	return svc.GetService().UserByToken(bearer(c))
}

func optionalUserID(c *gin.Context) uint64 {
	u, err := svc.GetService().UserByToken(bearer(c))
	if err != nil || u == nil {
		return 0
	}
	return u.ID
}

func catalogErr(err error) (int32, string) {
	switch {
	case errors.Is(err, svc.ErrParamInvalid):
		return http.StatusBadRequest, "type/id 参数无效"
	case errors.Is(err, svc.ErrBadType):
		return http.StatusBadRequest, "内容类型不匹配"
	case errors.Is(err, svc.ErrNotFound):
		return http.StatusNotFound, "内容不存在"
	default:
		return http.StatusInternalServerError, err.Error()
	}
}

func AuthGuest(c *gin.Context) {
	ctx := context.GetContext()
	var req struct {
		DeviceID string `json:"device_id"`
		Platform string `json:"platform"`
		Channel  string `json:"channel"`
	}
	var res struct {
		middleware.CommonResponse
		Token       string `json:"token"`
		UserID      uint64 `json:"user_id"`
		AccountType string `json:"account_type"`
		ExpireAt    int64  `json:"expire_at"`
	}
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[GlstrAuthGuest] ")
	defer done(c, ctx, &res)
	if err := c.ShouldBindJSON(&req); err != nil {
		res.ErrorCode, res.ErrorMsg = http.StatusBadRequest, "参数无效"
		return
	}
	if req.DeviceID == "" {
		req.DeviceID = c.GetHeader("X-Device-Id")
	}
	token, u, exp, err := svc.GetService().IssueGuest(req.DeviceID, req.Platform, req.Channel)
	if err != nil {
		res.ErrorCode, res.ErrorMsg = mapErr(err)
		return
	}
	res.ErrorCode = 0
	res.ErrorMsg = "success"
	res.Token = token
	res.UserID = u.ID
	res.AccountType = u.AccountType
	res.ExpireAt = exp
}

func AuthOAuthMock(c *gin.Context) {
	ctx := context.GetContext()
	var req struct {
		Provider    string `json:"provider"`
		MockIDToken string `json:"mock_id_token"`
		Platform    string `json:"platform"`
		Channel     string `json:"channel"`
	}
	var res struct {
		middleware.CommonResponse
		Token       string `json:"token"`
		UserID      uint64 `json:"user_id"`
		Nickname    string `json:"nickname"`
		AccountType string `json:"account_type"`
		ExpireAt    int64  `json:"expire_at"`
		AvatarURL   string `json:"avatar_url"`
	}
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[GlstrAuthOAuthMock] ")
	defer done(c, ctx, &res)
	if err := c.ShouldBindJSON(&req); err != nil {
		res.ErrorCode, res.ErrorMsg = http.StatusBadRequest, "参数无效"
		return
	}
	token, u, exp, err := svc.GetService().OAuthMock(
		req.Provider, req.MockIDToken, bearer(c), c.GetHeader("X-Device-Id"), req.Platform, req.Channel,
	)
	if err != nil {
		res.ErrorCode, res.ErrorMsg = mapErr(err)
		return
	}
	res.ErrorCode = 0
	res.ErrorMsg = "success"
	res.Token = token
	res.UserID = u.ID
	res.Nickname = u.Nickname
	res.AccountType = u.AccountType
	res.ExpireAt = exp
	res.AvatarURL = u.AvatarURL
}

func mapErr(err error) (int32, string) {
	switch {
	case errors.Is(err, svc.ErrParamInvalid):
		return http.StatusBadRequest, "参数无效"
	case errors.Is(err, svc.ErrUnauthorized), errors.Is(err, svc.ErrNeedLogin):
		return http.StatusUnauthorized, "请先登录"
	case errors.Is(err, svc.ErrForbidden):
		return http.StatusForbidden, "无权限"
	case errors.Is(err, svc.ErrNotFound):
		return http.StatusNotFound, "资源不存在"
	case errors.Is(err, svc.ErrConflict), errors.Is(err, svc.ErrUserExists):
		return http.StatusConflict, "已存在"
	case errors.Is(err, svc.ErrInsufficient):
		return http.StatusPaymentRequired, "金币不足"
	case errors.Is(err, svc.ErrAlreadyDone):
		return http.StatusConflict, "已完成"
	case errors.Is(err, svc.ErrDailyLimit):
		return http.StatusTooManyRequests, "今日次数已用完"
	case errors.Is(err, svc.ErrWrongPassword):
		return http.StatusUnauthorized, "用户名或密码错误"
	default:
		return http.StatusInternalServerError, err.Error()
	}
}
