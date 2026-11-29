package portrait

import (
	"github.com/gin-gonic/gin"
	"github.com/glstr/futty_golang/back_end/application/snow_world/controller/middleware"
	"github.com/glstr/futty_golang/back_end/application/snow_world/controller/views"
	"github.com/glstr/futty_golang/back_end/infra/context"
	"github.com/glstr/futty_golang/back_end/infra/logger"
	svc "github.com/glstr/futty_golang/back_end/projects/drama_operations/service/portrait"
)

type usersResp struct {
	middleware.CommonResponse
	Users []svc.Summary `json:"users"`
}

type detailResp struct {
	middleware.CommonResponse
	Detail svc.Detail `json:"detail"`
}

type segmentsResp struct {
	middleware.CommonResponse
	Segments []svc.SegmentView `json:"segments"`
}

type segmentResp struct {
	middleware.CommonResponse
	svc.SegmentDetail
}

type okResp struct {
	middleware.CommonResponse
}

func Users(c *gin.Context) {
	ctx := context.GetContext()
	var res usersResp
	res.RequestId = ctx.Logid
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice("%s", ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	res.Users, err = svc.GetService().Users(c.Query("q"))
}

func User(c *gin.Context) {
	ctx := context.GetContext()
	var res detailResp
	res.RequestId = ctx.Logid
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice("%s", ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	res.Detail, err = svc.GetService().Detail(c.Query("id"))
}

func Event(c *gin.Context) {
	ctx := context.GetContext()
	var res detailResp
	res.RequestId = ctx.Logid
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice("%s", ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	var in struct {
		UserID string `json:"user_id"`
		Type   string `json:"type"`
		Genre  string `json:"genre"`
	}
	if jerr := middleware.GetJsonParam(c, &in); jerr != nil {
		err = views.ErrParamInvalid
		return
	}
	res.Detail, err = svc.GetService().AddEvent(in.UserID, in.Type, in.Genre)
}

func Tag(c *gin.Context) {
	ctx := context.GetContext()
	var res detailResp
	res.RequestId = ctx.Logid
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice("%s", ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	var in struct {
		UserID string `json:"user_id"`
		Tag    string `json:"tag"`
		Op     string `json:"op"`
	}
	if jerr := middleware.GetJsonParam(c, &in); jerr != nil {
		err = views.ErrParamInvalid
		return
	}
	res.Detail, err = svc.GetService().SetTag(in.UserID, in.Tag, in.Op)
}

func Segments(c *gin.Context) {
	ctx := context.GetContext()
	var res segmentsResp
	res.RequestId = ctx.Logid
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice("%s", ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	res.Segments, err = svc.GetService().Segments()
}

func SaveSegment(c *gin.Context) {
	ctx := context.GetContext()
	var res segmentResp
	res.RequestId = ctx.Logid
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice("%s", ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	var in struct {
		Name      string `json:"name"`
		Lifecycle string `json:"lifecycle"`
		PayStatus string `json:"pay_status"`
		Interest  string `json:"interest"`
		Language  string `json:"language"`
		City      string `json:"city"`
	}
	if jerr := middleware.GetJsonParam(c, &in); jerr != nil {
		err = views.ErrParamInvalid
		return
	}
	d, e := svc.GetService().SaveSegment(in.Name, in.Lifecycle, in.PayStatus, in.Interest, in.Language, in.City)
	res.SegmentDetail = d
	err = e
}

func DeleteSegment(c *gin.Context) {
	ctx := context.GetContext()
	var res okResp
	res.RequestId = ctx.Logid
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice("%s", ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	var in struct {
		ID string `json:"id"`
	}
	if jerr := middleware.GetJsonParam(c, &in); jerr != nil {
		err = views.ErrParamInvalid
		return
	}
	err = svc.GetService().DeleteSegment(in.ID)
}

func Segment(c *gin.Context) {
	ctx := context.GetContext()
	var res segmentResp
	res.RequestId = ctx.Logid
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice("%s", ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	d, e := svc.GetService().Segment(c.Query("id"))
	res.SegmentDetail = d
	err = e
}

func Reset(c *gin.Context) {
	ctx := context.GetContext()
	var res okResp
	res.RequestId = ctx.Logid
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice("%s", ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	err = svc.GetService().Reset()
}
