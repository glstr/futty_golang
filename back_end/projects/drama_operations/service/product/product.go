package product

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/glstr/futty_golang/back_end/infra/global"
	"github.com/glstr/futty_golang/back_end/projects/common/service/svcerr"
	data "github.com/glstr/futty_golang/back_end/projects/drama_operations/repo/product"
	"github.com/go-sql-driver/mysql"
)

type ProductCreateReq struct {
	Kind             uint8   `json:"kind"`
	Name             string  `json:"name"`
	Description      string  `json:"description"`
	AmountCents      uint32  `json:"amount_cents"`
	Interval         uint8   `json:"interval"`
	IntroAmountCents *uint32 `json:"intro_amount_cents"`
	IntroPeriods     *uint16 `json:"intro_periods"`
}

type ProductUpdateReq struct {
	ID               uint64  `json:"id"`
	Kind             *uint8  `json:"kind"`
	Name             *string `json:"name"`
	Description      *string `json:"description"`
	AmountCents      *uint32 `json:"amount_cents"`
	Interval         *uint8  `json:"interval"`
	IntroAmountCents *uint32 `json:"intro_amount_cents"`
	IntroPeriods     *uint16 `json:"intro_periods"`
}

type ProductIDReq struct {
	ID uint64 `json:"id"`
}

type PaywallSetReq struct {
	ID        uint64 `json:"id"`
	OnPaywall *bool  `json:"on_paywall"`
	SortIndex *int   `json:"sort_index"`
}

type ProductView struct {
	ID               uint64 `json:"id"`
	Kind             uint8  `json:"kind"`
	Name             string `json:"name"`
	Description      string `json:"description"`
	AmountCents      uint32 `json:"amount_cents"`
	Currency         string `json:"currency"`
	Interval         uint8  `json:"interval"`
	OnPaywall        bool   `json:"on_paywall"`
	SortIndex        int    `json:"sort_index"`
	StripeProductID  string `json:"stripe_product_id,omitempty"`
	StripePriceID    string `json:"stripe_price_id,omitempty"`
	IntroAmountCents uint32 `json:"intro_amount_cents"`
	IntroPeriods     uint16 `json:"intro_periods"`
}

type PaywallItem struct {
	ID               uint64 `json:"id"`
	Kind             uint8  `json:"kind"`
	Name             string `json:"name"`
	Description      string `json:"description"`
	AmountCents      uint32 `json:"amount_cents"`
	Currency         string `json:"currency"`
	Interval         uint8  `json:"interval"`
	IntroAmountCents uint32 `json:"intro_amount_cents"`
	IntroPeriods     uint16 `json:"intro_periods"`
}

type ProductListResp struct {
	List []*ProductView `json:"list"`
}

type PaywallListResp struct {
	List []*PaywallItem `json:"list"`
}

type ProductOKResp struct {
	Success bool         `json:"success"`
	Product *ProductView `json:"product,omitempty"`
}

type CheckoutReq struct {
	ProductID uint64 `json:"product_id"`
	Provider  string `json:"provider"` // stripe | paypal | apple | google
}

type CheckoutResp struct {
	URL       string `json:"url"`
	SessionID string `json:"session_id"`
	Provider  string `json:"provider"`
	Mock      bool   `json:"mock"`
}

type PayProviderView struct {
	ID      string `json:"id"`
	Title   string `json:"title"`
	Mock    bool   `json:"mock"`
	Enabled bool   `json:"enabled"`
}

type PayProvidersResp struct {
	List []PayProviderView `json:"list"`
}

type ConfirmMockReq struct {
	SessionID string `json:"session_id"`
}

type PayOrderView struct {
	Status      string `json:"status"`
	Kind        uint8  `json:"kind"`
	ProductName string `json:"product_name"`
}

type CallbackView struct {
	ID        uint64 `json:"id"`
	EventID   string `json:"event_id"`
	EventType string `json:"event_type"`
	Status    string `json:"status"`
	ErrorMsg  string `json:"error_msg"`
	Payload   string `json:"payload"`
	CreatedAt uint64 `json:"created_at"`
}

