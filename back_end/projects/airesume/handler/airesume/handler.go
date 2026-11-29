package airesume

import (
	"github.com/gin-gonic/gin"
	"github.com/glstr/futty_golang/back_end/application/snow_world/controller/middleware"
	"github.com/glstr/futty_golang/back_end/application/snow_world/controller/views"
	"github.com/glstr/futty_golang/back_end/infra/context"
	"github.com/glstr/futty_golang/back_end/infra/logger"
	svc "github.com/glstr/futty_golang/back_end/projects/airesume/service/airesume"
)

type workspaceResponse struct {
	middleware.CommonResponse
	*svc.Workspace
}

type rewriteResponse struct {
	middleware.CommonResponse
	*svc.RewriteResult
}

func Workspace(c *gin.Context) {
	ctx := context.GetContext()
	var res workspaceResponse
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[AIResumeWorkspace] ")
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice("%s", ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	ws, serr := svc.GetService().Workspace()
	if serr != nil {
		err = serr
		return
	}
	res.Workspace = &ws
}

func Rewrite(c *gin.Context) {
	ctx := context.GetContext()
	var res rewriteResponse
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[AIResumeRewrite] ")
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice("%s", ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	var body svc.RewriteInput
	if c.BindJSON(&body) != nil {
		err = views.ErrParamInvalid
		return
	}
	out, serr := svc.GetService().Rewrite(body)
	if serr != nil {
		err = serr
		return
	}
	res.RewriteResult = &out
}

func SetPro(c *gin.Context) {
	ctx := context.GetContext()
	var res middleware.CommonResponse
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[AIResumeSetPro] ")
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice("%s", ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	var body struct {
		IsPro bool `json:"is_pro"`
	}
	if c.BindJSON(&body) != nil {
		err = views.ErrParamInvalid
		return
	}
	err = svc.GetService().SetPro(body.IsPro)
}

func BuyCredits(c *gin.Context) {
	ctx := context.GetContext()
	var res middleware.CommonResponse
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[AIResumeBuyCredits] ")
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice("%s", ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	var body struct {
		N int `json:"n"`
	}
	_ = c.BindJSON(&body)
	err = svc.GetService().BuyCredits(body.N)
}
