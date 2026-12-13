package page

import (
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/glstr/futty_golang/back_end/application/snow_world/controller/middleware"
	"github.com/glstr/futty_golang/back_end/infra/context"
	"github.com/glstr/futty_golang/back_end/infra/logger"
	contentsvc "github.com/glstr/futty_golang/back_end/projects/drama_walker/content/service"
	growthsvc "github.com/glstr/futty_golang/back_end/projects/drama_walker/growth/service"
	moneysvc "github.com/glstr/futty_golang/back_end/projects/drama_walker/monetize/service"
	usersvc "github.com/glstr/futty_golang/back_end/projects/drama_walker/user/service"
)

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
	case errors.Is(err, usersvc.ErrParamInvalid):
		return http.StatusBadRequest, "type/id 参数无效"
	case errors.Is(err, usersvc.ErrBadType):
		return http.StatusBadRequest, "内容类型不匹配"
	case errors.Is(err, usersvc.ErrNotFound):
		return http.StatusNotFound, "内容不存在"
	default:
		return http.StatusInternalServerError, err.Error()
	}
}

func OpsSaveHome(c *gin.Context) {
	ctx := context.GetContext()
	var req struct {
		Modules []contentsvc.HomeModule `json:"modules"`
	}
	var res middleware.CommonResponse
	res.RequestId = ctx.Logid
	defer done(c, ctx, &res)
	if err := c.ShouldBindJSON(&req); err != nil {
		res.ErrorCode, res.ErrorMsg = http.StatusBadRequest, "参数无效"
		return
	}
	if err := contentsvc.GetService().SaveHomeLayout(req.Modules); err != nil {
		res.ErrorCode, res.ErrorMsg = mapErr(err)
		return
	}
	res.ErrorCode = 0
	res.ErrorMsg = "success"
}

func OpsSaveTabs(c *gin.Context) {
	ctx := context.GetContext()
	var req struct {
		Tabs []contentsvc.TabConfig `json:"tabs"`
	}
	var res middleware.CommonResponse
	res.RequestId = ctx.Logid
	defer done(c, ctx, &res)
	if err := c.ShouldBindJSON(&req); err != nil {
		res.ErrorCode, res.ErrorMsg = http.StatusBadRequest, "参数无效"
		return
	}
	if err := contentsvc.GetService().SaveTabs(req.Tabs); err != nil {
		res.ErrorCode, res.ErrorMsg = mapErr(err)
		return
	}
	res.ErrorCode = 0
	res.ErrorMsg = "success"
}

func OpsGetSKU(c *gin.Context) {
	ctx := context.GetContext()
	var res struct {
		middleware.CommonResponse
		Items []moneysvc.Sku `json:"items"`
	}
	res.RequestId = ctx.Logid
	defer done(c, ctx, &res)
	res.ErrorCode = 0
	res.ErrorMsg = "success"
	res.Items = moneysvc.GetOrderService().GetSKUs()
}

func OpsSaveSKU(c *gin.Context) {
	ctx := context.GetContext()
	var req struct {
		Items []moneysvc.Sku `json:"items"`
	}
	var res middleware.CommonResponse
	res.RequestId = ctx.Logid
	defer done(c, ctx, &res)
	if err := c.ShouldBindJSON(&req); err != nil {
		res.ErrorCode, res.ErrorMsg = http.StatusBadRequest, "参数无效"
		return
	}
	if err := moneysvc.GetOrderService().SaveSKUs(req.Items); err != nil {
		res.ErrorCode, res.ErrorMsg = mapErr(err)
		return
	}
	res.ErrorCode = 0
	res.ErrorMsg = "success"
}

func OpsGetCampaigns(c *gin.Context) {
	ctx := context.GetContext()
	var res struct {
		middleware.CommonResponse
		Items []moneysvc.CampaignConfig `json:"items"`
	}
	res.RequestId = ctx.Logid
	defer done(c, ctx, &res)
	res.ErrorCode = 0
	res.ErrorMsg = "success"
	res.Items = moneysvc.GetPaywallStrategy().GetCampaignConfigs()
}

