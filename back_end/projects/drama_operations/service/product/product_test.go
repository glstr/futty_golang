package product

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	data "github.com/glstr/futty_golang/back_end/projects/drama_operations/repo/product"
	"github.com/glstr/futty_golang/back_end/projects/common/service/svcerr"
)

type memProducts struct {
	products  map[uint64]*data.Product
	byStripe  map[string]uint64
	orders    map[string]*data.PayOrder
	subs      map[string]*data.PaySubscription
	events    map[string]string
	callbacks []*data.StripeCallback
	nextID    uint64
}

func newMemProducts() *memProducts {
	return &memProducts{
		products: map[uint64]*data.Product{},
		byStripe: map[string]uint64{},
		orders:   map[string]*data.PayOrder{},
		subs:     map[string]*data.PaySubscription{},
		events:   map[string]string{},
		nextID:   1,
	}
}

func (m *memProducts) CreateTables() error { return nil }

func (m *memProducts) InsertProduct(p *data.Product) (uint64, error) {
	if p.StripeProductID != "" {
		if _, ok := m.byStripe[p.StripeProductID]; ok {
			return 0, errors.New("dup")
		}
	}
	id := m.nextID
	m.nextID++
	cp := *p
	cp.ID = id
	m.products[id] = &cp
	if cp.StripeProductID != "" {
		m.byStripe[cp.StripeProductID] = id
	}
	return id, nil
}

func (m *memProducts) SaveProduct(p *data.Product) error {
	if _, ok := m.products[p.ID]; !ok {
		return errors.New("missing")
	}
	cp := *p
	m.products[p.ID] = &cp
	return nil
}

func (m *memProducts) GetProduct(id uint64) (*data.Product, error) {
	p := m.products[id]
	if p == nil {
		return nil, nil
	}
	cp := *p
	return &cp, nil
}

func (m *memProducts) GetByStripeProductID(id string) (*data.Product, error) {
	pid, ok := m.byStripe[id]
	if !ok {
		return nil, nil
	}
	return m.GetProduct(pid)
}

func (m *memProducts) ListAdmin() ([]*data.Product, error) {
	out := make([]*data.Product, 0)
	for _, p := range m.products {
		if p.DeletedAt == 0 {
			cp := *p
			out = append(out, &cp)
		}
	}
	return out, nil
}

func (m *memProducts) ListPaywall() ([]*data.Product, error) {
	out := make([]*data.Product, 0)
	for _, p := range m.products {
		if p.DeletedAt == 0 && p.OnPaywall == 1 {
			cp := *p
			out = append(out, &cp)
		}
	}
	return out, nil
}

func (m *memProducts) InsertOrder(o *data.PayOrder) error {
	cp := *o
	cp.ID = m.nextID
	m.nextID++
	m.orders[cp.CheckoutSessionID] = &cp
	o.ID = cp.ID
	return nil
}

func (m *memProducts) GetOrderBySession(sessionID string) (*data.PayOrder, error) {
	o := m.orders[sessionID]
	if o == nil {
		return nil, nil
	}
	cp := *o
	return &cp, nil
}

func (m *memProducts) SaveOrder(o *data.PayOrder) error {
	cp := *o
	m.orders[o.CheckoutSessionID] = &cp
	return nil
}

func (m *memProducts) UpsertSubscription(s *data.PaySubscription) error {
	cp := *s
	m.subs[s.StripeSubscriptionID] = &cp
	return nil
}

func (m *memProducts) UpdateSubscriptionStatus(stripeSubID, status, customerID string, now uint64) error {
	cur := m.subs[stripeSubID]
	if cur == nil {
		return nil
	}
	if cur.Status == "canceled" && status == "past_due" {
		return nil
	}
	cur.Status = status
	if customerID != "" {
		cur.StripeCustomerID = customerID
	}
	cur.UpdatedAt = now
	return nil
}

func (m *memProducts) InsertEvent(eventID, eventType string, _ uint64) (bool, error) {
	if _, ok := m.events[eventID]; ok {
		return false, nil
	}
	m.events[eventID] = eventType
	return true, nil
}

func (m *memProducts) DeleteEvent(eventID string) error {
	delete(m.events, eventID)
	return nil
}

func (m *memProducts) InsertCallback(c *data.StripeCallback) (uint64, error) {
	cp := *c
	cp.ID = m.nextID
	m.nextID++
	m.callbacks = append(m.callbacks, &cp)
	c.ID = cp.ID
	return cp.ID, nil
}

