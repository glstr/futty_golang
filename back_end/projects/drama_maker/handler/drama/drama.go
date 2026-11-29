package drama

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/glstr/futty_golang/back_end/application/snow_world/controller/middleware"
	"github.com/glstr/futty_golang/back_end/application/snow_world/controller/views"
	"github.com/glstr/futty_golang/back_end/infra/context"
	"github.com/glstr/futty_golang/back_end/infra/logger"
	svc "github.com/glstr/futty_golang/back_end/projects/drama_maker/service/drama"
)

type listResp struct {
	middleware.CommonResponse
	*svc.ListResp
}

type projectResp struct {
	middleware.CommonResponse
	*svc.ProjectView
}

type configResp struct {
	middleware.CommonResponse
	*svc.ProviderConfigView
}

func ProjectList(c *gin.Context) {
	ctx := context.GetContext()
	var res listResp
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[DramaProjectList] ")
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice(ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	resp, serr := svc.GetDramaService().List(middleware.UserID(c))
	if serr != nil {
		err = serr
		return
	}
	res.ListResp = resp
}

func ProjectCreate(c *gin.Context) {
	ctx := context.GetContext()
	var res projectResp
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[DramaProjectCreate] ")
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice(ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	var req svc.CreateProjectReq
	if jerr := middleware.GetJsonParam(c, &req); jerr != nil {
		err = views.ErrParamInvalid
		return
	}
	resp, serr := svc.GetDramaService().Create(middleware.UserID(c), &req)
	if serr != nil {
		err = serr
		return
	}
	res.ProjectView = resp
}

func ProjectDetail(c *gin.Context) {
	ctx := context.GetContext()
	var res projectResp
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[DramaProjectDetail] ")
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
	resp, serr := svc.GetDramaService().Detail(middleware.UserID(c), id)
	if serr != nil {
		err = serr
		return
	}
	res.ProjectView = resp
}

func ProjectAdvance(c *gin.Context) {
	runProjectID(c, "DramaProjectAdvance", func(uid, id uint64) (*svc.ProjectView, error) {
		return svc.GetDramaService().Advance(uid, id)
	})
}

func QueuePause(c *gin.Context) {
	runProjectID(c, "DramaQueuePause", func(uid, id uint64) (*svc.ProjectView, error) {
		return svc.GetDramaService().PauseQueue(uid, id)
	})
}

func QueueResume(c *gin.Context) {
	runProjectID(c, "DramaQueueResume", func(uid, id uint64) (*svc.ProjectView, error) {
		return svc.GetDramaService().ResumeQueue(uid, id)
	})
}

func ScriptGenerate(c *gin.Context) {
	runProjectID(c, "DramaScriptGenerate", func(uid, id uint64) (*svc.ProjectView, error) {
		return svc.GetDramaService().GenerateScript(uid, id)
	})
}

func ScriptSave(c *gin.Context) {
	ctx := context.GetContext()
	var res projectResp
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[DramaScriptSave] ")
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice(ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	var req svc.ScriptSaveReq
	if jerr := middleware.GetJsonParam(c, &req); jerr != nil {
		err = views.ErrParamInvalid
		return
	}
	resp, serr := svc.GetDramaService().SaveScript(middleware.UserID(c), &req)
	if serr != nil {
		err = serr
		return
	}
	res.ProjectView = resp
}

func AssetUpsert(c *gin.Context) {
	ctx := context.GetContext()
	var res projectResp
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[DramaAssetUpsert] ")
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice(ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	var req svc.AssetUpsertReq
	if jerr := middleware.GetJsonParam(c, &req); jerr != nil {
		err = views.ErrParamInvalid
		return
	}
	resp, serr := svc.GetDramaService().UpsertAsset(middleware.UserID(c), &req)
	if serr != nil {
		err = serr
		return
	}
	res.ProjectView = resp
}

func Storyboard(c *gin.Context) {
	ctx := context.GetContext()
	var res projectResp
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[DramaStoryboard] ")
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice(ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	var req svc.StoryboardReq
	if jerr := middleware.GetJsonParam(c, &req); jerr != nil {
		err = views.ErrParamInvalid
		return
	}
	resp, serr := svc.GetDramaService().Storyboard(middleware.UserID(c), &req)
	if serr != nil {
		err = serr
		return
	}
	res.ProjectView = resp
}

func ShotAction(c *gin.Context) {
	ctx := context.GetContext()
	var res projectResp
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[DramaShotAction] ")
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice(ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	var req svc.ShotActionReq
	if jerr := middleware.GetJsonParam(c, &req); jerr != nil {
		err = views.ErrParamInvalid
		return
	}
	resp, serr := svc.GetDramaService().ShotAction(middleware.UserID(c), &req)
	if serr != nil {
		err = serr
		return
	}
	res.ProjectView = resp
}

func Compose(c *gin.Context) {
	runProjectID(c, "DramaCompose", func(uid, id uint64) (*svc.ProjectView, error) {
		return svc.GetDramaService().Compose(uid, id)
	})
}

func QASubmit(c *gin.Context) {
	ctx := context.GetContext()
	var res projectResp
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[DramaQASubmit] ")
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice(ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	var req svc.QASubmitReq
	if jerr := middleware.GetJsonParam(c, &req); jerr != nil {
		err = views.ErrParamInvalid
		return
	}
	resp, serr := svc.GetDramaService().SubmitQA(middleware.UserID(c), &req)
	if serr != nil {
		err = serr
		return
	}
	res.ProjectView = resp
}

func ProviderConfigGet(c *gin.Context) {
	ctx := context.GetContext()
	var res configResp
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[DramaProviderConfigGet] ")
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice(ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	res.ProviderConfigView = svc.GetDramaService().GetProviderConfig()
}

func ProviderConfigSave(c *gin.Context) {
	ctx := context.GetContext()
	var res configResp
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[DramaProviderConfigSave] ")
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice(ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	var req svc.ProviderConfigReq
	if jerr := middleware.GetJsonParam(c, &req); jerr != nil {
		err = views.ErrParamInvalid
		return
	}
	res.ProviderConfigView = svc.GetDramaService().SetProviderConfig(&req)
}

func runProjectID(c *gin.Context, method string, fn func(uid, id uint64) (*svc.ProjectView, error)) {
	ctx := context.GetContext()
	var res projectResp
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[" + method + "] ")
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice(ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	var req struct {
		ID uint64 `json:"id"`
	}
	if jerr := middleware.GetJsonParam(c, &req); jerr != nil || req.ID == 0 {
		err = views.ErrParamInvalid
		return
	}
	resp, serr := fn(middleware.UserID(c), req.ID)
	if serr != nil {
		err = serr
		return
	}
	res.ProjectView = resp
}
