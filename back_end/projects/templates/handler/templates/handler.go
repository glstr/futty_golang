package templates

import (
	"github.com/gin-gonic/gin"
	"github.com/glstr/futty_golang/back_end/application/snow_world/controller/middleware"
	"github.com/glstr/futty_golang/back_end/application/snow_world/controller/views"
	"github.com/glstr/futty_golang/back_end/infra/context"
	"github.com/glstr/futty_golang/back_end/infra/logger"
	svc "github.com/glstr/futty_golang/back_end/projects/templates/service/templates"
)

type listResponse struct {
	middleware.CommonResponse
	*svc.ListPage
}

type detailResponse struct {
	middleware.CommonResponse
	Item    *svc.ItemView `json:"item"`
	Preview string        `json:"preview"`
}

type downloadResponse struct {
	middleware.CommonResponse
	Filename string `json:"filename"`
	Content  string `json:"content"`
}

func List(c *gin.Context) {
	ctx := context.GetContext()
	var res listResponse
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[TemplatesList] ")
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

func Detail(c *gin.Context) {
	ctx := context.GetContext()
	var res detailResponse
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[TemplatesDetail] ")
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice("%s", ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	item, preview, serr := svc.GetService().Detail(c.Param("id"))
	if serr != nil {
		err = serr
		return
	}
	res.Item = &item
	res.Preview = preview
}

func Unlock(c *gin.Context) {
	ctx := context.GetContext()
	var res middleware.CommonResponse
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[TemplatesUnlock] ")
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice("%s", ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	var body struct {
		ID       string `json:"id"`
		FullPack bool   `json:"full_pack"`
	}
	if c.BindJSON(&body) != nil {
		err = views.ErrParamInvalid
		return
	}
	err = svc.GetService().Unlock(body.ID, body.FullPack)
}

func Download(c *gin.Context) {
	ctx := context.GetContext()
	var res downloadResponse
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[TemplatesDownload] ")
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice("%s", ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	name, content, serr := svc.GetService().Download(c.Param("id"))
	if serr != nil {
		err = serr
		return
	}
	res.Filename = name
	res.Content = content
}
