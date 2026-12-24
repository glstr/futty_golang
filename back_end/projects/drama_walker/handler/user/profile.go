package userauth

import (
	"io"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/glstr/futty_golang/back_end/projects/drama_walker/service/user"
)

const maxAvatarUpload = 2*1024*1024 + 1

func ProfileUpdate(c *gin.Context) {
	var req struct {
		Nickname string `json:"nickname"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, "昵称须为 1～20 个字符")
		return
	}
	nick, avatar, err := usersvc.UpdateNickname(accessToken(c), req.Nickname)
	if err != nil {
		failProfile(c, err)
		return
	}
	ok(c, gin.H{"nickname": nick, "avatar_url": avatar})
}

func ProfileAvatar(c *gin.Context) {
	fh, err := c.FormFile("file")
	if err != nil || fh == nil {
		fail(c, "请选择头像文件")
		return
	}
	if fh.Size > 2*1024*1024 {
		fail(c, "头像不能超过 2MB")
		return
	}
	f, err := fh.Open()
	if err != nil {
		fail(c, "请选择头像文件")
		return
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, maxAvatarUpload))
	if err != nil {
		fail(c, "请选择头像文件")
		return
	}
	nick, avatar, err := usersvc.UploadAvatar(accessToken(c), data)
	if err != nil {
		failProfile(c, err)
		return
	}
	ok(c, gin.H{"nickname": nick, "avatar_url": avatar})
}

func ProfileAvatarFile(c *gin.Context) {
	data, ctype, err := usersvc.ReadAvatarFile(c.Param("name"))
	if err != nil {
		fail(c, "头像不存在")
		return
	}
	c.Data(http.StatusOK, ctype, data)
}

func SettingsNotify(c *gin.Context) {
	var req struct {
		Enabled *bool `json:"enabled"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, "参数无效")
		return
	}
	on, reward, coins, err := usersvc.SetNotify(accessToken(c), req.Enabled)
	if err != nil {
		failProfile(c, err)
		return
	}
	ok(c, gin.H{"notify_enabled": on, "reward": reward, "coins": coins})
}

func failProfile(c *gin.Context, err error) {
	if err == usersvc.ErrUnauthorized {
		fail(c, "token 已过期")
		return
	}
	fail(c, err.Error())
}