type CallbackListResp struct {
	List []*CallbackView `json:"list"`
}

type ProductService interface {
	InitSchema() error
	Create(userID uint64, req *ProductCreateReq) (*ProductOKResp, error)
	Update(req *ProductUpdateReq) (*ProductOKResp, error)
	Delete(id uint64) (*ProductOKResp, error)
	List() (*ProductListResp, error)
	SetPaywall(req *PaywallSetReq) (*ProductOKResp, error)
	Paywall() (*PaywallListResp, error)
	Checkout(productID uint64, provider, requestOrigin string) (*CheckoutResp, error)
	Order(sessionID string) (*PayOrderView, error)
	HandleWebhook(payload []byte, sig string) error
	ListCallbacks(limit int) (*CallbackListResp, error)
	ListProviders() *PayProvidersResp
	ConfirmMock(sessionID string) (*PayOrderView, error)
	HandleProviderWebhook(provider string, payload []byte) error
}

var (
	productOnce sync.Once
	productSvc  ProductService
)

func GetProductService() ProductService {
	productOnce.Do(func() {
		db := global.GCliResource.SqlDB
		productSvc = &DefaultProductService{
			repo:   data.NewProductRepoSql(db),
			stripe: NewStripeFromEnv(),
		}
	})
	return productSvc
}

type DefaultProductService struct {
	repo   data.ProductRepo
	stripe StripeGateway
}

func (s *DefaultProductService) InitSchema() error {
	if s == nil || s.repo == nil {
		return nil
	}
	return s.repo.CreateTables()
}

func (s *DefaultProductService) Create(userID uint64, req *ProductCreateReq) (*ProductOKResp, error) {
	if req == nil {
		return nil, svcerr.PayParam("参数错误")
	}
	name := strings.TrimSpace(req.Name)
	desc := strings.TrimSpace(req.Description)
	if err := validateProductFields(req.Kind, name, desc, req.AmountCents, req.Interval); err != nil {
		return nil, err
	}
	introAmount, introPeriods, err := normalizeIntro(req.Kind, req.AmountCents, req.Interval, req.IntroAmountCents, req.IntroPeriods)
	if err != nil {
		return nil, err
	}
	now := nowMS()
	p := &data.Product{
		Kind:             req.Kind,
		Name:             name,
		Description:      desc,
		AmountCents:      req.AmountCents,
		Currency:         "usd",
		IntervalUnit:     req.Interval,
		IntroAmountCents: introAmount,
		IntroPeriods:     introPeriods,
		CreatedBy:        userID,
		CreatedAt:        now,
		UpdatedAt:        now,
	}
	if req.Kind == data.ProductKindOnce {
		p.IntervalUnit = data.IntervalNone
	} else {
		idem := subscriptionIdemKey(userID, name, req.AmountCents, req.Interval, introAmount, introPeriods)
		pid, priceID, err := s.stripe.CreateSubscription(name, desc, int64(req.AmountCents), req.Interval, idem)
		if err != nil {
			return nil, err
		}
		if existing, gerr := s.repo.GetByStripeProductID(pid); gerr != nil {
			return nil, gerr
		} else if existing != nil {
			return &ProductOKResp{Success: true, Product: toView(existing)}, nil
		}
		p.StripeProductID = pid
		p.StripePriceID = priceID
		if introPeriods > 0 {
			introPrice, cerr := s.stripe.SyncIntroPrice(pid, "", "", int64(introAmount), introPeriods, req.Interval, "intro-"+idem)
			if cerr != nil {
				_ = s.stripe.Deactivate(pid, priceID)
				return nil, cerr
			}
			p.StripeIntroPriceID = introPrice
		}
	}
	id, err := s.repo.InsertProduct(p)
	if err != nil {
		if req.Kind == data.ProductKindSub && isMySQLDup(err) {
			if existing, gerr := s.repo.GetByStripeProductID(p.StripeProductID); gerr == nil && existing != nil {
				return &ProductOKResp{Success: true, Product: toView(existing)}, nil
			}
		}
		if p.StripeIntroPriceID != "" || p.StripeCouponID != "" {
			_, _ = s.stripe.SyncIntroPrice(p.StripeProductID, p.StripeIntroPriceID, p.StripeCouponID, 0, 0, 0, "")
		}
		if p.StripeProductID != "" {
			_ = s.stripe.Deactivate(p.StripeProductID, p.StripePriceID)
		}
		return nil, err
	}
	p.ID = id
	return &ProductOKResp{Success: true, Product: toView(p)}, nil
}