func (m *memProducts) UpdateCallback(id uint64, status uint8, errMsg string) error {
	for _, c := range m.callbacks {
		if c.ID == id {
			c.ApplyStatus = status
			c.ErrorMsg = errMsg
			return nil
		}
	}
	return nil
}

func (m *memProducts) ListCallbacks(limit int) ([]*data.StripeCallback, error) {
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	out := make([]*data.StripeCallback, 0)
	for i := len(m.callbacks) - 1; i >= 0 && len(out) < limit; i-- {
		cp := *m.callbacks[i]
		out = append(out, &cp)
	}
	return out, nil
}

type fakeStripe struct {
	createCalls  int
	failCreate   bool
	checkoutURL  string
	notice       *StripeNotice
	parseErr     error
	prodSeq      int
	deactivated  string
	lastCheckout CheckoutDraft
	schedules    int
	lastPeriods  uint16
	lastInterval uint8
	lastIntro    string
	lastRegular  string
}

func (f *fakeStripe) Ready() error { return nil }
func (f *fakeStripe) WebOrigin(o string) string {
	if o != "" {
		return o
	}
	return "http://127.0.0.1:5173"
}
func (f *fakeStripe) CreateSubscription(name, desc string, amountCents int64, intervalUnit uint8, idemKey string) (string, string, error) {
	f.createCalls++
	if f.failCreate {
		return "", "", svcerr.ErrStripeUnavailable
	}
	f.prodSeq++
	return fmt.Sprintf("prod_%d", f.prodSeq), fmt.Sprintf("price_%d", f.prodSeq), nil
}
func (f *fakeStripe) UpdateProduct(productID, name, desc string) error { return nil }
func (f *fakeStripe) Deactivate(productID, priceID string) error {
	f.deactivated = productID
	return nil
}
func (f *fakeStripe) ReplacePrice(productID, oldPriceID string, amountCents int64, intervalUnit uint8) (string, error) {
	return "price_new", nil
}
func (f *fakeStripe) SyncIntroPrice(productID, oldIntroPriceID, oldCouponID string, introCents int64, periods uint16, intervalUnit uint8, idemKey string) (string, error) {
	if periods == 0 {
		return "", nil
	}
	return "price_intro", nil
}
func (f *fakeStripe) AttachIntroSchedule(subscriptionID, introPriceID, regularPriceID string, periods uint16, intervalUnit uint8) error {
	f.schedules++
	f.lastPeriods = periods
	f.lastInterval = intervalUnit
	f.lastIntro = introPriceID
	f.lastRegular = regularPriceID
	return nil
}
func (f *fakeStripe) CreateCheckout(in CheckoutDraft) (string, string, error) {
	f.lastCheckout = in
	f.createCalls++
	if f.checkoutURL == "" {
		f.checkoutURL = "https://checkout.stripe.com/c/pay/cs_test_x"
	}
	return f.checkoutURL, "cs_test_x", nil
}
func (f *fakeStripe) ParseWebhook(payload []byte, sig string) (*StripeNotice, error) {
	if f.parseErr != nil {
		return nil, f.parseErr
	}
	return f.notice, nil
}

