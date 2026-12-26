package content

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/glstr/futty_golang/back_end/application/snow_world/controller/middleware"
	"github.com/glstr/futty_golang/back_end/infra/context"
	"github.com/glstr/futty_golang/back_end/infra/logger"
	svc "github.com/glstr/futty_golang/back_end/projects/drama_walker/content/service"
)

type listResponse struct {
	middleware.CommonResponse
	Items   []svc.Item `json:"items"`
	Total   int        `json:"total"`
	Offset  int        `json:"offset"`
	Limit   int        `json:"limit"`
	HasMore bool       `json:"has_more"`
}

type detailResponse struct {
	middleware.CommonResponse
	Item *svc.Item `json:"item"`
}

func Health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"error_code": 0, "error_msg": "ok", "service": "drama_walker"})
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

	sortQ := strings.TrimSpace(c.Query("sort"))
	offQ := strings.TrimSpace(c.Query("offset"))
	limQ := strings.TrimSpace(c.Query("limit"))
	paging := sortQ != "" || offQ != "" || limQ != ""

	if !paging {
		items, err := svc.GetService().List(c.Query("type"), c.Query("q"))
		if err != nil {
			res.ErrorCode, res.ErrorMsg = errCode(err)
			return
		}
		res.ErrorCode = 0
		res.ErrorMsg = "success"
		res.Items = items
		res.Total = len(items)
		res.Offset = 0
		res.Limit = len(items)
		res.HasMore = false
		return
	}

	offset := 0
	if offQ != "" {
		n, err := strconv.Atoi(offQ)
		if err != nil {
			res.ErrorCode, res.ErrorMsg = http.StatusBadRequest, "参数无效"
			return
		}
		offset = n
	}
	limit := 0
	hasLimit := limQ != ""
	if hasLimit {
		n, err := strconv.Atoi(limQ)
		if err != nil {
			res.ErrorCode, res.ErrorMsg = http.StatusBadRequest, "参数无效"
			return
		}
		limit = n
	}

	page, err := svc.GetService().ListPage(c.Query("type"), c.Query("q"), sortQ, offset, limit, hasLimit)
	if err != nil {
		if errors.Is(err, svc.ErrParamInvalid) {
			res.ErrorCode, res.ErrorMsg = http.StatusBadRequest, "参数无效"
			return
		}
		res.ErrorCode, res.ErrorMsg = errCode(err)
		return
	}
	res.ErrorCode = 0
	res.ErrorMsg = "success"
	res.Items = page.Items
	res.Total = page.Total
	res.Offset = page.Offset
	res.Limit = page.Limit
	res.HasMore = page.HasMore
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

	item, err := svc.GetService().Detail(c.Query("type"), c.Query("id"))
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
