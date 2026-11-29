package datacollect

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	stored "github.com/glstr/futty_golang/back_end/projects/data-display/repo/datacollect"
	rpc "github.com/glstr/futty_golang/back_end/infra/rpc/datacollect"
	"github.com/glstr/futty_golang/back_end/projects/common/service/svcerr"
	"github.com/glstr/futty_golang/back_end/infra/utils"
)

const (
	CatDrama   = "drama"
	CatStock   = "stock"
	CatProduct = "product"
	SrcManual  = "manual"
	SrcDownload = "download"
)

var ProductTypes = []string{
	"smartphones", "laptops", "tablets", "mobile-accessories", "mens-watches",
	"womens-watches", "furniture", "groceries", "fragrances", "beauty",
}

var ErrBusy = errors.New("正在收集")

type paramError struct{ msg string }

func (e paramError) Error() string { return e.msg }
func (e paramError) Unwrap() error { return svcerr.ErrParamInvalid }

func invalid(msg string) error { return paramError{msg: msg} }

type Service struct {
	store  *stored.FileStore
	client *rpc.Client
	mu     sync.Mutex
	busy   map[string]bool
}

func New(dataDir string) *Service {
	dir := filepath.Join(dataDir, "data_collect")
	return &Service{
		store:  stored.NewFileStore(filepath.Join(dir, "state.json")),
		client: rpc.NewClient(filepath.Join(dir, "drama_pack.json"), filepath.Join(dir, "product_price_pack.json")),
		busy:   map[string]bool{},
	}
}

var defaultOnce sync.Once
var defaultSvc *Service

func GetService() *Service {
	defaultOnce.Do(func() {
		defaultSvc = New(utils.ResolveDataDir())
	})
	return defaultSvc
}

type RecordView struct {
	ID         int64           `json:"id"`
	Category   string          `json:"category"`
	Kind       string          `json:"kind"`
	Source     string          `json:"source"`
	OccurredAt string          `json:"occurred_at"`
	Payload    json.RawMessage `json:"payload"`
}

type Summary struct {
	Count        int                `json:"count"`
	RevenueSum   float64            `json:"revenue_sum"`
	AvgROI       *float64           `json:"avg_roi"`
	AvgLTV       *float64           `json:"avg_ltv"`
	AvgARPU      *float64           `json:"avg_arpu"`
	Market       map[string]any     `json:"market"`
	BuySum       float64            `json:"buy_sum"`
	SellSum      float64            `json:"sell_sum"`
	Platforms    int                `json:"platforms"`
	Prices       map[string]PriceStat `json:"prices"`
}

type PriceStat struct {
	Count int     `json:"count"`
	Min   float64 `json:"min"`
	Max   float64 `json:"max"`
	Avg   float64 `json:"avg"`
}

type Page struct {
	Category    string            `json:"category"`
	ProductType string            `json:"product_type"`
	Records     []RecordView      `json:"records"`
	Summary     Summary           `json:"summary"`
	Schedule    stored.Schedule   `json:"schedule"`
	Run         *stored.Run       `json:"run"`
	Sources     []rpc.Source      `json:"sources"`
	Types       []string          `json:"types"`
}

func (s *Service) Page(category, productType string) (Page, error) {
	if !validCategory(category) {
		return Page{}, invalid("分类不正确")
	}
	st, err := s.store.Load()
	if err != nil {
		return Page{}, err
	}
	sch := st.Schedules[category]
	if sch.Mode == "" {
		sch.Mode = "off"
	}
	if category == CatProduct && productType == "" {
		productType = sch.ProductType
	}
	page := Page{
		Category: category, ProductType: productType, Types: ProductTypes,
		Schedule: sch, Records: []RecordView{}, Summary: Summary{Prices: map[string]PriceStat{}},
	}
	if run, ok := st.Runs[category]; ok {
		page.Run = &run
	}
	if category == CatDrama {
		if pack, err := s.client.FetchDrama(); err == nil {
			page.Sources = pack.Sources
		}
	}
	var rows []stored.Record
	for _, rec := range st.Records {
		if rec.Category != category {
			continue
		}
		if category == CatProduct && productType != "" && payloadString(rec.Payload, "type") != productType {
			continue
		}
		rows = append(rows, rec)
	}
	sort.Slice(rows, func(i, j int) bool {
		if !rows[i].OccurredAt.Equal(rows[j].OccurredAt) {
			return rows[i].OccurredAt.After(rows[j].OccurredAt)
		}
		return rows[i].ID > rows[j].ID
	})
	for _, rec := range rows {
		page.Records = append(page.Records, toView(rec))
	}
	page.Summary = summarize(category, rows)
	return page, nil
}

