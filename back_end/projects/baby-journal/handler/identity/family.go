package identity

import (
	"github.com/gin-gonic/gin"
	"github.com/glstr/futty_golang/back_end/application/snow_world/controller/middleware"
	"github.com/glstr/futty_golang/back_end/application/snow_world/controller/views"
	"github.com/glstr/futty_golang/back_end/infra/context"
	"github.com/glstr/futty_golang/back_end/infra/logger"
	svc "github.com/glstr/futty_golang/back_end/projects/baby-journal/service/identity"
)

type FamilyInviteResponse struct {
	middleware.CommonResponse
	*svc.FamilyInviteResp
}

type FamilyJoinResponse struct {
	middleware.CommonResponse
	*svc.FamilyJoinResp
}

type FamilyMembersResponse struct {
	middleware.CommonResponse
	*svc.FamilyMembersResp
}

func FamilyInvite(c *gin.Context) {
	ctx := context.GetContext()
	var res FamilyInviteResponse
	res.CommonResponse.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[FamilyInvite] ")
	var err error
	defer func() {
		res.CommonResponse.ErrorCode, res.CommonResponse.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice(ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	var req svc.FamilyInviteReq
	if c.Request != nil && c.Request.ContentLength != 0 {
		if jerr := middleware.GetJsonParam(c, &req); jerr != nil {
			err = views.ErrParamInvalid
			return
		}
	}
	req.OwnerUserID = middleware.UserID(c)
	resp, serr := svc.GetFamilyService().Invite(&req)
	if serr != nil {
		err = serr
		return
	}
	res.FamilyInviteResp = resp
}

func FamilyJoin(c *gin.Context) {
	ctx := context.GetContext()
	var res FamilyJoinResponse
	res.CommonResponse.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[FamilyJoin] ")
	var err error
	defer func() {
		res.CommonResponse.ErrorCode, res.CommonResponse.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice(ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	var req svc.FamilyJoinReq
	if jerr := middleware.GetJsonParam(c, &req); jerr != nil {
		err = views.ErrParamInvalid
		return
	}
	req.UserID = middleware.UserID(c)
	req.ClientIP = c.ClientIP()
	resp, serr := svc.GetFamilyService().Join(&req)
	if serr != nil {
		err = serr
		return
	}
	res.FamilyJoinResp = resp
}

func FamilyMembers(c *gin.Context) {
	ctx := context.GetContext()
	var res FamilyMembersResponse
	res.CommonResponse.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[FamilyMembers] ")
	var err error
	defer func() {
		res.CommonResponse.ErrorCode, res.CommonResponse.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice(ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	resp, serr := svc.GetFamilyService().Members(middleware.UserID(c))
	if serr != nil {
		err = serr
		return
	}
	res.FamilyMembersResp = resp
}

func FamilyUpdateMember(c *gin.Context) {
	ctx := context.GetContext()
	var res middleware.CommonResponse
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[FamilyUpdateMember] ")
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice(ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	var req svc.FamilyUpdateReq
	if jerr := middleware.GetJsonParam(c, &req); jerr != nil {
		err = views.ErrParamInvalid
		return
	}
	req.OwnerUserID = middleware.UserID(c)
	err = svc.GetFamilyService().UpdateMember(&req)
}
