package codelayer

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/glstr/futty_golang/back_end/application/snow_world/controller/middleware"
	"github.com/glstr/futty_golang/back_end/application/snow_world/controller/views"
	"github.com/glstr/futty_golang/back_end/infra/context"
	"github.com/glstr/futty_golang/back_end/infra/logger"
	svc "github.com/glstr/futty_golang/back_end/projects/data-display/service/codelayer"
)

type scanResponse struct {
	middleware.CommonResponse
	*svc.ScanResp
}

// Scan 读取当前工作区的分包分层，只做协议转换。
func Scan(c *gin.Context) {
	ctx := context.GetContext()
	var res scanResponse
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[CodeLayerScan] ")
	var err error
	start := time.Now()
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice(ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	resp, serr := svc.Scan(c.Query("lang"), c.Query("project"))
	if serr != nil {
		err = serr
		return
	}
	res.ScanResp = resp
	ctx.LogBuffer.WriteLog("edges[%d] cost[%s] ", len(resp.Edges), time.Since(start))
}
