package formula

import (
	"testing"
)

func edgeMap(g RelationGraph) map[string]string {
	m := map[string]string{}
	for _, e := range g.Edges {
		m[e.From] = e.Relation
	}
	return m
}

func TestParseFormula_BasicCases(t *testing.T) {
	r, err := ParseFormula("F = m * a", "")
	if err != nil {
		t.Fatalf("F=m*a: %v", err)
	}
	if r.OutputVar != "F" {
		t.Fatalf("output=%s", r.OutputVar)
	}
	em := edgeMap(r.Graph)
	if em["m"] != RelSame || em["a"] != RelSame {
		t.Fatalf("edges=%v", em)
	}

	r, err = ParseFormula("v = s / t", "")
	if err != nil {
		t.Fatalf("v=s/t: %v", err)
	}
	em = edgeMap(r.Graph)
	if em["s"] != RelSame || em["t"] != RelOpposite {
		t.Fatalf("edges=%v", em)
	}

	r, err = ParseFormula("y = a - b", "")
	if err != nil {
		t.Fatalf("y=a-b: %v", err)
	}
	em = edgeMap(r.Graph)
	if em["a"] != RelSame || em["b"] != RelOpposite {
		t.Fatalf("edges=%v", em)
	}

	r, err = ParseFormula("y = a + b", "")
	if err != nil {
		t.Fatalf("y=a+b: %v", err)
	}
	em = edgeMap(r.Graph)
	if em["a"] != RelSame || em["b"] != RelSame {
		t.Fatalf("edges=%v", em)
	}

	_, err = ParseFormula("F = m*", "")
	if err == nil {
		t.Fatal("expected error for incomplete expr")
	}

	r, err = ParseFormula("F＝m×a", "")
	if err != nil {
		t.Fatalf("fullwidth ops: %v", err)
	}
	em = edgeMap(r.Graph)
	if em["m"] != RelSame || em["a"] != RelSame {
		t.Fatalf("fullwidth ops edges=%v", em)
	}

	r, err = ParseFormula("v=s/t+v0", "")
	if err != nil {
		t.Fatalf("v=s/t+v0: %v", err)
	}
	em = edgeMap(r.Graph)
	if em["s"] != RelSame || em["t"] != RelOpposite || em["v0"] != RelSame {
		t.Fatalf("edges=%v", em)
	}
}

func TestNormalizeFullwidthOps(t *testing.T) {
	n, err := NormalizeExpression(" F ＝ m × a ")
	if err != nil {
		t.Fatal(err)
	}
	if n != "F=m*a" {
		t.Fatalf("got %q", n)
	}
}

func TestParseFormulaSet_AdMetrics(t *testing.T) {
	raw := "ARPU(t) = R(t) / N\nCPI = Spend / N\nROI_t = LTV_t / CPI"
	r, err := ParseFormula(raw, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Graph.Formulas) < 3 {
		t.Fatalf("formulas=%v", r.Graph.Formulas)
	}
	if r.Graph.Formulas[0] != "ARPU_t=R_t/N" {
		t.Fatalf("first=%q", r.Graph.Formulas[0])
	}
	found := false
	for _, e := range r.Graph.Edges {
		if e.From == "LTV_t" && e.To == "ROI_t" {
			found = true
		}
	}
	if !found {
		t.Fatalf("missing LTV_t→ROI_t edge: %+v", r.Graph.Edges)
	}
}