func TestProductValidateAndSubscriptionCreate(t *testing.T) {
	repo := newMemProducts()
	fake := &fakeStripe{}
	svc := &DefaultProductService{repo: repo, stripe: fake}

	_, err := svc.Create(1, &ProductCreateReq{Kind: 1, Name: "", AmountCents: 100})
	if err == nil {
		t.Fatal("empty name should fail")
	}
	_, err = svc.Create(1, &ProductCreateReq{Kind: 1, Name: "明信片", AmountCents: 0})
	if err == nil {
		t.Fatal("zero price should fail")
	}
	if fake.createCalls != 0 {
		t.Fatal("one-time validation must not call stripe")
	}

	got, err := svc.Create(1, &ProductCreateReq{Kind: 1, Name: "一次明信片", AmountCents: 999})
	if err != nil || got.Product.StripeProductID != "" {
		t.Fatalf("one-time create: %+v %v", got, err)
	}
	if fake.createCalls != 0 {
		t.Fatal("one-time create must not call stripe product api")
	}
	badAmt := uint32(999)
	badN := uint16(2)
	_, err = svc.Create(1, &ProductCreateReq{Kind: 1, Name: "一次明信片", AmountCents: 999, IntroAmountCents: &badAmt, IntroPeriods: &badN})
	if err == nil {
		t.Fatal("one-time intro should fail")
	}
	high := uint32(499)
	n := uint16(3)
	_, err = svc.Create(1, &ProductCreateReq{Kind: 2, Name: "每月手账", AmountCents: 499, Interval: 1, IntroAmountCents: &high, IntroPeriods: &n})
	if err == nil {
		t.Fatal("intro price equal to regular should fail")
	}

	fake.failCreate = true
	_, err = svc.Create(1, &ProductCreateReq{Kind: 2, Name: "每月手账", AmountCents: 499, Interval: 1})
	if !errors.Is(err, svcerr.ErrStripeUnavailable) {
		t.Fatalf("stripe fail: %v", err)
	}
	list, _ := svc.List()
	if len(list.List) != 1 {
		t.Fatalf("failed subscription must not be stored, list=%d", len(list.List))
	}

	fake.failCreate = false
	sub, err := svc.Create(1, &ProductCreateReq{Kind: 2, Name: "每月手账", AmountCents: 499, Interval: 1})
	if err != nil || sub.Product.StripeProductID == "" {
		t.Fatalf("subscription create: %+v %v", sub, err)
	}

	introSkip := uint32(100)
	tooMany := uint16(4)
	_, err = svc.Create(1, &ProductCreateReq{Kind: 2, Name: "年卡超额", AmountCents: 499, Interval: data.IntervalYear, IntroAmountCents: &introSkip, IntroPeriods: &tooMany})
	if err == nil {
		t.Fatal("year intro over 3 should fail")
	}
	dayTooMany := uint16(1096)
	_, err = svc.Create(1, &ProductCreateReq{Kind: 2, Name: "日卡超额", AmountCents: 499, Interval: data.IntervalDay, IntroAmountCents: &introSkip, IntroPeriods: &dayTooMany})
	if err == nil {
		t.Fatal("day intro over 1095 should fail")
	}

	intro := uint32(100)
	periods := uint16(3)
	day, err := svc.Create(1, &ProductCreateReq{Kind: 2, Name: "每日手账", AmountCents: 499, Interval: data.IntervalDay, IntroAmountCents: &intro, IntroPeriods: &periods})
	if err != nil || day.Product.Interval != data.IntervalDay {
		t.Fatalf("day create: %+v %v", day, err)
	}
	if _, err = svc.Update(&ProductUpdateReq{ID: sub.Product.ID, IntroAmountCents: &intro, IntroPeriods: &periods}); err != nil {
		t.Fatal(err)
	}
	stored, _ := repo.GetProduct(sub.Product.ID)
	if stored.StripeIntroPriceID != "price_intro" || stored.IntroPeriods != 3 || stored.IntroAmountCents != 100 {
		t.Fatalf("intro not stored: %+v", stored)
	}
	on := true
	if _, err = svc.SetPaywall(&PaywallSetReq{ID: sub.Product.ID, OnPaywall: &on}); err != nil {
		t.Fatal(err)
	}
	if _, err = svc.Checkout(sub.Product.ID, "stripe", "http://127.0.0.1:5173"); err != nil {
		t.Fatal(err)
	}
	if fake.lastCheckout.StripePrice != "price_intro" {
		t.Fatalf("checkout price=%q", fake.lastCheckout.StripePrice)
	}
	fake.notice = &StripeNotice{EventID: "evt_intro", Type: "checkout.session.completed", SessionID: "cs_test_x", PaymentStatus: "paid", Mode: "subscription", SubscriptionID: "sub_test"}
	if err = svc.HandleWebhook([]byte("{}"), "sig"); err != nil {
		t.Fatal(err)
	}
	if fake.schedules != 1 || fake.lastPeriods != 3 || fake.lastInterval != data.IntervalMonth || fake.lastIntro != "price_intro" || fake.lastRegular != stored.StripePriceID {
		t.Fatalf("schedule periods=%d interval=%d intro=%s regular=%s calls=%d", fake.lastPeriods, fake.lastInterval, fake.lastIntro, fake.lastRegular, fake.schedules)
	}

	kind := uint8(1)
	_, err = svc.Update(&ProductUpdateReq{ID: sub.Product.ID, Kind: &kind})
	if err == nil {
		t.Fatal("kind change should fail")
	}
}

