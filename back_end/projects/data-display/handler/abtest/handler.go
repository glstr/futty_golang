package abtest

import (
	"github.com/gin-gonic/gin"
	"github.com/glstr/futty_golang/back_end/application/snow_world/controller/middleware"
	"github.com/glstr/futty_golang/back_end/application/snow_world/controller/views"
	"github.com/glstr/futty_golang/back_end/infra/context"
	"github.com/glstr/futty_golang/back_end/infra/logger"
	svc "github.com/glstr/futty_golang/back_end/projects/data-display/service/abtest"
)

type commonOK struct {
	middleware.CommonResponse
	*svc.OKResp
}

type layerListResp struct {
	middleware.CommonResponse
	List []*svc.LayerView `json:"list"`
}

type expListResp struct {
	middleware.CommonResponse
	List []*svc.ExperimentView `json:"list"`
}

type expDetailResp struct {
	middleware.CommonResponse
	*svc.ExperimentView
}

type wlListResp struct {
	middleware.CommonResponse
	List []*svc.WhitelistView `json:"list"`
}

type assignResp struct {
	middleware.CommonResponse
	*svc.AssignResp
}

type reportResp struct {
	middleware.CommonResponse
	*svc.ReportResp
}

func LayerList(c *gin.Context) {
	ctx := context.GetContext()
	var res layerListResp
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[ABLayerList] ")
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice(ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	list, serr := svc.GetService().ListLayers()
	if serr != nil {
		err = serr
		return
	}
	res.List = list
}

func LayerSave(c *gin.Context) {
	ctx := context.GetContext()
	var res commonOK
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[ABLayerSave] ")
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice(ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	var req svc.SaveLayerReq
	if jerr := middleware.GetJsonParam(c, &req); jerr != nil {
		err = views.ErrParamInvalid
		return
	}
	resp, serr := svc.GetService().SaveLayer(&req)
	if serr != nil {
		err = serr
		return
	}
	res.OKResp = resp
}

func LayerDelete(c *gin.Context) {
	ctx := context.GetContext()
	var res commonOK
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[ABLayerDelete] ")
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice(ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	var req svc.KeyReq
	if jerr := middleware.GetJsonParam(c, &req); jerr != nil {
		err = views.ErrParamInvalid
		return
	}
	resp, serr := svc.GetService().DeleteLayer(req.Key)
	if serr != nil {
		err = serr
		return
	}
	res.OKResp = resp
}

func ExperimentList(c *gin.Context) {
	ctx := context.GetContext()
	var res expListResp
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[ABExperimentList] ")
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice(ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	list, serr := svc.GetService().ListExperiments(c.Query("layer_key"))
	if serr != nil {
		err = serr
		return
	}
	res.List = list
}

func ExperimentDetail(c *gin.Context) {
	ctx := context.GetContext()
	var res expDetailResp
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[ABExperimentDetail] ")
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice(ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	v, serr := svc.GetService().DetailExperiment(c.Query("key"))
	if serr != nil {
		err = serr
		return
	}
	res.ExperimentView = v
}

func ExperimentSave(c *gin.Context) {
	ctx := context.GetContext()
	var res commonOK
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[ABExperimentSave] ")
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice(ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	var req svc.SaveExperimentReq
	if jerr := middleware.GetJsonParam(c, &req); jerr != nil {
		err = views.ErrParamInvalid
		return
	}
	resp, serr := svc.GetService().SaveExperiment(&req)
	if serr != nil {
		err = serr
		return
	}
	res.OKResp = resp
}

func ExperimentStatus(c *gin.Context) {
	ctx := context.GetContext()
	var res commonOK
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[ABExperimentStatus] ")
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice(ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	var req svc.StatusReq
	if jerr := middleware.GetJsonParam(c, &req); jerr != nil {
		err = views.ErrParamInvalid
		return
	}
	resp, serr := svc.GetService().SetStatus(&req)
	if serr != nil {
		err = serr
		return
	}
	res.OKResp = resp
}

func ExperimentDelete(c *gin.Context) {
	ctx := context.GetContext()
	var res commonOK
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[ABExperimentDelete] ")
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice(ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	var req svc.KeyReq
	if jerr := middleware.GetJsonParam(c, &req); jerr != nil {
		err = views.ErrParamInvalid
		return
	}
	resp, serr := svc.GetService().DeleteExperiment(req.Key)
	if serr != nil {
		err = serr
		return
	}
	res.OKResp = resp
}

func WhitelistList(c *gin.Context) {
	ctx := context.GetContext()
	var res wlListResp
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[ABWhitelistList] ")
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice(ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	list, serr := svc.GetService().ListWhitelist(c.Query("experiment_key"))
	if serr != nil {
		err = serr
		return
	}
	res.List = list
}

func WhitelistSave(c *gin.Context) {
	ctx := context.GetContext()
	var res commonOK
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[ABWhitelistSave] ")
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice(ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	var req svc.WhitelistReq
	if jerr := middleware.GetJsonParam(c, &req); jerr != nil {
		err = views.ErrParamInvalid
		return
	}
	resp, serr := svc.GetService().SaveWhitelist(&req)
	if serr != nil {
		err = serr
		return
	}
	res.OKResp = resp
}

func WhitelistDelete(c *gin.Context) {
	ctx := context.GetContext()
	var res commonOK
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[ABWhitelistDelete] ")
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice(ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	var req svc.WhitelistReq
	if jerr := middleware.GetJsonParam(c, &req); jerr != nil {
		err = views.ErrParamInvalid
		return
	}
	resp, serr := svc.GetService().DeleteWhitelist(req.ExperimentKey, req.DecisionID)
	if serr != nil {
		err = serr
		return
	}
	res.OKResp = resp
}

func Assign(c *gin.Context) {
	ctx := context.GetContext()
	var res assignResp
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[ABAssign] ")
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice(ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	var req svc.AssignReq
	if jerr := middleware.GetJsonParam(c, &req); jerr != nil {
		err = views.ErrParamInvalid
		return
	}
	resp, serr := svc.GetService().Assign(&req)
	if serr != nil {
		err = serr
		return
	}
	res.AssignResp = resp
}

func Track(c *gin.Context) {
	ctx := context.GetContext()
	var res commonOK
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[ABTrack] ")
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice(ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	var req svc.TrackReq
	if jerr := middleware.GetJsonParam(c, &req); jerr != nil {
		err = views.ErrParamInvalid
		return
	}
	resp, serr := svc.GetService().Track(&req)
	if serr != nil {
		err = serr
		return
	}
	res.OKResp = resp
}

func Report(c *gin.Context) {
	ctx := context.GetContext()
	var res reportResp
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[ABReport] ")
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice(ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	resp, serr := svc.GetService().Report(c.Query("experiment_key"))
	if serr != nil {
		err = serr
		return
	}
	res.ReportResp = resp
}

func Seed(c *gin.Context) {
	ctx := context.GetContext()
	var res commonOK
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[ABSeed] ")
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice(ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	resp, serr := svc.GetService().Seed()
	if serr != nil {
		err = serr
		return
	}
	res.OKResp = resp
}
