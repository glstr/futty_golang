package secondbrain

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/glstr/futty_golang/back_end/application/snow_world/controller/middleware"
	"github.com/glstr/futty_golang/back_end/application/snow_world/controller/views"
	"github.com/glstr/futty_golang/back_end/infra/context"
	"github.com/glstr/futty_golang/back_end/infra/logger"
	svc "github.com/glstr/futty_golang/back_end/projects/ai-workbench/service/secondbrain"
)

type listResponse struct {
	middleware.CommonResponse
	*svc.ListPage
}

type itemResponse struct {
	middleware.CommonResponse
	Item *svc.NoteView `json:"item"`
}

func List(c *gin.Context) {
	ctx := context.GetContext()
	var res listResponse
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[SecondBrainList] ")
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice("%s", ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	page, serr := svc.GetService().List(c.Query("q"), c.Query("tag"))
	if serr != nil {
		err = serr
		return
	}
	res.ListPage = &page
}

func Create(c *gin.Context) {
	ctx := context.GetContext()
	var res itemResponse
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[SecondBrainCreate] ")
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice("%s", ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	var body svc.UpsertInput
	if c.BindJSON(&body) != nil {
		err = views.ErrParamInvalid
		return
	}
	item, serr := svc.GetService().Create(body)
	if serr != nil {
		err = serr
		return
	}
	res.Item = &item
}

func Patch(c *gin.Context) {
	ctx := context.GetContext()
	var res itemResponse
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[SecondBrainPatch] ")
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
	var body svc.UpsertInput
	if c.BindJSON(&body) != nil {
		err = views.ErrParamInvalid
		return
	}
	item, serr := svc.GetService().Patch(id, body)
	if serr != nil {
		err = serr
		return
	}
	res.Item = &item
}

func Delete(c *gin.Context) {
	ctx := context.GetContext()
	var res middleware.CommonResponse
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[SecondBrainDelete] ")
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
	err = svc.GetService().Delete(id)
}

func Share(c *gin.Context) {
	ctx := context.GetContext()
	var res itemResponse
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[SecondBrainShare] ")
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
	item, serr := svc.GetService().Share(id)
	if serr != nil {
		err = serr
		return
	}
	res.Item = &item
}

func GetShare(c *gin.Context) {
	ctx := context.GetContext()
	var res itemResponse
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[SecondBrainGetShare] ")
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice("%s", ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	item, serr := svc.GetService().GetByShare(c.Param("token"))
	if serr != nil {
		err = serr
		return
	}
	res.Item = &item
}