func (s *DefaultProductService) Update(req *ProductUpdateReq) (*ProductOKResp, error) {
	if req == nil || req.ID == 0 {
		return nil, svcerr.PayParam("参数错误")
	}
	p, err := s.mustAlive(req.ID)
	if err != nil {
		return nil, err
	}
	if req.Kind != nil && *req.Kind != p.Kind {
		return nil, svcerr.PayParam("商品类型不能修改")
	}
	name, desc := p.Name, p.Description
	amount, interval := p.AmountCents, p.IntervalUnit
	metaChanged := false
	if req.Name != nil {
		name = strings.TrimSpace(*req.Name)
		metaChanged = name != p.Name
	}
	if req.Description != nil {
		desc = strings.TrimSpace(*req.Description)
		if desc != p.Description {
			metaChanged = true
		}
	}
	if req.AmountCents != nil {
		amount = *req.AmountCents
	}
	if req.Interval != nil {
		interval = *req.Interval
	}
	introAmount, introPeriods := p.IntroAmountCents, p.IntroPeriods
	if req.IntroAmountCents != nil {
		introAmount = *req.IntroAmountCents
	}
	if req.IntroPeriods != nil {
		introPeriods = *req.IntroPeriods
	}
	if p.Kind == data.ProductKindOnce {
		interval = data.IntervalNone
		introAmount, introPeriods = 0, 0
	}
	if err := validateProductFields(p.Kind, name, desc, amount, interval); err != nil {
		return nil, err
	}
	introAmount, introPeriods, err = normalizeIntro(p.Kind, amount, interval, &introAmount, &introPeriods)
	if err != nil {
		return nil, err
	}
	priceChanged := p.Kind == data.ProductKindSub && (amount != p.AmountCents || interval != p.IntervalUnit)
	if priceChanged {
		newPrice, rerr := s.stripe.ReplacePrice(p.StripeProductID, p.StripePriceID, int64(amount), interval)
		if rerr != nil {
			return nil, rerr
		}
		p.StripePriceID = newPrice
	}
	if p.Kind == data.ProductKindSub && metaChanged {
		if uerr := s.stripe.UpdateProduct(p.StripeProductID, name, desc); uerr != nil {
			return nil, uerr
		}
	}
	introPriceNeeded := p.Kind == data.ProductKindSub && introPeriods > 0 && (introAmount != p.IntroAmountCents || interval != p.IntervalUnit || p.StripeIntroPriceID == "" || p.StripeCouponID != "")
	introPriceClear := p.Kind == data.ProductKindSub && introPeriods == 0 && (p.StripeIntroPriceID != "" || p.StripeCouponID != "")
	if introPriceNeeded || introPriceClear {
		introPrice, cerr := s.stripe.SyncIntroPrice(p.StripeProductID, p.StripeIntroPriceID, p.StripeCouponID, int64(introAmount), introPeriods, interval, "")
		if cerr != nil {
			return nil, cerr
		}
		p.StripeIntroPriceID = introPrice
		p.StripeCouponID = ""
	}
	p.Name = name
	p.Description = desc
	p.AmountCents = amount
	p.IntervalUnit = interval
	p.IntroAmountCents = introAmount
	p.IntroPeriods = introPeriods
	p.UpdatedAt = nowMS()
	if err := s.repo.SaveProduct(p); err != nil {
		return nil, err
	}
	return &ProductOKResp{Success: true, Product: toView(p)}, nil
}

