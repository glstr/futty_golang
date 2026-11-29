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
	svc "github.com/glstr/futty_golang/back_end/projects/drama_walker/service/content"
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

func OpsSaveHome(c *gin.Context) {
	ctx := context.GetContext()
	var req struct {
		Modules []svc.HomeModule `json:"modules"`
	}
	var res middleware.CommonResponse
	res.RequestId = ctx.Logid
	defer done(c, ctx, &res)
	if err := c.ShouldBindJSON(&req); err != nil {
		res.ErrorCode, res.ErrorMsg = http.StatusBadRequest, "参数无效"
		return
	}
	if err := svc.GetService().SaveHomeLayout(req.Modules); err != nil {
		res.ErrorCode, res.ErrorMsg = mapErr(err)
		return
	}
	res.ErrorCode = 0
	res.ErrorMsg = "success"
}

func OpsSaveTabs(c *gin.Context) {
	ctx := context.GetContext()
	var req struct {
		Tabs []svc.TabConfig `json:"tabs"`
	}
	var res middleware.CommonResponse
	res.RequestId = ctx.Logid
	defer done(c, ctx, &res)
	if err := c.ShouldBindJSON(&req); err != nil {
		res.ErrorCode, res.ErrorMsg = http.StatusBadRequest, "参数无效"
		return
	}
	if err := svc.GetService().SaveTabs(req.Tabs); err != nil {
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
		Items []svc.Sku `json:"items"`
	}
	res.RequestId = ctx.Logid
	defer done(c, ctx, &res)
	res.ErrorCode = 0
	res.ErrorMsg = "success"
	res.Items = svc.GetService().GetSKUs()
}

func OpsSaveSKU(c *gin.Context) {
	ctx := context.GetContext()
	var req struct {
		Items []svc.Sku `json:"items"`
	}
	var res middleware.CommonResponse
	res.RequestId = ctx.Logid
	defer done(c, ctx, &res)
	if err := c.ShouldBindJSON(&req); err != nil {
		res.ErrorCode, res.ErrorMsg = http.StatusBadRequest, "参数无效"
		return
	}
	if err := svc.GetService().SaveSKUs(req.Items); err != nil {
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
		Items []svc.CampaignConfig `json:"items"`
	}
	res.RequestId = ctx.Logid
	defer done(c, ctx, &res)
	res.ErrorCode = 0
	res.ErrorMsg = "success"
	res.Items = svc.GetService().GetCampaignConfigs()
}

func OpsSaveCampaigns(c *gin.Context) {
	ctx := context.GetContext()
	var req struct {
		Items []svc.CampaignConfig `json:"items"`
	}
	var res middleware.CommonResponse
	res.RequestId = ctx.Logid
	defer done(c, ctx, &res)
	if err := c.ShouldBindJSON(&req); err != nil {
		res.ErrorCode, res.ErrorMsg = http.StatusBadRequest, "参数无效"
		return
	}
	if err := svc.GetService().SaveCampaignConfigs(req.Items); err != nil {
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
		Items []svc.TaskDef `json:"items"`
	}
	res.RequestId = ctx.Logid
	defer done(c, ctx, &res)
	res.ErrorCode = 0
	res.ErrorMsg = "success"
	res.Items = svc.GetService().GetTaskDefs()
}

func OpsSaveTasks(c *gin.Context) {
	ctx := context.GetContext()
	var req struct {
		Items []svc.TaskDef `json:"items"`
	}
	var res middleware.CommonResponse
	res.RequestId = ctx.Logid
	defer done(c, ctx, &res)
	if err := c.ShouldBindJSON(&req); err != nil {
		res.ErrorCode, res.ErrorMsg = http.StatusBadRequest, "参数无效"
		return
	}
	if err := svc.GetService().SaveTaskDefs(req.Items); err != nil {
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
		Items []svc.UserView `json:"items"`
	}
	res.RequestId = ctx.Logid
	defer done(c, ctx, &res)
	f := svc.UserFilter{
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
	res.Items = svc.GetService().FilterUsers(f)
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
