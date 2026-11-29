package courses

import (
	"github.com/gin-gonic/gin"
	"github.com/glstr/futty_golang/back_end/application/snow_world/controller/middleware"
	"github.com/glstr/futty_golang/back_end/application/snow_world/controller/views"
	"github.com/glstr/futty_golang/back_end/infra/context"
	"github.com/glstr/futty_golang/back_end/infra/logger"
	svc "github.com/glstr/futty_golang/back_end/projects/courses/service/courses"
)

type listResponse struct {
	middleware.CommonResponse
	*svc.ListPage
}

type detailResponse struct {
	middleware.CommonResponse
	*svc.CourseDetail
}

func List(c *gin.Context) {
	ctx := context.GetContext()
	var res listResponse
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[CoursesList] ")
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
	ctx.LogBuffer.WriteLog("method[CoursesDetail] ")
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice("%s", ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	id := c.Param("id")
	if id == "" {
		err = views.ErrParamInvalid
		return
	}
	d, serr := svc.GetService().Detail(id)
	if serr != nil {
		err = serr
		return
	}
	res.CourseDetail = &d
}

func MarkLesson(c *gin.Context) {
	ctx := context.GetContext()
	var res middleware.CommonResponse
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[CoursesMarkLesson] ")
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice("%s", ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	var body struct {
		CourseID string `json:"course_id"`
		LessonID string `json:"lesson_id"`
		Done     bool   `json:"done"`
	}
	if c.BindJSON(&body) != nil || body.CourseID == "" || body.LessonID == "" {
		err = views.ErrParamInvalid
		return
	}
	err = svc.GetService().MarkLesson(body.CourseID, body.LessonID, body.Done)
}

func SetPro(c *gin.Context) {
	ctx := context.GetContext()
	var res middleware.CommonResponse
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[CoursesSetPro] ")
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