func (s *DefaultProductService) Delete(id uint64) (*ProductOKResp, error) {
	p, err := s.mustAlive(id)
	if err != nil {
		return nil, err
	}
	if p.Kind == data.ProductKindSub && (p.StripeIntroPriceID != "" || p.StripeCouponID != "") {
		if _, err := s.stripe.SyncIntroPrice(p.StripeProductID, p.StripeIntroPriceID, p.StripeCouponID, 0, 0, p.IntervalUnit, ""); err != nil {
			return nil, err
		}
		p.StripeIntroPriceID = ""
		p.StripeCouponID = ""
	}
	if p.Kind == data.ProductKindSub && p.StripeProductID != "" {
		if err := s.stripe.Deactivate(p.StripeProductID, p.StripePriceID); err != nil {
			return nil, err
		}
	}
	p.OnPaywall = 0
	p.DeletedAt = nowMS()
	p.UpdatedAt = p.DeletedAt
	if err := s.repo.SaveProduct(p); err != nil {
		return nil, err
	}
	return &ProductOKResp{Success: true}, nil
}

func (s *DefaultProductService) List() (*ProductListResp, error) {
	rows, err := s.repo.ListAdmin()
	if err != nil {
		return nil, err
	}
	out := make([]*ProductView, 0, len(rows))
	for _, p := range rows {
		out = append(out, toView(p))
	}
	return &ProductListResp{List: out}, nil
}

func (s *DefaultProductService) SetPaywall(req *PaywallSetReq) (*ProductOKResp, error) {
	if req == nil || req.ID == 0 || (req.OnPaywall == nil && req.SortIndex == nil) {
		return nil, svcerr.PayParam("参数错误")
	}
	p, err := s.mustAlive(req.ID)
	if err != nil {
		return nil, err
	}
	if req.OnPaywall != nil {
		if *req.OnPaywall {
			p.OnPaywall = 1
		} else {
			p.OnPaywall = 0
		}
	}
	if req.SortIndex != nil {
		p.SortIndex = *req.SortIndex
	}
	p.UpdatedAt = nowMS()
	if err := s.repo.SaveProduct(p); err != nil {
		return nil, err
	}
	return &ProductOKResp{Success: true, Product: toView(p)}, nil
}

func (s *DefaultProductService) Paywall() (*PaywallListResp, error) {
	rows, err := s.repo.ListPaywall()
	if err != nil {
		return nil, err
	}
	out := make([]*PaywallItem, 0, len(rows))
	for _, p := range rows {
		out = append(out, &PaywallItem{
			ID: p.ID, Kind: p.Kind, Name: p.Name, Description: p.Description,
			AmountCents: p.AmountCents, Currency: p.Currency, Interval: p.IntervalUnit,
			IntroAmountCents: p.IntroAmountCents, IntroPeriods: p.IntroPeriods,
		})
	}
	return &PaywallListResp{List: out}, nil
}

func (s *DefaultProductService) ListProviders() *PayProvidersResp {
	stripeReady := s.stripe.Ready() == nil
	return &PayProvidersResp{List: []PayProviderView{
		{ID: "stripe", Title: "Stripe", Mock: !stripeReady, Enabled: true},
		{ID: "paypal", Title: "PayPal", Mock: true, Enabled: true},
		{ID: "apple", Title: "Apple", Mock: true, Enabled: true},
		{ID: "google", Title: "Google", Mock: true, Enabled: true},
	}}
}

func normalizeProvider(raw string) string {
	p := strings.ToLower(strings.TrimSpace(raw))
	switch p {
	case "", "stripe":
		return "stripe"
	case "paypal", "apple", "google":
		return p
	default:
		return ""
	}
}

func (s *DefaultProductService) Checkout(productID uint64, provider, requestOrigin string) (*CheckoutResp, error) {
	provider = normalizeProvider(provider)
	if provider == "" {
		return nil, svcerr.PayParam("不支持的支付渠道")
	}
	p, err := s.repo.GetProduct(productID)
	if err != nil {
		return nil, err
	}
	if p == nil || p.DeletedAt != 0 {
		return nil, svcerr.ErrProductMissing
	}
	if p.OnPaywall != 1 {
		return nil, svcerr.ErrProductNotPurchasable
	}

	if provider == "stripe" {
		return s.checkoutStripe(p, requestOrigin)
	}
	return s.checkoutMockProvider(p, provider, requestOrigin)
}

