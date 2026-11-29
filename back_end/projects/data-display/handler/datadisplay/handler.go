package datadisplay

import (
	"io"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/glstr/futty_golang/back_end/application/snow_world/controller/middleware"
	"github.com/glstr/futty_golang/back_end/application/snow_world/controller/views"
	"github.com/glstr/futty_golang/back_end/infra/context"
	"github.com/glstr/futty_golang/back_end/infra/logger"
	svc "github.com/glstr/futty_golang/back_end/projects/data-display/service/datadisplay"
)

type okResp struct {
	middleware.CommonResponse
	*svc.OKResp
}

type listResp struct {
	middleware.CommonResponse
	List []*svc.DatasetView `json:"list"`
}

type uploadResp struct {
	middleware.CommonResponse
	*svc.UploadResp
}

type detailResp struct {
	middleware.CommonResponse
	*svc.DatasetView
}

type overviewResp struct {
	middleware.CommonResponse
	*svc.OverviewResp
}

type rowsResp struct {
	middleware.CommonResponse
	*svc.RowsResp
}

type chartResp struct {
	middleware.CommonResponse
	*svc.ChartResp
}

func List(c *gin.Context) {
	ctx := context.GetContext()
	var res listResp
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[DDList] ")
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice(ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	list, serr := svc.GetService().List()
	if serr != nil {
		err = serr
		return
	}
	res.List = list
}

func Seed(c *gin.Context) {
	ctx := context.GetContext()
	var res okResp
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[DDSeed] ")
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice(ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	resp, serr := svc.GetService().Seed()
	if serr != nil {
		err = serr
		return
	}
	res.OKResp = resp
}

func Upload(c *gin.Context) {
	ctx := context.GetContext()
	var res uploadResp
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[DDUpload] ")
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice(ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	fh, herr := c.FormFile("file")
	if herr != nil {
		err = views.ErrParamInvalid
		return
	}
	f, oerr := fh.Open()
	if oerr != nil {
		err = views.ErrParamInvalid
		return
	}
	defer f.Close()
	raw, rerr := io.ReadAll(io.LimitReader(f, (8<<20)+1))
	if rerr != nil {
		err = views.ErrParamInvalid
		return
	}
	name := c.PostForm("name")
	ct := fh.Header.Get("Content-Type")
	resp, serr := svc.GetService().Upload(name, fh.Filename, ct, raw)
	if serr != nil {
		err = serr
		return
	}
	res.UploadResp = resp
}

func Detail(c *gin.Context) {
	ctx := context.GetContext()
	var res detailResp
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[DDDetail] ")
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice(ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	id, _ := strconv.ParseUint(c.Query("id"), 10, 64)
	v, serr := svc.GetService().Detail(id)
	if serr != nil {
		err = serr
		return
	}
	res.DatasetView = v
}

func Overview(c *gin.Context) {
	ctx := context.GetContext()
	var res overviewResp
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[DDOverview] ")
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice(ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	id, _ := strconv.ParseUint(c.Query("id"), 10, 64)
	v, serr := svc.GetService().Overview(id)
	if serr != nil {
		err = serr
		return
	}
	res.OverviewResp = v
}

func Rows(c *gin.Context) {
	ctx := context.GetContext()
	var res rowsResp
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[DDRows] ")
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice(ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	id, _ := strconv.ParseUint(c.Query("id"), 10, 64)
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	ps, _ := strconv.Atoi(c.DefaultQuery("page_size", "50"))
	v, serr := svc.GetService().Rows(id, page, ps, c.Query("q"), c.Query("sort"), c.Query("order"),
		c.Query("filter_col"), c.Query("filter_q"))
	if serr != nil {
		err = serr
		return
	}
	res.RowsResp = v
}

func Chart(c *gin.Context) {
	ctx := context.GetContext()
	var res chartResp
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[DDChart] ")
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice(ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	id, _ := strconv.ParseUint(c.Query("id"), 10, 64)
	v, serr := svc.GetService().Chart(id, c.Query("x"), c.Query("y"), c.Query("type"))
	if serr != nil {
		err = serr
		return
	}
	res.ChartResp = v
}

func Export(c *gin.Context) {
	ctx := context.GetContext()
	ctx.LogBuffer.WriteLog("method[DDExport] ")
	id, _ := strconv.ParseUint(c.Query("id"), 10, 64)
	name, ct, body, err := svc.GetService().Export(id, c.Query("format"))
	if err != nil {
		code, msg := views.GetErrInfoFromErr(err)
		logger.Notice(ctx.LogBuffer.String())
		c.JSON(200, gin.H{"error_code": code, "error_msg": msg, "request_id": ctx.Logid})
		context.PutContext(ctx)
		return
	}
	logger.Notice(ctx.LogBuffer.String())
	c.Header("Content-Disposition", `attachment; filename="`+name+`"`)
	c.Data(http.StatusOK, ct, body)
	context.PutContext(ctx)
}

func Delete(c *gin.Context) {
	ctx := context.GetContext()
	var res okResp
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[DDDelete] ")
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice(ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	var req struct {
		ID uint64 `json:"id"`
	}
	if jerr := middleware.GetJsonParam(c, &req); jerr != nil {
		err = views.ErrParamInvalid
		return
	}
	resp, serr := svc.GetService().Delete(req.ID)
	if serr != nil {
		err = serr
		return
	}
	res.OKResp = resp
}
