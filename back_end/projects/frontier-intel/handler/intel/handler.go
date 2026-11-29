package intel

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/glstr/futty_golang/back_end/application/snow_world/controller/middleware"
	"github.com/glstr/futty_golang/back_end/application/snow_world/controller/views"
	"github.com/glstr/futty_golang/back_end/infra/context"
	"github.com/glstr/futty_golang/back_end/infra/logger"
	svc "github.com/glstr/futty_golang/back_end/projects/frontier-intel/service/intel"
)

type listResponse struct {
	middleware.CommonResponse
	*svc.ListPage
}

type ruleResponse struct {
	middleware.CommonResponse
	Item *svc.RuleView `json:"item"`
}

type runResponse struct {
	middleware.CommonResponse
	*svc.RunResult
}

func List(c *gin.Context) {
	ctx := context.GetContext()
	var res listResponse
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[IntelList] ")
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice("%s", ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	page, serr := svc.GetService().List()
	if serr != nil {
		err = serr
		return
	}
	res.ListPage = &page
}

func CreateRule(c *gin.Context) {
	ctx := context.GetContext()
	var res ruleResponse
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[IntelCreateRule] ")
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice("%s", ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	var body struct {
		Keyword string `json:"keyword"`
	}
	if c.BindJSON(&body) != nil {
		err = views.ErrParamInvalid
		return
	}
	item, serr := svc.GetService().CreateRule(body.Keyword)
	if serr != nil {
		err = serr
		return
	}
	res.Item = &item
}

func UpdateRule(c *gin.Context) {
	ctx := context.GetContext()
	var res middleware.CommonResponse
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[IntelUpdateRule] ")
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice("%s", ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	id, e := strconv.ParseInt(c.Param("id"), 10, 64)
	if e != nil {
		err = views.ErrParamInvalid
		return
	}
	var body struct {
		Keyword string `json:"keyword"`
		Enabled bool   `json:"enabled"`
	}
	if c.BindJSON(&body) != nil {
		err = views.ErrParamInvalid
		return
	}
	err = svc.GetService().UpdateRule(id, body.Keyword, body.Enabled)
}

func DeleteRule(c *gin.Context) {
	ctx := context.GetContext()
	var res middleware.CommonResponse
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[IntelDeleteRule] ")
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice("%s", ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	id, e := strconv.ParseInt(c.Param("id"), 10, 64)
	if e != nil {
		err = views.ErrParamInvalid
		return
	}
	err = svc.GetService().DeleteRule(id)
}

func Run(c *gin.Context) {
	ctx := context.GetContext()
	var res runResponse
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[IntelRun] ")
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice("%s", ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	out, serr := svc.GetService().Run()
	if serr != nil {
		err = serr
		return
	}
	res.RunResult = &out
}

func SetPro(c *gin.Context) {
	ctx := context.GetContext()
	var res middleware.CommonResponse
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[IntelSetPro] ")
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
