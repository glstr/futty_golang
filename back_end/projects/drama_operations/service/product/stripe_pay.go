package product

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"github.com/glstr/futty_golang/back_end/projects/common/service/svcerr"
	"os"
	"strings"
	"sync"
	"time"

	stripe "github.com/stripe/stripe-go/v82"
	"github.com/stripe/stripe-go/v82/client"
	"github.com/stripe/stripe-go/v82/webhook"

	"github.com/glstr/futty_golang/back_end/infra/logger"
	data "github.com/glstr/futty_golang/back_end/projects/drama_operations/repo/product"
)

type CheckoutDraft struct {
	ProductID   uint64
	Kind        uint8
	Name        string
	Description string
	AmountCents int64
	StripePrice string
	SuccessURL  string
	CancelURL   string
}

type StripeNotice struct {
	EventID            string
	Type               string
	SessionID          string
	PaymentStatus      string
	Mode               string
	SubscriptionID     string
	CustomerID         string
	SubscriptionStatus string
}

type StripeGateway interface {
	Ready() error
	WebOrigin(requestOrigin string) string
	CreateSubscription(name, desc string, amountCents int64, intervalUnit uint8, idemKey string) (productID, priceID string, err error)
	UpdateProduct(productID, name, desc string) error
	Deactivate(productID, priceID string) error
	ReplacePrice(productID, oldPriceID string, amountCents int64, intervalUnit uint8) (newPriceID string, err error)
	SyncIntroPrice(productID, oldIntroPriceID, oldCouponID string, introCents int64, periods uint16, intervalUnit uint8, idemKey string) (introPriceID string, err error)
	AttachIntroSchedule(subscriptionID, introPriceID, regularPriceID string, periods uint16, intervalUnit uint8) error
	CreateCheckout(in CheckoutDraft) (url, sessionID string, err error)
	ParseWebhook(payload []byte, sig string) (*StripeNotice, error)
}

type StripeClient struct {
	secret  string
	webhook string
	origin  string
	once    sync.Once
	sc      *client.API
}

func NewStripeFromEnv() *StripeClient {
	name := strings.TrimSpace(os.Getenv("STRIPE_SANDBOX_NAME"))
	if name == "" {
		name = "snow tech sandbox"
	}
	key := strings.TrimSpace(os.Getenv("STRIPE_SECRET_KEY"))
	logger.Notice("stripe sandbox[%s] test_key[%v]", name, strings.HasPrefix(key, "sk_test_") || strings.HasPrefix(key, "rk_test_"))
	if strings.HasPrefix(key, "sk_live_") || strings.HasPrefix(key, "rk_live_") {
		logger.Warn("stripe live key refused")
	}
	return &StripeClient{
		secret:  key,
		webhook: strings.TrimSpace(os.Getenv("STRIPE_WEBHOOK_SECRET")),
		origin:  strings.TrimSpace(os.Getenv("PAY_WEB_ORIGIN")),
	}
}

func (c *StripeClient) Ready() error {
	if c == nil {
		return svcerr.ErrStripeUnavailable
	}
	key := c.secret
	if strings.HasPrefix(key, "sk_live_") || strings.HasPrefix(key, "rk_live_") {
		return svcerr.ErrStripeLiveForbidden
	}
	if !strings.HasPrefix(key, "sk_test_") && !strings.HasPrefix(key, "rk_test_") {
		return svcerr.ErrStripeUnavailable
	}
	return nil
}

func (c *StripeClient) api() (*client.API, error) {
	if err := c.Ready(); err != nil {
		return nil, err
	}
	c.once.Do(func() {
		c.sc = &client.API{}
		c.sc.Init(c.secret, nil)
	})
	return c.sc, nil
}

func (c *StripeClient) WebOrigin(requestOrigin string) string {
	if originOK(requestOrigin) {
		return strings.TrimRight(requestOrigin, "/")
	}
	if c != nil && originOK(c.origin) {
		return strings.TrimRight(c.origin, "/")
	}
	return "http://127.0.0.1:5173"
}

