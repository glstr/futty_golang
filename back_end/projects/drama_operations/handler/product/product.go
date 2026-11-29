package product

import (
	"io"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/glstr/futty_golang/back_end/application/snow_world/controller/middleware"
	"github.com/glstr/futty_golang/back_end/application/snow_world/controller/views"
	"github.com/glstr/futty_golang/back_end/infra/context"
	"github.com/glstr/futty_golang/back_end/infra/logger"
	svc "github.com/glstr/futty_golang/back_end/projects/drama_operations/service/product"
)

type ProductListResponse struct {
	middleware.CommonResponse
	*svc.ProductListResp
}

type ProductOKResponse struct {
	middleware.CommonResponse
	*svc.ProductOKResp
}

type PaywallListResponse struct {
	middleware.CommonResponse
	*svc.PaywallListResp
}

type CheckoutResponse struct {
	middleware.CommonResponse
	*svc.CheckoutResp
}

type PayOrderResponse struct {
	middleware.CommonResponse
	*svc.PayOrderView
}

type CallbackListResponse struct {
	middleware.CommonResponse
	*svc.CallbackListResp
}

func ProductList(c *gin.Context) {
	ctx := context.GetContext()
	var res ProductListResponse
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[ProductList] ")
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice(ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	resp, serr := svc.GetProductService().List()
	if serr != nil {
		err = serr
		return
	}
	res.ProductListResp = resp
}

func ProductCreate(c *gin.Context) {
	ctx := context.GetContext()
	var res ProductOKResponse
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[ProductCreate] ")
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice(ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	var req svc.ProductCreateReq
	if jerr := middleware.GetJsonParam(c, &req); jerr != nil {
		err = views.ErrParamInvalid
		return
	}
	resp, serr := svc.GetProductService().Create(middleware.UserID(c), &req)
	if serr != nil {
		err = serr
		return
	}
	res.ProductOKResp = resp
}

func ProductUpdate(c *gin.Context) {
	ctx := context.GetContext()
	var res ProductOKResponse
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[ProductUpdate] ")
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice(ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	var req svc.ProductUpdateReq
	if jerr := middleware.GetJsonParam(c, &req); jerr != nil {
		err = views.ErrParamInvalid
		return
	}
	resp, serr := svc.GetProductService().Update(&req)
	if serr != nil {
		err = serr
		return
	}
	res.ProductOKResp = resp
}

func ProductDelete(c *gin.Context) {
	ctx := context.GetContext()
	var res ProductOKResponse
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[ProductDelete] ")
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice(ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	var req svc.ProductIDReq
	if jerr := middleware.GetJsonParam(c, &req); jerr != nil {
		err = views.ErrParamInvalid
		return
	}
	resp, serr := svc.GetProductService().Delete(req.ID)
	if serr != nil {
		err = serr
		return
	}
	res.ProductOKResp = resp
}

func ProductPaywall(c *gin.Context) {
	ctx := context.GetContext()
	var res ProductOKResponse
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[ProductPaywall] ")
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice(ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	var req svc.PaywallSetReq
	if jerr := middleware.GetJsonParam(c, &req); jerr != nil {
		err = views.ErrParamInvalid
		return
	}
	resp, serr := svc.GetProductService().SetPaywall(&req)
	if serr != nil {
		err = serr
		return
	}
	res.ProductOKResp = resp
}

func PaywallList(c *gin.Context) {
	ctx := context.GetContext()
	var res PaywallListResponse
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[PaywallList] ")
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice(ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	resp, serr := svc.GetProductService().Paywall()
	if serr != nil {
		err = serr
		return
	}
	res.PaywallListResp = resp
}

func PayCheckout(c *gin.Context) {
	ctx := context.GetContext()
	var res CheckoutResponse
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[PayCheckout] ")
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice(ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	var req svc.CheckoutReq
	if jerr := middleware.GetJsonParam(c, &req); jerr != nil {
		err = views.ErrParamInvalid
		return
	}
	resp, serr := svc.GetProductService().Checkout(req.ProductID, req.Provider, c.GetHeader("Origin"))
	if serr != nil {
		err = serr
		return
	}
	res.CheckoutResp = resp
}

func PayProviders(c *gin.Context) {
	ctx := context.GetContext()
	var res struct {
		middleware.CommonResponse
		*svc.PayProvidersResp
	}
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[PayProviders] ")
	defer func() {
		logger.Notice(ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	res.ErrorCode = 0
	res.ErrorMsg = "success"
	res.PayProvidersResp = svc.GetProductService().ListProviders()
}

func PayConfirmMock(c *gin.Context) {
	ctx := context.GetContext()
	var res struct {
		middleware.CommonResponse
		*svc.PayOrderView
	}
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[PayConfirmMock] ")
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice(ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	var req svc.ConfirmMockReq
	if jerr := middleware.GetJsonParam(c, &req); jerr != nil {
		err = views.ErrParamInvalid
		return
	}
	resp, serr := svc.GetProductService().ConfirmMock(req.SessionID)
	if serr != nil {
		err = serr
		return
	}
	res.PayOrderView = resp
}

func PayPalWebhook(c *gin.Context) { providerWebhook(c, "paypal") }
func AppleWebhook(c *gin.Context)  { providerWebhook(c, "apple") }
func GoogleWebhook(c *gin.Context) { providerWebhook(c, "google") }

func providerWebhook(c *gin.Context, provider string) {
	ctx := context.GetContext()
	ctx.LogBuffer.WriteLog("method[PayProviderWebhook] provider[%s] ", provider)
	body, _ := c.GetRawData()
	serr := svc.GetProductService().HandleProviderWebhook(provider, body)
	if serr != nil {
		logger.Notice(ctx.LogBuffer.String())
		c.JSON(400, gin.H{"error_code": 400, "error_msg": serr.Error()})
		context.PutContext(ctx)
		return
	}
	logger.Notice(ctx.LogBuffer.String())
	c.JSON(200, gin.H{"error_code": 0, "error_msg": "success"})
	context.PutContext(ctx)
}

func PayOrder(c *gin.Context) {
	ctx := context.GetContext()
	var res PayOrderResponse
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[PayOrder] ")
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice(ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	resp, serr := svc.GetProductService().Order(c.Query("session_id"))
	if serr != nil {
		err = serr
		return
	}
	res.PayOrderView = resp
}

func StripeCallbackList(c *gin.Context) {
	ctx := context.GetContext()
	var res CallbackListResponse
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[StripeCallbackList] ")
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice(ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	limit := 50
	if raw := c.Query("limit"); raw != "" {
		if n, nerr := strconv.Atoi(raw); nerr == nil {
			limit = n
		}
	}
	resp, serr := svc.GetProductService().ListCallbacks(limit)
	if serr != nil {
		err = serr
		return
	}
	res.CallbackListResp = resp
}

func StripeWebhook(c *gin.Context) {
	ctx := context.GetContext()
	ctx.LogBuffer.WriteLog("method[StripeWebhook] ")
	defer func() {
		logger.Notice(ctx.LogBuffer.String())
		context.PutContext(ctx)
	}()
	body, rerr := io.ReadAll(c.Request.Body)
	if rerr != nil {
		c.JSON(http.StatusBadRequest, middleware.CommonResponse{ErrorCode: http.StatusBadRequest, ErrorMsg: "参数错误", RequestId: ctx.Logid})
		return
	}
	err := svc.GetProductService().HandleWebhook(body, c.GetHeader("Stripe-Signature"))
	if err == nil {
		c.JSON(http.StatusOK, middleware.CommonResponse{ErrorCode: 0, ErrorMsg: "success", RequestId: ctx.Logid})
		return
	}
	code, msg := views.GetErrInfoFromErr(err)
	status := http.StatusInternalServerError
	if code == http.StatusBadRequest {
		status = http.StatusBadRequest
	}
	c.JSON(status, middleware.CommonResponse{ErrorCode: code, ErrorMsg: msg, RequestId: ctx.Logid})
}
