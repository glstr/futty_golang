package material

import (
	"github.com/gin-gonic/gin"
	"github.com/glstr/futty_golang/back_end/application/snow_world/controller/middleware"
	"github.com/glstr/futty_golang/back_end/application/snow_world/controller/views"
	"github.com/glstr/futty_golang/back_end/infra/context"
	"github.com/glstr/futty_golang/back_end/infra/logger"
	svc "github.com/glstr/futty_golang/back_end/projects/data-display/service/material"
)

type GetMaterialListResponse struct {
	middleware.CommonResponse
	MaterialList []*svc.MaterialInfo `json:"material_list"`
}

func GetMaterialList(c *gin.Context) {
	ctx := context.GetContext()
	var res GetMaterialListResponse
	res.CommonResponse.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[GetMaterialList] ")
	var err error
	defer func() {
		res.CommonResponse.ErrorCode, res.CommonResponse.ErrorMsg =
			views.GetErrInfoFromErr(err)
		logger.Notice(ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()

	//call service
	ser := svc.GetMaterialService()
	var list []*svc.MaterialInfo
	list, err = ser.GetMaterialList()
	if err != nil {
		ctx.LogBuffer.WriteLog("error_msg[%s]", err.Error())
		return
	}

	ctx.LogBuffer.WriteLog("res_len[%d]", len(list))
	res.MaterialList = list
}
