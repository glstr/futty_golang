package contract

import (
	"path/filepath"
	"testing"
	"time"
)

func TestCreateListGate(t *testing.T) {
	dir := t.TempDir()
	svc := New(dir)
	due := time.Now().Add(10 * 24 * time.Hour).Format("2006-01-02")
	for i := 0; i < FreeLimit; i++ {
		_, err := svc.Create(UpsertInput{Title: "c" + string(rune('A'+i%26)), DueDate: due})
		if err != nil {
			t.Fatalf("create %d: %v", i, err)
		}
	}
	_, err := svc.Create(UpsertInput{Title: "overflow", DueDate: due})
	if err == nil {
		t.Fatal("expected free limit error")
	}
	page, err := svc.List(30)
	if err != nil {
		t.Fatal(err)
	}
	if page.Workspace.Count != FreeLimit {
		t.Fatalf("count=%d", page.Workspace.Count)
	}
	if len(page.Reminders) == 0 {
		t.Fatal("expected reminders")
	}
	csv, err := svc.ExportCSV()
	if err != nil || csv == "" {
		t.Fatalf("export: %v", err)
	}
	_ = filepath.Join(dir, "contract", "state.json")
}
