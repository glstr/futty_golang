package devtool

import "testing"

func TestConvertQuota(t *testing.T) {
	dir := t.TempDir()
	svc := New(dir)
	u, err := svc.EnsureKey()
	if err != nil || u.APIKey == "" {
		t.Fatalf("key: %v %+v", err, u)
	}
	r, err := svc.Convert("# Hello\n\n**world**", "")
	if err != nil {
		t.Fatal(err)
	}
	if r.HTML == "" || !contains(r.HTML, "<h1>") {
		t.Fatalf("html=%q", r.HTML)
	}
	if r.Usage.UsageCount != 1 {
		t.Fatalf("count=%d", r.Usage.UsageCount)
	}
	_, err = svc.Convert("x", "wrong")
	if err == nil {
		t.Fatal("expected bad key")
	}
}

func contains(s, sub string) bool {
	return len(s) >= len(sub) && (s == sub || len(sub) == 0 ||
		(func() bool {
			for i := 0; i+len(sub) <= len(s); i++ {
				if s[i:i+len(sub)] == sub {
					return true
				}
			}
			return false
		})())
}