func (s *DefaultProductService) checkoutStripe(p *data.Product, requestOrigin string) (*CheckoutResp, error) {
	if err := s.stripe.Ready(); err != nil {
		return nil, err
	}
	if p.Kind == data.ProductKindSub && p.StripePriceID == "" {
		return nil, svcerr.ErrStripeUnavailable
	}
	if p.Kind == data.ProductKindSub && p.IntroPeriods > 0 && p.StripeIntroPriceID == "" {
		introPrice, ierr := s.stripe.SyncIntroPrice(p.StripeProductID, "", p.StripeCouponID, int64(p.IntroAmountCents), p.IntroPeriods, p.IntervalUnit, "")
		if ierr != nil {
			return nil, ierr
		}
		p.StripeIntroPriceID = introPrice
		p.StripeCouponID = ""
		p.UpdatedAt = nowMS()
		if err := s.repo.SaveProduct(p); err != nil {
			return nil, err
		}
	}
	chargePrice := p.StripePriceID
	if p.IntroPeriods > 0 && p.StripeIntroPriceID != "" {
		chargePrice = p.StripeIntroPriceID
	}
	origin := s.stripe.WebOrigin(requestOrigin)
	url, sid, err := s.stripe.CreateCheckout(CheckoutDraft{
		ProductID:   p.ID,
		Kind:        p.Kind,
		Name:        p.Name,
		Description: p.Description,
		AmountCents: int64(p.AmountCents),
		StripePrice: chargePrice,
		SuccessURL:  origin + "/pay/result?status=success&session_id={CHECKOUT_SESSION_ID}",
		CancelURL:   origin + "/pay/result?status=cancel&session_id={CHECKOUT_SESSION_ID}",
	})
	if err != nil {
		return nil, err
	}
	now := nowMS()
	if err := s.repo.InsertOrder(&data.PayOrder{
		ProductID: p.ID, Kind: p.Kind, AmountCents: p.AmountCents, Currency: p.Currency,
		CheckoutSessionID: sid, Status: data.OrderCreated, ProductName: p.Name,
		IntroPeriods: p.IntroPeriods, IntervalUnit: p.IntervalUnit,
		IntroPriceID: p.StripeIntroPriceID, RegularPriceID: p.StripePriceID,
		CreatedAt: now, UpdatedAt: now,
	}); err != nil {
		return nil, err
	}
	return &CheckoutResp{URL: url, SessionID: sid, Provider: "stripe", Mock: false}, nil
}

func (s *DefaultProductService) checkoutMockProvider(p *data.Product, provider, requestOrigin string) (*CheckoutResp, error) {
	// 订阅商品仍要求已在 Stripe 建档（本站商品模型依赖 Stripe Price）；mock 渠道只模拟「收款确认」
	if p.Kind == data.ProductKindSub && p.StripePriceID == "" {
		return nil, svcerr.ErrStripeUnavailable
	}
	prefix := map[string]string{"paypal": "pp_mock_", "apple": "ap_mock_", "google": "gp_mock_"}[provider]
	sid := prefix + fmt.Sprintf("%d_%d", p.ID, nowMS())
	now := nowMS()
	if err := s.repo.InsertOrder(&data.PayOrder{
		ProductID: p.ID, Kind: p.Kind, AmountCents: p.AmountCents, Currency: p.Currency,
		CheckoutSessionID: sid, Status: data.OrderCreated, ProductName: p.Name,
		IntroPeriods: p.IntroPeriods, IntervalUnit: p.IntervalUnit,
		IntroPriceID: p.StripeIntroPriceID, RegularPriceID: p.StripePriceID,
		CreatedAt: now, UpdatedAt: now,
	}); err != nil {
		return nil, err
	}
	origin := s.stripe.WebOrigin(requestOrigin)
	url := origin + "/pay/result?status=success&session_id=" + sid + "&mock=1&provider=" + provider
	return &CheckoutResp{URL: url, SessionID: sid, Provider: provider, Mock: true}, nil
}

