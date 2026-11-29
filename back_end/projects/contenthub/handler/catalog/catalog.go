package catalog

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/glstr/futty_golang/back_end/application/snow_world/controller/middleware"
	"github.com/glstr/futty_golang/back_end/infra/context"
	"github.com/glstr/futty_golang/back_end/infra/logger"
	svc "github.com/glstr/futty_golang/back_end/projects/contenthub/service/contenthub"
)

type listResponse struct {
	middleware.CommonResponse
	Items []svc.Item `json:"items"`
}

type detailResponse struct {
	middleware.CommonResponse
	Item *svc.Item `json:"item"`
}

func Health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"error_code": 0, "error_msg": "ok", "service": "glstrworld", "legacy": "contenthub"})
}

func List(c *gin.Context) {
	ctx := context.GetContext()
	var res listResponse
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[ContentCatalogList] ")
	defer func() {
		logger.Notice("%s", ctx.LogBuffer.String())
		c.JSON(http.StatusOK, res)
		context.PutContext(ctx)
	}()

	items, err := svc.GetCatalogService().List(c.Query("type"), c.Query("q"))
	if err != nil {
		res.ErrorCode, res.ErrorMsg = errCode(err)
		return
	}
	res.ErrorCode = 0
	res.ErrorMsg = "success"
	res.Items = items
}

func Detail(c *gin.Context) {
	ctx := context.GetContext()
	var res detailResponse
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[ContentCatalogDetail] ")
	defer func() {
		logger.Notice("%s", ctx.LogBuffer.String())
		c.JSON(http.StatusOK, res)
		context.PutContext(ctx)
	}()

	item, err := svc.GetCatalogService().Detail(c.Query("type"), c.Query("id"))
	if err != nil {
		res.ErrorCode, res.ErrorMsg = errCode(err)
		return
	}
	res.ErrorCode = 0
	res.ErrorMsg = "success"
	res.Item = item
}

func errCode(err error) (int32, string) {
	switch {
	case errors.Is(err, svc.ErrParamInvalid):
		return http.StatusBadRequest, "type/id 参数无效"
	case errors.Is(err, svc.ErrBadType):
		return http.StatusBadRequest, "内容类型不匹配"
	case errors.Is(err, svc.ErrNotFound):
		return http.StatusNotFound, "内容不存在"
	default:
		return http.StatusInternalServerError, err.Error()
	}
}