func (s *Service) CreateManual(category string, payload json.RawMessage, at time.Time) error {
	body, kind, err := normalizeManual(category, payload)
	if err != nil {
		return err
	}
	return s.store.Update(func(st *stored.State) error {
		st.NextID++
		now := time.Now()
		st.Records = append(st.Records, stored.Record{
			ID: st.NextID, Category: category, Kind: kind, Source: SrcManual,
			OccurredAt: at, Payload: body, CreatedAt: now, UpdatedAt: now,
		})
		return nil
	})
}

func (s *Service) UpdateManual(id int64, payload json.RawMessage, at time.Time) error {
	return s.store.Update(func(st *stored.State) error {
		for i := range st.Records {
			if st.Records[i].ID != id {
				continue
			}
			if st.Records[i].Source != SrcManual {
				return invalid("下载来的记录不能修改")
			}
			body, kind, err := normalizeManual(st.Records[i].Category, payload)
			if err != nil {
				return err
			}
			st.Records[i].Payload = body
			st.Records[i].Kind = kind
			st.Records[i].OccurredAt = at
			st.Records[i].UpdatedAt = time.Now()
			return nil
		}
		return svcerr.ErrNotFound
	})
}

func (s *Service) DeleteManual(id int64) error {
	return s.store.Update(func(st *stored.State) error {
		for i := range st.Records {
			if st.Records[i].ID != id {
				continue
			}
			if st.Records[i].Source != SrcManual {
				return invalid("下载来的记录不能删除")
			}
			st.Records = append(st.Records[:i], st.Records[i+1:]...)
			return nil
		}
		return svcerr.ErrNotFound
	})
}

type RunResult struct {
	Added   int    `json:"added"`
	Updated int    `json:"updated"`
	Dropped int    `json:"dropped"`
	Message string `json:"message"`
}

func (s *Service) Run(category, productType string, now time.Time) (RunResult, error) {
	if !validCategory(category) {
		return RunResult{}, invalid("分类不正确")
	}
	if category == CatProduct {
		if !validType(productType) {
			return RunResult{}, invalid("请先选择商品类型")
		}
	}
	if !s.begin(category) {
		return RunResult{}, ErrBusy
	}
	defer s.end(category)
	return s.collect(category, productType, now)
}

func (s *Service) SetSchedule(category, mode, productType string, now time.Time) error {
	if !validCategory(category) {
		return invalid("分类不正确")
	}
	if mode != "off" && mode != "1h" && mode != "24h" {
		return invalid("间隔只能是关闭、每 1 小时或每 24 小时")
	}
	if category == CatProduct && mode != "off" && !validType(productType) {
		return invalid("请先选择商品类型")
	}
	return s.store.Update(func(st *stored.State) error {
		sch := stored.Schedule{Mode: mode, ProductType: productType}
		if mode != "off" {
			sch.NextRunAt = now.Add(interval(mode))
		}
		st.Schedules[category] = sch
		return nil
	})
}

func (s *Service) Tick(now time.Time) {
	st, err := s.store.Load()
	if err != nil {
		return
	}
	for _, cat := range []string{CatDrama, CatStock, CatProduct} {
		sch := st.Schedules[cat]
		if sch.Mode == "off" || sch.Mode == "" || sch.NextRunAt.After(now) {
			continue
		}
		if cat == CatProduct && !validType(sch.ProductType) {
			_ = s.store.Update(func(cur *stored.State) error {
				cur.Runs[cat] = stored.Run{RanAt: now, Message: "未选择商品类型"}
				next := cur.Schedules[cat]
				next.NextRunAt = now.Add(interval(next.Mode))
				cur.Schedules[cat] = next
				return nil
			})
			continue
		}
		_, _ = s.Run(cat, sch.ProductType, now)
		_ = s.store.Update(func(cur *stored.State) error {
			next := cur.Schedules[cat]
			if next.Mode == "off" || next.Mode == "" {
				return nil
			}
			next.NextRunAt = now.Add(interval(next.Mode))
			cur.Schedules[cat] = next
			return nil
		})
	}
}

