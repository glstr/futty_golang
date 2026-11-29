package monetize

import (
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/glstr/futty_golang/back_end/application/snow_world/controller/middleware"
	"github.com/glstr/futty_golang/back_end/infra/context"
	"github.com/glstr/futty_golang/back_end/infra/logger"
	svc "github.com/glstr/futty_golang/back_end/projects/drama_walker/service/content"
)


func WalletBalance(c *gin.Context) {
	ctx := context.GetContext()
	var res struct {
		middleware.CommonResponse
		Balance int `json:"balance"`
	}
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[GlstrWalletBalance] ")
	defer done(c, ctx, &res)

	u, err := requireUser(c)
	if err != nil {
		res.ErrorCode, res.ErrorMsg = mapErr(err)
		return
	}
	bal, err := svc.GetService().WalletBalance(u.ID)
	if err != nil {
		res.ErrorCode, res.ErrorMsg = mapErr(err)
		return
	}
	res.ErrorCode = 0
	res.ErrorMsg = "success"
	res.Balance = bal
}

func WalletLedger(c *gin.Context) {
	ctx := context.GetContext()
	var res struct {
		middleware.CommonResponse
		Items []svc.Ledger `json:"items"`
	}
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[GlstrWalletLedger] ")
	defer done(c, ctx, &res)

	u, err := requireUser(c)
	if err != nil {
		res.ErrorCode, res.ErrorMsg = mapErr(err)
		return
	}
	items, err := svc.GetService().WalletLedger(u.ID)
	if err != nil {
		res.ErrorCode, res.ErrorMsg = mapErr(err)
		return
	}
	res.ErrorCode = 0
	res.ErrorMsg = "success"
	res.Items = items
}

func VIPStatus(c *gin.Context) {
	ctx := context.GetContext()
	var res struct {
		middleware.CommonResponse
		VIP      bool  `json:"vip"`
		ExpireAt int64 `json:"expire_at"`
	}
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[GlstrVIPStatus] ")
	defer done(c, ctx, &res)

	u, err := requireUser(c)
	if err != nil {
		res.ErrorCode, res.ErrorMsg = mapErr(err)
		return
	}
	vip, exp, err := svc.GetService().VIPStatus(u.ID)
	if err != nil {
		res.ErrorCode, res.ErrorMsg = mapErr(err)
		return
	}
	res.ErrorCode = 0
	res.ErrorMsg = "success"
	res.VIP = vip
	res.ExpireAt = exp
}

func UnlockCoin(c *gin.Context) {
	ctx := context.GetContext()
	var req struct {
		UnitID      string `json:"unit_id"`
		ContentType string `json:"content_type"`
		ContentID   string `json:"content_id"`
	}
	var res struct {
		middleware.CommonResponse
		Balance int `json:"balance"`
	}
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[GlstrUnlockCoin] ")
	defer done(c, ctx, &res)

	u, err := requireUser(c)
	if err != nil {
		res.ErrorCode, res.ErrorMsg = mapErr(err)
		return
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		res.ErrorCode, res.ErrorMsg = http.StatusBadRequest, "参数无效"
		return
	}
	bal, err := svc.GetService().UnlockCoin(u.ID, req.ContentType, req.ContentID, req.UnitID)
	if err != nil {
		res.ErrorCode, res.ErrorMsg = mapErr(err)
		return
	}
	res.ErrorCode = 0
	res.ErrorMsg = "success"
	res.Balance = bal
}

func RemainingPackQuote(c *gin.Context) {
	ctx := context.GetContext()
	var res struct {
		middleware.CommonResponse
		Quote *svc.RemainingPackQuote `json:"quote"`
	}
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[GlstrRemainingPackQuote] ")
	defer done(c, ctx, &res)
	u, err := requireUser(c)
	if err != nil {
		res.ErrorCode, res.ErrorMsg = mapErr(err)
		return
	}
	q, err := svc.GetService().RemainingPackQuote(u.ID, c.Query("content_type"), c.Query("content_id"))
	if err != nil {
		res.ErrorCode, res.ErrorMsg = mapErr(err)
		return
	}
	res.ErrorCode = 0
	res.ErrorMsg = "success"
	res.Quote = q
}

func UnlockRemainingPack(c *gin.Context) {
	ctx := context.GetContext()
	var req struct {
		ContentType string `json:"content_type"`
		ContentID   string `json:"content_id"`
	}
	var res struct {
		middleware.CommonResponse
		Balance  int `json:"balance"`
		Charged  int `json:"charged"`
		Unlocked int `json:"unlocked"`
	}
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[GlstrUnlockRemainingPack] ")
	defer done(c, ctx, &res)
	u, err := requireUser(c)
	if err != nil {
		res.ErrorCode, res.ErrorMsg = mapErr(err)
		return
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		res.ErrorCode, res.ErrorMsg = http.StatusBadRequest, "参数无效"
		return
	}
	bal, charged, n, err := svc.GetService().UnlockRemainingPack(u.ID, req.ContentType, req.ContentID)
	if err != nil {
		res.ErrorCode, res.ErrorMsg = mapErr(err)
		res.Balance = bal
		return
	}
	res.ErrorCode = 0
	res.ErrorMsg = "success"
	res.Balance = bal
	res.Charged = charged
	res.Unlocked = n
}

