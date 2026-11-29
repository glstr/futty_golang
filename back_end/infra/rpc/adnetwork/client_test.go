package adnetwork

import "testing"

func TestSignPangle(t *testing.T) {
	params := map[string]string{
		"currency":  "usd",
		"date":      "2026-10-01",
		"role_id":   "2",
		"sign_type": "MD5",
		"time_zone": "8",
		"timestamp": "1",
		"user_id":   "3",
		"version":   "2.0",
	}
	got := SignPangle(params, "sec")
	const want = "6884ee70130b445cf417c3afb841f3a6"
	if got != want {
		t.Fatalf("sign %s want %s", got, want)
	}
}

func TestParseMeta(t *testing.T) {
	body := []byte(`{
	  "data": [{
	    "results": [
	      {"time":"2026-10-01T08:00:00+0000","metric":"fb_ad_network_revenue","breakdowns":[{"key":"country","value":"us"}],"value":"1.25"},
	      {"time":"2026-10-01T08:00:00+0000","metric":"fb_ad_network_imp","breakdowns":[{"key":"country","value":"US"}],"value":"1000"},
	      {"time":"2026-10-01T08:00:00+0000","metric":"fb_ad_network_click","breakdowns":[{"key":"country","value":"US"}],"value":"10"},
	      {"time":"2026-10-01T08:00:00+0000","metric":"fb_ad_network_request","breakdowns":[{"key":"country","value":"US"}],"value":"1200"}
	    ]
	  }]
	}`)
	rows, _, err := ParseMeta(body)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 {
		t.Fatalf("rows %d", len(rows))
	}
	r := rows[0]
	if r.StatDate != "2026-10-01" || r.Country != "US" || r.RevenueCents != 125 || r.Impressions != 1000 || r.Clicks != 10 || r.Requests != 1200 {
		t.Fatalf("%+v", r)
	}
}

func TestParsePangle(t *testing.T) {
	body := []byte(`{"code":"100","data":{"2026-10-01":[{"region":"us","ad_slot_id":9,"show":100,"click":2,"revenue":0.5,"currency":"usd"}]}}`)
	rows, err := ParsePangle(body, "2026-10-01")
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 || rows[0].RevenueCents != 50 || rows[0].Impressions != 100 || rows[0].Placement != "9" || rows[0].Country != "US" {
		t.Fatalf("%+v", rows)
	}
}