func (s *DefaultProductService) ConfirmMock(sessionID string) (*PayOrderView, error) {
	sessionID = strings.TrimSpace(sessionID)
	if sessionID == "" || !isMockSession(sessionID) {
		return nil, svcerr.PayParam("仅支持 mock 会话确认")
	}
	n, err := s.noticeForMockPaid(sessionID, "mock_"+sessionID, "cus_mock")
	if err != nil {
		return nil, err
	}
	if err := s.completeCheckout(n); err != nil {
		return nil, err
	}
	return s.Order(sessionID)
}

func (s *DefaultProductService) HandleProviderWebhook(provider string, payload []byte) error {
	provider = normalizeProvider(provider)
	if provider == "" || provider == "stripe" {
		return svcerr.PayParam("渠道无效")
	}
	var body struct {
		SessionID     string `json:"session_id"`
		PaymentStatus string `json:"payment_status"`
		EventID       string `json:"event_id"`
	}
	if err := json.Unmarshal(payload, &body); err != nil || strings.TrimSpace(body.SessionID) == "" {
		return svcerr.PayParam("webhook 参数无效")
	}
	status := body.PaymentStatus
	if status == "" {
		status = "paid"
	}
	eid := body.EventID
	if eid == "" {
		eid = provider + "_" + body.SessionID
	}
	if status != "paid" {
		return s.expireCheckout(&StripeNotice{
			EventID: eid, Type: "checkout.session.expired", SessionID: body.SessionID,
		})
	}
	n, err := s.noticeForMockPaid(body.SessionID, eid, "cus_"+provider)
	if err != nil {
		return err
	}
	return s.completeCheckout(n)
}

func (s *DefaultProductService) noticeForMockPaid(sessionID, eventID, customerID string) (*StripeNotice, error) {
	o, err := s.repo.GetOrderBySession(sessionID)
	if err != nil {
		return nil, err
	}
	if o == nil {
		return nil, svcerr.ErrProductMissing
	}
	n := &StripeNotice{
		EventID:       eventID,
		Type:          "checkout.session.completed",
		SessionID:     sessionID,
		PaymentStatus: "paid",
		Mode:          "payment",
		CustomerID:    customerID,
	}
	if o.Kind == data.ProductKindSub {
		n.Mode = "subscription"
		n.SubscriptionID = "sub_mock_" + sessionID
		n.SubscriptionStatus = "active"
	}
	return n, nil
}

func isMockSession(sid string) bool {
	return strings.HasPrefix(sid, "pp_mock_") || strings.HasPrefix(sid, "ap_mock_") || strings.HasPrefix(sid, "gp_mock_")
}

func (s *DefaultProductService) Order(sessionID string) (*PayOrderView, error) {
	sessionID = strings.TrimSpace(sessionID)
	if sessionID == "" {
		return nil, svcerr.PayParam("参数错误")
	}
	o, err := s.repo.GetOrderBySession(sessionID)
	if err != nil {
		return nil, err
	}
	if o == nil {
		return nil, svcerr.ErrProductMissing
	}
	return &PayOrderView{Status: orderStatusName(o.Status), Kind: o.Kind, ProductName: o.ProductName}, nil
}

func (s *DefaultProductService) HandleWebhook(payload []byte, sig string) error {
	n, perr := s.stripe.ParseWebhook(payload, sig)
	row := &data.StripeCallback{
		Payload:     clipPayload(payload),
		ApplyStatus: data.CallbackApplied,
		CreatedAt:   nowMS(),
	}
	if n != nil {
		row.EventID = n.EventID
		row.EventType = n.Type
	}
	if perr != nil || n == nil || n.EventID == "" {
		row.ApplyStatus = data.CallbackRejected
		row.ErrorMsg = "签名校验失败"
		_, _ = s.repo.InsertCallback(row)
		if perr != nil {
			return perr
		}
		return svcerr.ErrWebhookSignature
	}
	cid, ierr := s.repo.InsertCallback(row)
	if ierr != nil {
		cid = 0
	}
	fresh, err := s.repo.InsertEvent(n.EventID, n.Type, nowMS())
	if err != nil {
		_ = s.repo.UpdateCallback(cid, data.CallbackFailed, clipErr(err))
		return err
	}
	if !fresh {
		_ = s.repo.UpdateCallback(cid, data.CallbackDuplicate, "同一事件已处理过")
		return nil
	}
	if err := s.applyNotice(n); err != nil {
		_ = s.repo.DeleteEvent(n.EventID)
		_ = s.repo.UpdateCallback(cid, data.CallbackFailed, clipErr(err))
		return err
	}
	return nil
}

