package router

import (
	"encoding/json"

	"github.com/glstr/futty_golang/back_end/infra/context"
	"github.com/glstr/futty_golang/back_end/infra/logger"
	"github.com/glstr/futty_golang/back_end/infra/models"
	rtr "github.com/glstr/futty_golang/back_end/projects/common/repo/router"
	"github.com/glstr/futty_golang/back_end/projects/common/service/nettool"
	"github.com/glstr/futty_golang/back_end/projects/common/service/task"
)

func StartTraceRouter(ip string) (int32, error) {
	traceRouterFunc := func() error {
		newLogger := context.NewLogBuffer()
		newLogger.WriteLog("tracerouter start ")
		defer func() {
			logger.Notice("%s", newLogger.String())
		}()
		result, err := nettool.TraceRouter(newLogger, ip)
		if err != nil {
			newLogger.WriteLog("trace router failed, err:%s", err.Error())
			return err
		}

		resultStr, err := json.Marshal(result)
		if err != nil {
			newLogger.WriteLog("result marshal failed:%s", err.Error())
			return err
		}

		newLogger.WriteLog("trace router result:%s", resultStr)
		err = rtr.GetTraceDataRepo().SaveData(ip, &models.TraceData{
			IP:   ip,
			Data: resultStr,
		})
		if err != nil {
			newLogger.WriteLog("save data failed:%s", err.Error())
			return err
		}
		return nil
	}

	extraInfo, err := json.Marshal(struct {
		IP string `json:"ip"`
	}{IP: ip})
	if err != nil {
		return 0, err
	}
	return task.GetTaskService().SetTask(traceRouterFunc, extraInfo)
}

func GetTraceRouterResult(taskID int32) (result string, state task.TaskState, err error) {
	taskSer := task.GetTaskService()
	tr, err := taskSer.GetTask(taskID)
	if err != nil {
		return "", 0, err
	}
	state = tr.GetState()
	if state == task.TaskStatInit || state == task.TaskStatFailed {
		return "", state, nil
	}
	var req struct {
		IP string `json:"ip"`
	}
	if err = json.Unmarshal(tr.GetExtraInfo(), &req); err != nil {
		return "", state, err
	}
	data, err := rtr.GetTraceDataRepo().GetData(req.IP)
	if err != nil {
		return "", state, err
	}
	return string(data.Data), state, nil
}
