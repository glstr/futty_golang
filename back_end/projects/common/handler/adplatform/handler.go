package adplatform

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/glstr/futty_golang/back_end/application/snow_world/controller/middleware"
	"github.com/glstr/futty_golang/back_end/application/snow_world/controller/views"
	"github.com/glstr/futty_golang/back_end/infra/context"
	"github.com/glstr/futty_golang/back_end/infra/logger"
	svc "github.com/glstr/futty_golang/back_end/projects/common/service/adplatform"
)

type listResp struct {
	middleware.CommonResponse
	*svc.AccountListResp
}

type okResp struct {
	middleware.CommonResponse
	*svc.OKResp
}

type summaryResp struct {
	middleware.CommonResponse
	*svc.SummaryResp
}

func NetworkList(c *gin.Context) {
	ctx := context.GetContext()
	var res listResp
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[AdNetworkList] ")
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice(ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	resp, serr := svc.GetService().ListAccounts()
	if serr != nil {
		err = serr
		return
	}
	res.AccountListResp = resp
}

func AccountSave(c *gin.Context) {
	ctx := context.GetContext()
	var res okResp
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[AdAccountSave] ")
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice(ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	var req svc.SaveAccountReq
	if jerr := middleware.GetJsonParam(c, &req); jerr != nil {
		err = views.ErrParamInvalid
		return
	}
	resp, serr := svc.GetService().SaveAccount(&req)
	if serr != nil {
		err = serr
		return
	}
	res.OKResp = resp
}

func AccountDelete(c *gin.Context) {
	ctx := context.GetContext()
	var res okResp
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[AdAccountDelete] ")
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice(ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	var req svc.IDReq
	if jerr := middleware.GetJsonParam(c, &req); jerr != nil {
		err = views.ErrParamInvalid
		return
	}
	resp, serr := svc.GetService().DeleteAccount(req.ID)
	if serr != nil {
		err = serr
		return
	}
	res.OKResp = resp
}

func RevenueSync(c *gin.Context) {
	ctx := context.GetContext()
	var res okResp
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[AdRevenueSync] ")
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice(ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	var req svc.SyncReq
	if jerr := middleware.GetJsonParam(c, &req); jerr != nil {
		err = views.ErrParamInvalid
		return
	}
	resp, serr := svc.GetService().Sync(&req)
	if serr != nil {
		err = serr
		return
	}
	res.OKResp = resp
}

func RevenueSample(c *gin.Context) {
	ctx := context.GetContext()
	var res okResp
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[AdRevenueSample] ")
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice(ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	var req svc.SyncReq
	_ = middleware.GetJsonParam(c, &req)
	resp, serr := svc.GetService().LoadSample(req.Start, req.End)
	if serr != nil {
		err = serr
		return
	}
	res.OKResp = resp
}

func RevenueSummary(c *gin.Context) {
	ctx := context.GetContext()
	var res summaryResp
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[AdRevenueSummary] ")
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice(ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	var accountID uint64
	if raw := c.Query("account_id"); raw != "" {
		n, perr := strconv.ParseUint(raw, 10, 64)
		if perr != nil {
			err = views.ErrParamInvalid
			return
		}
		accountID = n
	}
	resp, serr := svc.GetService().Summary(accountID, c.Query("network"), c.Query("start"), c.Query("end"))
	if serr != nil {
		err = serr
		return
	}
	res.SummaryResp = resp
}
