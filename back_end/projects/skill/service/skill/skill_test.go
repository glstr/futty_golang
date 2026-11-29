package skill

import (
	"testing"
)

func TestValidateSkillName(t *testing.T) {
	s := GetSkillService()
	cases := []struct {
		name    string
		wantErr bool
	}{
		{"local-deployer", false},
		{"a", false},
		{"My_Skill", true},
		{"-bad", true},
		{"bad-", true},
		{"bad--name", true},
		{"", true},
		{"all", true},
		{"../etc", true},
	}
	for _, c := range cases {
		err := s.validateName(c.name)
		if (err != nil) != c.wantErr {
			t.Fatalf("name=%q err=%v wantErr=%v", c.name, err, c.wantErr)
		}
	}
}

func TestComputeGrade(t *testing.T) {
	if g := computeGrade(12, 12, 8, 8); g != "A+" {
		t.Fatalf("got %s", g)
	}
	if g := computeGrade(12, 12, 6, 8); g != "A" {
		t.Fatalf("got %s", g)
	}
	if g := computeGrade(12, 12, 5, 8); g != "A-" {
		t.Fatalf("got %s", g)
	}
	if g := computeGrade(12, 12, 3, 8); g != "B" {
		t.Fatalf("got %s", g)
	}
	if g := computeGrade(10, 12, 8, 8); g != "C" {
		t.Fatalf("got %s", g)
	}
	if g := computeGrade(8, 12, 8, 8); g != "D" {
		t.Fatalf("got %s", g)
	}
}

func TestHasWhen(t *testing.T) {
	if !hasWhen("导出报表。Invoke when user asks to export.") {
		t.Fatal("expected when")
	}
	if hasWhen("只写了能力没有触发条件") {
		t.Fatal("expected no when")
	}
}

func TestParseFrontmatter(t *testing.T) {
	raw := "---\nname: \"foo\"\ndescription: \"bar Invoke when x\"\n---\n\n# 标题\n"
	n, d, title := parseFrontmatter(raw)
	if n != "foo" || d == "" || title != "标题" {
		t.Fatalf("n=%q d=%q title=%q", n, d, title)
	}
}

func TestRewriteFrontmatterDescription(t *testing.T) {
	raw := "---\nname: \"foo\"\ndescription: \"old\"\n---\n\n# 标题\n"
	out, err := rewriteFrontmatterDescription(raw, "new Invoke when x")
	if err != nil {
		t.Fatal(err)
	}
	_, d, _ := parseFrontmatter(out)
	if d != "new Invoke when x" {
		t.Fatalf("desc=%q", d)
	}
}

func TestBuildEvalViewRates(t *testing.T) {
	yes, no := true, false
	es := &SkillEvalSet{
		TP: []SkillEvalCase{
			{Query: "tp1", ActualHit: &yes},
			{Query: "tp2", ActualHit: &no},
			{Query: "tp3"}, {Query: "tp4"}, {Query: "tp5"},
			{Query: "tp6"}, {Query: "tp7"}, {Query: "tp8"},
			{Query: "tp9"}, {Query: "tp10"},
		},
		TN: []SkillEvalCase{
			{Query: "tn1", ActualHit: &no},
			{Query: "tn2", ActualHit: &yes},
			{Query: "tn3"}, {Query: "tn4"}, {Query: "tn5"},
			{Query: "tn6"}, {Query: "tn7"}, {Query: "tn8"},
			{Query: "tn9"}, {Query: "tn10"},
		},
	}
	v := buildEvalView("demo", es)
	if !v.Ready {
		t.Fatal("ready")
	}
	if v.TPHitRate != 0.5 || v.TNOkRate != 0.5 {
		t.Fatalf("tp=%v tn=%v", v.TPHitRate, v.TNOkRate)
	}
	if v.PublishReady {
		t.Fatal("not enough marked for publish")
	}
}
