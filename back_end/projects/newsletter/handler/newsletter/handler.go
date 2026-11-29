package newsletter

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/glstr/futty_golang/back_end/application/snow_world/controller/middleware"
	"github.com/glstr/futty_golang/back_end/application/snow_world/controller/views"
	"github.com/glstr/futty_golang/back_end/infra/context"
	"github.com/glstr/futty_golang/back_end/infra/logger"
	svc "github.com/glstr/futty_golang/back_end/projects/newsletter/service/newsletter"
)

type listResponse struct {
	middleware.CommonResponse
	*svc.ListPage
}

type itemResponse struct {
	middleware.CommonResponse
	Item *svc.ArticleView `json:"item"`
}

func List(c *gin.Context) {
	ctx := context.GetContext()
	var res listResponse
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[NewsletterList] ")
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice("%s", ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	author := c.Query("author") == "1" || c.Query("author") == "true"
	page, serr := svc.GetService().List(author, c.Query("topic"))
	if serr != nil {
		err = serr
		return
	}
	res.ListPage = &page
}

func Detail(c *gin.Context) {
	ctx := context.GetContext()
	var res itemResponse
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[NewsletterDetail] ")
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice("%s", ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	id, e := strconv.ParseInt(c.Query("id"), 10, 64)
	if e != nil {
		err = views.ErrParamInvalid
		return
	}
	author := c.Query("author") == "1" || c.Query("author") == "true"
	item, serr := svc.GetService().Detail(id, author)
	if serr != nil {
		err = serr
		return
	}
	res.Item = &item
}

func Save(c *gin.Context) {
	ctx := context.GetContext()
	var res itemResponse
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[NewsletterSave] ")
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice("%s", ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	var body svc.SaveInput
	if c.BindJSON(&body) != nil {
		err = views.ErrParamInvalid
		return
	}
	item, serr := svc.GetService().Save(body)
	if serr != nil {
		err = serr
		return
	}
	res.Item = &item
}

func Publish(c *gin.Context) {
	ctx := context.GetContext()
	var res itemResponse
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[NewsletterPublish] ")
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice("%s", ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	var body struct {
		ID int64 `json:"id"`
	}
	if c.BindJSON(&body) != nil || body.ID == 0 {
		err = views.ErrParamInvalid
		return
	}
	item, serr := svc.GetService().Publish(body.ID)
	if serr != nil {
		err = serr
		return
	}
	res.Item = &item
}

func Subscribe(c *gin.Context) {
	ctx := context.GetContext()
	var res middleware.CommonResponse
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[NewsletterSubscribe] ")
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice("%s", ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	var body struct {
		Email string `json:"email"`
	}
	if c.BindJSON(&body) != nil {
		err = views.ErrParamInvalid
		return
	}
	err = svc.GetService().Subscribe(body.Email)
}

func RSS(c *gin.Context) {
	xml, err := svc.GetService().RSS()
	if err != nil {
		c.String(500, "rss error")
		return
	}
	c.Header("Content-Type", "application/rss+xml; charset=utf-8")
	c.String(200, xml)
}
