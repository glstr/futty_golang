package secondbrain

import "testing"

func TestCRUDShareSearch(t *testing.T) {
	dir := t.TempDir()
	svc := New(dir)
	n, err := svc.Create(UpsertInput{Title: "Go notes", Body: "FileStore pattern", Tags: []string{"go", "json"}})
	if err != nil {
		t.Fatal(err)
	}
	page, err := svc.List("filestore", "")
	if err != nil || len(page.Items) != 1 {
		t.Fatalf("search: %v %+v", err, page)
	}
	page, err = svc.List("", "go")
	if err != nil || len(page.Items) != 1 {
		t.Fatalf("tag: %v %+v", err, page)
	}
	sh, err := svc.Share(n.ID)
	if err != nil || sh.ShareToken == "" {
		t.Fatalf("share: %v %+v", err, sh)
	}
	got, err := svc.GetByShare(sh.ShareToken)
	if err != nil || got.ID != n.ID {
		t.Fatalf("getshare: %v %+v", err, got)
	}
	if _, err = svc.Patch(n.ID, UpsertInput{Title: "Go notes 2", Body: "x", Tags: []string{"go"}}); err != nil {
		t.Fatal(err)
	}
	if err = svc.Delete(n.ID); err != nil {
		t.Fatal(err)
	}
}
