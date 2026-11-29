package gift

import (
	"github.com/gin-gonic/gin"
	"github.com/glstr/futty_golang/back_end/application/snow_world/controller/middleware"
	"github.com/glstr/futty_golang/back_end/application/snow_world/controller/views"
	"github.com/glstr/futty_golang/back_end/infra/context"
	"github.com/glstr/futty_golang/back_end/infra/logger"
	svc "github.com/glstr/futty_golang/back_end/projects/baby-journal/service/gift"
	"github.com/glstr/futty_golang/back_end/infra/utils"
)

type countdownResponse struct {
	middleware.CommonResponse
	*svc.CountdownResp
}

type careListResponse struct {
	middleware.CommonResponse
	*svc.CareListResp
}

type careReportResponse struct {
	middleware.CommonResponse
	*svc.CareReportResp
}

type capsuleListResponse struct {
	middleware.CommonResponse
	*svc.CapsuleListResp
}

type capsuleOneResponse struct {
	middleware.CommonResponse
	ID uint64 `json:"id,omitempty"`
	*svc.CapsuleItem
}

type albumResponse struct {
	middleware.CommonResponse
	*svc.AlbumResp
}

type commentListResponse struct {
	middleware.CommonResponse
	*svc.CommentListResp
}

type likeResponse struct {
	middleware.CommonResponse
	*svc.LikeResp
}

type printResponse struct {
	middleware.CommonResponse
	*svc.PrintBookResp
}

func GiftCountdown(c *gin.Context) {
	ctx := context.GetContext()
	var res countdownResponse
	res.RequestId = ctx.Logid
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice(ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	resp, serr := svc.GetGiftService().Countdown(middleware.UserID(c), utils.BindQueryUint64(c, "baby_id", 0))
	if serr != nil {
		err = serr
		return
	}
	res.CountdownResp = resp
}

func GiftCountdownNote(c *gin.Context) {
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
	var req struct {
		BabyID  uint64 `json:"baby_id"`
		Code    string `json:"code"`
		Message string `json:"message"`
	}
	if jerr := middleware.GetJsonParam(c, &req); jerr != nil {
		err = views.ErrParamInvalid
		return
	}
	err = svc.GetGiftService().SaveGreeting(middleware.UserID(c), req.BabyID, req.Code, req.Message)
}

func GiftCareAdd(c *gin.Context) {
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
	var req svc.CareAddReq
	if jerr := middleware.GetJsonParam(c, &req); jerr != nil {
		err = views.ErrParamInvalid
		return
	}
	req.UserID = middleware.UserID(c)
	err = svc.GetGiftService().AddCare(&req)
}

func GiftCareList(c *gin.Context) {
	ctx := context.GetContext()
	var res careListResponse
	res.RequestId = ctx.Logid
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice(ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	resp, serr := svc.GetGiftService().ListCare(middleware.UserID(c), utils.BindQueryUint64(c, "baby_id", 0), c.Query("day"))
	if serr != nil {
		err = serr
		return
	}
	res.CareListResp = resp
}

func GiftCareReport(c *gin.Context) {
	ctx := context.GetContext()
	var res careReportResponse
	res.RequestId = ctx.Logid
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice(ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	resp, serr := svc.GetGiftService().CareReport(middleware.UserID(c), utils.BindQueryUint64(c, "baby_id", 0), c.Query("day"))
	if serr != nil {
		err = serr
		return
	}
	res.CareReportResp = resp
}

func GiftCapsuleSave(c *gin.Context) {
	ctx := context.GetContext()
	var res capsuleOneResponse
	res.RequestId = ctx.Logid
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice(ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	var req svc.CapsuleSaveReq
	if jerr := middleware.GetJsonParam(c, &req); jerr != nil {
		err = views.ErrParamInvalid
		return
	}
	req.UserID = middleware.UserID(c)
	id, serr := svc.GetGiftService().SaveCapsule(&req)
	if serr != nil {
		err = serr
		return
	}
	res.ID = id
}

func GiftCapsuleList(c *gin.Context) {
	ctx := context.GetContext()
	var res capsuleListResponse
	res.RequestId = ctx.Logid
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice(ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	resp, serr := svc.GetGiftService().ListCapsules(middleware.UserID(c), utils.BindQueryUint64(c, "baby_id", 0))
	if serr != nil {
		err = serr
		return
	}
	res.CapsuleListResp = resp
}

func GiftCapsuleEdit(c *gin.Context) {
	ctx := context.GetContext()
	var res capsuleOneResponse
	res.RequestId = ctx.Logid
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice(ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	item, serr := svc.GetGiftService().EditCapsule(middleware.UserID(c), utils.BindQueryUint64(c, "id", 0))
	if serr != nil {
		err = serr
		return
	}
	res.CapsuleItem = item
	res.ID = item.ID
}

func GiftAlbum(c *gin.Context) {
	ctx := context.GetContext()
	var res albumResponse
	res.RequestId = ctx.Logid
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice(ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	resp, serr := svc.GetGiftService().Album(middleware.UserID(c), utils.BindQueryUint64(c, "baby_id", 0))
	if serr != nil {
		err = serr
		return
	}
	res.AlbumResp = resp
}

func GiftCommentAdd(c *gin.Context) {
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
	var req svc.CommentAddReq
	if jerr := middleware.GetJsonParam(c, &req); jerr != nil {
		err = views.ErrParamInvalid
		return
	}
	req.UserID = middleware.UserID(c)
	err = svc.GetGiftService().AddComment(&req)
}

func GiftCommentDelete(c *gin.Context) {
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
	var req struct {
		ID uint64 `json:"id"`
	}
	if jerr := middleware.GetJsonParam(c, &req); jerr != nil {
		err = views.ErrParamInvalid
		return
	}
	err = svc.GetGiftService().DeleteComment(middleware.UserID(c), req.ID)
}

func GiftCommentList(c *gin.Context) {
	ctx := context.GetContext()
	var res commentListResponse
	res.RequestId = ctx.Logid
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice(ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	resp, serr := svc.GetGiftService().ListComments(middleware.UserID(c), utils.BindQueryUint64(c, "record_id", 0))
	if serr != nil {
		err = serr
		return
	}
	res.CommentListResp = resp
}

func GiftLike(c *gin.Context) {
	ctx := context.GetContext()
	var res likeResponse
	res.RequestId = ctx.Logid
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice(ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	var req struct {
		RecordID uint64 `json:"record_id"`
	}
	if jerr := middleware.GetJsonParam(c, &req); jerr != nil {
		err = views.ErrParamInvalid
		return
	}
	resp, serr := svc.GetGiftService().ToggleLike(middleware.UserID(c), req.RecordID)
	if serr != nil {
		err = serr
		return
	}
	res.LikeResp = resp
}

func GiftPrintBook(c *gin.Context) {
	ctx := context.GetContext()
	var res printResponse
	res.RequestId = ctx.Logid
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice(ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	resp, serr := svc.GetGiftService().PrintBook(
		middleware.UserID(c),
		utils.BindQueryUint64(c, "baby_id", 0),
		c.Query("start"),
		c.Query("end"),
	)
	if serr != nil {
		err = serr
		return
	}
	res.PrintBookResp = resp
}
