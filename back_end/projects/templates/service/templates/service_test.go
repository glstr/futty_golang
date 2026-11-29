package templates

import (
	"os"
	"path/filepath"
	"testing"
)

func TestListUnlockDownload(t *testing.T) {
	dir := t.TempDir()
	tplDir := filepath.Join(dir, "templates")
	_ = os.MkdirAll(tplDir, 0o755)
	_ = os.WriteFile(filepath.Join(tplDir, "meeting-notes.md"), []byte("# meeting"), 0o644)
	_ = os.WriteFile(filepath.Join(tplDir, "prd-outline.md"), []byte("# prd"), 0o644)
	_ = os.WriteFile(filepath.Join(tplDir, "weekly-report.md"), []byte("# weekly"), 0o644)
	svc := New(dir)
	page, err := svc.List()
	if err != nil || len(page.Items) < 3 {
		t.Fatalf("list: %v %+v", err, page)
	}
	_, _, err = svc.Download("weekly-report")
	if err == nil {
		t.Fatal("expected lock")
	}
	if err = svc.Unlock("weekly-report", false); err != nil {
		t.Fatal(err)
	}
	name, body, err := svc.Download("weekly-report")
	if err != nil || name == "" || body == "" {
		t.Fatalf("download: %v %s %s", err, name, body)
	}
}
