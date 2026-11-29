package identity

import (
	"github.com/gin-gonic/gin"
	"github.com/glstr/futty_golang/back_end/application/snow_world/controller/middleware"
	"github.com/glstr/futty_golang/back_end/application/snow_world/controller/views"
	"github.com/glstr/futty_golang/back_end/infra/context"
	"github.com/glstr/futty_golang/back_end/infra/logger"
	svc "github.com/glstr/futty_golang/back_end/projects/baby-journal/service/identity"
)

type JournalCreateResponse struct {
	middleware.CommonResponse
	*svc.JournalCreateResp
}

func JournalCreate(c *gin.Context) {
	ctx := context.GetContext()
	var res JournalCreateResponse
	res.CommonResponse.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[JournalCreate] ")
	var err error
	defer func() {
		res.CommonResponse.ErrorCode, res.CommonResponse.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice(ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	var req svc.JournalCreateReq
	if jerr := middleware.GetJsonParam(c, &req); jerr != nil {
		err = views.ErrParamInvalid
		return
	}
	req.OwnerUserID = middleware.UserID(c)
	resp, serr := svc.GetJournalService().Create(&req)
	if serr != nil {
		err = serr
		return
	}
	res.JournalCreateResp = resp
}
