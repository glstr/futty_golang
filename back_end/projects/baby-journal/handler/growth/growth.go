package growth

import (
	"github.com/gin-gonic/gin"
	"github.com/glstr/futty_golang/back_end/application/snow_world/controller/middleware"
	"github.com/glstr/futty_golang/back_end/application/snow_world/controller/views"
	"github.com/glstr/futty_golang/back_end/infra/context"
	"github.com/glstr/futty_golang/back_end/infra/logger"
	svc "github.com/glstr/futty_golang/back_end/projects/baby-journal/service/growth"
	"github.com/glstr/futty_golang/back_end/infra/utils"
)

type GrowthCurveResponse struct {
	middleware.CommonResponse
	*svc.GrowthCurveResp
}

func GrowthAdd(c *gin.Context) {
	ctx := context.GetContext()
	var res middleware.CommonResponse
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[GrowthAdd] ")
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice(ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	var req svc.GrowthAddReq
	if jerr := middleware.GetJsonParam(c, &req); jerr != nil {
		err = views.ErrParamInvalid
		return
	}
	req.UserID = middleware.UserID(c)
	err = svc.GetGrowthService().Add(&req)
}

func GrowthCurve(c *gin.Context) {
	ctx := context.GetContext()
	var res GrowthCurveResponse
	res.CommonResponse.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[GrowthCurve] ")
	var err error
	defer func() {
		res.CommonResponse.ErrorCode, res.CommonResponse.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice(ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	resp, serr := svc.GetGrowthService().Curve(
		middleware.UserID(c),
		utils.BindQueryUint64(c, "baby_id", 0),
		c.Query("metric"),
		c.Query("age_range"),
	)
	if serr != nil {
		err = serr
		return
	}
	res.GrowthCurveResp = resp
}
