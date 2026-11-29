package adplatform

import (
	"context"
	"encoding/json"
	"strings"
	"sync"
	"time"

	"github.com/glstr/futty_golang/back_end/infra/global"
	data "github.com/glstr/futty_golang/back_end/projects/common/repo/adplatform"
	"github.com/glstr/futty_golang/back_end/infra/rpc/adnetwork"
	"github.com/glstr/futty_golang/back_end/projects/common/service/svcerr"
)

type FieldSpec struct {
	Key      string `json:"key"`
	Label    string `json:"label"`
	Required bool   `json:"required"`
	Secret   bool   `json:"secret"`
}

type NetworkSpec struct {
	Code   string      `json:"code"`
	Name   string      `json:"name"`
	Fields []FieldSpec `json:"fields"`
}

var networkCatalog = []NetworkSpec{
	{
		Code: "meta",
		Name: "Meta Audience Network",
		Fields: []FieldSpec{
			{Key: "app_id", Label: "应用 ID", Required: true},
			{Key: "access_token", Label: "Access Token", Required: true, Secret: true},
		},
	},
	{
		Code: "tiktok",
		Name: "TikTok Pangle",
		Fields: []FieldSpec{
			{Key: "user_id", Label: "User ID", Required: true},
			{Key: "role_id", Label: "Role ID", Required: true},
			{Key: "security_key", Label: "Security Key", Required: true, Secret: true},
			{Key: "currency", Label: "币种，默认 usd", Required: false},
			{Key: "time_zone", Label: "时区，默认 8", Required: false},
		},
	},
}

type Fetcher interface {
	Fetch(ctx context.Context, network string, cred map[string]string, start, end string) ([]adnetwork.ReportRow, error)
}

type SaveAccountReq struct {
	ID          uint64            `json:"id"`
	Network     string            `json:"network"`
	DisplayName string            `json:"display_name"`
	ExternalID  string            `json:"external_id"`
	Credentials map[string]string `json:"credentials"`
}

type IDReq struct {
	ID uint64 `json:"id"`
}

type SyncReq struct {
	AccountID uint64 `json:"account_id"`
	Start     string `json:"start"`
	End       string `json:"end"`
}

type AccountView struct {
	ID            uint64 `json:"id"`
	Network       string `json:"network"`
	NetworkName   string `json:"network_name"`
	DisplayName   string `json:"display_name"`
	ExternalID    string `json:"external_id"`
	Ready         bool   `json:"ready"`
	LastSyncAt    uint64 `json:"last_sync_at"`
	LastSyncError string `json:"last_sync_error"`
	Sample        bool   `json:"sample"`
}

type AccountListResp struct {
	Networks []NetworkSpec  `json:"networks"`
	List     []*AccountView `json:"list"`
}

type OKResp struct {
	Success bool   `json:"success"`
	ID      uint64 `json:"id,omitempty"`
	Rows    int    `json:"rows,omitempty"`
	Message string `json:"message,omitempty"`
}

type Metric struct {
	Impressions  uint64  `json:"impressions"`
	Clicks       uint64  `json:"clicks"`
	Requests     uint64  `json:"requests"`
	RevenueCents int64   `json:"revenue_cents"`
	CTR          float64 `json:"ctr"`
	ECPMCents    float64 `json:"ecpm_cents"`
	FillRate     float64 `json:"fill_rate"`
}

type NetworkMetric struct {
	Network string `json:"network"`
	Name    string `json:"name"`
	Metric
}

type DailyMetric struct {
	Date    string `json:"date"`
	Network string `json:"network"`
	Metric
}

type RowView struct {
	Date         string  `json:"date"`
	Network      string  `json:"network"`
	AccountName  string  `json:"account_name"`
	Placement    string  `json:"placement"`
	Country      string  `json:"country"`
	Currency     string  `json:"currency"`
	Source       string  `json:"source"`
	Impressions  uint64  `json:"impressions"`
	Clicks       uint64  `json:"clicks"`
	Requests     uint64  `json:"requests"`
	RevenueCents int64   `json:"revenue_cents"`
	CTR          float64 `json:"ctr"`
	ECPMCents    float64 `json:"ecpm_cents"`
}

type SummaryResp struct {
	Start      string          `json:"start"`
	End        string          `json:"end"`
	Currencies []string        `json:"currencies"`
	Totals     Metric          `json:"totals"`
	ByNetwork  []NetworkMetric `json:"by_network"`
	Daily      []DailyMetric   `json:"daily"`
	Rows       []RowView       `json:"rows"`
}

