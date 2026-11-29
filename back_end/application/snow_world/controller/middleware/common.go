package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/glstr/futty_golang/back_end/projects/baby-journal/service/identity"
	"github.com/glstr/futty_golang/back_end/projects/common/service/svcerr"
)

const CtxUserID = "account_user_id"

type CommonResponse struct {
	ErrorCode int32  `json:"error_code"`
	ErrorMsg  string `json:"error_msg"`
	RequestId int64  `json:"request_id"`
}

func BearerToken(c *gin.Context) string {
	h := c.GetHeader("Authorization")
	const p = "Bearer "
	if len(h) > len(p) && strings.EqualFold(h[:len(p)], p) {
		return strings.TrimSpace(h[len(p):])
	}
	return ""
}

func UserID(c *gin.Context) uint64 {
	v, ok := c.Get(CtxUserID)
	if !ok {
		return 0
	}
	id, _ := v.(uint64)
	return id
}

func RequireLogin(c *gin.Context) {
	acc, err := identity.GetAccountService().UserByToken(BearerToken(c))
	if err != nil || acc == nil {
		c.AbortWithStatusJSON(http.StatusOK, CommonResponse{
			ErrorCode: http.StatusUnauthorized,
			ErrorMsg:  svcerr.ErrUnauthorized.Error(),
		})
		return
	}
	c.Set(CtxUserID, acc.ID)
	c.Next()
}

// OptionalLogin 有合法 token 时写入用户 id，没有也不拦截。用于非宝宝手账的公开作品接口。
func OptionalLogin(c *gin.Context) {
	acc, err := identity.GetAccountService().UserByToken(BearerToken(c))
	if err == nil && acc != nil {
		c.Set(CtxUserID, acc.ID)
	}
	c.Next()
}
