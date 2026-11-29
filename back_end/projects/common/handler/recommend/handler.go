package recommend

import (
	"github.com/gin-gonic/gin"
	"github.com/glstr/futty_golang/back_end/application/snow_world/controller/middleware"
	"github.com/glstr/futty_golang/back_end/application/snow_world/controller/views"
	"github.com/glstr/futty_golang/back_end/infra/context"
	"github.com/glstr/futty_golang/back_end/infra/logger"
	svc "github.com/glstr/futty_golang/back_end/projects/common/service/recommend"
)

type usersResp struct {
	middleware.CommonResponse
	Users []svc.UserView `json:"users"`
}

type itemsResp struct {
	middleware.CommonResponse
	Items []svc.Item `json:"items"`
}

type itemResp struct {
	middleware.CommonResponse
	Item svc.Item `json:"item"`
}

type feedResp struct {
	middleware.CommonResponse
	*svc.FeedResp
}

type profileResp struct {
	middleware.CommonResponse
	Profile svc.Profile `json:"profile"`
}

type activityResp struct {
	middleware.CommonResponse
	List []svc.Activity `json:"list"`
}

type weightsResp struct {
	middleware.CommonResponse
	Weights svc.Weights `json:"weights"`
}

type pinsResp struct {
	middleware.CommonResponse
	Pins []svc.Pin `json:"pins"`
}

type blackResp struct {
	middleware.CommonResponse
	Blacklist []string `json:"blacklist"`
}

type metricsResp struct {
	middleware.CommonResponse
	Metrics svc.Metrics `json:"metrics"`
}

type replayResp struct {
	middleware.CommonResponse
	*svc.ReplayResp
}

type okResp struct {
	middleware.CommonResponse
}

func Users(c *gin.Context) {
	ctx := context.GetContext()
	var res usersResp
	res.RequestId = ctx.Logid
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice("%s", ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	res.Users, err = svc.GetService().Users()
}

func Items(c *gin.Context) {
	ctx := context.GetContext()
	var res itemsResp
	res.RequestId = ctx.Logid
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice("%s", ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	res.Items, err = svc.GetService().Items()
}

func SaveItem(c *gin.Context) {
	ctx := context.GetContext()
	var res itemResp
	res.RequestId = ctx.Logid
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice("%s", ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	var in svc.ItemIn
	if jerr := middleware.GetJsonParam(c, &in); jerr != nil {
		err = views.ErrParamInvalid
		return
	}
	res.Item, err = svc.GetService().SaveItem(in)
}

func SetStatus(c *gin.Context) {
	ctx := context.GetContext()
	var res okResp
	res.RequestId = ctx.Logid
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice("%s", ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	var in struct {
		ID     string `json:"id"`
		Online bool   `json:"online"`
	}
	if jerr := middleware.GetJsonParam(c, &in); jerr != nil || in.ID == "" {
		err = views.ErrParamInvalid
		return
	}
	err = svc.GetService().SetStatus(in.ID, in.Online)
}

func Feed(c *gin.Context) {
	ctx := context.GetContext()
	var res feedResp
	res.RequestId = ctx.Logid
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice("%s", ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	var in svc.FeedReq
	if jerr := middleware.GetJsonParam(c, &in); jerr != nil {
		err = views.ErrParamInvalid
		return
	}
	out, ferr := svc.GetService().Feed(in)
	if ferr != nil {
		err = ferr
		return
	}
	res.FeedResp = &out
}

func Record(c *gin.Context) {
	ctx := context.GetContext()
	var res okResp
	res.RequestId = ctx.Logid
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice("%s", ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	var in svc.EventIn
	if jerr := middleware.GetJsonParam(c, &in); jerr != nil {
		err = views.ErrParamInvalid
		return
	}
	err = svc.GetService().Record(in)
}

func Profile(c *gin.Context) {
	ctx := context.GetContext()
	var res profileResp
	res.RequestId = ctx.Logid
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice("%s", ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	res.Profile, err = svc.GetService().Profile(c.Query("user_id"))
}

func Activity(c *gin.Context) {
	ctx := context.GetContext()
	var res activityResp
	res.RequestId = ctx.Logid
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice("%s", ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	res.List, err = svc.GetService().Activity(c.Query("user_id"))
}

func GetWeights(c *gin.Context) {
	ctx := context.GetContext()
	var res weightsResp
	res.RequestId = ctx.Logid
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice("%s", ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	res.Weights, err = svc.GetService().Weights()
}

func SetWeights(c *gin.Context) {
	ctx := context.GetContext()
	var res okResp
	res.RequestId = ctx.Logid
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice("%s", ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	var in svc.Weights
	if jerr := middleware.GetJsonParam(c, &in); jerr != nil {
		err = views.ErrParamInvalid
		return
	}
	err = svc.GetService().SetWeights(in)
}

func Pins(c *gin.Context) {
	ctx := context.GetContext()
	var res pinsResp
	res.RequestId = ctx.Logid
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice("%s", ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	res.Pins, err = svc.GetService().Pins()
}

func SetPin(c *gin.Context) {
	ctx := context.GetContext()
	var res okResp
	res.RequestId = ctx.Logid
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice("%s", ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	var in struct {
		ItemID   string `json:"item_id"`
		Position int    `json:"position"`
		Clear    bool   `json:"clear"`
	}
	if jerr := middleware.GetJsonParam(c, &in); jerr != nil {
		err = views.ErrParamInvalid
		return
	}
	if in.Clear {
		err = svc.GetService().ClearPin(in.ItemID)
		return
	}
	err = svc.GetService().SetPin(in.ItemID, in.Position)
}

func Blacklist(c *gin.Context) {
	ctx := context.GetContext()
	var res blackResp
	res.RequestId = ctx.Logid
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice("%s", ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	res.Blacklist, err = svc.GetService().Blacklist()
}

func SetBlack(c *gin.Context) {
	ctx := context.GetContext()
	var res okResp
	res.RequestId = ctx.Logid
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice("%s", ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	var in struct {
		ItemID string `json:"item_id"`
		On     bool   `json:"on"`
	}
	if jerr := middleware.GetJsonParam(c, &in); jerr != nil || in.ItemID == "" {
		err = views.ErrParamInvalid
		return
	}
	err = svc.GetService().SetBlack(in.ItemID, in.On)
}

func Metrics(c *gin.Context) {
	ctx := context.GetContext()
	var res metricsResp
	res.RequestId = ctx.Logid
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice("%s", ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	res.Metrics, err = svc.GetService().Metrics(c.Query("day"))
}

func Replay(c *gin.Context) {
	ctx := context.GetContext()
	var res replayResp
	res.RequestId = ctx.Logid
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice("%s", ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	out, rerr := svc.GetService().Replay(c.Query("user_id"))
	if rerr != nil {
		err = rerr
		return
	}
	res.ReplayResp = &out
}

func Reset(c *gin.Context) {
	ctx := context.GetContext()
	var res okResp
	res.RequestId = ctx.Logid
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice("%s", ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	var in struct {
		UserID string `json:"user_id"`
	}
	if jerr := middleware.GetJsonParam(c, &in); jerr != nil || in.UserID == "" {
		err = views.ErrParamInvalid
		return
	}
	err = svc.GetService().Reset(in.UserID)
}