type Service interface {
	InitSchema() error
	Networks() []NetworkSpec
	ListAccounts() (*AccountListResp, error)
	SaveAccount(req *SaveAccountReq) (*OKResp, error)
	DeleteAccount(id uint64) (*OKResp, error)
	Sync(req *SyncReq) (*OKResp, error)
	LoadSample(start, end string) (*OKResp, error)
	Summary(accountID uint64, network, start, end string) (*SummaryResp, error)
}

type DefaultService struct {
	repo    data.Repo
	fetcher Fetcher
}

var (
	once sync.Once
	svc  Service
)

func GetService() Service {
	once.Do(func() {
		svc = &DefaultService{
			repo:    data.NewSqlRepo(global.GCliResource.SqlDB),
			fetcher: adnetwork.New(),
		}
	})
	return svc
}

func (s *DefaultService) InitSchema() error {
	if s == nil || s.repo == nil {
		return nil
	}
	return s.repo.CreateTable()
}

func (s *DefaultService) Networks() []NetworkSpec { return networkCatalog }

func (s *DefaultService) ListAccounts() (*AccountListResp, error) {
	list, err := s.repo.ListAccounts()
	if err != nil {
		return nil, err
	}
	views := make([]*AccountView, 0, len(list))
	for _, a := range list {
		views = append(views, toView(a))
	}
	return &AccountListResp{Networks: networkCatalog, List: views}, nil
}

func (s *DefaultService) SaveAccount(req *SaveAccountReq) (*OKResp, error) {
	if req == nil {
		return nil, svcerr.PayParam("参数为空")
	}
	spec := findNetwork(req.Network)
	if spec == nil {
		return nil, svcerr.PayParam("不支持的媒体")
	}
	name := strings.TrimSpace(req.DisplayName)
	if name == "" {
		return nil, svcerr.PayParam("请填写账号名称")
	}
	if len(name) > 80 {
		return nil, svcerr.PayParam("账号名称太长")
	}
	cred := map[string]string{}
	var old *data.Account
	if req.ID != 0 {
		var err error
		old, err = s.repo.GetAccount(req.ID)
		if err != nil {
			return nil, err
		}
		if old == nil {
			return nil, svcerr.PayParam("找不到这个账号")
		}
		_ = json.Unmarshal([]byte(old.CredentialText), &cred)
	}
	for _, f := range spec.Fields {
		v := strings.TrimSpace(req.Credentials[f.Key])
		if v == "" {
			if f.Required && cred[f.Key] == "" {
				return nil, svcerr.PayParam("请填写 " + f.Label)
			}
			continue
		}
		cred[f.Key] = v
	}
	raw, err := json.Marshal(cred)
	if err != nil {
		return nil, err
	}
	now := nowMS()
	external := strings.TrimSpace(req.ExternalID)
	if external == "" {
		external = cred["app_id"]
		if external == "" {
			external = cred["user_id"]
		}
	}
	acc := &data.Account{
		ID:             req.ID,
		Network:        spec.Code,
		DisplayName:    name,
		ExternalID:     external,
		CredentialText: string(raw),
		UpdatedAt:      now,
	}
	if old == nil {
		acc.CreatedAt = now
		id, err := s.repo.InsertAccount(acc)
		if err != nil {
			return nil, err
		}
		return &OKResp{Success: true, ID: id}, nil
	}
	if err := s.repo.UpdateAccount(acc); err != nil {
		return nil, err
	}
	return &OKResp{Success: true, ID: acc.ID}, nil
}

func (s *DefaultService) DeleteAccount(id uint64) (*OKResp, error) {
	if id == 0 {
		return nil, svcerr.PayParam("缺少账号")
	}
	acc, err := s.repo.GetAccount(id)
	if err != nil {
		return nil, err
	}
	if acc == nil {
		return nil, svcerr.PayParam("找不到这个账号")
	}
	if err := s.repo.SoftDeleteAccount(id, nowMS()); err != nil {
		return nil, err
	}
	return &OKResp{Success: true, ID: id}, nil
}

