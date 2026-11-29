package storyjokes

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	rpc "github.com/glstr/futty_golang/back_end/infra/rpc/storyjokes"
	stored "github.com/glstr/futty_golang/back_end/projects/drama_maker/repo/storyjokes"
)

func TestRunSeedDedupAndStats(t *testing.T) {
	dir := t.TempDir()
	sjDir := filepath.Join(dir, "story_jokes")
	if err := os.MkdirAll(sjDir, 0o755); err != nil {
		t.Fatal(err)
	}
	channels := `{
  "channels": [
    {
      "category": "joke",
      "name": "seed-test",
      "url": "https://example.com",
      "fetch_kind": "seed",
      "seeds": [
        {"title": "J1", "url": "https://example.com/j1", "content": "a"},
        {"title": "J2", "url": "https://example.com/j2", "content": "bb"},
        {"title": "J3", "url": "https://example.com/j3", "content": "ccc"},
        {"title": "J4", "url": "https://example.com/j4", "content": "dddd"},
        {"title": "J5", "url": "https://example.com/j5", "content": "eeeee"},
        {"title": "J6", "url": "https://example.com/j6", "content": "ffffff"},
        {"title": "J7", "url": "https://example.com/j7", "content": "ggggggg"},
        {"title": "J8", "url": "https://example.com/j8", "content": "hhhhhhhh"},
        {"title": "J9", "url": "https://example.com/j9", "content": "iiiiiiiii"},
        {"title": "J10", "url": "https://example.com/j10", "content": "jjjjjjjjjj"},
        {"title": "J11", "url": "https://example.com/j11", "content": "kkkkkkkkkkk"}
      ]
    }
  ]
}`
	if err := os.WriteFile(filepath.Join(sjDir, "channels.json"), []byte(channels), 0o644); err != nil {
		t.Fatal(err)
	}
	svc := &Service{
		store:  stored.NewFileStore(filepath.Join(sjDir, "state.json")),
		client: rpc.NewClient(filepath.Join(sjDir, "channels.json")),
		busy:   map[string]bool{},
	}
	res, err := svc.Run(CatJoke, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if res.Added != 10 {
		t.Fatalf("want 10 added, got %+v", res)
	}
	page, err := svc.Page(CatJoke)
	if err != nil {
		t.Fatal(err)
	}
	if page.Stats.Count != 10 {
		t.Fatalf("want count 10, got %+v", page.Stats)
	}
	if page.Stats.Chars <= 0 {
		t.Fatalf("want chars > 0, got %+v", page.Stats)
	}
	res2, err := svc.Run(CatJoke, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if res2.Added != 1 {
		t.Fatalf("second run should add remaining 1 seed, got %+v", res2)
	}
	res3, err := svc.Run(CatJoke, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if res3.Added != 0 {
		t.Fatalf("third run should add 0, got %+v", res3)
	}
	if err = svc.SetSchedule(CatJoke, "24h", time.Now()); err != nil {
		t.Fatal(err)
	}
	page2, err := svc.Page(CatJoke)
	if err != nil {
		t.Fatal(err)
	}
	if page2.Schedule.Mode != "24h" {
		t.Fatalf("want mode 24h, got %s", page2.Schedule.Mode)
	}
}
