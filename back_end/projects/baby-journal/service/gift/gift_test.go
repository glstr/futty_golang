package gift

import (
	"image"
	"image/color"
	"testing"
	"time"
)

func TestSolarToLunarNewYear2025(t *testing.T) {
	y, m, d, leap := SolarToLunar(2025, time.January, 29)
	if y != 2025 || m != 1 || d != 1 || leap {
		t.Fatalf("2025-01-29 lunar = %d-%d-%d leap=%v", y, m, d, leap)
	}
}

func TestCountdown100Days(t *testing.T) {
	birth := time.Date(2025, 11, 19, 0, 0, 0, 0, time.Local)
	now := birth
	dates := countdownDates(birth, now)
	got := dates["d100"].Format("2006-01-02")
	want := birth.AddDate(0, 0, 100).Format("2006-01-02")
	if got != want {
		t.Fatalf("d100 %s want %s", got, want)
	}
	if daysLeft(birth, dates["d100"]) != 100 {
		t.Fatalf("days left %d", daysLeft(birth, dates["d100"]))
	}
}

func TestAHashSameColor(t *testing.T) {
	a := image.NewRGBA(image.Rect(0, 0, 16, 16))
	b := image.NewRGBA(image.Rect(0, 0, 32, 32))
	for y := 0; y < 16; y++ {
		for x := 0; x < 16; x++ {
			a.Set(x, y, color.RGBA{R: 200, G: 80, B: 40, A: 255})
		}
	}
	for y := 0; y < 32; y++ {
		for x := 0; x < 32; x++ {
			b.Set(x, y, color.RGBA{R: 200, G: 80, B: 40, A: 255})
		}
	}
	if hamming64(aHash(a), aHash(b)) != 0 {
		t.Fatal("solid colors should match")
	}
}

func TestKindergartenAfterAugust(t *testing.T) {
	birth := time.Date(2025, 11, 19, 0, 0, 0, 0, time.Local)
	got := kindergartenDate(birth).Format("2006-01-02")
	if got != "2029-09-01" {
		t.Fatalf("got %s", got)
	}
}
