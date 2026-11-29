package explore

import (
	"github.com/gin-gonic/gin"
	"github.com/glstr/futty_golang/back_end/application/snow_world/controller/middleware"
	"github.com/glstr/futty_golang/back_end/application/snow_world/controller/views"
	"github.com/glstr/futty_golang/back_end/infra/context"
	"github.com/glstr/futty_golang/back_end/infra/logger"
	svc "github.com/glstr/futty_golang/back_end/projects/baby-journal/service/explore"
	"github.com/glstr/futty_golang/back_end/infra/utils"
)

type weeklyResponse struct {
	middleware.CommonResponse
	*svc.WeeklyResp
}

type treeResponse struct {
	middleware.CommonResponse
	Nodes []svc.TreeNodeResp `json:"nodes"`
}

type physicalResponse struct {
	middleware.CommonResponse
	Items []svc.PhysicalItem `json:"items"`
	*svc.PhysicalItem
}

func WeeklyGet(c *gin.Context) {
	ctx := context.GetContext()
	var res weeklyResponse
	res.RequestId = ctx.Logid
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice(ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	resp, serr := svc.GetExploreService().GetWeekly(middleware.UserID(c), utils.BindQueryUint64(c, "baby_id", 0), c.Query("week"))
	if serr != nil {
		err = serr
		return
	}
	res.WeeklyResp = resp
}

func WeeklyGenerate(c *gin.Context) {
	ctx := context.GetContext()
	var res weeklyResponse
	res.RequestId = ctx.Logid
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice(ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	var req struct {
		BabyID uint64 `json:"baby_id"`
		Week   string `json:"week"`
	}
	if jerr := middleware.GetJsonParam(c, &req); jerr != nil {
		err = views.ErrParamInvalid
		return
	}
	resp, serr := svc.GetExploreService().GenerateWeekly(middleware.UserID(c), req.BabyID, req.Week)
	if serr != nil {
		err = serr
		return
	}
	res.WeeklyResp = resp
}

func WeeklySave(c *gin.Context) {
	ctx := context.GetContext()
	var res middleware.CommonResponse
	res.RequestId = ctx.Logid
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice(ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	var req svc.WeeklySaveReq
	if jerr := middleware.GetJsonParam(c, &req); jerr != nil {
		err = views.ErrParamInvalid
		return
	}
	req.UserID = middleware.UserID(c)
	err = svc.GetExploreService().SaveWeekly(&req)
}

func TreeList(c *gin.Context) {
	ctx := context.GetContext()
	var res treeResponse
	res.RequestId = ctx.Logid
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice(ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	nodes, serr := svc.GetExploreService().ListTree(middleware.UserID(c), utils.BindQueryUint64(c, "baby_id", 0))
	if serr != nil {
		err = serr
		return
	}
	res.Nodes = nodes
}

func TreeAdd(c *gin.Context) {
	ctx := context.GetContext()
	var res struct {
		middleware.CommonResponse
		ID uint64 `json:"id"`
	}
	res.RequestId = ctx.Logid
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice(ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	var req svc.TreeSaveReq
	if jerr := middleware.GetJsonParam(c, &req); jerr != nil {
		err = views.ErrParamInvalid
		return
	}
	req.UserID = middleware.UserID(c)
	id, serr := svc.GetExploreService().AddTree(&req)
	if serr != nil {
		err = serr
		return
	}
	res.ID = id
}

func PhysicalList(c *gin.Context) {
	ctx := context.GetContext()
	var res physicalResponse
	res.RequestId = ctx.Logid
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice(ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	items, serr := svc.GetExploreService().ListPhysical(middleware.UserID(c), utils.BindQueryUint64(c, "baby_id", 0))
	if serr != nil {
		err = serr
		return
	}
	res.Items = items
}

func PhysicalAdd(c *gin.Context) {
	ctx := context.GetContext()
	var res physicalResponse
	res.RequestId = ctx.Logid
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice(ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	var req svc.PhysicalSaveReq
	if jerr := middleware.GetJsonParam(c, &req); jerr != nil {
		err = views.ErrParamInvalid
		return
	}
	req.UserID = middleware.UserID(c)
	item, serr := svc.GetExploreService().AddPhysical(&req)
	if serr != nil {
		err = serr
		return
	}
	res.PhysicalItem = item
}
