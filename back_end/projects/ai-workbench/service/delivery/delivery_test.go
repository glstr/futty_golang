package delivery

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/glstr/futty_golang/back_end/infra/utils"
)

func TestListContainsRD002AICoding(t *testing.T) {
	resp, err := GetService().List()
	if err != nil {
		t.Fatal(err)
	}
	if len(resp.Workflow) != 7 {
		t.Fatalf("want 7 stages, got %v", resp.Workflow)
	}
	found := false
	for _, item := range resp.List {
		if item.ID == "RD002-ai-coding-workbench" {
			found = true
			if item.CurrentStage == "" {
				t.Fatalf("RD002 current_stage empty")
			}
			break
		}
	}
	if !found {
		root, _ := utils.FindProjectRoot()
		if _, err := os.Stat(filepath.Join(root, "doc", "rd", "ai-workbench", "RD002-ai-coding-workbench")); err != nil {
			t.Skip("RD002 not present")
		}
		t.Fatalf("RD002 missing from list, got %d items", len(resp.List))
	}
}

func TestDetailRD002AICoding(t *testing.T) {
	resp, err := GetService().Detail("RD002-ai-coding-workbench", false)
	if err != nil {
		root, _ := utils.FindProjectRoot()
		if _, serr := os.Stat(filepath.Join(root, "doc", "rd", "ai-workbench", "RD002-ai-coding-workbench")); serr != nil {
			t.Skip("RD002 not present")
		}
		t.Fatal(err)
	}
	if resp.SourceDir != "doc/rd/ai-workbench/RD002-ai-coding-workbench" {
		t.Fatalf("source_dir=%s", resp.SourceDir)
	}
	if len(resp.Stages) != 7 {
		t.Fatalf("want 7 stages, got %d", len(resp.Stages))
	}
	if !resp.Documents.Requirement || !resp.Documents.TechDesign || !resp.Documents.Progress {
		t.Fatalf("documents incomplete: %+v", resp.Documents)
	}
}

func TestStats(t *testing.T) {
	resp, err := GetService().Stats()
	if err != nil {
		t.Fatal(err)
	}
	if resp.Total < 1 {
		t.Fatalf("total=%d", resp.Total)
	}
	if len(resp.StuckByStage) != 7 {
		t.Fatalf("stuck keys=%v", resp.StuckByStage)
	}
}
