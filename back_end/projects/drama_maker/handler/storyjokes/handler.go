package storyjokes

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/glstr/futty_golang/back_end/application/snow_world/controller/middleware"
	"github.com/glstr/futty_golang/back_end/application/snow_world/controller/views"
	"github.com/glstr/futty_golang/back_end/infra/context"
	"github.com/glstr/futty_golang/back_end/infra/logger"
	svc "github.com/glstr/futty_golang/back_end/projects/drama_maker/service/storyjokes"
)

type pageResponse struct {
	middleware.CommonResponse
	*svc.Page
}

type runResponse struct {
	middleware.CommonResponse
	*svc.RunResult
}

func List(c *gin.Context) {
	ctx := context.GetContext()
	var res pageResponse
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[StoryJokesList] ")
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice("%s", ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	page, serr := svc.GetService().Page(c.Query("category"))
	if serr != nil {
		err = serr
		return
	}
	res.Page = &page
}

func Run(c *gin.Context) {
	ctx := context.GetContext()
	var res runResponse
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[StoryJokesRun] ")
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice("%s", ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	var body struct {
		Category string `json:"category"`
	}
	_ = c.ShouldBindJSON(&body)
	out, serr := svc.GetService().Run(body.Category, time.Now())
	if serr != nil {
		err = serr
		return
	}
	res.RunResult = &out
}

func Schedule(c *gin.Context) {
	ctx := context.GetContext()
	var res middleware.CommonResponse
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[StoryJokesSchedule] ")
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice("%s", ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	var body struct {
		Category string `json:"category"`
		Mode     string `json:"mode"`
	}
	if c.BindJSON(&body) != nil {
		err = views.ErrParamInvalid
		return
	}
	err = svc.GetService().SetSchedule(body.Category, body.Mode, time.Now())
}
