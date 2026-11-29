package clipper

import "testing"

func TestCreateListGate(t *testing.T) {
	dir := t.TempDir()
	svc := New(dir)
	for i := 0; i < FreeLimit; i++ {
		_, err := svc.Create(CreateInput{Title: "t", URL: "https://example.com", Content: "c"})
		if err != nil {
			t.Fatalf("create %d: %v", i, err)
		}
	}
	_, err := svc.Create(CreateInput{Title: "overflow"})
	if err == nil {
		t.Fatal("expected free limit error")
	}
	page, err := svc.List()
	if err != nil {
		t.Fatal(err)
	}
	if page.Count != FreeLimit {
		t.Fatalf("count=%d", page.Count)
	}
	if err = svc.SetPro(true); err != nil {
		t.Fatal(err)
	}
	if _, err = svc.Create(CreateInput{Title: "pro"}); err != nil {
		t.Fatal(err)
	}
	if err = svc.Delete(1); err != nil {
		t.Fatal(err)
	}
}