func PaywallList(c *gin.Context) {
	ctx := context.GetContext()
	var res struct {
		middleware.CommonResponse
		Items []svc.Sku `json:"items"`
	}
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[GlstrPaywallList] ")
	defer done(c, ctx, &res)
	res.ErrorCode = 0
	res.ErrorMsg = "success"
	res.Items = svc.GetService().PaywallFor(optionalUserID(c))
}

func CampaignList(c *gin.Context) {
	ctx := context.GetContext()
	var res struct {
		middleware.CommonResponse
		Items []svc.Campaign `json:"items"`
	}
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[GlstrCampaignList] ")
	defer done(c, ctx, &res)
	res.ErrorCode = 0
	res.ErrorMsg = "success"
	res.Items = svc.GetService().CampaignList()
}

func PayCheckout(c *gin.Context) {
	ctx := context.GetContext()
	var req struct {
		SkuID string `json:"sku_id"`
	}
	var res struct {
		middleware.CommonResponse
		OrderID     string `json:"order_id"`
		CheckoutURL string `json:"checkout_url"`
		Mock        bool   `json:"mock"`
	}
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[GlstrPayCheckout] ")
	defer done(c, ctx, &res)

	u, err := requireUser(c)
	if err != nil {
		res.ErrorCode, res.ErrorMsg = mapErr(err)
		return
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		res.ErrorCode, res.ErrorMsg = http.StatusBadRequest, "参数无效"
		return
	}
	o, url, mock, err := svc.GetService().Checkout(u.ID, req.SkuID)
	if err != nil {
		res.ErrorCode, res.ErrorMsg = mapErr(err)
		return
	}
	res.ErrorCode = 0
	res.ErrorMsg = "success"
	res.OrderID = o.ID
	res.CheckoutURL = url
	res.Mock = mock
}

func PayConfirmMock(c *gin.Context) {
	ctx := context.GetContext()
	var req struct {
		OrderID string `json:"order_id"`
	}
	var res struct {
		middleware.CommonResponse
		OK bool `json:"ok"`
	}
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[GlstrPayConfirmMock] ")
	defer done(c, ctx, &res)

	u, err := requireUser(c)
	if err != nil {
		res.ErrorCode, res.ErrorMsg = mapErr(err)
		return
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		res.ErrorCode, res.ErrorMsg = http.StatusBadRequest, "参数无效"
		return
	}
	if err := svc.GetService().ConfirmMock(u.ID, req.OrderID); err != nil {
		res.ErrorCode, res.ErrorMsg = mapErr(err)
		return
	}
	res.ErrorCode = 0
	res.ErrorMsg = "success"
	res.OK = true
}

func done(c *gin.Context, ctx *context.Context, body any) {
	logger.Notice("%s", ctx.LogBuffer.String())
	c.JSON(http.StatusOK, body)
	context.PutContext(ctx)
}

func bearer(c *gin.Context) string {
	h := c.GetHeader("Authorization")
	if len(h) > 7 && strings.EqualFold(h[:7], "bearer ") {
		return strings.TrimSpace(h[7:])
	}
	return ""
}

func requireUser(c *gin.Context) (*svc.User, error) {
	return svc.GetService().UserByToken(bearer(c))
}

func optionalUserID(c *gin.Context) uint64 {
	u, err := svc.GetService().UserByToken(bearer(c))
	if err != nil || u == nil {
		return 0
	}
	return u.ID
}

func catalogErr(err error) (int32, string) {
	switch {
	case errors.Is(err, svc.ErrParamInvalid):
		return http.StatusBadRequest, "type/id 参数无效"
	case errors.Is(err, svc.ErrBadType):
		return http.StatusBadRequest, "内容类型不匹配"
	case errors.Is(err, svc.ErrNotFound):
		return http.StatusNotFound, "内容不存在"
	default:
		return http.StatusInternalServerError, err.Error()
	}
}

func mapErr(err error) (int32, string) {
	switch {
	case errors.Is(err, svc.ErrParamInvalid):
		return http.StatusBadRequest, "参数无效"
	case errors.Is(err, svc.ErrUnauthorized), errors.Is(err, svc.ErrNeedLogin):
		return http.StatusUnauthorized, "请先登录"
	case errors.Is(err, svc.ErrForbidden):
		return http.StatusForbidden, "无权限"
	case errors.Is(err, svc.ErrNotFound):
		return http.StatusNotFound, "资源不存在"
	case errors.Is(err, svc.ErrConflict), errors.Is(err, svc.ErrUserExists):
		return http.StatusConflict, "已存在"
	case errors.Is(err, svc.ErrInsufficient):
		return http.StatusPaymentRequired, "金币不足"
	case errors.Is(err, svc.ErrAlreadyDone):
		return http.StatusConflict, "已完成"
	case errors.Is(err, svc.ErrDailyLimit):
		return http.StatusTooManyRequests, "今日次数已用完"
	case errors.Is(err, svc.ErrWrongPassword):
		return http.StatusUnauthorized, "用户名或密码错误"
	default:
		return http.StatusInternalServerError, err.Error()
	}
}
