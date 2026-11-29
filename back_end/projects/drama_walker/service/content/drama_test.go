package content

import (
	"errors"
	"testing"
	"time"
)

func TestUnlockRemainingPack(t *testing.T) {
	s := &DefaultService{store: newMemStore()}
	u, err := s.Register("pack_user", "secret1", "")
	if err != nil {
		t.Fatal(err)
	}
	s.setBalanceForTest(u.ID, 200)
	if _, err := s.UnlockCoin(u.ID, "video", "v_night_shift", "e4"); err != nil {
		t.Fatal(err)
	}
	q, err := s.RemainingPackQuote(u.ID, "video", "v_night_shift")
	if err != nil || q.UnitCount < 3 || q.PackPrice >= q.SumPrice {
		t.Fatalf("quote %+v %v", q, err)
	}
	before, _ := s.WalletBalance(u.ID)
	bal, charged, n, err := s.UnlockRemainingPack(u.ID, "video", "v_night_shift")
	if err != nil || n != q.UnitCount || charged != q.PackPrice || charged >= q.SumPrice {
		t.Fatalf("pack bal=%d charged=%d n=%d want n=%d pack=%d sum=%d err=%v", bal, charged, n, q.UnitCount, q.PackPrice, q.SumPrice, err)
	}
	if before-bal != charged {
		t.Fatalf("balance delta %d want %d", before-bal, charged)
	}
	for _, id := range q.UnitIDs {
		tk, err := s.PlayTicket(u.ID, "video", "v_night_shift", id)
		if err != nil || !tk.Allowed {
			t.Fatalf("%s not unlocked: %+v %v", id, tk, err)
		}
	}
	_, charged2, n2, err := s.UnlockRemainingPack(u.ID, "video", "v_night_shift")
	if err != nil || charged2 != 0 || n2 != 0 {
		t.Fatalf("idempotent pack charged=%d n=%d err=%v", charged2, n2, err)
	}
}

func TestPackPriceFromSum(t *testing.T) {
	if got := packPriceFromSum(30); got >= 30 || got < 1 {
		t.Fatalf("got %d", got)
	}
}

func TestShortDramaUnlockAndVIP(t *testing.T) {
	base := time.Date(2026, 10, 18, 12, 0, 0, 0, time.Local)
	nowFn = func() time.Time { return base }
	t.Cleanup(func() { nowFn = time.Now })

	s := &DefaultService{store: newMemStore()}
	guest, err := s.PlayTicket(0, "video", "v_night_shift", "e1")
	if err != nil || !guest.Allowed {
		t.Fatalf("free ep: %+v %v", guest, err)
	}
	for _, id := range []string{"e2", "e3"} {
		tk, err := s.PlayTicket(0, "video", "v_night_shift", id)
		if err != nil || !tk.Allowed {
			t.Fatalf("%s should be free: %+v %v", id, tk, err)
		}
	}
	locked, err := s.PlayTicket(0, "video", "v_night_shift", "e4")
	if err != nil || locked.Allowed || locked.CoinPrice != 10 {
		t.Fatalf("e4: %+v %v", locked, err)
	}

	u, err := s.Register("drama_user", "secret1", "")
	if err != nil {
		t.Fatal(err)
	}
	bal, err := s.WalletBalance(u.ID)
	if err != nil || bal != signupBonus {
		t.Fatalf("signup balance=%d %v", bal, err)
	}
	if _, err := s.Register("drama_user", "secret1", ""); !errors.Is(err, ErrUserExists) {
		t.Fatalf("replay register: %v", err)
	}
	bal, _ = s.WalletBalance(u.ID)
	if bal != signupBonus {
		t.Fatalf("signup doubled: %d", bal)
	}

	s.setBalanceForTest(u.ID, 0)
	if _, err := s.UnlockCoin(u.ID, "video", "v_night_shift", "e4"); !errors.Is(err, ErrInsufficient) {
		t.Fatalf("insufficient: %v", err)
	}
	if got, _ := s.WalletBalance(u.ID); got != 0 {
		t.Fatalf("balance changed: %d", got)
	}

	s.setBalanceForTest(u.ID, 10)
	if got, err := s.UnlockCoin(u.ID, "video", "v_night_shift", "e4"); err != nil || got != 0 {
		t.Fatalf("unlock: bal=%d %v", got, err)
	}
	if got, err := s.UnlockCoin(u.ID, "video", "v_night_shift", "e4"); err != nil || got != 0 {
		t.Fatalf("repeat unlock: bal=%d %v", got, err)
	}
	ok, err := s.PlayTicket(u.ID, "video", "v_night_shift", "e4")
	if err != nil || !ok.Allowed {
		t.Fatalf("unlocked ticket: %+v %v", ok, err)
	}

	vipUser, err := s.Register("vip_user", "secret1", "")
	if err != nil {
		t.Fatal(err)
	}
	order, _, _, err := s.Checkout(vipUser.ID, "vip_week")
	if err != nil {
		t.Fatal(err)
	}
	if err := s.ConfirmMock(vipUser.ID, order.ID); err != nil {
		t.Fatal(err)
	}
	before, _ := s.WalletBalance(vipUser.ID)
	tk, err := s.PlayTicket(vipUser.ID, "video", "v_night_shift", "e4")
	if err != nil || !tk.Allowed {
		t.Fatalf("vip ticket: %+v %v", tk, err)
	}
	after, _ := s.WalletBalance(vipUser.ID)
	if before != after {
		t.Fatalf("vip spent coins %d -> %d", before, after)
	}
	novel, err := s.PlayTicket(vipUser.ID, "novel", "n_starlight_trail", "c3")
	if err != nil || novel.Allowed {
		t.Fatalf("novel should stay locked: %+v %v", novel, err)
	}

	nowFn = func() time.Time { return base.AddDate(0, 0, 11) }
	expired, err := s.PlayTicket(vipUser.ID, "video", "v_night_shift", "e4")
	if err != nil || expired.Allowed {
		t.Fatalf("expired vip: %+v %v", expired, err)
	}
	kept, err := s.PlayTicket(u.ID, "video", "v_night_shift", "e4")
	if err != nil || !kept.Allowed {
		t.Fatalf("coin unlock should remain: %+v %v", kept, err)
	}
}

