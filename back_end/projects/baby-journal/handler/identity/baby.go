package identity

import (
	"github.com/gin-gonic/gin"
	"github.com/glstr/futty_golang/back_end/application/snow_world/controller/middleware"
	"github.com/glstr/futty_golang/back_end/application/snow_world/controller/views"
	"github.com/glstr/futty_golang/back_end/infra/context"
	"github.com/glstr/futty_golang/back_end/infra/logger"
	svc "github.com/glstr/futty_golang/back_end/projects/baby-journal/service/identity"
	"github.com/glstr/futty_golang/back_end/infra/utils"
)

type BabyCreateResponse struct {
	middleware.CommonResponse
	*svc.BabyCreateResp
}

type BabyUpdateResponse struct {
	middleware.CommonResponse
	*svc.BabyUpdateResp
}

type BabyListResponse struct {
	middleware.CommonResponse
	*svc.BabyListResp
}

type BabyDeleteResponse struct {
	middleware.CommonResponse
	*svc.BabyDeleteResp
}

func BabyCreate(c *gin.Context) {
	ctx := context.GetContext()
	var res BabyCreateResponse
	res.CommonResponse.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[BabyCreate] ")
	var err error
	defer func() {
		res.CommonResponse.ErrorCode, res.CommonResponse.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice(ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()

	var req svc.BabyCreateReq
	if c.Request != nil && c.Request.ContentLength != 0 {
		if jerr := middleware.GetJsonParam(c, &req); jerr != nil {
			err = views.ErrParamInvalid
			ctx.LogBuffer.WriteLog("bind_error[%s]", jerr.Error())
			return
		}
	}
	if uid := middleware.UserID(c); uid != 0 {
		req.OwnerUserID = uid
	}
	svc := svc.GetBabyService()
	resp, serr := svc.Create(&req)
	if serr != nil {
		err = serr
		ctx.LogBuffer.WriteLog("service_error[%s]", serr.Error())
		return
	}
	res.BabyCreateResp = resp
	ctx.LogBuffer.WriteLog("baby_id[%d]", resp.BabyID)
}

func BabyUpdate(c *gin.Context) {
	ctx := context.GetContext()
	var res BabyUpdateResponse
	res.CommonResponse.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[BabyUpdate] ")
	var err error
	defer func() {
		res.CommonResponse.ErrorCode, res.CommonResponse.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice(ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()

	var req svc.BabyUpdateReq
	if c.Request != nil && c.Request.ContentLength != 0 {
		if jerr := middleware.GetJsonParam(c, &req); jerr != nil {
			err = views.ErrParamInvalid
			ctx.LogBuffer.WriteLog("bind_error[%s]", jerr.Error())
			return
		}
	}
	if uid := middleware.UserID(c); uid != 0 {
		req.OwnerUserID = uid
	}
	svc := svc.GetBabyService()
	resp, serr := svc.Update(&req)
	if serr != nil {
		err = serr
		ctx.LogBuffer.WriteLog("service_error[%s]", serr.Error())
		return
	}
	res.BabyUpdateResp = resp
	ctx.LogBuffer.WriteLog("success[%v]", resp.Success)
}

func BabyList(c *gin.Context) {
	ctx := context.GetContext()
	var res BabyListResponse
	res.CommonResponse.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[BabyList] ")
	var err error
	defer func() {
		res.CommonResponse.ErrorCode, res.CommonResponse.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice(ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()

	req := &svc.BabyListReq{
		OwnerUserID: utils.BindQueryUint64(c, "owner_user_id", 0),
	}
	if uid := middleware.UserID(c); uid != 0 {
		req.OwnerUserID = uid
	}
	if req.OwnerUserID == 0 {
		err = views.ErrParamInvalid
		ctx.LogBuffer.WriteLog("error_msg[owner_user_id required]")
		return
	}
	svc := svc.GetBabyService()
	resp, serr := svc.List(req)
	if serr != nil {
		err = serr
		ctx.LogBuffer.WriteLog("service_error[%s]", serr.Error())
		return
	}
	res.BabyListResp = resp
	ctx.LogBuffer.WriteLog("list_len[%d]", len(resp.List))
}

func BabyDelete(c *gin.Context) {
	ctx := context.GetContext()
	var res BabyDeleteResponse
	res.CommonResponse.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[BabyDelete] ")
	var err error
	defer func() {
		res.CommonResponse.ErrorCode, res.CommonResponse.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice(ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()

	var req svc.BabyDeleteReq
	if c.Request != nil && c.Request.ContentLength != 0 {
		if jerr := middleware.GetJsonParam(c, &req); jerr != nil {
			err = views.ErrParamInvalid
			ctx.LogBuffer.WriteLog("bind_error[%s]", jerr.Error())
			return
		}
	}
	if uid := middleware.UserID(c); uid != 0 {
		req.OwnerUserID = uid
	}
	svc := svc.GetBabyService()
	resp, serr := svc.Delete(&req)
	if serr != nil {
		err = serr
		ctx.LogBuffer.WriteLog("service_error[%s]", serr.Error())
		return
	}
	res.BabyDeleteResp = resp
	ctx.LogBuffer.WriteLog("success[%v]", resp.Success)
}
