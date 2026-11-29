package devtool

import (
	"github.com/gin-gonic/gin"
	"github.com/glstr/futty_golang/back_end/application/snow_world/controller/middleware"
	"github.com/glstr/futty_golang/back_end/application/snow_world/controller/views"
	"github.com/glstr/futty_golang/back_end/infra/context"
	"github.com/glstr/futty_golang/back_end/infra/logger"
	svc "github.com/glstr/futty_golang/back_end/projects/devtool/service/devtool"
)

type usageResponse struct {
	middleware.CommonResponse
	*svc.UsageView
}

type convertResponse struct {
	middleware.CommonResponse
	HTML  string         `json:"html"`
	Usage *svc.UsageView `json:"usage"`
}

func Usage(c *gin.Context) {
	ctx := context.GetContext()
	var res usageResponse
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[DevtoolUsage] ")
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice("%s", ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	u, serr := svc.GetService().Usage()
	if serr != nil {
		err = serr
		return
	}
	res.UsageView = &u
}

func EnsureKey(c *gin.Context) {
	ctx := context.GetContext()
	var res usageResponse
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[DevtoolKey] ")
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice("%s", ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	u, serr := svc.GetService().EnsureKey()
	if serr != nil {
		err = serr
		return
	}
	res.UsageView = &u
}

func Convert(c *gin.Context) {
	ctx := context.GetContext()
	var res convertResponse
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[DevtoolConvert] ")
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice("%s", ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	var body struct {
		Markdown string `json:"markdown"`
		APIKey   string `json:"api_key"`
	}
	if c.BindJSON(&body) != nil {
		err = views.ErrParamInvalid
		return
	}
	r, serr := svc.GetService().Convert(body.Markdown, body.APIKey)
	if serr != nil {
		err = serr
		return
	}
	res.HTML = r.HTML
	u := r.Usage
	res.Usage = &u
}