func TestCoinPackBonusAndVIPStack(t *testing.T) {
	base := time.Date(2026, 10, 18, 12, 0, 0, 0, time.Local)
	nowFn = func() time.Time { return base }
	t.Cleanup(func() { nowFn = time.Now })

	s := &DefaultService{store: newMemStore()}
	u, err := s.Register("pay_user", "secret1", "")
	if err != nil {
		t.Fatal(err)
	}
	first, _, _, err := s.Checkout(u.ID, "coin_100")
	if err != nil {
		t.Fatal(err)
	}
	if err := s.ConfirmMock(u.ID, first.ID); err != nil {
		t.Fatal(err)
	}
	if err := s.ConfirmMock(u.ID, first.ID); err != nil {
		t.Fatal(err)
	}
	bal, _ := s.WalletBalance(u.ID)
	if bal != signupBonus+100+20 {
		t.Fatalf("first pack balance=%d", bal)
	}
	second, _, _, err := s.Checkout(u.ID, "coin_500")
	if err != nil {
		t.Fatal(err)
	}
	if err := s.ConfirmMock(u.ID, second.ID); err != nil {
		t.Fatal(err)
	}
	bal, _ = s.WalletBalance(u.ID)
	if bal != signupBonus+100+20+500 {
		t.Fatalf("second pack balance=%d", bal)
	}

	week, _, _, err := s.Checkout(u.ID, "vip_week")
	if err != nil {
		t.Fatal(err)
	}
	if err := s.ConfirmMock(u.ID, week.ID); err != nil {
		t.Fatal(err)
	}
	week2, _, _, err := s.Checkout(u.ID, "vip_week")
	if err != nil {
		t.Fatal(err)
	}
	if err := s.ConfirmMock(u.ID, week2.ID); err != nil {
		t.Fatal(err)
	}
	_, exp, err := s.VIPStatus(u.ID)
	if err != nil {
		t.Fatal(err)
	}
	want := base.AddDate(0, 0, 17).UnixMilli()
	if exp < want-int64(time.Hour/time.Millisecond) || exp > want+int64(time.Hour/time.Millisecond) {
		t.Fatalf("expire=%d want≈%d", exp, want)
	}
}

func TestCheckinStreak(t *testing.T) {
	base := time.Date(2026, 10, 18, 8, 0, 0, 0, time.Local)
	nowFn = func() time.Time { return base }
	t.Cleanup(func() { nowFn = time.Now })

	s := &DefaultService{store: newMemStore()}
	u, err := s.Register("check_user", "secret1", "")
	if err != nil {
		t.Fatal(err)
	}
	start, _ := s.WalletBalance(u.ID)
	if _, reward, err := s.Checkin(u.ID); err != nil || reward != 10 {
		t.Fatalf("day1 reward=%d %v", reward, err)
	}
	if _, _, err := s.Checkin(u.ID); !errors.Is(err, ErrAlreadyDone) {
		t.Fatalf("same day: %v", err)
	}
	if got, _ := s.WalletBalance(u.ID); got != start+10 {
		t.Fatalf("same day changed balance %d", got)
	}

	nowFn = func() time.Time { return base.AddDate(0, 0, 1) }
	if _, reward, err := s.Checkin(u.ID); err != nil || reward != 15 {
		t.Fatalf("day2 reward=%d %v", reward, err)
	}
	nowFn = func() time.Time { return base.AddDate(0, 0, 3) }
	if _, reward, err := s.Checkin(u.ID); err != nil || reward != 10 {
		t.Fatalf("break reward=%d %v", reward, err)
	}

	nowFn = func() time.Time { return base }
	s2 := &DefaultService{store: newMemStore()}
	u2, err := s2.Register("cycle_user", "secret1", "")
	if err != nil {
		t.Fatal(err)
	}
	want := []int{10, 15, 20, 25, 30, 40, 50, 10}
	for i, w := range want {
		day := i
		nowFn = func() time.Time { return base.AddDate(0, 0, day) }
		_, reward, err := s2.Checkin(u2.ID)
		if err != nil || reward != w {
			t.Fatalf("day %d reward=%d want=%d err=%v", i+1, reward, w, err)
		}
	}
}