func TestCheckoutAndWebhook(t *testing.T) {
	repo := newMemProducts()
	fake := &fakeStripe{}
	svc := &DefaultProductService{repo: repo, stripe: fake}
	created, err := svc.Create(1, &ProductCreateReq{Kind: 1, Name: "一次明信片", AmountCents: 999})
	if err != nil {
		t.Fatal(err)
	}
	_, err = svc.Checkout(created.Product.ID, "stripe", "http://127.0.0.1:5173")
	if !errors.Is(err, svcerr.ErrProductNotPurchasable) {
		t.Fatalf("off wall: %v", err)
	}
	on := true
	if _, err = svc.SetPaywall(&PaywallSetReq{ID: created.Product.ID, OnPaywall: &on}); err != nil {
		t.Fatal(err)
	}
	out, err := svc.Checkout(created.Product.ID, "stripe", "http://127.0.0.1:5173")
	if err != nil || out.URL == "" || out.SessionID != "cs_test_x" {
		t.Fatalf("checkout: %+v %v", out, err)
	}

	fake.notice = &StripeNotice{EventID: "evt_1", Type: "checkout.session.completed", SessionID: "cs_test_x", PaymentStatus: "paid", Mode: "payment"}
	if err := svc.HandleWebhook([]byte("{}"), "sig"); err != nil {
		t.Fatal(err)
	}
	view, err := svc.Order("cs_test_x")
	if err != nil || view.Status != "paid" {
		t.Fatalf("order: %+v %v", view, err)
	}
	logged, err := svc.ListCallbacks(20)
	if err != nil || len(logged.List) != 1 || logged.List[0].Status != "applied" || logged.List[0].EventType != "checkout.session.completed" {
		t.Fatalf("callback log: %+v %v", logged, err)
	}
	o, _ := repo.GetOrderBySession("cs_test_x")
	o.Status = data.OrderCreated
	_ = repo.SaveOrder(o)
	if err := svc.HandleWebhook([]byte("{}"), "sig"); err != nil {
		t.Fatal(err)
	}
	o, _ = repo.GetOrderBySession("cs_test_x")
	if o.Status != data.OrderCreated {
		t.Fatal("duplicate event should not apply again")
	}
	logged, err = svc.ListCallbacks(20)
	if err != nil || len(logged.List) != 2 || logged.List[0].Status != "duplicate" {
		t.Fatalf("duplicate callback: %+v %v", logged, err)
	}

	o.Status = data.OrderPaid
	_ = repo.SaveOrder(o)
	fake.notice = &StripeNotice{EventID: "evt_2", Type: "checkout.session.expired", SessionID: "cs_test_x"}
	if err := svc.HandleWebhook(nil, "sig"); err != nil {
		t.Fatal(err)
	}
	o, _ = repo.GetOrderBySession("cs_test_x")
	if o.Status != data.OrderPaid {
		t.Fatal("expired must not overwrite paid")
	}
}

func TestMockProviderCheckoutConfirmAndWebhook(t *testing.T) {
	repo := newMemProducts()
	fake := &fakeStripe{}
	svc := &DefaultProductService{repo: repo, stripe: fake}
	created, err := svc.Create(1, &ProductCreateReq{Kind: 1, Name: "PayPal 明信片", AmountCents: 500})
	if err != nil {
		t.Fatal(err)
	}
	on := true
	if _, err = svc.SetPaywall(&PaywallSetReq{ID: created.Product.ID, OnPaywall: &on}); err != nil {
		t.Fatal(err)
	}
	out, err := svc.Checkout(created.Product.ID, "paypal", "http://127.0.0.1:5173")
	if err != nil || !out.Mock || out.Provider != "paypal" || !strings.HasPrefix(out.SessionID, "pp_mock_") {
		t.Fatalf("paypal checkout: %+v %v", out, err)
	}
	view, err := svc.ConfirmMock(out.SessionID)
	if err != nil || view.Status != "paid" {
		t.Fatalf("confirm_mock: %+v %v", view, err)
	}
	// Apple: webhook 路径
	out2, err := svc.Checkout(created.Product.ID, "apple", "http://127.0.0.1:5173")
	if err != nil || !strings.HasPrefix(out2.SessionID, "ap_mock_") {
		t.Fatalf("apple checkout: %+v %v", out2, err)
	}
	payload := []byte(`{"session_id":"` + out2.SessionID + `","payment_status":"paid"}`)
	if err := svc.HandleProviderWebhook("apple", payload); err != nil {
		t.Fatal(err)
	}
	view2, err := svc.Order(out2.SessionID)
	if err != nil || view2.Status != "paid" {
		t.Fatalf("apple order: %+v %v", view2, err)
	}
	providers := svc.ListProviders()
	if providers == nil || len(providers.List) < 4 {
		t.Fatalf("providers: %+v", providers)
	}
}
