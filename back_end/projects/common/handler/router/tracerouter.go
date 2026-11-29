package router

import (
	"github.com/gin-gonic/gin"
	"github.com/glstr/futty_golang/back_end/application/snow_world/controller/middleware"
	"github.com/glstr/futty_golang/back_end/application/snow_world/controller/views"
	"github.com/glstr/futty_golang/back_end/infra/context"
	"github.com/glstr/futty_golang/back_end/infra/logger"
	svc "github.com/glstr/futty_golang/back_end/projects/common/service/router"
	"github.com/glstr/futty_golang/back_end/projects/common/service/task"
)

type TraceRouterRequest struct {
	IP string `json:"ip"`
}

type TraceRouterResponse struct {
	TaskID int32 `json:"task_id"`
	middleware.CommonResponse
}

func TraceRouterHandler(c *gin.Context) {
	ctx := context.GetContext()
	var res TraceRouterResponse
	res.CommonResponse.RequestId = ctx.Logid
	var err error
	defer func() {
		res.CommonResponse.ErrorCode, res.CommonResponse.ErrorMsg =
			views.GetErrInfoFromErr(err)
		c.JSON(200, res)
		logger.Notice(ctx.LogBuffer.String())
		context.PutContext(ctx)
	}()

	var req TraceRouterRequest
	err = middleware.GetJsonParam(c, &req)
	if err != nil {
		ctx.LogBuffer.WriteLog("get_param[failed] error_msg[%s]", err.Error())
		return
	}
	ctx.LogBuffer.WriteLog("IP[%s]", req.IP)

	res.TaskID, err = svc.StartTraceRouter(req.IP)
	if err != nil {
		ctx.LogBuffer.WriteLog("set_task[failed] error_msg[%s]", err.Error())
		return
	}
}

type GetRouterInfoRequest struct {
	TaskID int32 `json:"task_id"`
}

type GetRouterInfoResponse struct {
	Result string         `json:"result"`
	State  task.TaskState `json:"state"`
	middleware.CommonResponse
}

func GetRouterInfoHandler(c *gin.Context) {
	ctx := context.GetContext()
	var res GetRouterInfoResponse
	res.CommonResponse.RequestId = ctx.Logid
	var err error
	defer func() {
		res.CommonResponse.ErrorCode, res.CommonResponse.ErrorMsg =
			views.GetErrInfoFromErr(err)
		c.JSON(200, res)
		logger.Notice(ctx.LogBuffer.String())
		context.PutContext(ctx)
	}()

	var req GetRouterInfoRequest
	err = middleware.GetJsonParam(c, &req)
	if err != nil {
		ctx.LogBuffer.WriteLog("get_param[failed] error_msg[%s]", err.Error())
		return
	}
	ctx.LogBuffer.WriteLog("TaskID[%d]", req.TaskID)

	res.Result, res.State, err = svc.GetTraceRouterResult(req.TaskID)
	if err != nil {
		ctx.LogBuffer.WriteLog("get_trace[failed] error_msg[%s]", err.Error())
		return
	}
	ctx.LogBuffer.WriteLog("task_state[%d]", res.State)
}
