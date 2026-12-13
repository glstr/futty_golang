package content

import (
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/glstr/futty_golang/back_end/application/snow_world/controller/middleware"
	"github.com/glstr/futty_golang/back_end/infra/context"
	"github.com/glstr/futty_golang/back_end/infra/logger"
	svc "github.com/glstr/futty_golang/back_end/projects/drama_walker/content/service"
	usersvc "github.com/glstr/futty_golang/back_end/projects/drama_walker/user/service"
)

func PlayTicket(c *gin.Context) {
	ctx := context.GetContext()
	var req struct {
		Type      string `json:"type"`
		ContentID string `json:"content_id"`
		UnitID    string `json:"unit_id"`
	}
	var res struct {
		middleware.CommonResponse
		Allowed   bool   `json:"allowed"`
		PlayURL   string `json:"play_url,omitempty"`
		Reason    string `json:"reason,omitempty"`
		CoinPrice int    `json:"coin_price,omitempty"`
		Access    string `json:"access,omitempty"`
	}
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[GlstrPlayTicket] ")
	defer done(c, ctx, &res)

	if err := c.ShouldBindJSON(&req); err != nil {
		res.ErrorCode, res.ErrorMsg = http.StatusBadRequest, "参数无效"
		return
	}
	t, err := svc.GetService().PlayTicket(optionalUserID(c), req.Type, req.ContentID, req.UnitID)
	if err != nil {
		res.ErrorCode, res.ErrorMsg = mapErr(err)
		return
	}
	res.Allowed = t.Allowed
	res.PlayURL = t.PlayURL
	res.Reason = t.Reason
	res.CoinPrice = t.CoinPrice
	res.Access = t.Access
	if t.Allowed {
		res.ErrorCode = 0
		res.ErrorMsg = "success"
	} else {
		res.ErrorCode = http.StatusPaymentRequired
		res.ErrorMsg = t.Reason
	}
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

func requireUser(c *gin.Context) (*usersvc.User, error) {
	return usersvc.GetService().UserByToken(bearer(c))
}

func optionalUserID(c *gin.Context) uint64 {
	u, err := usersvc.GetService().UserByToken(bearer(c))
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

func Search(c *gin.Context) {
	ctx := context.GetContext()
	var res struct {
		middleware.CommonResponse
		Items []svc.SearchHit `json:"items"`
	}
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[GlstrSearch] ")
	defer done(c, ctx, &res)
	items, err := svc.GetService().Search(c.Query("q"))
	if err != nil {
		res.ErrorCode, res.ErrorMsg = catalogErr(err)
		return
	}
	res.ErrorCode = 0
	res.ErrorMsg = "success"
	res.Items = items
}

func ConfigHome(c *gin.Context) {
	ctx := context.GetContext()
	var res struct {
		middleware.CommonResponse
		Modules []svc.HomeModule `json:"modules"`
	}
	res.RequestId = ctx.Logid
	defer done(c, ctx, &res)
	res.ErrorCode = 0
	res.ErrorMsg = "success"
	res.Modules = svc.GetService().GetHomeLayout()
}

func ConfigTabs(c *gin.Context) {
	ctx := context.GetContext()
	var res struct {
		middleware.CommonResponse
		Tabs []svc.TabConfig `json:"tabs"`
	}
	res.RequestId = ctx.Logid
	defer done(c, ctx, &res)
	res.ErrorCode = 0
	res.ErrorMsg = "success"
	res.Tabs = svc.GetService().GetTabs()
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
