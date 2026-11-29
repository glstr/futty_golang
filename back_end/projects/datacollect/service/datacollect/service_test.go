package datacollect

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	rpc "github.com/glstr/futty_golang/back_end/infra/rpc/datacollect"
)

func TestStockWindow(t *testing.T) {
	dir := t.TempDir()
	var bars []string
	for i := 0; i < 31; i++ {
		day := time.Date(2026, 1, 1, 0, 0, 0, 0, time.Local).AddDate(0, 0, i).Format("2006-01-02")
		close := 10.0
		// 取日期最新的 30 条后再丢弃非法价；非法价放在窗口内
		if i == 30 {
			close = 0
		}
		bars = append(bars, fmt.Sprintf(`{"Date":"%s","Close":%v}`, day, close))
	}
	body := `{"symbol":"AAPL","prices":[` + strings.Join(bars, ",") + `]}`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(body))
	}))
	defer srv.Close()
	svc := New(dir)
	svc.client.StockURL = srv.URL
	res, err := svc.Run(CatStock, "", time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if res.Added != 29 || res.Dropped != 1 {
		t.Fatalf("stock %+v", res)
	}
	page, err := svc.Page(CatStock, "")
	if err != nil {
		t.Fatal(err)
	}
	if page.Summary.BuySum != 0 || page.Summary.SellSum != 0 || page.Summary.Count != 29 {
		t.Fatalf("stock summary %+v", page.Summary)
	}
}

func fmtFloat(v float64) string {
	return json.Number(trimFloat(v)).String()
}

func trimFloat(v float64) string {
	b, _ := json.Marshal(v)
	return string(b)
}

func join(parts []string) string {
	out := ""
	for i, p := range parts {
		if i > 0 {
			out += ","
		}
		out += p
	}
	return out
}

func TestDramaAndProductRules(t *testing.T) {
	dir := t.TempDir()
	write := func(name string, v any) {
		b, err := json.Marshal(v)
		if err != nil {
			t.Fatal(err)
		}
		if err = os.WriteFile(filepath.Join(dir, name), b, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	rev := 10.0
	roi := 1.2
	write("drama_pack.json", rpc.DramaPack{
		Sources: []rpc.Source{{Title: "样例", URL: "https://example.com"}},
		Apps: []rpc.DramaApp{
			{AppName: "甲", Period: "2026-02", Revenue: &rev, ROI: &roi},
			{AppName: "", Period: "2026-02", Revenue: &rev},
		},
		Markets: []rpc.DramaMarket{{Period: "2026-02", CoverageYi: &rev}},
	})
	write("product_price_pack.json", rpc.PricePack{Rows: []rpc.PriceRow{
		{Type: "smartphones", ID: "jd", Title: "手机", Platform: "京东样例", Price: 100, Currency: "CNY"},
		{Type: "laptops", ID: "x", Title: "本", Platform: "京东样例", Price: 50, Currency: "CNY"},
	}})

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/stock" {
			http.Error(w, "no", http.StatusBadGateway)
			return
		}
		_, _ = w.Write([]byte(`{"products":[{"id":1,"title":"Phone","price":9.9},{"id":2,"title":"","price":1}]}`))
	}))
	defer srv.Close()

	svc := New(dir)
	svc.client.DramaPath = filepath.Join(dir, "drama_pack.json")
	svc.client.PricePath = filepath.Join(dir, "product_price_pack.json")
	svc.client.StockURL = srv.URL + "/stock"
	svc.client.ProductURL = srv.URL + "/cat/"

	now := time.Date(2026, 10, 18, 12, 0, 0, 0, time.Local)
	res, err := svc.Run(CatDrama, "", now)
	if err != nil {
		t.Fatal(err)
	}
	if res.Added != 2 || res.Dropped != 1 {
		t.Fatalf("drama added=%d dropped=%d", res.Added, res.Dropped)
	}
	page, err := svc.Page(CatDrama, "")
	if err != nil {
		t.Fatal(err)
	}
	if page.Summary.RevenueSum != 10 || page.Summary.AvgROI == nil || *page.Summary.AvgROI != 1.2 {
		t.Fatalf("summary %+v", page.Summary)
	}
	again, err := svc.Run(CatDrama, "", now)
	if err != nil || again.Added != 0 || again.Updated != 2 {
		t.Fatalf("second %+v %v", again, err)
	}

	if _, err = svc.Run(CatProduct, "", now); err == nil {
		t.Fatal("empty type should fail")
	}
	prod, err := svc.Run(CatProduct, "smartphones", now)
	if err != nil {
		t.Fatal(err)
	}
	if prod.Added != 2 || prod.Dropped != 1 {
		t.Fatalf("product %+v", prod)
	}
	view, err := svc.Page(CatProduct, "smartphones")
	if err != nil {
		t.Fatal(err)
	}
	if view.Summary.Platforms != 2 {
		t.Fatalf("platforms %d", view.Summary.Platforms)
	}
	if view.Summary.Prices["CNY"].Min != 100 || view.Summary.Prices["USD"].Min != 9.9 {
		t.Fatalf("prices %+v", view.Summary.Prices)
	}

	before := len(page.Records)
	if _, err = svc.Run(CatStock, "", now); err == nil {
		t.Fatal("stock failure should return error")
	}
	page, err = svc.Page(CatDrama, "")
	if err != nil || len(page.Records) != before {
		t.Fatalf("records changed %d -> %d err %v", before, len(page.Records), err)
	}

	raw := []byte(`{"kind":"app","app_name":"手工","period":"2026-03","revenue":3,"roi":2}`)
	if err = svc.CreateManual(CatDrama, raw, now); err != nil {
		t.Fatal(err)
	}
	var manualID int64
	var downloadID int64
	after, err := svc.Page(CatDrama, "")
	if err != nil {
		t.Fatal(err)
	}
	for _, rec := range after.Records {
		if rec.Source == SrcManual {
			manualID = rec.ID
		} else {
			downloadID = rec.ID
		}
	}
	if err = svc.UpdateManual(downloadID, raw, now); err == nil {
		t.Fatal("download row should not update")
	}
	if err = svc.DeleteManual(downloadID); err == nil {
		t.Fatal("download row should not delete")
	}
	if err = svc.UpdateManual(manualID, raw, now); err != nil {
		t.Fatal(err)
	}

	if err = svc.SetSchedule(CatDrama, "1h", "", now); err != nil {
		t.Fatal(err)
	}
	svc.Tick(now.Add(time.Hour))
	done, err := svc.Page(CatDrama, "")
	if err != nil || done.Run == nil || !done.Run.OK {
		t.Fatalf("tick %+v %v", done.Run, err)
	}
	if err = svc.SetSchedule(CatDrama, "off", "", now); err != nil {
		t.Fatal(err)
	}
	off, err := svc.Page(CatDrama, "")
	if err != nil || off.Schedule.Mode != "off" {
		t.Fatalf("schedule %+v %v", off.Schedule, err)
	}
}
