package imap

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/glstr/futty_golang/back_end/application/snow_world/controller/middleware"
	"github.com/glstr/futty_golang/back_end/application/snow_world/controller/views"
	"github.com/glstr/futty_golang/back_end/infra/context"
	"github.com/glstr/futty_golang/back_end/infra/logger"
	svc "github.com/glstr/futty_golang/back_end/projects/drama_maker/service/imap"
)

type roomResponse struct {
	middleware.CommonResponse
	*svc.RoomResp
}

type routeResponse struct {
	middleware.CommonResponse
	*svc.RouteResp
}

func RoomCreate(c *gin.Context) {
	ctx := context.GetContext()
	var res roomResponse
	res.CommonResponse.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[ImapRoomCreate] ")
	var err error
	defer func() {
		res.CommonResponse.ErrorCode, res.CommonResponse.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice(ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	var req svc.CreateReq
	if jerr := middleware.GetJsonParam(c, &req); jerr != nil {
		err = views.ErrParamInvalid
		return
	}
	resp, serr := svc.Get().Create(&req)
	if serr != nil {
		err = serr
		return
	}
	res.RoomResp = resp
	ctx.LogBuffer.WriteLog("room[%s]", resp.RoomCode)
}

func RoomJoin(c *gin.Context) {
	ctx := context.GetContext()
	var res roomResponse
	res.CommonResponse.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[ImapRoomJoin] ")
	var err error
	defer func() {
		res.CommonResponse.ErrorCode, res.CommonResponse.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice(ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	var req svc.JoinReq
	if jerr := middleware.GetJsonParam(c, &req); jerr != nil {
		err = views.ErrParamInvalid
		return
	}
	resp, serr := svc.Get().Join(&req)
	if serr != nil {
		err = serr
		return
	}
	res.RoomResp = resp
}

func RoomState(c *gin.Context) {
	ctx := context.GetContext()
	var res roomResponse
	res.CommonResponse.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[ImapRoomState] ")
	var err error
	defer func() {
		res.CommonResponse.ErrorCode, res.CommonResponse.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice(ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	code := strings.TrimSpace(c.Query("room_code"))
	pid := strings.TrimSpace(c.Query("player_id"))
	resp, serr := svc.Get().State(code, pid)
	if serr != nil {
		err = serr
		return
	}
	res.RoomResp = resp
}

func RoomLeave(c *gin.Context) {
	ctx := context.GetContext()
	var res middleware.CommonResponse
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[ImapRoomLeave] ")
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice(ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	var req struct {
		RoomCode string `json:"room_code"`
		PlayerID string `json:"player_id"`
	}
	if jerr := middleware.GetJsonParam(c, &req); jerr != nil {
		err = views.ErrParamInvalid
		return
	}
	err = svc.Get().Leave(req.RoomCode, req.PlayerID)
}

func RoomSync(c *gin.Context) {
	ctx := context.GetContext()
	var res roomResponse
	res.CommonResponse.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[ImapRoomSync] ")
	var err error
	defer func() {
		res.CommonResponse.ErrorCode, res.CommonResponse.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice(ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	var req svc.SyncReq
	if jerr := middleware.GetJsonParam(c, &req); jerr != nil {
		err = views.ErrParamInvalid
		return
	}
	resp, serr := svc.Get().Sync(&req)
	if serr != nil {
		err = serr
		return
	}
	res.RoomResp = resp
}

func Route(c *gin.Context) {
	ctx := context.GetContext()
	var res routeResponse
	res.CommonResponse.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[ImapRoute] ")
	var err error
	defer func() {
		res.CommonResponse.ErrorCode, res.CommonResponse.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice(ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	fromLng, ok1 := parseF(c.Query("from_lng"))
	fromLat, ok2 := parseF(c.Query("from_lat"))
	toLng, ok3 := parseF(c.Query("to_lng"))
	toLat, ok4 := parseF(c.Query("to_lat"))
	if !ok1 || !ok2 || !ok3 || !ok4 {
		err = views.ErrParamInvalid
		ctx.LogBuffer.WriteLog("error_msg[coords]")
		return
	}
	mode := strings.TrimSpace(c.Query("mode"))
	resp, serr := svc.Get().Route(fromLng, fromLat, toLng, toLat, mode)
	if serr != nil {
		err = serr
		return
	}
	res.RouteResp = resp
	ctx.LogBuffer.WriteLog("points[%d]", len(resp.Points))
}

func parseF(s string) (float64, bool) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, false
	}
	var n float64
	_, err := fmt.Sscanf(s, "%f", &n)
	if err != nil {
		f, e2 := strconv.ParseFloat(s, 64)
		if e2 != nil {
			return 0, false
		}
		return f, true
	}
	return n, true
}