func originOK(s string) bool {
	s = strings.TrimSpace(s)
	return strings.HasPrefix(s, "http://") || strings.HasPrefix(s, "https://")
}

func intervalName(unit uint8) (string, error) {
	switch unit {
	case data.IntervalDay:
		return "day", nil
	case data.IntervalMonth:
		return "month", nil
	case data.IntervalYear:
		return "year", nil
	default:
		return "", svcerr.PayParam("订阅需要选择每日、每月或每年")
	}
}

func (c *StripeClient) CreateSubscription(name, desc string, amountCents int64, intervalUnit uint8, idemKey string) (string, string, error) {
	api, err := c.api()
	if err != nil {
		return "", "", err
	}
	interval, err := intervalName(intervalUnit)
	if err != nil {
		return "", "", err
	}
	pp := &stripe.ProductParams{
		Name: stripe.String(name),
		Metadata: map[string]string{
			"local_kind": "subscription",
		},
	}
	if desc != "" {
		pp.Description = stripe.String(desc)
	}
	if idemKey != "" {
		pp.SetIdempotencyKey(idemKey)
	}
	prod, err := api.Products.New(pp)
	if err != nil {
		logger.Warn("stripe product create failed: %v", err)
		return "", "", svcerr.ErrStripeUnavailable
	}
	priceKey := ""
	if idemKey != "" {
		priceKey = "price-" + idemKey
	}
	pr, err := c.newRecurringPrice(api, prod.ID, amountCents, interval, priceKey)
	if err != nil {
		_, _ = api.Products.Update(prod.ID, &stripe.ProductParams{Active: stripe.Bool(false)})
		logger.Warn("stripe price create failed product[%s]: %v", maskStripe(prod.ID), err)
		return "", "", svcerr.ErrStripeUnavailable
	}
	return prod.ID, pr.ID, nil
}

func (c *StripeClient) newRecurringPrice(api *client.API, productID string, amountCents int64, interval, idemKey string) (*stripe.Price, error) {
	params := &stripe.PriceParams{
		Product:    stripe.String(productID),
		Currency:   stripe.String("usd"),
		UnitAmount: stripe.Int64(amountCents),
		Recurring: &stripe.PriceRecurringParams{
			Interval: stripe.String(interval),
		},
	}
	if idemKey != "" {
		params.SetIdempotencyKey(idemKey)
	}
	return api.Prices.New(params)
}

func (c *StripeClient) UpdateProduct(productID, name, desc string) error {
	api, err := c.api()
	if err != nil {
		return err
	}
	params := &stripe.ProductParams{Name: stripe.String(name), Description: stripe.String(desc)}
	if _, err = api.Products.Update(productID, params); err != nil {
		logger.Warn("stripe product update failed id[%s]: %v", maskStripe(productID), err)
		return svcerr.ErrStripeUnavailable
	}
	return nil
}

func (c *StripeClient) Deactivate(productID, priceID string) error {
	api, err := c.api()
	if err != nil {
		return err
	}
	if priceID != "" {
		if _, err = api.Prices.Update(priceID, &stripe.PriceParams{Active: stripe.Bool(false)}); err != nil {
			logger.Warn("stripe price deactivate failed id[%s]: %v", maskStripe(priceID), err)
			return svcerr.ErrStripeUnavailable
		}
	}
	if productID != "" {
		if _, err = api.Products.Update(productID, &stripe.ProductParams{Active: stripe.Bool(false)}); err != nil {
			logger.Warn("stripe product deactivate failed id[%s]: %v", maskStripe(productID), err)
			return svcerr.ErrStripeUnavailable
		}
	}
	return nil
}

