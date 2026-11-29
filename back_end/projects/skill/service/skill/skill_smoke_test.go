package skill

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSkillListAndValidateSmoke(t *testing.T) {
	root, err := GetSkillService().projectRoot()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, "doc", ".agent", "skills", "local-deployer")); err != nil {
		t.Skip("local-deployer missing")
	}
	list, err := GetSkillService().List("")
	if err != nil {
		t.Fatal(err)
	}
	if len(list.Skills) < 1 {
		t.Fatal("expected skills")
	}
	res, err := GetSkillService().Validate(&SkillValidateReq{Name: "local-deployer"})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Results) != 1 {
		t.Fatalf("results=%d", len(res.Results))
	}
	if res.Results[0].L0Total < 1 {
		t.Fatalf("empty l0: %+v", res.Results[0])
	}
	t.Logf("grade=%s l0=%d/%d hints=%d", res.Results[0].Grade, res.Results[0].L0Pass, res.Results[0].L0Total, len(res.Results[0].Hints))
}

func TestSkillCreateDeleteRoundtrip(t *testing.T) {
	name := "zz-panel-smoke-skill"
	s := GetSkillService()
	root, _ := s.projectRoot()
	dir := filepath.Join(root, "doc", ".agent", "skills", name)
	_ = os.RemoveAll(dir)
	// scrub index residue if any
	_, _ = s.Delete(&SkillDeleteReq{Name: name, Confirm: true})

	_, err := s.Create(&SkillCreateReq{
		Name:        name,
		Title:       "面板冒烟",
		Description: "面板冒烟测试用 Skill。Invoke when user asks for panel smoke test only.",
	})
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		_, _ = s.Delete(&SkillDeleteReq{Name: name, Confirm: true})
	}()
	if _, err := os.Stat(filepath.Join(dir, "SKILL.md")); err != nil {
		t.Fatal(err)
	}
	d, err := s.Detail(name)
	if err != nil || d.Content == "" {
		t.Fatalf("detail err=%v", err)
	}
	_, err = s.Delete(&SkillDeleteReq{Name: name, Confirm: true})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Fatalf("dir should be gone: %v", err)
	}
}
