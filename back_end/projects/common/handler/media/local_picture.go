package media

import (
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/glstr/futty_golang/back_end/application/snow_world/controller/middleware"
	"github.com/glstr/futty_golang/back_end/application/snow_world/controller/views"
	"github.com/glstr/futty_golang/back_end/infra/context"
	"github.com/glstr/futty_golang/back_end/infra/logger"
	svc "github.com/glstr/futty_golang/back_end/projects/common/service/media"
)

func containsAny(s string, subs ...string) bool {
	for _, sub := range subs {
		if strings.Contains(s, sub) {
			return true
		}
	}
	return false
}

type GetLocalPictureListResponse struct {
	middleware.CommonResponse
	Total    int64                   `json:"total"`
	Page     int                     `json:"page"`
	PageSize int                     `json:"page_size"`
	List     []*svc.LocalPictureInfo `json:"list"`
}

type ImportLocalPictureResponse struct {
	middleware.CommonResponse
	*svc.ImportLocalPictureResp
}

func toInt(v interface{}) int {
	switch t := v.(type) {
	case int:
		return t
	case int64:
		return int(t)
	case uint:
		return int(t)
	case float64:
		return int(t)
	case string:
		return 0
	}
	return 0
}

func bindQueryInt(c *gin.Context, key string, def int) int {
	raw, ok := c.GetQuery(key)
	if !ok || raw == "" {
		return def
	}
	return toInt(raw)
}

func GetLocalPictureList(c *gin.Context) {
	ctx := context.GetContext()
	var res GetLocalPictureListResponse
	res.CommonResponse.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[GetLocalPictureList] ")
	var err error
	defer func() {
		res.CommonResponse.ErrorCode, res.CommonResponse.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice(ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()

	req := &svc.GetLocalPictureListReq{
		Page:     bindQueryInt(c, "page", 1),
		PageSize: bindQueryInt(c, "page_size", 20),
		Keyword:  c.DefaultQuery("keyword", ""),
		Ext:      c.DefaultQuery("ext", ""),
		Status:   int8(bindQueryInt(c, "status", 1)),
		OrderBy:  c.DefaultQuery("order_by", "mtime_desc"),
	}
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.PageSize <= 0 {
		req.PageSize = 20
	}
	if req.PageSize > 500 {
		err = views.ErrParamInvalid
		ctx.LogBuffer.WriteLog("error_msg[page_size too large %d]", req.PageSize)
		return
	}
	ser := svc.GetLocalPictureService()
	resp, svcErr := ser.GetLocalPictureList(req)
	if svcErr != nil {
		err = svcErr
		ctx.LogBuffer.WriteLog("error_msg[%s]", svcErr.Error())
		return
	}
	res.Total = resp.Total
	res.Page = resp.Page
	res.PageSize = resp.PageSize
	res.List = resp.List
	ctx.LogBuffer.WriteLog("total[%d] list_len[%d]", resp.Total, len(resp.List))
}

func ImportLocalPictureMetadata(c *gin.Context) {
	ctx := context.GetContext()
	var res ImportLocalPictureResponse
	res.CommonResponse.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[ImportLocalPictureMetadata] ")
	var err error
	defer func() {
		res.CommonResponse.ErrorCode, res.CommonResponse.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice(ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()

	var req svc.ImportLocalPictureReq
	if c.Request != nil && c.Request.ContentLength != 0 {
		if cerr := c.ShouldBindJSON(&req); cerr != nil {
			err = views.ErrParamInvalid
			ctx.LogBuffer.WriteLog("bind_error[%s]", cerr.Error())
			return
		}
	}
	ser := svc.GetLocalPictureService()
	resp, svcErr := ser.ImportLocalPicture(&req)
	if svcErr != nil {
		err = svcErr
		ctx.LogBuffer.WriteLog("error_msg[%s]", svcErr.Error())
		if containsAny(svcErr.Error(), "scan_path", "not allowed", "outside project", "not a directory", "stat failed") {
			err = views.ErrParamInvalid
		}
		return
	}
	res.ImportLocalPictureResp = resp
	ctx.LogBuffer.WriteLog("scan[%s] scanned[%d] inserted[%d] updated[%d] skipped[%d] errors[%d] dry[%v]",
		resp.ScanPath, resp.TotalScanned, resp.Inserted, resp.Updated, resp.Skipped, len(resp.Errors), resp.DryRun)
}
