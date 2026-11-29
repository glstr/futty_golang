package middleware

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/glstr/futty_golang/back_end/projects/baby-journal/service/identity"
	"github.com/glstr/futty_golang/back_end/projects/common/service/svcerr"
)

// RequireBabyRole 按技术文档 §7.3 拦住宝宝接口。
// owner 仅主账号；write 主账号和协同成员；read 含只读。
// 没有 baby_id 的请求直接拒绝，避免漏检。
func RequireBabyRole(level string) gin.HandlerFunc {
	return func(c *gin.Context) {
		babyID := babyIDFrom(c)
		if babyID == 0 {
			c.AbortWithStatusJSON(http.StatusOK, CommonResponse{
				ErrorCode: http.StatusBadRequest,
				ErrorMsg:  svcerr.ErrParamInvalid.Error(),
			})
			return
		}
		role, err := identity.LookupBabyRole(serviceUser(c), babyID)
		if err != nil {
			code := http.StatusForbidden
			if err == svcerr.ErrParamInvalid {
				code = http.StatusBadRequest
			}
			c.AbortWithStatusJSON(http.StatusOK, CommonResponse{
				ErrorCode: int32(code),
				ErrorMsg:  err.Error(),
			})
			return
		}
		if !identity.RoleAllows(level, role) {
			c.AbortWithStatusJSON(http.StatusOK, CommonResponse{
				ErrorCode: http.StatusForbidden,
				ErrorMsg:  svcerr.ErrPermissionDenied.Error(),
			})
			return
		}
		c.Set("baby_role", role)
		c.Next()
	}
}

func serviceUser(c *gin.Context) uint64 {
	return UserID(c)
}

func babyIDFrom(c *gin.Context) uint64 {
	if v := c.Query("baby_id"); v != "" {
		n, _ := strconv.ParseUint(v, 10, 64)
		return n
	}
	if v := c.PostForm("baby_id"); v != "" {
		n, _ := strconv.ParseUint(v, 10, 64)
		return n
	}
	if c.Request == nil || c.Request.Body == nil {
		return 0
	}
	ct := c.ContentType()
	if ct != "" && ct != "application/json" {
		return 0
	}
	raw, err := io.ReadAll(c.Request.Body)
	if err != nil {
		return 0
	}
	c.Request.Body = io.NopCloser(bytes.NewReader(raw))
	var probe struct {
		BabyID uint64 `json:"baby_id"`
	}
	_ = json.Unmarshal(raw, &probe)
	return probe.BabyID
}
