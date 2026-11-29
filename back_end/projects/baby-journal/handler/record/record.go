package record

import (
	"fmt"
	"strings"

	"github.com/glstr/futty_golang/back_end/infra/utils"

	"github.com/gin-gonic/gin"
	"github.com/glstr/futty_golang/back_end/application/snow_world/controller/middleware"
	"github.com/glstr/futty_golang/back_end/application/snow_world/controller/views"
	"github.com/glstr/futty_golang/back_end/infra/context"
	"github.com/glstr/futty_golang/back_end/infra/logger"
	svc "github.com/glstr/futty_golang/back_end/projects/baby-journal/service/record"
)

type RecordCreateResponse struct {
	middleware.CommonResponse
	*svc.RecordCreateResp
}

type RecordUpdateResponse struct {
	middleware.CommonResponse
	*svc.RecordUpdateResp
}

type RecordDeleteResponse struct {
	middleware.CommonResponse
	*svc.RecordDeleteResp
}

type RecordListResponse struct {
	middleware.CommonResponse
	*svc.RecordListResp
}

type RecordDetailResponse struct {
	middleware.CommonResponse
	*svc.RecordDetailResp
}

type RecordMapPointsResponse struct {
	middleware.CommonResponse
	*svc.MapPointsResp
}

type RecordReverseGeocodeResponse struct {
	middleware.CommonResponse
	*svc.ReverseGeocodeResp
}

