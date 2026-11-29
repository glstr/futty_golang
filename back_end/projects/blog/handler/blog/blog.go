package blog

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/glstr/futty_golang/back_end/application/snow_world/controller/middleware"
	"github.com/glstr/futty_golang/back_end/application/snow_world/controller/views"
	"github.com/glstr/futty_golang/back_end/infra/context"
	"github.com/glstr/futty_golang/back_end/infra/logger"
	svc "github.com/glstr/futty_golang/back_end/projects/blog/service/blog"
)

type ListResponse struct {
	middleware.CommonResponse
	*svc.ListResp
}

type DetailResponse struct {
	middleware.CommonResponse
	*svc.PostView
}

type OKResponse struct {
	middleware.CommonResponse
	*svc.OKResp
}

type RevisionsResponse struct {
	middleware.CommonResponse
	*svc.RevisionsResp
}

type ReadingListResponse struct {
	middleware.CommonResponse
	*svc.ReadingListResp
}

type StatsResponse struct {
	middleware.CommonResponse
	*svc.StatsResp
}

func BlogList(c *gin.Context) {
	ctx := context.GetContext()
	var res ListResponse
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[BlogList] ")
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice(ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	resp, serr := svc.GetBlogService().List(middleware.UserID(c))
	if serr != nil {
		err = serr
		return
	}
	res.ListResp = resp
}

func BlogDetail(c *gin.Context) {
	ctx := context.GetContext()
	var res DetailResponse
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[BlogDetail] ")
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice(ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	id, perr := strconv.ParseUint(c.Query("id"), 10, 64)
	if perr != nil || id == 0 {
		err = views.ErrParamInvalid
		return
	}
	resp, serr := svc.GetBlogService().Detail(middleware.UserID(c), id)
	if serr != nil {
		err = serr
		return
	}
	res.PostView = resp
}

func BlogSave(c *gin.Context) {
	ctx := context.GetContext()
	var res OKResponse
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[BlogSave] ")
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice(ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	var req svc.SaveReq
	if jerr := middleware.GetJsonParam(c, &req); jerr != nil {
		err = views.ErrParamInvalid
		return
	}
	resp, serr := svc.GetBlogService().Save(middleware.UserID(c), &req)
	if serr != nil {
		err = serr
		return
	}
	res.OKResp = resp
}

func BlogPublish(c *gin.Context) {
	ctx := context.GetContext()
	var res OKResponse
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[BlogPublish] ")
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice(ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	var req svc.IDReq
	if jerr := middleware.GetJsonParam(c, &req); jerr != nil || req.ID == 0 {
		err = views.ErrParamInvalid
		return
	}
	resp, serr := svc.GetBlogService().Publish(middleware.UserID(c), req.ID)
	if serr != nil {
		err = serr
		return
	}
	res.OKResp = resp
}

func BlogUnpublish(c *gin.Context) {
	ctx := context.GetContext()
	var res OKResponse
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[BlogUnpublish] ")
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice(ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	var req svc.IDReq
	if jerr := middleware.GetJsonParam(c, &req); jerr != nil || req.ID == 0 {
		err = views.ErrParamInvalid
		return
	}
	resp, serr := svc.GetBlogService().Unpublish(middleware.UserID(c), req.ID)
	if serr != nil {
		err = serr
		return
	}
	res.OKResp = resp
}

func BlogDelete(c *gin.Context) {
	ctx := context.GetContext()
	var res OKResponse
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[BlogDelete] ")
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice(ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	var req svc.IDReq
	if jerr := middleware.GetJsonParam(c, &req); jerr != nil || req.ID == 0 {
		err = views.ErrParamInvalid
		return
	}
	resp, serr := svc.GetBlogService().Delete(middleware.UserID(c), req.ID)
	if serr != nil {
		err = serr
		return
	}
	res.OKResp = resp
}

func BlogRevisions(c *gin.Context) {
	ctx := context.GetContext()
	var res RevisionsResponse
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[BlogRevisions] ")
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice(ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	id, perr := strconv.ParseUint(c.Query("id"), 10, 64)
	if perr != nil || id == 0 {
		err = views.ErrParamInvalid
		return
	}
	resp, serr := svc.GetBlogService().Revisions(middleware.UserID(c), id)
	if serr != nil {
		err = serr
		return
	}
	res.RevisionsResp = resp
}

func BlogRestore(c *gin.Context) {
	ctx := context.GetContext()
	var res OKResponse
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[BlogRestore] ")
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice(ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	var req svc.RestoreReq
	if jerr := middleware.GetJsonParam(c, &req); jerr != nil {
		err = views.ErrParamInvalid
		return
	}
	resp, serr := svc.GetBlogService().Restore(middleware.UserID(c), &req)
	if serr != nil {
		err = serr
		return
	}
	res.OKResp = resp
}

func BlogReadingHistoryGet(c *gin.Context) {
	ctx := context.GetContext()
	var res ReadingListResponse
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[BlogReadingHistoryGet] ")
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice(ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	deviceKey := c.Query("device_key")
	resp, serr := svc.GetBlogService().ListReading(middleware.UserID(c), deviceKey)
	if serr != nil {
		err = serr
		return
	}
	res.ReadingListResp = resp
}

func BlogReadingHistoryPost(c *gin.Context) {
	ctx := context.GetContext()
	var res OKResponse
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[BlogReadingHistoryPost] ")
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice(ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	var req svc.ReadingUpsertReq
	if jerr := middleware.GetJsonParam(c, &req); jerr != nil {
		err = views.ErrParamInvalid
		return
	}
	resp, serr := svc.GetBlogService().UpsertReading(middleware.UserID(c), &req)
	if serr != nil {
		err = serr
		return
	}
	res.OKResp = resp
}

func BlogView(c *gin.Context) {
	ctx := context.GetContext()
	var res OKResponse
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[BlogView] ")
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice(ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	var req svc.ViewReq
	if jerr := middleware.GetJsonParam(c, &req); jerr != nil {
		err = views.ErrParamInvalid
		return
	}
	resp, serr := svc.GetBlogService().RecordView(middleware.UserID(c), &req)
	if serr != nil {
		err = serr
		return
	}
	res.OKResp = resp
}

func BlogStats(c *gin.Context) {
	ctx := context.GetContext()
	var res StatsResponse
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[BlogStats] ")
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice(ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	id, perr := strconv.ParseUint(c.Query("id"), 10, 64)
	if perr != nil || id == 0 {
		err = views.ErrParamInvalid
		return
	}
	resp, serr := svc.GetBlogService().Stats(middleware.UserID(c), id)
	if serr != nil {
		err = serr
		return
	}
	res.StatsResp = resp
}
