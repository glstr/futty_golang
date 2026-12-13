package service

import (
	"path/filepath"
	"testing"
	"time"
)

func TestSeedFeedsDifferAndColdStart(t *testing.T) {
	svc := New(filepath.Join(t.TempDir(), "store.json"))
	svc.now = func() time.Time { return time.Date(2026, 10, 18, 12, 0, 0, 0, shanghai) }
	if err := svc.Seed(); err != nil {
		t.Fatal(err)
	}
	if err := svc.Seed(); err != nil {
		t.Fatal(err)
	}
	items, err := svc.Items()
	if err != nil {
		t.Fatal(err)
	}
	if len(items) < 30 {
		t.Fatalf("items=%d", len(items))
	}
	counts := map[string]int{}
	titles := map[string]int{}
	for _, it := range items {
		counts[it.Category]++
		titles[it.Title]++
		if titles[it.Title] > 1 {
			t.Fatalf("dup title %s", it.Title)
		}
	}
	for _, cat := range []string{"科幻", "美食", "旅行", "音乐"} {
		if counts[cat] < 5 {
			t.Fatalf("cat %s = %d", cat, counts[cat])
		}
	}
	a, err := svc.Feed(FeedReq{UserID: "u_xiaoman", Scene: SceneHome})
	if err != nil {
		t.Fatal(err)
	}
	b, err := svc.Feed(FeedReq{UserID: "u_xiaohe", Scene: SceneHome})
	if err != nil {
		t.Fatal(err)
	}
	if sameTitles(topTitles(a.Cards, 10), topTitles(b.Cards, 10)) {
		t.Fatalf("feeds equal %v", topTitles(a.Cards, 10))
	}
	if !traceHas(a.Trace, ChCF) || !traceHas(a.Trace, ChContent) || !traceHas(a.Trace, ChHot) || !traceHas(a.Trace, ChLatest) {
		h, l, c, f := channelHits(a.Trace)
		t.Fatalf("xiaoman channels hot=%d latest=%d content=%d cf=%d", h, l, c, f)
	}
	n, err := svc.Feed(FeedReq{UserID: "u_newbie", Scene: SceneHome})
	if err != nil {
		t.Fatal(err)
	}
	if traceHas(n.Trace, ChContent) || traceHas(n.Trace, ChCF) {
		t.Fatal("newbie should not have content or cf")
	}
	explore := 0
	for i, c := range n.Cards {
		if c.Reason == "新品探索" {
			explore++
			if i != 2 && i != 6 {
				t.Fatalf("explore at %d", i)
			}
		}
	}
	if explore != 2 {
		t.Fatalf("explore=%d", explore)
	}
	if !monotonic(a.Trace) {
		t.Fatal("trace not sorted")
	}
}

