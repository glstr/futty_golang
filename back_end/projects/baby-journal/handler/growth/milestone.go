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

type MilestoneListResponse struct {
	middleware.CommonResponse
	*svc.MilestoneListResp
}

func MilestoneMark(c *gin.Context) {
	ctx := context.GetContext()
	var res middleware.CommonResponse
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[MilestoneMark] ")
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice(ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	var req svc.MilestoneMarkReq
	if jerr := middleware.GetJsonParam(c, &req); jerr != nil {
		err = views.ErrParamInvalid
		return
	}
	req.UserID = middleware.UserID(c)
	err = svc.GetMilestoneService().Mark(&req)
}

func MilestoneList(c *gin.Context) {
	ctx := context.GetContext()
	var res MilestoneListResponse
	res.CommonResponse.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[MilestoneList] ")
	var err error
	defer func() {
		res.CommonResponse.ErrorCode, res.CommonResponse.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice(ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	resp, serr := svc.GetMilestoneService().List(middleware.UserID(c), utils.BindQueryUint64(c, "baby_id", 0))
	if serr != nil {
		err = serr
		return
	}
	res.MilestoneListResp = resp
}
