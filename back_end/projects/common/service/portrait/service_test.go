package portrait

import (
	"path/filepath"
	"testing"
	"time"
)

func newTest(t *testing.T) *Service {
	t.Helper()
	svc := New(filepath.Join(t.TempDir(), "store.json"))
	svc.now = func() time.Time {
		return time.Date(2026, 10, 18, 15, 0, 0, 0, shanghai)
	}
	return svc
}

func TestSeedTagsMatchPersonas(t *testing.T) {
	svc := newTest(t)
	want := map[string]Tags{
		"u_lin":  {LifeNew, PayFree, "甜宠", UnlockFree, SlotEvening},
		"u_zhou": {LifeActive, PayCoin, "逆袭", UnlockPay, SlotEvening},
		"u_su":   {LifeActive, PayVip, "古装", UnlockPay, SlotEvening},
		"u_ma":   {LifeActive, PayFree, "战神", UnlockAd, SlotEvening},
		"u_chen": {LifeLost, PayFree, "悬疑", UnlockFree, SlotEvening},
	}
	for id, exp := range want {
		d, err := svc.Detail(id)
		if err != nil {
			t.Fatal(id, err)
		}
		if d.Tags != exp {
			t.Fatalf("%s got %+v", id, d.Tags)
		}
		if len(d.Events) == 0 || d.User.Name == "" {
			t.Fatalf("%s detail incomplete", id)
		}
	}
}

func TestSearchLin(t *testing.T) {
	svc := newTest(t)
	list, err := svc.Users("林")
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 1 || list[0].Name != "林晓" {
		t.Fatalf("%+v", list)
	}
}

func TestSubscribeBeatsCoin(t *testing.T) {
	svc := newTest(t)
	d, err := svc.AddEvent("u_zhou", "subscribe", "")
	if err != nil {
		t.Fatal(err)
	}
	if d.Tags.PayStatus != PayVip || d.Tags.Interest != "逆袭" {
		t.Fatalf("%+v", d.Tags)
	}
}

func TestManualTag(t *testing.T) {
	svc := newTest(t)
	d, err := svc.SetTag("u_lin", "高潜", "add")
	if err != nil {
		t.Fatal(err)
	}
	if len(d.ManualTags) != 1 || d.ManualTags[0] != "高潜" || d.Tags.Lifecycle != LifeNew {
		t.Fatalf("%+v", d)
	}
	d, err = svc.SetTag("u_lin", "高潜", "remove")
	if err != nil {
		t.Fatal(err)
	}
	if len(d.ManualTags) != 0 {
		t.Fatalf("still %v", d.ManualTags)
	}
}

func TestLostSegment(t *testing.T) {
	svc := newTest(t)
	d, err := svc.Segment("s1")
	if err != nil {
		t.Fatal(err)
	}
	if d.Segment.Count != 1 || len(d.Members) != 1 || d.Members[0].Name != "陈蔓" {
		t.Fatalf("%+v", d.Members)
	}
}

func TestPlayRequiresGenre(t *testing.T) {
	svc := newTest(t)
	if _, err := svc.AddEvent("u_lin", "play", ""); err == nil {
		t.Fatal("expected error")
	}
}

func TestResetClearsManualTag(t *testing.T) {
	svc := newTest(t)
	if _, err := svc.SetTag("u_lin", "高潜", "add"); err != nil {
		t.Fatal(err)
	}
	if err := svc.Reset(); err != nil {
		t.Fatal(err)
	}
	d, err := svc.Detail("u_lin")
	if err != nil {
		t.Fatal(err)
	}
	if len(d.ManualTags) != 0 || d.Tags.Lifecycle != LifeNew {
		t.Fatalf("%+v", d)
	}
	seg, err := svc.Segment("s1")
	if err != nil {
		t.Fatal(err)
	}
	if seg.Segment.Name != "流失未付费" || seg.Segment.Count != 1 {
		t.Fatalf("%+v", seg.Segment)
	}
}

func TestDeleteSegment(t *testing.T) {
	svc := newTest(t)
	if err := svc.DeleteSegment("s1"); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Segment("s1"); err == nil {
		t.Fatal("expected missing")
	}
}