func (s *DefaultProductService) ListCallbacks(limit int) (*CallbackListResp, error) {
	rows, err := s.repo.ListCallbacks(limit)
	if err != nil {
		return nil, err
	}
	out := make([]*CallbackView, 0, len(rows))
	for _, c := range rows {
		out = append(out, &CallbackView{
			ID: c.ID, EventID: c.EventID, EventType: c.EventType,
			Status: callbackStatusName(c.ApplyStatus), ErrorMsg: c.ErrorMsg,
			Payload: c.Payload, CreatedAt: c.CreatedAt,
		})
	}
	return &CallbackListResp{List: out}, nil
}

func (s *DefaultProductService) applyNotice(n *StripeNotice) error {
	switch n.Type {
	case "checkout.session.completed":
		return s.completeCheckout(n)
	case "checkout.session.expired":
		return s.expireCheckout(n)
	case "customer.subscription.updated", "customer.subscription.deleted":
		status := n.SubscriptionStatus
		if n.Type == "customer.subscription.deleted" {
			status = "canceled"
		}
		return s.repo.UpdateSubscriptionStatus(n.SubscriptionID, status, n.CustomerID, nowMS())
	case "invoice.paid":
		return s.repo.UpdateSubscriptionStatus(n.SubscriptionID, "active", n.CustomerID, nowMS())
	case "invoice.payment_failed":
		return s.repo.UpdateSubscriptionStatus(n.SubscriptionID, "past_due", n.CustomerID, nowMS())
	default:
		return nil
	}
}

func (s *DefaultProductService) completeCheckout(n *StripeNotice) error {
	o, err := s.repo.GetOrderBySession(n.SessionID)
	if err != nil {
		return err
	}
	if o == nil {
		return svcerr.ErrWebhookRetry
	}
	paid := n.PaymentStatus == "paid" || (n.Mode == "subscription" && n.SubscriptionID != "" && n.PaymentStatus != "unpaid")
	if paid && (o.Status == data.OrderCreated || o.Status == data.OrderPaid) {
		o.Status = data.OrderPaid
	}
	if n.CustomerID != "" {
		o.StripeCustomerID = n.CustomerID
	}
	if n.SubscriptionID != "" {
		o.StripeSubscriptionID = n.SubscriptionID
	}
	o.UpdatedAt = nowMS()
	if err := s.repo.SaveOrder(o); err != nil {
		return err
	}
	if o.Status == data.OrderPaid && n.SubscriptionID != "" {
		st := n.SubscriptionStatus
		if st == "" {
			st = "active"
		}
		now := nowMS()
		if err := s.repo.UpsertSubscription(&data.PaySubscription{
			ProductID: o.ProductID, StripeSubscriptionID: n.SubscriptionID,
			StripeCustomerID: n.CustomerID, Status: st, CreatedAt: now, UpdatedAt: now,
		}); err != nil {
			return err
		}
		if o.IntroPeriods > 0 {
			return s.stripe.AttachIntroSchedule(n.SubscriptionID, o.IntroPriceID, o.RegularPriceID, o.IntroPeriods, o.IntervalUnit)
		}
	}
	return nil
}

func (s *DefaultProductService) expireCheckout(n *StripeNotice) error {
	o, err := s.repo.GetOrderBySession(n.SessionID)
	if err != nil {
		return err
	}
	if o == nil {
		return svcerr.ErrWebhookRetry
	}
	if o.Status != data.OrderCreated {
		return nil
	}
	o.Status = data.OrderCanceled
	o.UpdatedAt = nowMS()
	return s.repo.SaveOrder(o)
}

