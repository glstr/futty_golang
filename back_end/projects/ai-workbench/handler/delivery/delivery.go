package delivery

import (
	"encoding/json"

	"github.com/gin-gonic/gin"
	"github.com/glstr/futty_golang/back_end/application/snow_world/controller/middleware"
	"github.com/glstr/futty_golang/back_end/application/snow_world/controller/views"
	"github.com/glstr/futty_golang/back_end/infra/context"
	"github.com/glstr/futty_golang/back_end/infra/logger"
	svc "github.com/glstr/futty_golang/back_end/projects/ai-workbench/service/delivery"
)

type ListResponse struct {
	middleware.CommonResponse
	*svc.ListResp
}

type DetailResponse struct {
	middleware.CommonResponse
	*svc.DetailResp
}

type StatsResponse struct {
	middleware.CommonResponse
	*svc.StatsResp
}

type GateRunResponse struct {
	middleware.CommonResponse
	*svc.GateRunResp
}

func DeliveryList(c *gin.Context) {
	ctx := context.GetContext()
	var res ListResponse
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[DeliveryList] ")
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice("%s", ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	resp, serr := svc.GetService().List()
	if serr != nil {
		err = serr
		return
	}
	res.ListResp = resp
}

func DeliveryDetail(c *gin.Context) {
	ctx := context.GetContext()
	var res DetailResponse
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[DeliveryDetail] ")
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice("%s", ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	run := c.Query("run") == "1" || c.Query("run") == "true"
	resp, serr := svc.GetService().Detail(c.Query("id"), run)
	if serr != nil {
		err = serr
		return
	}
	res.DetailResp = resp
}

func DeliveryStats(c *gin.Context) {
	ctx := context.GetContext()
	var res StatsResponse
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[DeliveryStats] ")
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice("%s", ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	resp, serr := svc.GetService().Stats()
	if serr != nil {
		err = serr
		return
	}
	res.StatsResp = resp
}

func DeliveryGateRun(c *gin.Context) {
	ctx := context.GetContext()
	var res GateRunResponse
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[DeliveryGateRun] ")
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice("%s", ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	var body struct {
		ID string `json:"id"`
	}
	if c.Request.Body != nil {
		_ = json.NewDecoder(c.Request.Body).Decode(&body)
	}
	id := body.ID
	if id == "" {
		id = c.Query("id")
	}
	resp, serr := svc.GetService().GateRun(id)
	if serr != nil {
		err = serr
		return
	}
	res.GateRunResp = resp
}
