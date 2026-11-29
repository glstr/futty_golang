package datacollect

import (
	"encoding/json"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/glstr/futty_golang/back_end/application/snow_world/controller/middleware"
	"github.com/glstr/futty_golang/back_end/application/snow_world/controller/views"
	"github.com/glstr/futty_golang/back_end/infra/context"
	"github.com/glstr/futty_golang/back_end/infra/logger"
	svc "github.com/glstr/futty_golang/back_end/projects/data-display/service/datacollect"
)

type pageResponse struct {
	middleware.CommonResponse
	*svc.Page
}

type runResponse struct {
	middleware.CommonResponse
	*svc.RunResult
}

func List(c *gin.Context) {
	ctx := context.GetContext()
	var res pageResponse
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[DataCollectList] ")
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice("%s", ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	page, serr := svc.GetService().Page(c.Query("category"), c.Query("type"))
	if serr != nil {
		err = serr
		return
	}
	res.Page = &page
}

func Create(c *gin.Context) {
	ctx := context.GetContext()
	var res middleware.CommonResponse
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[DataCollectCreate] ")
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice("%s", ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	var body struct {
		Category   string          `json:"category"`
		OccurredAt string          `json:"occurred_at"`
		Payload    json.RawMessage `json:"payload"`
	}
	if c.BindJSON(&body) != nil {
		err = views.ErrParamInvalid
		return
	}
	at, perr := parseTime(body.OccurredAt)
	if perr != nil {
		err = views.ErrParamInvalid
		return
	}
	err = svc.GetService().CreateManual(body.Category, body.Payload, at)
}

func Update(c *gin.Context) {
	ctx := context.GetContext()
	var res middleware.CommonResponse
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[DataCollectUpdate] ")
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice("%s", ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	id, perr := strconv.ParseInt(c.Param("id"), 10, 64)
	if perr != nil || id <= 0 {
		err = views.ErrParamInvalid
		return
	}
	var body struct {
		OccurredAt string          `json:"occurred_at"`
		Payload    json.RawMessage `json:"payload"`
	}
	if c.BindJSON(&body) != nil {
		err = views.ErrParamInvalid
		return
	}
	at, terr := parseTime(body.OccurredAt)
	if terr != nil {
		err = views.ErrParamInvalid
		return
	}
	err = svc.GetService().UpdateManual(id, body.Payload, at)
}

func Delete(c *gin.Context) {
	ctx := context.GetContext()
	var res middleware.CommonResponse
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[DataCollectDelete] ")
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice("%s", ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	id, perr := strconv.ParseInt(c.Param("id"), 10, 64)
	if perr != nil || id <= 0 {
		err = views.ErrParamInvalid
		return
	}
	err = svc.GetService().DeleteManual(id)
}

func Run(c *gin.Context) {
	ctx := context.GetContext()
	var res runResponse
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[DataCollectRun] ")
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice("%s", ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	var body struct {
		Category string `json:"category"`
		Type     string `json:"type"`
	}
	if c.BindJSON(&body) != nil {
		err = views.ErrParamInvalid
		return
	}
	out, serr := svc.GetService().Run(body.Category, body.Type, time.Now())
	if serr != nil {
		err = serr
		return
	}
	res.RunResult = &out
}

func Schedule(c *gin.Context) {
	ctx := context.GetContext()
	var res middleware.CommonResponse
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[DataCollectSchedule] ")
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice("%s", ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	var body struct {
		Category string `json:"category"`
		Mode     string `json:"mode"`
		Type     string `json:"type"`
	}
	if c.BindJSON(&body) != nil {
		err = views.ErrParamInvalid
		return
	}
	err = svc.GetService().SetSchedule(body.Category, body.Mode, body.Type, time.Now())
}

type typesResponse struct {
	middleware.CommonResponse
	Types []string `json:"types"`
}

func ProductTypes(c *gin.Context) {
	ctx := context.GetContext()
	res := typesResponse{Types: svc.ProductTypes}
	res.RequestId = ctx.Logid
	res.ErrorMsg = "success"
	logger.Notice("%s", ctx.LogBuffer.String())
	c.JSON(200, res)
	context.PutContext(ctx)
}

func OpenDrama(c *gin.Context) {
	writePack(c, "DataCollectOpenDrama", svc.GetService().ReadDramaPack)
}

func OpenPrices(c *gin.Context) {
	writePack(c, "DataCollectOpenPrices", svc.GetService().ReadPricePack)
}

func writePack(c *gin.Context, name string, read func() ([]byte, error)) {
	ctx := context.GetContext()
	ctx.LogBuffer.WriteLog("method[%s] ", name)
	b, err := read()
	code, msg := views.GetErrInfoFromErr(err)
	logger.Notice("%s", ctx.LogBuffer.String())
	if err != nil {
		c.JSON(200, middleware.CommonResponse{ErrorCode: code, ErrorMsg: msg, RequestId: ctx.Logid})
		context.PutContext(ctx)
		return
	}
	c.Data(200, "application/json; charset=utf-8", b)
	context.PutContext(ctx)
}

func parseTime(v string) (time.Time, error) {
	if v == "" {
		return time.Now(), nil
	}
	if t, err := time.Parse(time.RFC3339, v); err == nil {
		return t, nil
	}
	return time.ParseInLocation("2006-01-02", v, time.Local)
}
