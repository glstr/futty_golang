package novel

import (
	"github.com/gin-gonic/gin"
	"github.com/glstr/futty_golang/back_end/application/snow_world/controller/middleware"
	"github.com/glstr/futty_golang/back_end/application/snow_world/controller/views"
	"github.com/glstr/futty_golang/back_end/infra/context"
	"github.com/glstr/futty_golang/back_end/infra/logger"
	svc "github.com/glstr/futty_golang/back_end/projects/drama_maker/service/novel"
)

type listResp struct {
	middleware.CommonResponse
	*svc.ListResp
}

type detailResp struct {
	middleware.CommonResponse
	*svc.Detail
}

type okResp struct {
	middleware.CommonResponse
	Success bool `json:"success"`
}

func NovelList(c *gin.Context) {
	ctx := context.GetContext()
	var res listResp
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[NovelList] ")
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice(ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	res.ListResp = svc.GetService().List()
}

func NovelCreate(c *gin.Context) {
	ctx := context.GetContext()
	var res detailResp
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[NovelCreate] ")
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice(ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	var req struct {
		Title string `json:"title"`
	}
	if jerr := middleware.GetJsonParam(c, &req); jerr != nil {
		err = views.ErrParamInvalid
		return
	}
	resp, serr := svc.GetService().Create(req.Title)
	if serr != nil {
		err = serr
		return
	}
	res.Detail = resp
}

func NovelDetail(c *gin.Context) {
	ctx := context.GetContext()
	var res detailResp
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[NovelDetail] ")
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice(ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	resp, serr := svc.GetService().Detail(c.Query("id"))
	if serr != nil {
		err = serr
		return
	}
	res.Detail = resp
}

func NovelSave(c *gin.Context) {
	ctx := context.GetContext()
	var res detailResp
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[NovelSave] ")
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice(ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	var req svc.Novel
	if jerr := middleware.GetJsonParam(c, &req); jerr != nil {
		err = views.ErrParamInvalid
		return
	}
	resp, serr := svc.GetService().Save(&req)
	if serr != nil {
		err = serr
		return
	}
	res.Detail = resp
}

func NovelDelete(c *gin.Context) {
	ctx := context.GetContext()
	var res okResp
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[NovelDelete] ")
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice(ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	var req struct {
		ID      string `json:"id"`
		Confirm bool   `json:"confirm"`
	}
	if jerr := middleware.GetJsonParam(c, &req); jerr != nil {
		err = views.ErrParamInvalid
		return
	}
	if serr := svc.GetService().Delete(req.ID, req.Confirm); serr != nil {
		err = serr
		return
	}
	res.Success = true
}

func NovelEnsureDemo(c *gin.Context) {
	ctx := context.GetContext()
	var res detailResp
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[NovelEnsureDemo] ")
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice(ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	var req struct {
		Reset bool `json:"reset"`
	}
	_ = middleware.GetJsonParam(c, &req)
	svcInst := svc.GetService()
	if req.Reset {
		if serr := svcInst.ResetDemo(); serr != nil {
			err = serr
			return
		}
	} else if serr := svcInst.EnsureDemo(); serr != nil {
		err = serr
		return
	}
	resp, serr := svcInst.Detail(svc.DemoQinglanID)
	if serr != nil {
		err = serr
		return
	}
	res.Detail = resp
}

func NovelPlayState(c *gin.Context) {
	ctx := context.GetContext()
	var res struct {
		middleware.CommonResponse
		Play *svc.PlayState `json:"play_state"`
	}
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[NovelPlayState] ")
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice(ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	var req struct {
		ID   string         `json:"id"`
		Play *svc.PlayState `json:"play_state"`
	}
	if jerr := middleware.GetJsonParam(c, &req); jerr != nil {
		err = views.ErrParamInvalid
		return
	}
	play, serr := svc.GetService().UpdatePlay(req.ID, req.Play)
	if serr != nil {
		err = serr
		return
	}
	res.Play = play
}
