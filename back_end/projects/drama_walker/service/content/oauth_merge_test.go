package content

import (
	"fmt"
	"strings"
	"testing"
)

func TestGuestOAuthUpgradeAndMerge(t *testing.T) {
	s := &DefaultService{store: newMemStore()}
	d, err := s.RegisterDevice("web", "1", "fp-guest-1")
	if err != nil {
		t.Fatal(err)
	}
	token, u, _, err := s.IssueGuest(d.ID, "web", "organic")
	if err != nil || u.AccountType != "guest" || token == "" {
		t.Fatalf("guest: %v %#v", err, u)
	}
	_ = s.HistoryUpsert(u.ID, d.ID, History{ContentType: "video", ContentID: "v1", UnitID: "e1", Title: "t", Progress: 10})
	st := s.store
	st.mu.Lock()
	st.favorites[fmt.Sprintf("%d:video:demo", u.ID)] = &Favorite{UserID: u.ID, ContentType: "video", ContentID: "demo", Title: "demo"}
	st.wallets[u.ID].Balance = 30
	st.mu.Unlock()

	tok2, u2, _, err := s.OAuthMock("google", "mock:google:subA", token, d.ID, "web", "organic")
	if err != nil {
		t.Fatal(err)
	}
	if u2.AccountType != "oauth_google" || tok2 == "" {
		t.Fatalf("upgrade %#v", u2)
	}
	me, err := s.Me(u2.ID, d.ID)
	if err != nil || me.AccountType != "oauth_google" {
		t.Fatalf("me %#v %v", me, err)
	}
	if me.Coins < 80 { // 30 merge + 50 signup
		t.Fatalf("coins want >=80 got %d", me.Coins)
	}
	_, _, _, err = s.OAuthMock("google", "mock:google:subA", "", d.ID, "web", "organic")
	if err != nil {
		t.Fatal(err)
	}
	me2, _ := s.Me(u2.ID, d.ID)
	if me2.Coins != me.Coins {
		t.Fatalf("double signup bonus: %d -> %d", me.Coins, me2.Coins)
	}
}

func TestOAuthProviders(t *testing.T) {
	s := &DefaultService{store: newMemStore()}
	for _, p := range []string{"meta", "tiktok"} {
		d, _ := s.RegisterDevice("web", "1", "fp-"+p)
		gt, _, _, _ := s.IssueGuest(d.ID, "web", "")
		_, u, _, err := s.OAuthMock(p, "mock:"+p+":x", gt, d.ID, "web", "")
		if err != nil || !strings.HasPrefix(u.AccountType, "oauth_") {
			t.Fatalf("%s: %v %#v", p, err, u)
		}
	}
}

func TestSearchHighlight(t *testing.T) {
	h := highlight("夜班便利店", "夜班")
	if !strings.Contains(h, "<em>夜班</em>") {
		t.Fatalf("got %s", h)
	}
}

func TestFilterUsersVIPCoins(t *testing.T) {
	s := &DefaultService{store: newMemStore()}
	st := s.store
	st.mu.Lock()
	st.users[9] = &User{ID: 9, Nickname: "vipuser", AccountType: "password", LastActiveAt: nowMs()}
	st.users[10] = &User{ID: 10, Nickname: "poor", AccountType: "password", LastActiveAt: nowMs()}
	st.wallets[9] = &Wallet{UserID: 9, Balance: 200}
	st.wallets[10] = &Wallet{UserID: 10, Balance: 10}
	st.vips[9] = &VIP{UserID: 9, ExpireAt: nowMs() + 86400000}
	st.nextUserID = 11
	st.mu.Unlock()
	b := true
	min := 100
	list := s.FilterUsers(UserFilter{IsVIP: &b, CoinMin: &min})
	if len(list) != 1 || list[0].UserID != 9 {
		t.Fatalf("%#v", list)
	}
}

func TestClaimVIPDaysTask(t *testing.T) {
	s := &DefaultService{store: newMemStore()}
	u, err := s.Register("vipclaim", "secret1", "n")
	if err != nil {
		t.Fatal(err)
	}
	st := s.store
	st.mu.Lock()
	st.tasks[fmt.Sprintf("%d:vip_trial:%s", u.ID, today())] = &TaskProgress{
		UserID: u.ID, TaskCode: "vip_trial", Date: today(), Status: "claimable",
	}
	st.mu.Unlock()
	_, days, err := s.ClaimTask(u.ID, "vip_trial")
	if err != nil || days != 1 {
		t.Fatalf("%v %d", err, days)
	}
	ok, exp, _ := s.VIPStatus(u.ID)
	if !ok || exp <= nowMs() {
		t.Fatalf("vip %v %d", ok, exp)
	}
	_, _, err = s.ClaimTask(u.ID, "vip_trial")
	if err != ErrAlreadyDone {
		t.Fatalf("want already done got %v", err)
	}
}

func TestSaveSKUDisable(t *testing.T) {
	s := &DefaultService{store: newMemStore()}
	skus := s.GetSKUs()
	off := false
	skus[0].Enabled = &off
	if err := s.SaveSKUs(skus); err != nil {
		t.Fatal(err)
	}
	list := s.PaywallList()
	for _, sk := range list {
		if sk.ID == skus[0].ID {
			t.Fatalf("disabled sku still listed")
		}
	}
}