func (c *StripeClient) ReplacePrice(productID, oldPriceID string, amountCents int64, intervalUnit uint8) (string, error) {
	api, err := c.api()
	if err != nil {
		return "", err
	}
	interval, err := intervalName(intervalUnit)
	if err != nil {
		return "", err
	}
	pr, err := c.newRecurringPrice(api, productID, amountCents, interval, "")
	if err != nil {
		logger.Warn("stripe replace price failed product[%s]: %v", maskStripe(productID), err)
		return "", svcerr.ErrStripeUnavailable
	}
	if oldPriceID != "" && oldPriceID != pr.ID {
		if _, err = api.Prices.Update(oldPriceID, &stripe.PriceParams{Active: stripe.Bool(false)}); err != nil {
			_, _ = api.Prices.Update(pr.ID, &stripe.PriceParams{Active: stripe.Bool(false)})
			logger.Warn("stripe old price deactivate failed: %v", err)
			return "", svcerr.ErrStripeUnavailable
		}
	}
	return pr.ID, nil
}

func (c *StripeClient) SyncIntroPrice(productID, oldIntroPriceID, oldCouponID string, introCents int64, periods uint16, intervalUnit uint8, idemKey string) (string, error) {
	if periods == 0 {
		if oldIntroPriceID != "" {
			if err := c.deactivatePrice(oldIntroPriceID); err != nil {
				return "", err
			}
		}
		if oldCouponID != "" {
			_ = c.deleteCoupon(oldCouponID)
		}
		return "", nil
	}
	api, err := c.api()
	if err != nil {
		return "", err
	}
	interval, err := intervalName(intervalUnit)
	if err != nil {
		return "", err
	}
	if introCents < 0 {
		return "", svcerr.PayParam("优惠价必须低于正价")
	}
	pr, err := c.newRecurringPrice(api, productID, introCents, interval, idemKey)
	if err != nil {
		logger.Warn("stripe intro price create failed product[%s]: %v", maskStripe(productID), err)
		return "", svcerr.ErrStripeUnavailable
	}
	if oldIntroPriceID != "" && oldIntroPriceID != pr.ID {
		if err = c.deactivatePrice(oldIntroPriceID); err != nil {
			_, _ = api.Prices.Update(pr.ID, &stripe.PriceParams{Active: stripe.Bool(false)})
			return "", err
		}
	}
	if oldCouponID != "" {
		_ = c.deleteCoupon(oldCouponID)
	}
	return pr.ID, nil
}

func (c *StripeClient) deactivatePrice(priceID string) error {
	if priceID == "" {
		return nil
	}
	api, err := c.api()
	if err != nil {
		return err
	}
	if _, err = api.Prices.Update(priceID, &stripe.PriceParams{Active: stripe.Bool(false)}); err != nil {
		logger.Warn("stripe price deactivate failed id[%s]: %v", maskStripe(priceID), err)
		return svcerr.ErrStripeUnavailable
	}
	return nil
}

