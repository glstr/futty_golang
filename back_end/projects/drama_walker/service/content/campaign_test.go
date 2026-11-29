package content

import (
	"testing"
	"time"
)

func TestCampaignFirstPriceThenFlash(t *testing.T) {
	base := time.Date(2026, 10, 18, 12, 0, 0, 0, time.Local)
	nowFn = func() time.Time { return base }
	t.Cleanup(func() { nowFn = time.Now })

	s := &DefaultService{store: newMemStore()}
	u, err := s.Register("camp_user", "secret1", "")
	if err != nil {
		t.Fatal(err)
	}

	var small Sku
	for _, sk := range s.PaywallFor(u.ID) {
		if sk.ID == "coin_100" {
			small = sk
		}
	}
	if small.CampaignID != "first_recharge" || small.PayCents != 99 || small.ListPriceCents != 199 {
		t.Fatalf("first offer %+v", small)
	}

	order, _, mock, err := s.Checkout(u.ID, "coin_100")
	if err != nil || !mock || order.PayCents != 99 || order.GrantBonus != 20 {
		t.Fatalf("checkout %+v mock=%v err=%v", order, mock, err)
	}
	if err := s.ConfirmMock(u.ID, order.ID); err != nil {
		t.Fatal(err)
	}
	if err := s.ConfirmMock(u.ID, order.ID); err != nil {
		t.Fatal(err)
	}
	bal, _ := s.WalletBalance(u.ID)
	if bal != signupBonus+120 {
		t.Fatalf("first balance=%d", bal)
	}

	var big Sku
	for _, sk := range s.PaywallFor(u.ID) {
		if sk.ID == "coin_1200" {
			big = sk
		}
		if sk.ID == "coin_500" && sk.CampaignID != "" {
			t.Fatalf("mid pack should have no offer after first recharge: %+v", sk)
		}
	}
	if big.CampaignID != "flash_coin_1200" || big.ExtraCoins != 80 || big.PayCents != 1299 {
		t.Fatalf("flash offer %+v", big)
	}
	second, _, _, err := s.Checkout(u.ID, "coin_1200")
	if err != nil {
		t.Fatal(err)
	}
	if err := s.ConfirmMock(u.ID, second.ID); err != nil {
		t.Fatal(err)
	}
	bal, _ = s.WalletBalance(u.ID)
	if bal != signupBonus+120+1200+80 {
		t.Fatalf("flash balance=%d", bal)
	}

	outside := time.Date(2027, 2, 1, 0, 0, 0, 0, time.Local)
	nowFn = func() time.Time { return outside }
	for _, sk := range s.PaywallFor(u.ID) {
		if sk.ID == "coin_1200" && sk.CampaignID != "" {
			t.Fatalf("flash should end: %+v", sk)
		}
	}
}
