package userrepo

import "testing"

func TestGuestLoginKeepsMappedGuest(t *testing.T) {
	r := NewMemory()
	d, err := r.RegisterDevice("fp-keep-guest", "US", "web", "1")
	if err != nil {
		t.Fatal(err)
	}
	first, err := r.GuestLogin(d.DeviceID)
	if err != nil || first.AccountType != "guest" {
		t.Fatalf("first guest: %v %#v", err, first)
	}
	second, err := r.GuestLogin(d.DeviceID)
	if err != nil {
		t.Fatal(err)
	}
	if second.UserID != first.UserID || second.AccountType != "guest" {
		t.Fatalf("mapped guest should be reused: first=%s second=%s type=%s", first.UserID, second.UserID, second.AccountType)
	}
}

func TestGuestLoginOpensNewGuestAfterOAuthUpgrade(t *testing.T) {
	r := NewMemory()
	d, err := r.RegisterDevice("fp-oauth-upgrade", "US", "web", "1")
	if err != nil {
		t.Fatal(err)
	}
	guest, err := r.GuestLogin(d.DeviceID)
	if err != nil {
		t.Fatal(err)
	}
	bound, err := r.BindOAuth("google", "sub-logout", d.DeviceID, guest.Token)
	if err != nil {
		t.Fatal(err)
	}
	if bound.UserID != guest.UserID || bound.AccountType != "google" {
		t.Fatalf("upgrade should keep userID: guest=%s bound=%s type=%s", guest.UserID, bound.UserID, bound.AccountType)
	}
	after, err := r.GuestLogin(d.DeviceID)
	if err != nil {
		t.Fatal(err)
	}
	if after.UserID == guest.UserID || after.AccountType != "guest" {
		t.Fatalf("logout guest issue should open new guest: old=%s new=%s type=%s", guest.UserID, after.UserID, after.AccountType)
	}
	again, err := r.GuestLogin(d.DeviceID)
	if err != nil {
		t.Fatal(err)
	}
	if again.UserID != after.UserID {
		t.Fatalf("new mapped guest should be reused: %s vs %s", again.UserID, after.UserID)
	}
	relogin, err := r.BindOAuth("google", "sub-logout", d.DeviceID, after.Token)
	if err != nil {
		t.Fatal(err)
	}
	if relogin.UserID != bound.UserID {
		t.Fatalf("same subject should still bind original user: want %s got %s", bound.UserID, relogin.UserID)
	}
}

func TestGuestLoginOpensNewGuestWhenAccountNoLongerGuest(t *testing.T) {
	r := NewMemory()
	formal := map[string]bool{}
	r.SetGuestReusable(func(userID string) bool {
		return !formal[userID]
	})
	d, err := r.RegisterDevice("fp-mock-upgrade", "US", "web", "1")
	if err != nil {
		t.Fatal(err)
	}
	guest, err := r.GuestLogin(d.DeviceID)
	if err != nil {
		t.Fatal(err)
	}
	formal[guest.UserID] = true
	after, err := r.GuestLogin(d.DeviceID)
	if err != nil {
		t.Fatal(err)
	}
	if after.UserID == guest.UserID || after.AccountType != "guest" {
		t.Fatalf("account upgraded user must not be reissued: old=%s new=%s type=%s", guest.UserID, after.UserID, after.AccountType)
	}
}