func (c *StripeClient) AttachIntroSchedule(subscriptionID, introPriceID, regularPriceID string, periods uint16, intervalUnit uint8) error {
	if subscriptionID == "" || introPriceID == "" || regularPriceID == "" || periods == 0 {
		return svcerr.ErrStripeUnavailable
	}
	api, err := c.api()
	if err != nil {
		return err
	}
	interval, err := intervalName(intervalUnit)
	if err != nil {
		return err
	}
	sched, err := api.SubscriptionSchedules.New(&stripe.SubscriptionScheduleParams{
		FromSubscription: stripe.String(subscriptionID),
	})
	if err != nil {
		if !scheduleAlreadyAttached(err) {
			logger.Warn("stripe schedule create failed sub[%s]: %v", maskStripe(subscriptionID), err)
			return svcerr.ErrStripeUnavailable
		}
		sched, err = c.scheduleForSub(api, subscriptionID)
		if err != nil || sched == nil {
			logger.Warn("stripe schedule lookup failed sub[%s]: %v", maskStripe(subscriptionID), err)
			return svcerr.ErrStripeUnavailable
		}
		if len(sched.Phases) >= 2 {
			return nil
		}
	}
	var start int64
	if len(sched.Phases) > 0 {
		start = sched.Phases[0].StartDate
	}
	first := &stripe.SubscriptionSchedulePhaseParams{
		Items: []*stripe.SubscriptionSchedulePhaseItemParams{{
			Price:    stripe.String(introPriceID),
			Quantity: stripe.Int64(1),
		}},
		Duration: &stripe.SubscriptionSchedulePhaseDurationParams{
			Interval:      stripe.String(interval),
			IntervalCount: stripe.Int64(int64(periods)),
		},
		ProrationBehavior: stripe.String("none"),
	}
	if start > 0 {
		first.StartDate = stripe.Int64(start)
	} else {
		first.StartDateNow = stripe.Bool(true)
	}
	params := &stripe.SubscriptionScheduleParams{
		EndBehavior:       stripe.String(string(stripe.SubscriptionScheduleEndBehaviorRelease)),
		ProrationBehavior: stripe.String("none"),
		Phases: []*stripe.SubscriptionSchedulePhaseParams{
			first,
			{
				Items: []*stripe.SubscriptionSchedulePhaseItemParams{{
					Price:    stripe.String(regularPriceID),
					Quantity: stripe.Int64(1),
				}},
				ProrationBehavior: stripe.String("none"),
			},
		},
	}
	if _, err = api.SubscriptionSchedules.Update(sched.ID, params); err != nil {
		logger.Warn("stripe schedule update failed sub[%s]: %v", maskStripe(subscriptionID), err)
		return svcerr.ErrStripeUnavailable
	}
	return nil
}

func (c *StripeClient) scheduleForSub(api *client.API, subscriptionID string) (*stripe.SubscriptionSchedule, error) {
	params := &stripe.SubscriptionParams{}
	params.AddExpand("schedule")
	sub, err := api.Subscriptions.Get(subscriptionID, params)
	if err != nil {
		return nil, err
	}
	if sub.Schedule == nil || sub.Schedule.ID == "" {
		return nil, nil
	}
	if len(sub.Schedule.Phases) > 0 {
		return sub.Schedule, nil
	}
	return api.SubscriptionSchedules.Get(sub.Schedule.ID, nil)
}

func scheduleAlreadyAttached(err error) bool {
	se, ok := err.(*stripe.Error)
	if !ok || se == nil {
		return false
	}
	msg := strings.ToLower(se.Msg)
	return strings.Contains(msg, "already") && strings.Contains(msg, "schedule")
}

func (c *StripeClient) deleteCoupon(id string) error {
	api, err := c.api()
	if err != nil {
		return err
	}
	if _, err = api.Coupons.Del(id, nil); err != nil {
		if se, ok := err.(*stripe.Error); ok && se.Code == stripe.ErrorCodeResourceMissing {
			return nil
		}
		logger.Warn("stripe coupon delete failed id[%s]: %v", maskStripe(id), err)
		return svcerr.ErrStripeUnavailable
	}
	return nil
}

