package formula

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/glstr/futty_golang/back_end/application/snow_world/controller/middleware"
	"github.com/glstr/futty_golang/back_end/application/snow_world/controller/views"
	"github.com/glstr/futty_golang/back_end/infra/context"
	"github.com/glstr/futty_golang/back_end/infra/logger"
	svc "github.com/glstr/futty_golang/back_end/projects/formula/service/formula"
)

type FormulaListResponse struct {
	middleware.CommonResponse
	*svc.FormulaListResp
}

type FormulaDetailResponse struct {
	middleware.CommonResponse
	*svc.FormulaView
}

type FormulaOKResponse struct {
	middleware.CommonResponse
	*svc.FormulaOKResp
}

type FormulaPreviewResponse struct {
	middleware.CommonResponse
	*svc.FormulaPreviewResp
}

func FormulaList(c *gin.Context) {
	ctx := context.GetContext()
	var res FormulaListResponse
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[FormulaList] ")
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice(ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	resp, serr := svc.GetFormulaService().List(middleware.UserID(c))
	if serr != nil {
		err = serr
		return
	}
	res.FormulaListResp = resp
}

func FormulaDetail(c *gin.Context) {
	ctx := context.GetContext()
	var res FormulaDetailResponse
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[FormulaDetail] ")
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
	resp, serr := svc.GetFormulaService().Detail(middleware.UserID(c), id)
	if serr != nil {
		err = serr
		return
	}
	res.FormulaView = resp
}

func FormulaCreate(c *gin.Context) {
	ctx := context.GetContext()
	var res FormulaOKResponse
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[FormulaCreate] ")
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice(ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	var req svc.FormulaUpsertReq
	if jerr := middleware.GetJsonParam(c, &req); jerr != nil {
		err = views.ErrParamInvalid
		return
	}
	resp, serr := svc.GetFormulaService().Create(middleware.UserID(c), &req)
	if serr != nil {
		err = serr
		return
	}
	res.FormulaOKResp = resp
}

func FormulaUpdate(c *gin.Context) {
	ctx := context.GetContext()
	var res FormulaOKResponse
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[FormulaUpdate] ")
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice(ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	var req svc.FormulaUpsertReq
	if jerr := middleware.GetJsonParam(c, &req); jerr != nil {
		err = views.ErrParamInvalid
		return
	}
	resp, serr := svc.GetFormulaService().Update(middleware.UserID(c), &req)
	if serr != nil {
		err = serr
		return
	}
	res.FormulaOKResp = resp
}

func FormulaDelete(c *gin.Context) {
	ctx := context.GetContext()
	var res FormulaOKResponse
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[FormulaDelete] ")
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice(ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	var req svc.FormulaIDReq
	if jerr := middleware.GetJsonParam(c, &req); jerr != nil {
		err = views.ErrParamInvalid
		return
	}
	resp, serr := svc.GetFormulaService().Delete(middleware.UserID(c), req.ID)
	if serr != nil {
		err = serr
		return
	}
	res.FormulaOKResp = resp
}

func FormulaPreview(c *gin.Context) {
	ctx := context.GetContext()
	var res FormulaPreviewResponse
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[FormulaPreview] ")
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice(ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	var req svc.FormulaPreviewReq
	if jerr := middleware.GetJsonParam(c, &req); jerr != nil {
		err = views.ErrParamInvalid
		return
	}
	resp, serr := svc.GetFormulaService().Preview(&req)
	if serr != nil {
		err = serr
		return
	}
	res.FormulaPreviewResp = resp
}
