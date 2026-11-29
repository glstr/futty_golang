package identity

import (
	"testing"
)

func TestCalcZodiac_SpringFestivalBoundary(t *testing.T) {
	cases := []struct {
		name     string
		birth    string
		expected string
	}{
		{
			name:     "AC-MVP-01: 2026-02-17 腊月廿九（未过2026春节）= 马",
			birth:    "2026-02-17",
			expected: "马",
		},
		{
			name:     "2026-02-18 已过2026春节 = 马",
			birth:    "2026-02-18",
			expected: "马",
		},
		{
			name:     "2025-01-28 2025春节前 = 龙",
			birth:    "2025-01-28",
			expected: "龙",
		},
		{
			name:     "2025-01-29 2025春节当天 = 蛇",
			birth:    "2025-01-29",
			expected: "蛇",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := calcZodiac(c.birth)
			if err != nil {
				t.Fatalf("calcZodiac(%s) unexpected err: %v", c.birth, err)
			}
			if got != c.expected {
				t.Errorf("calcZodiac(%s) = %q, want %q", c.birth, got, c.expected)
			}
		})
	}
}

func TestCalcConstellation_Boundary(t *testing.T) {
	cases := []struct {
		name     string
		birth    string
		expected string
	}{
		{
			name:     "AC: 6月21日 = 双子座",
			birth:    "2026-06-21",
			expected: "双子座",
		},
		{
			name:     "AC: 6月22日 = 巨蟹座",
			birth:    "2026-06-22",
			expected: "巨蟹座",
		},
		{
			name:     "摩羯座年初 1月1日 = 摩羯座",
			birth:    "2026-01-01",
			expected: "摩羯座",
		},
		{
			name:     "水瓶座第一天 1月20日 = 水瓶座",
			birth:    "2026-01-20",
			expected: "水瓶座",
		},
		{
			name:     "摩羯座年末 12月22日 = 摩羯座",
			birth:    "2026-12-22",
			expected: "摩羯座",
		},
		{
			name:     "射手座最后一天 12月21日 = 射手座",
			birth:    "2026-12-21",
			expected: "射手座",
		},
		{
			name:     "狮子座第一天 7月23日 = 狮子座",
			birth:    "2026-07-23",
			expected: "狮子座",
		},
		{
			name:     "巨蟹座最后一天 7月22日 = 巨蟹座",
			birth:    "2026-07-22",
			expected: "巨蟹座",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := calcConstellation(c.birth)
			if err != nil {
				t.Fatalf("calcConstellation(%s) unexpected err: %v", c.birth, err)
			}
			if got != c.expected {
				t.Errorf("calcConstellation(%s) = %q, want %q", c.birth, got, c.expected)
			}
		})
	}
}

func TestCalcZodiac_InvalidDate(t *testing.T) {
	_, err := calcZodiac("not-a-date")
	if err == nil {
		t.Error("calcZodiac invalid date expected err, got nil")
	}
}

func TestCalcConstellation_InvalidDate(t *testing.T) {
	_, err := calcConstellation("2026/06/21")
	if err == nil {
		t.Error("calcConstellation invalid format expected err, got nil")
	}
}

func TestIsDuplicateEntryErr(t *testing.T) {
	if isDuplicateEntryErr(nil) {
		t.Error("nil should not be duplicate")
	}
}
