package airesume

import "testing"

func TestRewriteCreditsAndPro(t *testing.T) {
	dir := t.TempDir()
	svc := New(dir)
	ws, err := svc.Workspace()
	if err != nil {
		t.Fatal(err)
	}
	if ws.Credits != 5 {
		t.Fatalf("credits=%d", ws.Credits)
	}
	for i := 0; i < 5; i++ {
		_, err := svc.Rewrite(RewriteInput{Name: "A", TargetRole: "BE", Experience: "did x", Skills: "Go"})
		if err != nil {
			t.Fatalf("rewrite %d: %v", i, err)
		}
	}
	_, err = svc.Rewrite(RewriteInput{Name: "A", TargetRole: "BE"})
	if err == nil {
		t.Fatal("expected no credits")
	}
	if err = svc.BuyCredits(2); err != nil {
		t.Fatal(err)
	}
	if _, err = svc.Rewrite(RewriteInput{Name: "A", TargetRole: "BE"}); err != nil {
		t.Fatal(err)
	}
	if err = svc.SetPro(true); err != nil {
		t.Fatal(err)
	}
	r, err := svc.Rewrite(RewriteInput{Name: "B", TargetRole: "FE", Skills: "React,TS"})
	if err != nil {
		t.Fatal(err)
	}
	if r.Mode != "mock" {
		t.Fatalf("mode=%s", r.Mode)
	}
	ws, _ = svc.Workspace()
	if len(ws.History) < 7 {
		t.Fatalf("history=%d", len(ws.History))
	}
}
