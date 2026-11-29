package contract

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/glstr/futty_golang/back_end/application/snow_world/controller/middleware"
	"github.com/glstr/futty_golang/back_end/application/snow_world/controller/views"
	"github.com/glstr/futty_golang/back_end/infra/context"
	"github.com/glstr/futty_golang/back_end/infra/logger"
	svc "github.com/glstr/futty_golang/back_end/projects/contract/service/contract"
)

type workspaceResponse struct {
	middleware.CommonResponse
	*svc.WorkspaceView
}

type listResponse struct {
	middleware.CommonResponse
	*svc.ListPage
}

type itemResponse struct {
	middleware.CommonResponse
	Item *svc.ContractView `json:"item"`
}

type importResponse struct {
	middleware.CommonResponse
	Added   int `json:"added"`
	Skipped int `json:"skipped"`
}

type exportResponse struct {
	middleware.CommonResponse
	CSV string `json:"csv"`
}

func Workspace(c *gin.Context) {
	ctx := context.GetContext()
	var res workspaceResponse
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[ContractWorkspace] ")
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice("%s", ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	w, serr := svc.GetService().Workspace()
	if serr != nil {
		err = serr
		return
	}
	res.WorkspaceView = &w
}

func List(c *gin.Context) {
	ctx := context.GetContext()
	var res listResponse
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[ContractList] ")
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice("%s", ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	days, _ := strconv.Atoi(c.Query("remind_days"))
	page, serr := svc.GetService().List(days)
	if serr != nil {
		err = serr
		return
	}
	res.ListPage = &page
}

func Create(c *gin.Context) {
	ctx := context.GetContext()
	var res itemResponse
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[ContractCreate] ")
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice("%s", ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	var body svc.UpsertInput
	if c.BindJSON(&body) != nil {
		err = views.ErrParamInvalid
		return
	}
	item, serr := svc.GetService().Create(body)
	if serr != nil {
		err = serr
		return
	}
	res.Item = &item
}

func Update(c *gin.Context) {
	ctx := context.GetContext()
	var res itemResponse
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[ContractUpdate] ")
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice("%s", ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	id, e := strconv.ParseInt(c.Param("id"), 10, 64)
	if e != nil {
		err = views.ErrParamInvalid
		return
	}
	var body svc.UpsertInput
	if c.BindJSON(&body) != nil {
		err = views.ErrParamInvalid
		return
	}
	item, serr := svc.GetService().Update(id, body)
	if serr != nil {
		err = serr
		return
	}
	res.Item = &item
}

func Delete(c *gin.Context) {
	ctx := context.GetContext()
	var res middleware.CommonResponse
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[ContractDelete] ")
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice("%s", ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	id, e := strconv.ParseInt(c.Param("id"), 10, 64)
	if e != nil {
		err = views.ErrParamInvalid
		return
	}
	err = svc.GetService().Delete(id)
}

func Export(c *gin.Context) {
	ctx := context.GetContext()
	var res exportResponse
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[ContractExport] ")
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice("%s", ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	csv, serr := svc.GetService().ExportCSV()
	if serr != nil {
		err = serr
		return
	}
	res.CSV = csv
}

func Import(c *gin.Context) {
	ctx := context.GetContext()
	var res importResponse
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[ContractImport] ")
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice("%s", ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	var body struct {
		CSV string `json:"csv"`
	}
	if c.BindJSON(&body) != nil {
		err = views.ErrParamInvalid
		return
	}
	added, skipped, serr := svc.GetService().ImportCSV(body.CSV)
	if serr != nil {
		err = serr
		return
	}
	res.Added, res.Skipped = added, skipped
}

func SetPro(c *gin.Context) {
	ctx := context.GetContext()
	var res middleware.CommonResponse
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[ContractSetPro] ")
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice("%s", ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	var body struct {
		IsPro bool `json:"is_pro"`
	}
	if c.BindJSON(&body) != nil {
		err = views.ErrParamInvalid
		return
	}
	err = svc.GetService().SetPro(body.IsPro)
}