func (s *Service) StartScheduler() {
	go func() {
		t := time.NewTicker(time.Minute)
		defer t.Stop()
		for now := range t.C {
			s.Tick(now)
		}
	}()
}

func (s *Service) collect(category, productType string, now time.Time) (RunResult, error) {
	var incoming []incoming
	var note string
	var err error
	switch category {
	case CatDrama:
		incoming, err = s.pullDrama(now)
	case CatStock:
		incoming, err = s.pullStock(now)
	default:
		incoming, note, err = s.pullProduct(productType, now)
	}
	res := RunResult{Message: note}
	run := stored.Run{RanAt: now, Message: note}
	if err != nil {
		run.Message = err.Error()
		_ = s.store.Update(func(st *stored.State) error {
			st.Runs[category] = run
			return nil
		})
		return res, err
	}
	err = s.store.Update(func(st *stored.State) error {
		index := map[string]int{}
		for i, rec := range st.Records {
			if rec.Category == category && rec.Source == SrcDownload && rec.SourceKey != "" {
				index[rec.SourceKey] = i
			}
		}
		for _, row := range incoming {
			if !row.ok {
				res.Dropped++
				continue
			}
			if i, found := index[row.key]; found {
				st.Records[i].Payload = row.payload
				st.Records[i].Kind = row.kind
				st.Records[i].OccurredAt = row.at
				st.Records[i].UpdatedAt = now
				res.Updated++
				continue
			}
			st.NextID++
			st.Records = append(st.Records, stored.Record{
				ID: st.NextID, Category: category, Kind: row.kind, Source: SrcDownload,
				SourceKey: row.key, OccurredAt: row.at, Payload: row.payload,
				CreatedAt: now, UpdatedAt: now,
			})
			res.Added++
		}
		run.OK = true
		run.Added, run.Updated, run.Dropped = res.Added, res.Updated, res.Dropped
		if note != "" {
			run.Message = note
		}
		st.Runs[category] = run
		if category == CatProduct {
			sch := st.Schedules[category]
			sch.ProductType = productType
			if sch.Mode == "" {
				sch.Mode = "off"
			}
			st.Schedules[category] = sch
		}
		return nil
	})
	res.Message = run.Message
	return res, err
}

type incoming struct {
	ok      bool
	key     string
	kind    string
	at      time.Time
	payload json.RawMessage
}

func (s *Service) pullDrama(now time.Time) ([]incoming, error) {
	pack, err := s.client.FetchDrama()
	if err != nil {
		return nil, err
	}
	var out []incoming
	for _, app := range pack.Apps {
		row := incoming{kind: "app", key: "app|" + strings.TrimSpace(app.AppName) + "|" + strings.TrimSpace(app.Period)}
		if strings.TrimSpace(app.AppName) == "" || strings.TrimSpace(app.Period) == "" || app.Revenue == nil || *app.Revenue < 0 {
			out = append(out, row)
			continue
		}
		body, _ := json.Marshal(app)
		row.ok = true
		row.payload = body
		row.at = periodTime(app.Period, now)
		out = append(out, row)
	}
	for _, m := range pack.Markets {
		row := incoming{kind: "market", key: "market|" + strings.TrimSpace(m.Period)}
		if strings.TrimSpace(m.Period) == "" || (m.CoverageYi == nil && m.MauYi == nil && m.RevenueYi == nil) {
			out = append(out, row)
			continue
		}
		body, _ := json.Marshal(m)
		row.ok = true
		row.payload = body
		row.at = periodTime(m.Period, now)
		out = append(out, row)
	}
	return out, nil
}

