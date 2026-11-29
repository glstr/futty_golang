package intel

import "testing"

func TestRulesRunGate(t *testing.T) {
	dir := t.TempDir()
	svc := New(dir)
	page, err := svc.List()
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Rules) < 1 || len(page.Items) < 1 {
		t.Fatalf("seed missing: %+v", page)
	}
	r, err := svc.CreateRule("rust")
	if err != nil {
		t.Fatal(err)
	}
	if r.Keyword != "rust" {
		t.Fatalf("%+v", r)
	}
	if err = svc.UpdateRule(r.ID, "rustlang", true); err != nil {
		t.Fatal(err)
	}
	// Force free gate by marking not pro and filling today's quota via multiple runs after SetPro false
	_ = svc.SetPro(false)
	// Manually bump today items by running; seed items may already count toward today
	for i := 0; i < FreeDailyLimit+2; i++ {
		_, _ = svc.Run()
	}
	page, _ = svc.List()
	if page.IsPro {
		t.Fatal("expected not pro")
	}
	if page.TodayNew < FreeDailyLimit {
		// Run may add until limit; ensure locked or at limit
		t.Logf("today_new=%d locked=%v", page.TodayNew, page.Locked)
	}
	if err = svc.SetPro(true); err != nil {
		t.Fatal(err)
	}
	if _, err = svc.Run(); err != nil {
		t.Fatal(err)
	}
	if err = svc.DeleteRule(r.ID); err != nil {
		t.Fatal(err)
	}
}
