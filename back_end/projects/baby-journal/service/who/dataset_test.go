package who

import "testing"

func TestHashAndExactPercentiles(t *testing.T) {
	if err := Load(); err != nil {
		t.Fatal(err)
	}
	// 12 组：男女 × 0/12 月 × P3/P50/P97，对齐 WHO 简化现场表（小数点后一位）。
	cases := []struct {
		gender int
		month  float64
		field  string
		want   float64
	}{
		{1, 0, "p3", 46.3},
		{1, 0, "p50", 49.9},
		{1, 0, "p97", 53.4},
		{1, 12, "p3", 71.3},
		{1, 12, "p50", 75.7},
		{1, 12, "p97", 80.2},
		{2, 0, "p3", 45.6},
		{2, 0, "p50", 49.1},
		{2, 0, "p97", 52.7},
		{2, 12, "p3", 69.2},
		{2, 12, "p50", 74.0},
		{2, 12, "p97", 78.9},
	}
	for _, c := range cases {
		pt, ok := At(c.gender, "height", c.month)
		if !ok {
			t.Fatalf("missing gender=%d month=%v", c.gender, c.month)
		}
		got := pt.P50
		switch c.field {
		case "p3":
			got = pt.P3
		case "p97":
			got = pt.P97
		}
		if got != c.want {
			t.Fatalf("gender=%d month=%v %s got %v want %v", c.gender, c.month, c.field, got, c.want)
		}
	}
}

func TestMonth24MatchesWHO(t *testing.T) {
	boys, ok := At(1, "height", 24)
	if !ok || boys.P3 != 82.1 || boys.P50 != 87.8 || boys.P97 != 93.6 {
		t.Fatalf("boys 24m %+v", boys)
	}
	girls, ok := At(2, "height", 24)
	if !ok || girls.P3 != 80.3 || girls.P50 != 86.4 || girls.P97 != 92.5 {
		t.Fatalf("girls 24m %+v", girls)
	}
}
