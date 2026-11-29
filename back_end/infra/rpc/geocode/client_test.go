package geocode

import "testing"

func TestNeedsReverse(t *testing.T) {
	if !NeedsReverse("") {
		t.Fatal("empty should need reverse")
	}
	if !NeedsReverse(" 39.9, 116.4 ") {
		t.Fatal("coord fallback should need reverse")
	}
	if NeedsReverse("朝阳公园") {
		t.Fatal("named place should not need reverse")
	}
}

func TestValidLatLng(t *testing.T) {
	if ValidLatLng(0, 0) {
		t.Fatal("0,0 invalid")
	}
	if !ValidLatLng(39.9, 116.4) {
		t.Fatal("beijing should be valid")
	}
	if ValidLatLng(100, 0) {
		t.Fatal("lat out of range")
	}
}

func TestPickPlace(t *testing.T) {
	r := &nominatimResp{DisplayName: "fallback"}
	r.Address.City = "北京市"
	r.Address.Suburb = "朝阳区"
	r.Name = "朝阳公园"
	got := pickPlace(r)
	if got == "" || got == "fallback" {
		t.Fatalf("unexpected place %q", got)
	}
}
