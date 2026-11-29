package techinfo

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	rpc "github.com/glstr/futty_golang/back_end/infra/rpc/techinfo"
	stored "github.com/glstr/futty_golang/back_end/projects/frontier-intel/repo/techinfo"
)

func TestRunSeedAndSummary(t *testing.T) {
	dir := t.TempDir()
	techDir := filepath.Join(dir, "tech_info")
	if err := os.MkdirAll(techDir, 0o755); err != nil {
		t.Fatal(err)
	}
	channels := `{
  "channels": [
    {
      "category": "storage",
      "side": "industry",
      "name": "seed-test",
      "url": "https://example.com",
      "fetch_kind": "seed",
      "seeds": [
        {"title": "S1", "url": "https://example.com/s1"},
        {"title": "S2", "url": "https://example.com/s2"},
        {"title": "S3", "url": "https://example.com/s3"},
        {"title": "S4", "url": "https://example.com/s4"},
        {"title": "S5", "url": "https://example.com/s5"},
        {"title": "S6", "url": "https://example.com/s6"}
      ]
    }
  ]
}`
	if err := os.WriteFile(filepath.Join(techDir, "channels.json"), []byte(channels), 0o644); err != nil {
		t.Fatal(err)
	}
	svc := &Service{
		store:  stored.NewFileStore(filepath.Join(techDir, "state.json")),
		client: rpc.NewClient(filepath.Join(techDir, "channels.json")),
		busy:   map[string]bool{},
	}
	res, err := svc.Run(CatStorage, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if res.Added != 5 {
		t.Fatalf("want 5 added, got %+v", res)
	}
	page, err := svc.Page(CatStorage)
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Items) != 5 {
		t.Fatalf("want 5 items, got %d", len(page.Items))
	}
	res2, err := svc.Run(CatStorage, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if res2.Added != 1 {
		t.Fatalf("second run should add remaining 1 seed, got %+v", res2)
	}
	res3, err := svc.Run(CatStorage, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if res3.Added != 0 {
		t.Fatalf("third run should add 0, got %+v", res3)
	}
	pending, err := svc.PendingSummary(10)
	if err != nil || len(pending) != 6 {
		t.Fatalf("pending=%d err=%v", len(pending), err)
	}
	id := pending[0].ID
	if err = svc.SetSummary(id, SummaryInput{
		Application: "对象存储",
		Principle:   "按对象键读写",
		Metrics:     "延迟与可用性",
		Limits:      "强一致代价",
	}); err != nil {
		t.Fatal(err)
	}
	page, err = svc.Page(CatStorage)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, it := range page.Items {
		if it.ID == id {
			found = true
			if it.SummaryStatus != stored.StatusDone || it.Application == "" {
				t.Fatalf("summary not applied: %+v", it)
			}
		}
	}
	if !found {
		t.Fatal("item missing")
	}
	if err = svc.SetSchedule(CatStorage, "7d", time.Now()); err != nil {
		t.Fatal(err)
	}
	page, err = svc.Page(CatStorage)
	if err != nil {
		t.Fatal(err)
	}
	if page.Schedule.Mode != "7d" {
		t.Fatalf("schedule=%+v", page.Schedule)
	}
}
