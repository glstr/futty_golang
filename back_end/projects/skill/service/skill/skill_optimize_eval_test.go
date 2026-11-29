package skill

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glstr/futty_golang/back_end/infra/utils"
)

func TestApplyHintL07WritesFile(t *testing.T) {
	root, err := utils.FindProjectRoot()
	if err != nil {
		t.Fatal(err)
	}
	name := "apply-hint-test"
	dir := filepath.Join(root, "doc", ".agent", "skills", name)
	_ = os.RemoveAll(dir)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)
	raw := "---\nname: \"apply-hint-test\"\ndescription: \"short what only\"\n---\n\n# Test\n\nbody only\n"
	if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte(raw), 0o644); err != nil {
		t.Fatal(err)
	}
	resp, err := GetSkillService().ApplyHint(&SkillApplyHintReq{Name: name, CheckID: "L0-7"})
	if err != nil {
		t.Fatalf("apply: %v", err)
	}
	if !resp.Success || !strings.Contains(resp.Content, "Invoke when") {
		t.Fatalf("resp=%+v", resp)
	}
	b, err := os.ReadFile(filepath.Join(dir, "SKILL.md"))
	if err != nil {
		t.Fatal(err)
	}
	got := string(b)
	if !strings.Contains(got, "Invoke when") {
		t.Fatalf("file not updated:\n%s", got)
	}
	_, desc, _ := parseFrontmatter(got)
	if utf8Len := len([]rune(desc)); utf8Len < 30 {
		t.Fatalf("desc too short after apply: %q len=%d", desc, utf8Len)
	}
}

func TestApplyHintL12WhenAlreadyHasSection(t *testing.T) {
	root, err := utils.FindProjectRoot()
	if err != nil {
		t.Fatal(err)
	}
	name := "apply-hint-test2"
	dir := filepath.Join(root, "doc", ".agent", "skills", name)
	_ = os.RemoveAll(dir)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)
	raw := "---\nname: \"apply-hint-test2\"\ndescription: \"xxxxxxxxxxxxxxxxxxxxxxxxxxxxxx Invoke when user asks for x\"\n---\n\n# T\n\n## 2. 前置检查清单\n\n- [ ] a\n"
	if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte(raw), 0o644); err != nil {
		t.Fatal(err)
	}
	resp, err := GetSkillService().ApplyHint(&SkillApplyHintReq{Name: name, CheckID: "L1-2"})
	if err != nil {
		t.Fatalf("apply: %v", err)
	}
	if !resp.Success || !strings.Contains(resp.Message, "无需再改") {
		t.Fatalf("expected soft-skip success, got %+v", resp)
	}
}
