package newsletter

import (
	"strings"
	"testing"
)

func TestSavePublishSubscribeRSS(t *testing.T) {
	dir := t.TempDir()
	svc := New(dir)
	a, err := svc.Save(SaveInput{Title: "Hello", Body: "full body content here", Topic: "tech", Paid: true, Excerpt: "teaser"})
	if err != nil {
		t.Fatal(err)
	}
	if a.Status != "draft" {
		t.Fatalf("status=%s", a.Status)
	}
	a, err = svc.Publish(a.ID)
	if err != nil || a.Status != "published" {
		t.Fatalf("publish: %v %+v", err, a)
	}
	pub, err := svc.Detail(a.ID, false)
	if err != nil {
		t.Fatal(err)
	}
	if !pub.Paywalled || pub.Body != "teaser" {
		t.Fatalf("paywall: %+v", pub)
	}
	if err = svc.Subscribe("a@b.com"); err != nil {
		t.Fatal(err)
	}
	rss, err := svc.RSS()
	if err != nil || !strings.Contains(rss, "Hello") {
		t.Fatalf("rss: %v %s", err, rss)
	}
}
