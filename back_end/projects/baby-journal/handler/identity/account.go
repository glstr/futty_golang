package identity

import (
	"github.com/gin-gonic/gin"
	"github.com/glstr/futty_golang/back_end/application/snow_world/controller/middleware"
	"github.com/glstr/futty_golang/back_end/application/snow_world/controller/views"
	"github.com/glstr/futty_golang/back_end/infra/context"
	"github.com/glstr/futty_golang/back_end/infra/logger"
	svc "github.com/glstr/futty_golang/back_end/projects/baby-journal/service/identity"
)

type AccountRegisterResponse struct {
	middleware.CommonResponse
	*svc.AccountRegisterResp
}

type AccountLoginResponse struct {
	middleware.CommonResponse
	*svc.AccountLoginResp
}

type AccountMeResponse struct {
	middleware.CommonResponse
	*svc.AccountMeResp
}

func AccountRegister(c *gin.Context) {
	ctx := context.GetContext()
	var res AccountRegisterResponse
	res.CommonResponse.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[AccountRegister] ")
	var err error
	defer func() {
		res.CommonResponse.ErrorCode, res.CommonResponse.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice(ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	var req svc.AccountRegisterReq
	if jerr := middleware.GetJsonParam(c, &req); jerr != nil {
		err = views.ErrParamInvalid
		return
	}
	resp, serr := svc.GetAccountService().Register(&req)
	if serr != nil {
		err = serr
		return
	}
	res.AccountRegisterResp = resp
}

func AccountLogin(c *gin.Context) {
	ctx := context.GetContext()
	var res AccountLoginResponse
	res.CommonResponse.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[AccountLogin] ")
	var err error
	defer func() {
		res.CommonResponse.ErrorCode, res.CommonResponse.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice(ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	var req svc.AccountLoginReq
	if jerr := middleware.GetJsonParam(c, &req); jerr != nil {
		err = views.ErrParamInvalid
		return
	}
	resp, serr := svc.GetAccountService().Login(&req)
	if serr != nil {
		err = serr
		return
	}
	res.AccountLoginResp = resp
}

func AccountLogout(c *gin.Context) {
	ctx := context.GetContext()
	var res middleware.CommonResponse
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[AccountLogout] ")
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice(ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	err = svc.GetAccountService().Logout(middleware.BearerToken(c))
}

func AccountMe(c *gin.Context) {
	ctx := context.GetContext()
	var res AccountMeResponse
	res.CommonResponse.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[AccountMe] ")
	var err error
	defer func() {
		res.CommonResponse.ErrorCode, res.CommonResponse.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice(ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	resp, serr := svc.GetAccountService().Me(middleware.UserID(c))
	if serr != nil {
		err = serr
		return
	}
	res.AccountMeResp = resp
}