func RecordCreate(c *gin.Context) {
	ctx := context.GetContext()
	var res RecordCreateResponse
	res.CommonResponse.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[RecordCreate] ")
	var err error
	defer func() {
		res.CommonResponse.ErrorCode, res.CommonResponse.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice(ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	var req svc.RecordCreateReq
	if c.Request != nil && c.Request.ContentLength != 0 {
		if jerr := middleware.GetJsonParam(c, &req); jerr != nil {
			err = views.ErrParamInvalid
			ctx.LogBuffer.WriteLog("bind_error[%s]", jerr.Error())
			return
		}
	}
	if uid := middleware.UserID(c); uid != 0 {
		req.PublisherUserID = uid
	} else {
		err = views.ErrParamInvalid
		ctx.LogBuffer.WriteLog("publisher[missing]")
		return
	}
	svc := svc.GetRecordService()
	resp, serr := svc.Create(&req)
	if serr != nil {
		err = serr
		ctx.LogBuffer.WriteLog("service_error[%s]", serr.Error())
		return
	}
	res.RecordCreateResp = resp
	ctx.LogBuffer.WriteLog("record_id[%d]", resp.RecordID)
}

func RecordUpdate(c *gin.Context) {
	ctx := context.GetContext()
	var res RecordUpdateResponse
	res.CommonResponse.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[RecordUpdate] ")
	var err error
	defer func() {
		res.CommonResponse.ErrorCode, res.CommonResponse.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice(ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	var req svc.RecordUpdateReq
	if c.Request != nil && c.Request.ContentLength != 0 {
		if jerr := middleware.GetJsonParam(c, &req); jerr != nil {
			err = views.ErrParamInvalid
			ctx.LogBuffer.WriteLog("bind_error[%s]", jerr.Error())
			return
		}
	}
	if uid := middleware.UserID(c); uid != 0 {
		req.OwnerUserID = uid
		req.PublisherUserID = uid
	}
	svc := svc.GetRecordService()
	resp, serr := svc.Update(&req)
	if serr != nil {
		err = serr
		ctx.LogBuffer.WriteLog("service_error[%s]", serr.Error())
		return
	}
	res.RecordUpdateResp = resp
	ctx.LogBuffer.WriteLog("success[%v]", resp.Success)
}

func RecordDelete(c *gin.Context) {
	ctx := context.GetContext()
	var res RecordDeleteResponse
	res.CommonResponse.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[RecordDelete] ")
	var err error
	defer func() {
		res.CommonResponse.ErrorCode, res.CommonResponse.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice(ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	var req svc.RecordDeleteReq
	if c.Request != nil && c.Request.ContentLength != 0 {
		if jerr := middleware.GetJsonParam(c, &req); jerr != nil {
			err = views.ErrParamInvalid
			ctx.LogBuffer.WriteLog("bind_error[%s]", jerr.Error())
			return
		}
	}
	if uid := middleware.UserID(c); uid != 0 {
		req.OwnerUserID = uid
	}
	svc := svc.GetRecordService()
	resp, serr := svc.Delete(&req)
	if serr != nil {
		err = serr
		ctx.LogBuffer.WriteLog("service_error[%s]", serr.Error())
		return
	}
	res.RecordDeleteResp = resp
	ctx.LogBuffer.WriteLog("success[%v]", resp.Success)
}

func RecordList(c *gin.Context) {
	ctx := context.GetContext()
	var res RecordListResponse
	res.CommonResponse.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[RecordList] ")
	var err error
	defer func() {
		res.CommonResponse.ErrorCode, res.CommonResponse.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice(ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	req := &svc.RecordListReq{
		BabyID:    utils.BindQueryUint64(c, "baby_id", 0),
		OwnerUser: utils.BindQueryUint64(c, "owner_user_id", 0),
		Page:      uint32(utils.BindQueryUint64(c, "page", 1)),
		Size:      uint32(utils.BindQueryUint64(c, "size", 20)),
		TimeStart: getQueryStr(c, "time_start"),
		TimeEnd:   getQueryStr(c, "time_end"),
		Types:     parseUint8Slice(c, "types"),
		Tags:      parseStrSlice(c, "tags"),
		TagLogic:  getQueryStr(c, "tag_logic"),
		Keyword:   getQueryStr(c, "keyword"),
	}
	if req.TagLogic == "" {
		req.TagLogic = "AND"
	}
	if uid := middleware.UserID(c); uid != 0 {
		req.OwnerUser = uid
	}
	if req.BabyID == 0 {
		err = views.ErrParamInvalid
		ctx.LogBuffer.WriteLog("error_msg[baby_id required]")
		return
	}
	svc := svc.GetRecordService()
	resp, serr := svc.List(req)
	if serr != nil {
		err = serr
		ctx.LogBuffer.WriteLog("service_error[%s]", serr.Error())
		return
	}
	res.RecordListResp = resp
	ctx.LogBuffer.WriteLog("list_len[%d] total[%d]", len(resp.List), resp.Total)
}

func RecordDetail(c *gin.Context) {
	ctx := context.GetContext()
	var res RecordDetailResponse
	res.CommonResponse.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[RecordDetail] ")
	var err error
	defer func() {
		res.CommonResponse.ErrorCode, res.CommonResponse.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice(ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	req := &svc.RecordDetailReq{
		ID:       utils.BindQueryUint64(c, "id", 0),
		ByUserID: utils.BindQueryUint64(c, "user_id", 0),
	}
	if req.ID == 0 {
		err = views.ErrParamInvalid
		ctx.LogBuffer.WriteLog("error_msg[id required]")
		return
	}
	svc := svc.GetRecordService()
	resp, serr := svc.Detail(req)
	if serr != nil {
		err = serr
		ctx.LogBuffer.WriteLog("service_error[%s]", serr.Error())
		return
	}
	res.RecordDetailResp = resp
	ctx.LogBuffer.WriteLog("media_len[%d]", len(resp.Media))
}

func RecordMapPoints(c *gin.Context) {
	ctx := context.GetContext()
	var res RecordMapPointsResponse
	res.CommonResponse.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[RecordMapPoints] ")
	var err error
	defer func() {
		res.CommonResponse.ErrorCode, res.CommonResponse.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice(ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	req := &svc.MapPointsReq{
		BabyID:    utils.BindQueryUint64(c, "baby_id", 0),
		OwnerUser: middleware.UserID(c),
	}
	if req.BabyID == 0 {
		err = views.ErrParamInvalid
		ctx.LogBuffer.WriteLog("error_msg[baby_id required]")
		return
	}
	resp, serr := svc.GetRecordService().MapPoints(req)
	if serr != nil {
		err = serr
		ctx.LogBuffer.WriteLog("service_error[%s]", serr.Error())
		return
	}
	res.MapPointsResp = resp
	ctx.LogBuffer.WriteLog("list_len[%d]", len(resp.List))
}

func RecordReverseGeocode(c *gin.Context) {
	ctx := context.GetContext()
	var res RecordReverseGeocodeResponse
	res.CommonResponse.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[RecordReverseGeocode] ")
	var err error
	defer func() {
		res.CommonResponse.ErrorCode, res.CommonResponse.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice(ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	lat, latOK := parseQueryFloat(c, "lat")
	lng, lngOK := parseQueryFloat(c, "lng")
	if !latOK || !lngOK {
		err = views.ErrParamInvalid
		ctx.LogBuffer.WriteLog("error_msg[lat/lng required]")
		return
	}
	resp, serr := svc.GetRecordService().ReverseGeocode(&svc.ReverseGeocodeReq{Lat: lat, Lng: lng})
	if serr != nil {
		err = serr
		ctx.LogBuffer.WriteLog("service_error[%s]", serr.Error())
		return
	}
	res.ReverseGeocodeResp = resp
	ctx.LogBuffer.WriteLog("place[%s]", resp.Place)
}

func parseQueryFloat(c *gin.Context, key string) (float64, bool) {
	raw, ok := c.GetQuery(key)
	if !ok {
		return 0, false
	}
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return 0, false
	}
	var n float64
	_, err := fmt.Sscanf(raw, "%f", &n)
	if err != nil {
		return 0, false
	}
	return n, true
}

func getQueryStr(c *gin.Context, key string) string {
	raw, ok := c.GetQuery(key)
	if !ok {
		return ""
	}
	return strings.TrimSpace(raw)
}

func parseStrSlice(c *gin.Context, key string) []string {
	raw, ok := c.GetQuery(key)
	if !ok || raw == "" {
		return nil
	}
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		t := strings.TrimSpace(p)
		if t != "" {
			out = append(out, t)
		}
	}
	return out
}

func parseUint8Slice(c *gin.Context, key string) []uint8 {
	raw, ok := c.GetQuery(key)
	if !ok || raw == "" {
		return nil
	}
	parts := strings.Split(raw, ",")
	out := make([]uint8, 0, len(parts))
	for _, p := range parts {
		t := strings.TrimSpace(p)
		if t == "" {
			continue
		}
		n := utils.ToUint64(t)
		if n > 0 && n <= 255 {
			out = append(out, uint8(n))
		}
	}
	return out
}