func (c *StripeClient) CreateCheckout(in CheckoutDraft) (string, string, error) {
	api, err := c.api()
	if err != nil {
		return "", "", err
	}
	ref := fmt.Sprintf("%d", in.ProductID)
	params := &stripe.CheckoutSessionParams{
		SuccessURL:        stripe.String(in.SuccessURL),
		CancelURL:         stripe.String(in.CancelURL),
		ClientReferenceID: stripe.String(ref),
		Metadata: map[string]string{
			"product_id": ref,
			"kind":       fmt.Sprintf("%d", in.Kind),
		},
	}
	item := &stripe.CheckoutSessionLineItemParams{Quantity: stripe.Int64(1)}
	if in.Kind == data.ProductKindSub {
		params.Mode = stripe.String(string(stripe.CheckoutSessionModeSubscription))
		item.Price = stripe.String(in.StripePrice)
	} else {
		params.Mode = stripe.String(string(stripe.CheckoutSessionModePayment))
		pd := &stripe.CheckoutSessionLineItemPriceDataProductDataParams{Name: stripe.String(in.Name)}
		if in.Description != "" {
			pd.Description = stripe.String(in.Description)
		}
		item.PriceData = &stripe.CheckoutSessionLineItemPriceDataParams{
			Currency:    stripe.String("usd"),
			UnitAmount:  stripe.Int64(in.AmountCents),
			ProductData: pd,
		}
	}
	params.LineItems = []*stripe.CheckoutSessionLineItemParams{item}
	sess, err := api.CheckoutSessions.New(params)
	if err != nil {
		logger.Warn("stripe checkout create failed product[%d]: %v", in.ProductID, err)
		return "", "", svcerr.ErrStripeUnavailable
	}
	if sess.URL == "" {
		return "", "", svcerr.ErrStripeUnavailable
	}
	return sess.URL, sess.ID, nil
}

func (c *StripeClient) ParseWebhook(payload []byte, sig string) (*StripeNotice, error) {
	if c == nil || c.webhook == "" || sig == "" {
		return nil, svcerr.ErrWebhookSignature
	}
	evt, err := webhook.ConstructEventWithOptions(payload, sig, c.webhook, webhook.ConstructEventOptions{
		IgnoreAPIVersionMismatch: true,
	})
	if err != nil {
		logger.Warn("stripe webhook signature failed")
		return nil, svcerr.ErrWebhookSignature
	}
	n := &StripeNotice{EventID: evt.ID, Type: string(evt.Type)}
	switch n.Type {
	case "checkout.session.completed", "checkout.session.expired":
		var sess stripe.CheckoutSession
		if err := json.Unmarshal(evt.Data.Raw, &sess); err != nil {
			return nil, err
		}
		n.SessionID = sess.ID
		n.PaymentStatus = string(sess.PaymentStatus)
		n.Mode = string(sess.Mode)
		n.CustomerID = customerID(sess.Customer)
		if sess.Subscription != nil {
			n.SubscriptionID = sess.Subscription.ID
			n.SubscriptionStatus = string(sess.Subscription.Status)
		}
	case "customer.subscription.updated", "customer.subscription.deleted":
		var sub stripe.Subscription
		if err := json.Unmarshal(evt.Data.Raw, &sub); err != nil {
			return nil, err
		}
		n.SubscriptionID = sub.ID
		n.SubscriptionStatus = string(sub.Status)
		n.CustomerID = customerID(sub.Customer)
	case "invoice.paid", "invoice.payment_failed":
		var inv stripe.Invoice
		if err := json.Unmarshal(evt.Data.Raw, &inv); err != nil {
			return nil, err
		}
		n.CustomerID = customerID(inv.Customer)
		if inv.Parent != nil && inv.Parent.SubscriptionDetails != nil && inv.Parent.SubscriptionDetails.Subscription != nil {
			n.SubscriptionID = inv.Parent.SubscriptionDetails.Subscription.ID
		}
	}
	return n, nil
}

func customerID(c *stripe.Customer) string {
	if c == nil {
		return ""
	}
	return c.ID
}

func maskStripe(id string) string {
	if len(id) <= 8 {
		return id
	}
	return id[:4] + "…" + id[len(id)-4:]
}

func subscriptionIdemKey(userID uint64, name string, amount uint32, interval uint8, introAmount uint32, introPeriods uint16) string {
	raw := fmt.Sprintf("%d|%s|%d|%d|%d|%d|%d", userID, name, amount, interval, introAmount, introPeriods, time.Now().Unix()/60)
	sum := sha256.Sum256([]byte(raw))
	return "sub-" + hex.EncodeToString(sum[:16])
}