func TestDislikeOfflineFatigueWeightsReplay(t *testing.T) {
	svc := New(filepath.Join(t.TempDir(), "store.json"))
	now := time.Date(2026, 10, 18, 12, 0, 0, 0, shanghai)
	svc.now = func() time.Time { return now }
	feed, err := svc.Feed(FeedReq{UserID: "u_newbie", Scene: SceneHome})
	if err != nil {
		t.Fatal(err)
	}
	if len(feed.Cards) == 0 {
		t.Fatal("empty")
	}
	victim := feed.Cards[0]
	if err := svc.Record(EventIn{UserID: "u_newbie", ItemID: victim.Item.ID, Type: EvDislike, Scene: SceneHome}); err != nil {
		t.Fatal(err)
	}
	again, err := svc.Feed(FeedReq{UserID: "u_newbie", Scene: SceneHome})
	if err != nil {
		t.Fatal(err)
	}
	if containsID(again.Cards, victim.Item.ID) {
		t.Fatal("disliked still shown")
	}
	prof, err := svc.Profile("u_newbie")
	if err != nil {
		t.Fatal(err)
	}
	if prof.Empty {
		t.Fatal("profile should record negative")
	}

	online := firstOnline(t, svc, "it_sf_5")
	if err := svc.SetStatus(online, false); err != nil {
		t.Fatal(err)
	}
	off, err := svc.Feed(FeedReq{UserID: "u_xiaohe", Scene: SceneHome})
	if err != nil {
		t.Fatal(err)
	}
	if containsID(off.Cards, online) || containsTrace(off.Trace, online) {
		t.Fatal("offline still recommended")
	}

	for i := 0; i < 3; i++ {
		if err := svc.Record(EventIn{UserID: "u_xiaohe", ItemID: "it_trip_1", Type: EvExpose, Scene: SceneHome}); err != nil {
			t.Fatal(err)
		}
	}
	fat, err := svc.Feed(FeedReq{UserID: "u_xiaohe", Scene: SceneHome})
	if err != nil {
		t.Fatal(err)
	}
	if containsID(fat.Cards, "it_trip_1") || containsTrace(fat.Trace, "it_trip_1") {
		t.Fatal("fatigued item still in")
	}

	if err := svc.SetWeights(Weights{Hot: 1}); err != nil {
		t.Fatal(err)
	}
	hot, err := svc.Feed(FeedReq{UserID: "u_xiaoman", Scene: SceneHome})
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range hot.Cards {
		if c.Main == ChExplore || c.Main == ChPin {
			continue
		}
		if c.Main != ChHot || c.Reason != "热门" {
			t.Fatalf("main=%s reason=%s", c.Main, c.Reason)
		}
	}

	sim, err := svc.Feed(FeedReq{UserID: "u_xiaoman", Scene: SceneSimilar, AnchorID: "it_sf_5"})
	if err != nil {
		t.Fatal(err)
	}
	if containsID(sim.Cards, "it_sf_5") {
		t.Fatal("similar contains self")
	}
	for _, c := range sim.Cards {
		if c.Reason != "和当前内容相似" && !hasPrefix(c.Reason, "看过《") {
			t.Fatalf("similar reason %s", c.Reason)
		}
	}

	before, err := svc.Activity("u_xiaoman")
	if err != nil {
		t.Fatal(err)
	}
	rep, err := svc.Replay("u_xiaoman")
	if err != nil {
		t.Fatal(err)
	}
	if rep.HeldTitle == "" || len(rep.Titles) == 0 {
		t.Fatalf("replay %+v", rep)
	}
	after, err := svc.Activity("u_xiaoman")
	if err != nil {
		t.Fatal(err)
	}
	if len(before) != len(after) {
		t.Fatal("replay changed events")
	}
	if _, err := svc.Replay("u_newbie"); err == nil {
		t.Fatal("newbie replay should fail")
	}

	cat, err := svc.Feed(FeedReq{UserID: "u_xiaohe", Scene: SceneCategory, Category: "美食"})
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range cat.Cards {
		if c.Item.Category != "美食" {
			t.Fatalf("category leak %s", c.Item.Category)
		}
	}

	if err := svc.SetPin("it_music_1", 1); err != nil {
		t.Fatal(err)
	}
	pinned, err := svc.Feed(FeedReq{UserID: "u_newbie", Scene: SceneHome})
	if err != nil {
		t.Fatal(err)
	}
	if len(pinned.Cards) == 0 || pinned.Cards[0].Item.ID != "it_music_1" || pinned.Cards[0].Reason != "编辑推荐" {
		t.Fatalf("pin %+v", pinned.Cards[0])
	}
	if err := svc.SetBlack("it_music_1", true); err != nil {
		t.Fatal(err)
	}
	black, err := svc.Feed(FeedReq{UserID: "u_newbie", Scene: SceneHome})
	if err != nil {
		t.Fatal(err)
	}
	if containsID(black.Cards, "it_music_1") {
		t.Fatal("blacklist failed")
	}

	day := now.Format("2006-01-02")
	for i := 0; i < 10; i++ {
		if err := svc.Record(EventIn{UserID: "u_newbie", ItemID: "it_music_2", Type: EvExpose, Scene: SceneHome, Channel: ChHot}); err != nil {
			t.Fatal(err)
		}
	}
	for i := 0; i < 2; i++ {
		if err := svc.Record(EventIn{UserID: "u_newbie", ItemID: "it_music_2", Type: EvClick, Scene: SceneHome, Channel: ChHot}); err != nil {
			t.Fatal(err)
		}
	}
	met, err := svc.Metrics(day)
	if err != nil {
		t.Fatal(err)
	}
	if met.Expose < 10 || met.Click < 2 || met.CTR == nil || *met.CTR <= 0 {
		t.Fatalf("metrics %+v", met)
	}
	empty, err := svc.Metrics("2020-01-01")
	if err != nil {
		t.Fatal(err)
	}
	if empty.CTR != nil {
		t.Fatal("empty day should have nil ctr")
	}
}

func topTitles(cards []Row, n int) []string {
	if len(cards) < n {
		n = len(cards)
	}
	out := make([]string, n)
	for i := 0; i < n; i++ {
		out[i] = cards[i].Item.Title
	}
	return out
}

func sameTitles(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func traceHas(rows []Row, ch string) bool {
	for _, row := range rows {
		switch ch {
		case ChHot:
			if row.Scores.HotHit {
				return true
			}
		case ChLatest:
			if row.Scores.LatestHit {
				return true
			}
		case ChContent:
			if row.Scores.ContentHit {
				return true
			}
		case ChCF:
			if row.Scores.CFHit {
				return true
			}
		}
	}
	return false
}

func channelHits(rows []Row) (hot, latest, content, cf int) {
	for _, row := range rows {
		if row.Scores.HotHit {
			hot++
		}
		if row.Scores.LatestHit {
			latest++
		}
		if row.Scores.ContentHit {
			content++
		}
		if row.Scores.CFHit {
			cf++
		}
	}
	return
}

func monotonic(rows []Row) bool {
	for i := 1; i < len(rows); i++ {
		if rows[i].Final > rows[i-1].Final {
			return false
		}
	}
	return true
}

func containsID(rows []Row, id string) bool {
	for _, row := range rows {
		if row.Item.ID == id {
			return true
		}
	}
	return false
}

func containsTrace(rows []Row, id string) bool { return containsID(rows, id) }

func firstOnline(t *testing.T, svc *RecommendService, id string) string {
	t.Helper()
	items, err := svc.Items()
	if err != nil {
		t.Fatal(err)
	}
	for _, it := range items {
		if it.ID == id && it.Online {
			return it.ID
		}
	}
	t.Fatalf("missing %s", id)
	return ""
}

func hasPrefix(s, p string) bool {
	return len(s) >= len(p) && s[:len(p)] == p
}