func OpsSaveCampaigns(c *gin.Context) {
	ctx := context.GetContext()
	var req struct {
		Items []moneysvc.CampaignConfig `json:"items"`
	}
	var res middleware.CommonResponse
	res.RequestId = ctx.Logid
	defer done(c, ctx, &res)
	if err := c.ShouldBindJSON(&req); err != nil {
		res.ErrorCode, res.ErrorMsg = http.StatusBadRequest, "参数无效"
		return
	}
	if err := moneysvc.GetPaywallStrategy().SaveCampaignConfigs(req.Items); err != nil {
		res.ErrorCode, res.ErrorMsg = mapErr(err)
		return
	}
	res.ErrorCode = 0
	res.ErrorMsg = "success"
}

func OpsGetTasks(c *gin.Context) {
	ctx := context.GetContext()
	var res struct {
		middleware.CommonResponse
		Items []growthsvc.TaskDef `json:"items"`
	}
	res.RequestId = ctx.Logid
	defer done(c, ctx, &res)
	res.ErrorCode = 0
	res.ErrorMsg = "success"
	res.Items = growthsvc.GetRewardService().GetTaskDefs()
}

func OpsSaveTasks(c *gin.Context) {
	ctx := context.GetContext()
	var req struct {
		Items []growthsvc.TaskDef `json:"items"`
	}
	var res middleware.CommonResponse
	res.RequestId = ctx.Logid
	defer done(c, ctx, &res)
	if err := c.ShouldBindJSON(&req); err != nil {
		res.ErrorCode, res.ErrorMsg = http.StatusBadRequest, "参数无效"
		return
	}
	if err := growthsvc.GetRewardService().SaveTaskDefs(req.Items); err != nil {
		res.ErrorCode, res.ErrorMsg = mapErr(err)
		return
	}
	res.ErrorCode = 0
	res.ErrorMsg = "success"
}

func OpsUsers(c *gin.Context) {
	ctx := context.GetContext()
	var res struct {
		middleware.CommonResponse
		Items []usersvc.UserView `json:"items"`
	}
	res.RequestId = ctx.Logid
	defer done(c, ctx, &res)
	f := usersvc.UserFilter{
		Channel: c.Query("channel"), Platform: c.Query("platform"), AccountType: c.Query("account_type"),
	}
	if v := c.Query("is_vip"); v == "true" || v == "1" {
		b := true
		f.IsVIP = &b
	} else if v == "false" || v == "0" {
		b := false
		f.IsVIP = &b
	}
	if v := c.Query("coin_min"); v != "" {
		var n int
		if _, err := fmt.Sscanf(v, "%d", &n); err == nil {
			f.CoinMin = &n
		}
	}
	if v := c.Query("coin_max"); v != "" {
		var n int
		if _, err := fmt.Sscanf(v, "%d", &n); err == nil {
			f.CoinMax = &n
		}
	}
	if v := c.Query("active_within_days"); v != "" {
		var n int
		if _, err := fmt.Sscanf(v, "%d", &n); err == nil {
			f.ActiveWithinDays = &n
		}
	}
	res.ErrorCode = 0
	res.ErrorMsg = "success"
	res.Items = usersvc.GetService().FilterUsers(f)
}

func mapErr(err error) (int32, string) {
	switch {
	case errors.Is(err, usersvc.ErrParamInvalid):
		return http.StatusBadRequest, "参数无效"
	case errors.Is(err, usersvc.ErrUnauthorized), errors.Is(err, usersvc.ErrNeedLogin):
		return http.StatusUnauthorized, "请先登录"
	case errors.Is(err, usersvc.ErrForbidden):
		return http.StatusForbidden, "无权限"
	case errors.Is(err, usersvc.ErrNotFound):
		return http.StatusNotFound, "资源不存在"
	case errors.Is(err, usersvc.ErrConflict), errors.Is(err, usersvc.ErrUserExists):
		return http.StatusConflict, "已存在"
	case errors.Is(err, usersvc.ErrInsufficient):
		return http.StatusPaymentRequired, "金币不足"
	case errors.Is(err, usersvc.ErrAlreadyDone):
		return http.StatusConflict, "已完成"
	case errors.Is(err, usersvc.ErrDailyLimit):
		return http.StatusTooManyRequests, "今日次数已用完"
	case errors.Is(err, usersvc.ErrWrongPassword):
		return http.StatusUnauthorized, "用户名或密码错误"
	default:
		return http.StatusInternalServerError, err.Error()
	}
}