func (s *DefaultProductService) mustAlive(id uint64) (*data.Product, error) {
	p, err := s.repo.GetProduct(id)
	if err != nil {
		return nil, err
	}
	if p == nil || p.DeletedAt != 0 {
		return nil, svcerr.ErrProductMissing
	}
	return p, nil
}

func normalizeIntro(kind uint8, price uint32, interval uint8, amount *uint32, periods *uint16) (uint32, uint16, error) {
	var a uint32
	var n uint16
	if amount != nil {
		a = *amount
	}
	if periods != nil {
		n = *periods
	}
	if kind != data.ProductKindSub {
		if a != 0 || n != 0 {
			return 0, 0, svcerr.PayParam("单次商品不能设置首期优惠")
		}
		return 0, 0, nil
	}
	if n == 0 && a == 0 {
		return 0, 0, nil
	}
	if n == 0 {
		return 0, 0, svcerr.PayParam("请填写优惠期数")
	}
	if a >= price {
		return 0, 0, svcerr.PayParam("优惠价必须低于正价")
	}
	limit := introPeriodLimit(interval)
	if limit == 0 || int(n) > limit {
		return 0, 0, svcerr.PayParam("优惠期数超出范围，按日最多 1095 期，按月最多 36 期，按年最多 3 期")
	}
	return a, n, nil
}

func introPeriodLimit(interval uint8) int {
	switch interval {
	case data.IntervalDay:
		return 1095
	case data.IntervalMonth:
		return 36
	case data.IntervalYear:
		return 3
	default:
		return 0
	}
}

func validateProductFields(kind uint8, name, desc string, amount uint32, interval uint8) error {
	if name == "" || utf8.RuneCountInString(name) > 80 {
		return svcerr.PayParam("请填写商品名称，最多 80 字")
	}
	if utf8.RuneCountInString(desc) > 500 {
		return svcerr.PayParam("说明最多 500 字")
	}
	if amount == 0 {
		return svcerr.PayParam("价格必须大于 0")
	}
	switch kind {
	case data.ProductKindOnce:
		if interval != data.IntervalNone {
			return svcerr.PayParam("单次商品不需要周期")
		}
	case data.ProductKindSub:
		if interval != data.IntervalDay && interval != data.IntervalMonth && interval != data.IntervalYear {
			return svcerr.PayParam("订阅需要选择每日、每月或每年")
		}
	default:
		return svcerr.PayParam("请选择单次或订阅")
	}
	return nil
}

func toView(p *data.Product) *ProductView {
	if p == nil {
		return nil
	}
	return &ProductView{
		ID: p.ID, Kind: p.Kind, Name: p.Name, Description: p.Description,
		AmountCents: p.AmountCents, Currency: p.Currency, Interval: p.IntervalUnit,
		IntroAmountCents: p.IntroAmountCents, IntroPeriods: p.IntroPeriods,
		OnPaywall: p.OnPaywall == 1, SortIndex: p.SortIndex,
		StripeProductID: p.StripeProductID, StripePriceID: p.StripePriceID,
	}
}

func callbackStatusName(st uint8) string {
	switch st {
	case data.CallbackDuplicate:
		return "duplicate"
	case data.CallbackFailed:
		return "failed"
	case data.CallbackRejected:
		return "rejected"
	default:
		return "applied"
	}
}

func clipPayload(b []byte) string {
	const max = 256 * 1024
	if len(b) <= max {
		return string(b)
	}
	return string(b[:max]) + "\n…已截断"
}

func clipErr(err error) string {
	if err == nil {
		return ""
	}
	msg := err.Error()
	r := []rune(msg)
	if len(r) > 200 {
		return string(r[:200])
	}
	return msg
}

func orderStatusName(st uint8) string {
	switch st {
	case data.OrderPaid:
		return "paid"
	case data.OrderCanceled:
		return "canceled"
	case data.OrderFailed:
		return "failed"
	default:
		return "pending"
	}
}

func nowMS() uint64 { return uint64(time.Now().UnixMilli()) }

func isMySQLDup(err error) bool {
	var me *mysql.MySQLError
	return errors.As(err, &me) && me.Number == 1062
}