func TestAdSharePushAndYear(t *testing.T) {
	base := time.Date(2026, 10, 18, 9, 0, 0, 0, time.Local)
	nowFn = func() time.Time { return base }
	t.Cleanup(func() { nowFn = time.Now })

	s := &DefaultService{store: newMemStore()}
	u, err := s.Register("ad_user", "secret1", "")
	if err != nil {
		t.Fatal(err)
	}
	start, _ := s.WalletBalance(u.ID)
	for i := 0; i < 5; i++ {
		bal, reward, left, err := s.AdCoin(u.ID)
		if err != nil || reward != 10 || left != 4-i {
			t.Fatalf("ad coin %d bal=%d reward=%d left=%d err=%v", i, bal, reward, left, err)
		}
	}
	if _, _, _, err := s.AdCoin(u.ID); !errors.Is(err, ErrDailyLimit) {
		t.Fatalf("6th ad coin: %v", err)
	}
	if got, _ := s.WalletBalance(u.ID); got != start+50 {
		t.Fatalf("ad coin balance=%d", got)
	}

	if _, err := s.AdUnlock(u.ID, "video", "v_night_shift", "e4"); err != nil {
		t.Fatal(err)
	}
	tk, err := s.PlayTicket(u.ID, "video", "v_night_shift", "e4")
	if err != nil || !tk.Allowed {
		t.Fatalf("ad unlock ticket %+v %v", tk, err)
	}
	left, err := s.AdUnlock(u.ID, "video", "v_night_shift", "e4")
	if err != nil || left != 4 {
		t.Fatalf("repeat ad unlock left=%d err=%v", left, err)
	}
	for _, id := range []string{"e5", "e6", "e7", "e8"} {
		if _, err := s.AdUnlock(u.ID, "video", "v_night_shift", id); err != nil {
			t.Fatalf("unlock %s: %v", id, err)
		}
	}
	if _, err := s.AdUnlock(u.ID, "video", "v_night_shift", "e9"); !errors.Is(err, ErrDailyLimit) {
		t.Fatalf("6th ad unlock: %v", err)
	}
	still, err := s.PlayTicket(u.ID, "video", "v_night_shift", "e9")
	if err != nil || still.Allowed {
		t.Fatalf("e9 should stay locked: %+v %v", still, err)
	}

	if _, reward, err := s.ShareReward(u.ID); err != nil || reward != 5 {
		t.Fatalf("share %d %v", reward, err)
	}
	if _, _, err := s.ShareReward(u.ID); !errors.Is(err, ErrAlreadyDone) {
		t.Fatalf("share twice: %v", err)
	}
	if _, reward, err := s.PushReward(u.ID); err != nil || reward != 20 {
		t.Fatalf("push %d %v", reward, err)
	}
	if _, _, err := s.PushReward(u.ID); !errors.Is(err, ErrAlreadyDone) {
		t.Fatalf("push twice: %v", err)
	}

	year, _, _, err := s.Checkout(u.ID, "vip_year")
	if err != nil {
		t.Fatal(err)
	}
	if err := s.ConfirmMock(u.ID, year.ID); err != nil {
		t.Fatal(err)
	}
	_, exp, err := s.VIPStatus(u.ID)
	if err != nil {
		t.Fatal(err)
	}
	want := base.AddDate(0, 0, 365).UnixMilli()
	if exp < want-int64(time.Hour/time.Millisecond) || exp > want+int64(time.Hour/time.Millisecond) {
		t.Fatalf("year expire=%d want≈%d", exp, want)
	}
}

func (s *DefaultService) setBalanceForTest(userID uint64, n int) {
	s.store.mu.Lock()
	defer s.store.mu.Unlock()
	w := s.store.wallets[userID]
	if w == nil {
		w = &Wallet{UserID: userID}
		s.store.wallets[userID] = w
	}
	w.Balance = n
}
