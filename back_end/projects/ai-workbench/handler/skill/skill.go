package skill

import (
	"github.com/gin-gonic/gin"
	"github.com/glstr/futty_golang/back_end/application/snow_world/controller/middleware"
	"github.com/glstr/futty_golang/back_end/application/snow_world/controller/views"
	"github.com/glstr/futty_golang/back_end/infra/context"
	"github.com/glstr/futty_golang/back_end/infra/logger"
	svc "github.com/glstr/futty_golang/back_end/projects/ai-workbench/service/skill"
)

type SkillListResponse struct {
	middleware.CommonResponse
	*svc.SkillListResp
}

type SkillDetailResponse struct {
	middleware.CommonResponse
	*svc.SkillDetailView
}

type SkillOKResponse struct {
	middleware.CommonResponse
	*svc.SkillOKResp
}

type SkillValidateResponse struct {
	middleware.CommonResponse
	*svc.SkillValidateResp
}

type SkillApplyHintResponse struct {
	middleware.CommonResponse
	*svc.SkillApplyHintResp
}

type SkillEvalResponse struct {
	middleware.CommonResponse
	*svc.SkillEvalView
}

func SkillList(c *gin.Context) {
	ctx := context.GetContext()
	var res SkillListResponse
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[SkillList] ")
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice(ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	resp, serr := svc.GetSkillService().List(c.Query("q"))
	if serr != nil {
		err = serr
		return
	}
	res.SkillListResp = resp
}

func SkillDetail(c *gin.Context) {
	ctx := context.GetContext()
	var res SkillDetailResponse
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[SkillDetail] ")
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice(ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	name := c.Query("name")
	resp, serr := svc.GetSkillService().Detail(name)
	if serr != nil {
		err = serr
		return
	}
	res.SkillDetailView = resp
}

func SkillCreate(c *gin.Context) {
	ctx := context.GetContext()
	var res SkillOKResponse
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[SkillCreate] ")
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice(ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	var req svc.SkillCreateReq
	if jerr := middleware.GetJsonParam(c, &req); jerr != nil {
		err = views.ErrParamInvalid
		return
	}
	resp, serr := svc.GetSkillService().Create(&req)
	if serr != nil {
		err = serr
		return
	}
	res.SkillOKResp = resp
}

func SkillDelete(c *gin.Context) {
	ctx := context.GetContext()
	var res SkillOKResponse
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[SkillDelete] ")
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice(ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	var req svc.SkillDeleteReq
	if jerr := middleware.GetJsonParam(c, &req); jerr != nil {
		err = views.ErrParamInvalid
		return
	}
	resp, serr := svc.GetSkillService().Delete(&req)
	if serr != nil {
		err = serr
		return
	}
	res.SkillOKResp = resp
}

func SkillValidate(c *gin.Context) {
	ctx := context.GetContext()
	var res SkillValidateResponse
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[SkillValidate] ")
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice(ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	var req svc.SkillValidateReq
	if jerr := middleware.GetJsonParam(c, &req); jerr != nil {
		err = views.ErrParamInvalid
		return
	}
	resp, serr := svc.GetSkillService().Validate(&req)
	if serr != nil {
		err = serr
		return
	}
	res.SkillValidateResp = resp
}

func SkillApplyHint(c *gin.Context) {
	ctx := context.GetContext()
	var res SkillApplyHintResponse
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[SkillApplyHint] ")
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice("%s", ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	var req svc.SkillApplyHintReq
	if jerr := middleware.GetJsonParam(c, &req); jerr != nil {
		err = views.ErrParamInvalid
		return
	}
	resp, serr := svc.GetSkillService().ApplyHint(&req)
	if serr != nil {
		err = serr
		return
	}
	res.SkillApplyHintResp = resp
}

func SkillEvalGet(c *gin.Context) {
	ctx := context.GetContext()
	var res SkillEvalResponse
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[SkillEvalGet] ")
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice("%s", ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	resp, serr := svc.GetSkillService().GetEval(c.Query("name"))
	if serr != nil {
		err = serr
		return
	}
	res.SkillEvalView = resp
}

func SkillEvalSave(c *gin.Context) {
	ctx := context.GetContext()
	var res SkillEvalResponse
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[SkillEvalSave] ")
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice("%s", ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	var req svc.SkillEvalSaveReq
	if jerr := middleware.GetJsonParam(c, &req); jerr != nil {
		err = views.ErrParamInvalid
		return
	}
	resp, serr := svc.GetSkillService().SaveEval(&req)
	if serr != nil {
		err = serr
		return
	}
	res.SkillEvalView = resp
}

func SkillEvalSeed(c *gin.Context) {
	ctx := context.GetContext()
	var res SkillEvalResponse
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[SkillEvalSeed] ")
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice("%s", ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	var req struct {
		Name string `json:"name"`
	}
	if jerr := middleware.GetJsonParam(c, &req); jerr != nil {
		err = views.ErrParamInvalid
		return
	}
	resp, serr := svc.GetSkillService().SeedEval(req.Name)
	if serr != nil {
		err = serr
		return
	}
	res.SkillEvalView = resp
}