func (s *Service) pullStock(now time.Time) ([]incoming, error) {
	pack, err := s.client.FetchStock()
	if err != nil {
		return nil, err
	}
	symbol := strings.TrimSpace(pack.Symbol)
	if symbol == "" {
		symbol = "AAPL"
	}
	bars := pack.Prices
	if len(bars) > 30 {
		bars = bars[len(bars)-30:]
	}
	var out []incoming
	for _, bar := range bars {
		at, perr := time.ParseInLocation("2006-01-02", bar.Date, time.Local)
		row := incoming{key: symbol + "|" + bar.Date}
		if perr != nil || bar.Close <= 0 {
			out = append(out, row)
			continue
		}
		payload, _ := json.Marshal(map[string]any{
			"name": symbol, "side": "", "price": bar.Close, "qty": 1, "amount": bar.Close,
		})
		row.ok = true
		row.at = at
		row.payload = payload
		out = append(out, row)
		_ = now
	}
	return out, nil
}

func (s *Service) pullProduct(productType string, now time.Time) ([]incoming, string, error) {
	var notes []string
	rows, err := s.client.FetchDummy(productType)
	if err != nil {
		notes = append(notes, err.Error())
		rows = nil
	}
	pack, perr := s.client.FetchPricePack()
	if perr != nil {
		notes = append(notes, perr.Error())
	}
	for _, row := range pack.Rows {
		if row.Type == productType {
			rows = append(rows, row)
		}
	}
	if len(rows) == 0 && len(notes) > 0 {
		return nil, "", errors.New(strings.Join(notes, "；"))
	}
	var out []incoming
	n := 0
	for _, row := range rows {
		if row.Platform == "DummyJSON" {
			n++
			if n > 30 {
				continue
			}
		}
		item := incoming{key: productType + "|" + row.Platform + "|" + row.ID}
		if strings.TrimSpace(row.Title) == "" || row.Price <= 0 || strings.TrimSpace(row.Platform) == "" {
			out = append(out, item)
			continue
		}
		if row.Currency == "" {
			row.Currency = "USD"
		}
		body, _ := json.Marshal(map[string]any{
			"type": productType, "title": strings.TrimSpace(row.Title), "platform": row.Platform,
			"price": row.Price, "currency": row.Currency,
		})
		item.ok = true
		item.payload = body
		item.at = dateOnly(now)
		out = append(out, item)
	}
	note := ""
	if len(notes) > 0 {
		note = "部分平台失败：" + strings.Join(notes, "；")
	}
	return out, note, nil
}

func (s *Service) begin(category string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.busy[category] {
		return false
	}
	s.busy[category] = true
	return true
}

func (s *Service) end(category string) {
	s.mu.Lock()
	s.busy[category] = false
	s.mu.Unlock()
}

func validCategory(c string) bool {
	return c == CatDrama || c == CatStock || c == CatProduct
}

func validType(t string) bool {
	for _, item := range ProductTypes {
		if item == t {
			return true
		}
	}
	return false
}

func interval(mode string) time.Duration {
	if mode == "1h" {
		return time.Hour
	}
	return 24 * time.Hour
}

func dateOnly(t time.Time) time.Time {
	y, m, d := t.In(time.Local).Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.Local)
}

func periodTime(period string, now time.Time) time.Time {
	if t, err := time.ParseInLocation("2006-01", period, time.Local); err == nil {
		return t
	}
	return dateOnly(now)
}

func toView(rec stored.Record) RecordView {
	return RecordView{
		ID: rec.ID, Category: rec.Category, Kind: rec.Kind, Source: rec.Source,
		OccurredAt: rec.OccurredAt.Format(time.RFC3339), Payload: rec.Payload,
	}
}

func (s *Service) ReadDramaPack() ([]byte, error) {
	return readPack(s.client.DramaPath)
}

func (s *Service) ReadPricePack() ([]byte, error) {
	return readPack(s.client.PricePath)
}

func readPack(path string) ([]byte, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, errors.New("数据包不可用")
	}
	return b, nil
}

func payloadString(raw json.RawMessage, key string) string {
	var m map[string]any
	_ = json.Unmarshal(raw, &m)
	s, _ := m[key].(string)
	return s
}
