package datacollect

import (
	"encoding/json"
	"strings"
	"time"

	stored "github.com/glstr/futty_golang/back_end/projects/data-display/repo/datacollect"
	rpc "github.com/glstr/futty_golang/back_end/infra/rpc/datacollect"
)

func normalizeManual(category string, raw json.RawMessage) (json.RawMessage, string, error) {
	switch category {
	case CatDrama:
		var body struct {
			Kind       string   `json:"kind"`
			AppName    string   `json:"app_name"`
			Period     string   `json:"period"`
			Revenue    *float64 `json:"revenue"`
			ROI        *float64 `json:"roi"`
			LTV        *float64 `json:"ltv"`
			ARPU       *float64 `json:"arpu"`
			CoverageYi *float64 `json:"coverage_yi"`
			MauYi      *float64 `json:"mau_yi"`
			RevenueYi  *float64 `json:"revenue_yi"`
			Note       string   `json:"note"`
		}
		if err := json.Unmarshal(raw, &body); err != nil {
			return nil, "", invalid("记录内容不正确")
		}
		body.Period = strings.TrimSpace(body.Period)
		if body.Period == "" {
			return nil, "", invalid("请填写统计周期")
		}
		if body.Kind == "market" {
			if negative(body.CoverageYi) || negative(body.MauYi) || negative(body.RevenueYi) {
				return nil, "", invalid("大盘指标不能为负")
			}
			if body.CoverageYi == nil && body.MauYi == nil && body.RevenueYi == nil {
				return nil, "", invalid("大盘至少填一项指标")
			}
			out, _ := json.Marshal(rpc.DramaMarket{
				Period: body.Period, CoverageYi: body.CoverageYi, MauYi: body.MauYi, RevenueYi: body.RevenueYi, Note: body.Note,
			})
			return out, "market", nil
		}
		body.AppName = strings.TrimSpace(body.AppName)
		if body.AppName == "" || body.Revenue == nil || *body.Revenue < 0 {
			return nil, "", invalid("请填写 App 名称和非负流水")
		}
		if body.ROI != nil && *body.ROI <= 0 {
			return nil, "", invalid("ROI 必须大于 0")
		}
		if (body.LTV != nil && *body.LTV < 0) || (body.ARPU != nil && *body.ARPU < 0) {
			return nil, "", invalid("LTV 和 ARPU 不能为负")
		}
		out, _ := json.Marshal(rpc.DramaApp{
			AppName: body.AppName, Period: body.Period, Revenue: body.Revenue,
			ROI: body.ROI, LTV: body.LTV, ARPU: body.ARPU, Note: body.Note,
		})
		return out, "app", nil
	case CatStock:
		var body struct {
			Name  string  `json:"name"`
			Side  string  `json:"side"`
			Price float64 `json:"price"`
			Qty   int     `json:"qty"`
		}
		if err := json.Unmarshal(raw, &body); err != nil {
			return nil, "", invalid("记录内容不正确")
		}
		body.Name = strings.TrimSpace(body.Name)
		if body.Name == "" || (body.Side != "buy" && body.Side != "sell") || body.Price <= 0 || body.Qty < 0 {
			return nil, "", invalid("请填写名称、买入或卖出、大于 0 的价格和非负数量")
		}
		out, _ := json.Marshal(map[string]any{
			"name": body.Name, "side": body.Side, "price": body.Price, "qty": body.Qty,
			"amount": float64(body.Qty) * body.Price,
		})
		return out, "", nil
	case CatProduct:
		var body struct {
			Type     string  `json:"type"`
			Title    string  `json:"title"`
			Platform string  `json:"platform"`
			Price    float64 `json:"price"`
			Currency string  `json:"currency"`
		}
		if err := json.Unmarshal(raw, &body); err != nil {
			return nil, "", invalid("记录内容不正确")
		}
		body.Title = strings.TrimSpace(body.Title)
		body.Platform = strings.TrimSpace(body.Platform)
		if !validType(body.Type) || body.Title == "" || body.Platform == "" || body.Price <= 0 {
			return nil, "", invalid("请填写商品类型、名称、平台和大于 0 的价格")
		}
		if body.Currency != "USD" && body.Currency != "CNY" {
			return nil, "", invalid("币种只能是 USD 或 CNY")
		}
		out, _ := json.Marshal(body)
		return out, "", nil
	default:
		return nil, "", invalid("分类不正确")
	}
}

func summarize(category string, rows []stored.Record) Summary {
	sum := Summary{Prices: map[string]PriceStat{}}
	switch category {
	case CatDrama:
		var roiN, ltvN, arpuN int
		var roiS, ltvS, arpuS float64
		var latest time.Time
		var market map[string]any
		for _, rec := range rows {
			sum.Count++
			if rec.Kind == "market" {
				if market == nil || rec.OccurredAt.After(latest) {
					latest = rec.OccurredAt
					_ = json.Unmarshal(rec.Payload, &market)
				}
				continue
			}
			var app rpc.DramaApp
			_ = json.Unmarshal(rec.Payload, &app)
			if app.Revenue != nil {
				sum.RevenueSum += *app.Revenue
			}
			if app.ROI != nil {
				roiS += *app.ROI
				roiN++
			}
			if app.LTV != nil {
				ltvS += *app.LTV
				ltvN++
			}
			if app.ARPU != nil {
				arpuS += *app.ARPU
				arpuN++
			}
		}
		sum.AvgROI = avg(roiS, roiN)
		sum.AvgLTV = avg(ltvS, ltvN)
		sum.AvgARPU = avg(arpuS, arpuN)
		sum.Market = market
	case CatStock:
		for _, rec := range rows {
			sum.Count++
			var body struct {
				Side   string  `json:"side"`
				Amount float64 `json:"amount"`
			}
			_ = json.Unmarshal(rec.Payload, &body)
			if body.Side == "buy" {
				sum.BuySum += body.Amount
			} else if body.Side == "sell" {
				sum.SellSum += body.Amount
			}
		}
	case CatProduct:
		seen := map[string]struct{}{}
		for _, rec := range rows {
			sum.Count++
			var body struct {
				Platform string  `json:"platform"`
				Price    float64 `json:"price"`
				Currency string  `json:"currency"`
			}
			_ = json.Unmarshal(rec.Payload, &body)
			seen[body.Platform] = struct{}{}
			stat := sum.Prices[body.Currency]
			if stat.Count == 0 || body.Price < stat.Min {
				stat.Min = body.Price
			}
			if body.Price > stat.Max {
				stat.Max = body.Price
			}
			stat.Avg = (stat.Avg*float64(stat.Count) + body.Price) / float64(stat.Count+1)
			stat.Count++
			sum.Prices[body.Currency] = stat
		}
		sum.Platforms = len(seen)
	}
	return sum
}

func negative(v *float64) bool {
	return v != nil && *v < 0
}

func avg(sum float64, n int) *float64 {
	if n == 0 {
		return nil
	}
	v := sum / float64(n)
	return &v
}
