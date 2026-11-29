package clipper

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/glstr/futty_golang/back_end/application/snow_world/controller/middleware"
	"github.com/glstr/futty_golang/back_end/application/snow_world/controller/views"
	"github.com/glstr/futty_golang/back_end/infra/context"
	"github.com/glstr/futty_golang/back_end/infra/logger"
	svc "github.com/glstr/futty_golang/back_end/projects/clipper/service/clipper"
)

type listResponse struct {
	middleware.CommonResponse
	*svc.ListPage
}

type itemResponse struct {
	middleware.CommonResponse
	Item *svc.ClipView `json:"item"`
}

func List(c *gin.Context) {
	ctx := context.GetContext()
	var res listResponse
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[ClipperList] ")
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

func Create(c *gin.Context) {
	ctx := context.GetContext()
	var res itemResponse
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[ClipperCreate] ")
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice("%s", ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	var body svc.CreateInput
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

func Delete(c *gin.Context) {
	ctx := context.GetContext()
	var res middleware.CommonResponse
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[ClipperDelete] ")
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

func SetPro(c *gin.Context) {
	ctx := context.GetContext()
	var res middleware.CommonResponse
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[ClipperSetPro] ")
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