func (s *DefaultService) Sync(req *SyncReq) (*OKResp, error) {
	if req == nil || req.AccountID == 0 {
		return nil, svcerr.PayParam("请选择要拉取的账号")
	}
	start, end, err := normalizeRange(req.Start, req.End)
	if err != nil {
		return nil, err
	}
	acc, err := s.repo.GetAccount(req.AccountID)
	if err != nil {
		return nil, err
	}
	if acc == nil {
		return nil, svcerr.PayParam("找不到这个账号")
	}
	cred := map[string]string{}
	if err := json.Unmarshal([]byte(acc.CredentialText), &cred); err != nil {
		return nil, svcerr.PayParam("账号凭证损坏")
	}
	if cred["sample"] == "true" {
		return nil, svcerr.PayParam("示例账号不会访问媒体，请用载入示例")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	rows, ferr := s.fetcher.Fetch(ctx, acc.Network, cred, start, end)
	now := nowMS()
	if ferr != nil {
		_ = s.repo.TouchSync(acc.ID, now, ferr.Error())
		return nil, svcerr.PayParam(ferr.Error())
	}
	stored := make([]data.Revenue, 0, len(rows))
	for _, row := range rows {
		stored = append(stored, data.Revenue{
			AccountID:    acc.ID,
			Network:      acc.Network,
			StatDate:     row.StatDate,
			Placement:    row.Placement,
			Country:      row.Country,
			Impressions:  row.Impressions,
			Clicks:       row.Clicks,
			Requests:     row.Requests,
			RevenueCents: row.RevenueCents,
			Currency:     row.Currency,
			Source:       "api",
		})
	}
	if err := s.repo.UpsertRevenue(stored, now); err != nil {
		_ = s.repo.TouchSync(acc.ID, now, err.Error())
		return nil, err
	}
	if err := s.repo.TouchSync(acc.ID, now, ""); err != nil {
		return nil, err
	}
	return &OKResp{Success: true, ID: acc.ID, Rows: len(stored), Message: "已写入 " + itoa(len(stored)) + " 行"}, nil
}

func (s *DefaultService) LoadSample(start, end string) (*OKResp, error) {
	start, end, err := normalizeRange(start, end)
	if err != nil {
		return nil, err
	}
	days, err := eachDay(start, end)
	if err != nil {
		return nil, err
	}
	metaID, err := s.ensureSample("meta", "sample-meta", "Meta 示例")
	if err != nil {
		return nil, err
	}
	ttID, err := s.ensureSample("tiktok", "sample-tiktok", "TikTok 示例")
	if err != nil {
		return nil, err
	}
	var rows []data.Revenue
	for i, day := range days {
		rows = append(rows, data.Revenue{
			AccountID: metaID, Network: "meta", StatDate: day, Country: "US",
			Impressions: uint64(10000 + i*500), Clicks: uint64(180 + i*8), Requests: uint64(12000 + i*400),
			RevenueCents: int64(4200 + i*180), Currency: "USD", Source: "sample",
		})
		rows = append(rows, data.Revenue{
			AccountID: ttID, Network: "tiktok", StatDate: day, Country: "US", Placement: "slot-1",
			Impressions: uint64(8000 + i*300), Clicks: uint64(90 + i*4), Requests: uint64(10000 + i*200),
			RevenueCents: int64(2600 + i*90), Currency: "USD", Source: "sample",
		})
	}
	now := nowMS()
	if err := s.repo.UpsertRevenue(rows, now); err != nil {
		return nil, err
	}
	_ = s.repo.TouchSync(metaID, now, "")
	_ = s.repo.TouchSync(ttID, now, "")
	return &OKResp{Success: true, Rows: len(rows), Message: "已写入示例收益，不会访问 Meta 或 TikTok"}, nil
}

func (s *DefaultService) Summary(accountID uint64, network, start, end string) (*SummaryResp, error) {
	start, end, err := normalizeRange(start, end)
	if err != nil {
		return nil, err
	}
	q := data.RevenueQuery{AccountID: accountID, Network: strings.TrimSpace(network), Start: start, End: end}
	total, err := s.repo.Totals(q)
	if err != nil {
		return nil, err
	}
	byNet, err := s.repo.ByNetwork(q)
	if err != nil {
		return nil, err
	}
	daily, err := s.repo.ByDay(q)
	if err != nil {
		return nil, err
	}
	details, err := s.repo.Details(q, 200)
	if err != nil {
		return nil, err
	}
	curs, err := s.repo.Currencies(q)
	if err != nil {
		return nil, err
	}
	resp := &SummaryResp{
		Start:      start,
		End:        end,
		Currencies: curs,
		Totals:     metricOf(total.Impressions, total.Clicks, total.Requests, total.RevenueCents),
		ByNetwork:  []NetworkMetric{},
		Daily:      []DailyMetric{},
		Rows:       []RowView{},
	}
	for _, n := range byNet {
		resp.ByNetwork = append(resp.ByNetwork, NetworkMetric{
			Network: n.Network,
			Name:    networkName(n.Network),
			Metric:  metricOf(n.Impressions, n.Clicks, n.Requests, n.RevenueCents),
		})
	}
	for _, d := range daily {
		resp.Daily = append(resp.Daily, DailyMetric{
			Date:    d.StatDate,
			Network: d.Network,
			Metric:  metricOf(d.Impressions, d.Clicks, d.Requests, d.RevenueCents),
		})
	}
	for _, row := range details {
		m := metricOf(row.Impressions, row.Clicks, row.Requests, row.RevenueCents)
		resp.Rows = append(resp.Rows, RowView{
			Date: row.StatDate, Network: row.Network, AccountName: row.AccountName,
			Placement: row.Placement, Country: row.Country, Currency: row.Currency, Source: row.Source,
			Impressions: row.Impressions, Clicks: row.Clicks, Requests: row.Requests, RevenueCents: row.RevenueCents,
			CTR: m.CTR, ECPMCents: m.ECPMCents,
		})
	}
	return resp, nil
}

func (s *DefaultService) ensureSample(network, external, name string) (uint64, error) {
	acc, err := s.repo.FindByExternal(network, external)
	if err != nil {
		return 0, err
	}
	if acc != nil {
		return acc.ID, nil
	}
	now := nowMS()
	return s.repo.InsertAccount(&data.Account{
		Network:        network,
		DisplayName:    name,
		ExternalID:     external,
		CredentialText: `{"sample":"true"}`,
		CreatedAt:      now,
		UpdatedAt:      now,
	})
}

func metricOf(impr, clicks, requests uint64, cents int64) Metric {
	m := Metric{Impressions: impr, Clicks: clicks, Requests: requests, RevenueCents: cents}
	if impr > 0 {
		m.CTR = float64(clicks) / float64(impr)
		m.ECPMCents = float64(cents) / float64(impr) * 1000
	}
	if requests > 0 {
		m.FillRate = float64(impr) / float64(requests)
	}
	return m
}

func toView(a *data.Account) *AccountView {
	cred := map[string]string{}
	_ = json.Unmarshal([]byte(a.CredentialText), &cred)
	ready := true
	if spec := findNetwork(a.Network); spec != nil {
		for _, f := range spec.Fields {
			if f.Required && strings.TrimSpace(cred[f.Key]) == "" {
				ready = false
			}
		}
	}
	return &AccountView{
		ID: a.ID, Network: a.Network, NetworkName: networkName(a.Network),
		DisplayName: a.DisplayName, ExternalID: a.ExternalID, Ready: ready,
		LastSyncAt: a.LastSyncAt, LastSyncError: a.LastSyncError, Sample: cred["sample"] == "true",
	}
}

func findNetwork(code string) *NetworkSpec {
	code = strings.ToLower(strings.TrimSpace(code))
	for i := range networkCatalog {
		if networkCatalog[i].Code == code {
			return &networkCatalog[i]
		}
	}
	return nil
}

func networkName(code string) string {
	if spec := findNetwork(code); spec != nil {
		return spec.Name
	}
	return code
}

func normalizeRange(start, end string) (string, string, error) {
	if strings.TrimSpace(start) == "" || strings.TrimSpace(end) == "" {
		endT := time.Now()
		startT := endT.AddDate(0, 0, -6)
		return startT.Format("2006-01-02"), endT.Format("2006-01-02"), nil
	}
	if _, err := eachDay(start, end); err != nil {
		return "", "", svcerr.PayParam(err.Error())
	}
	return start, end, nil
}

func eachDay(start, end string) ([]string, error) {
	s, err := time.Parse("2006-01-02", start)
	if err != nil {
		return nil, errDate("开始日期无效")
	}
	e, err := time.Parse("2006-01-02", end)
	if err != nil {
		return nil, errDate("结束日期无效")
	}
	if e.Before(s) {
		return nil, errDate("结束日期不能早于开始日期")
	}
	var out []string
	for !s.After(e) {
		out = append(out, s.Format("2006-01-02"))
		s = s.AddDate(0, 0, 1)
		if len(out) > 31 {
			return nil, errDate("一次最多 31 天")
		}
	}
	return out, nil
}

type dateErr string

func (e dateErr) Error() string { return string(e) }
func errDate(msg string) error  { return dateErr(msg) }

func nowMS() uint64 { return uint64(time.Now().UnixMilli()) }

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b [20]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	return string(b[i:])
}
