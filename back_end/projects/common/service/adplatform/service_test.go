package adplatform

import (
	"context"
	"testing"

	data "github.com/glstr/futty_golang/back_end/projects/common/repo/adplatform"
	"github.com/glstr/futty_golang/back_end/infra/rpc/adnetwork"
)

func TestMetricFormulas(t *testing.T) {
	m := metricOf(1000, 25, 1250, 400)
	if m.CTR != 0.025 {
		t.Fatalf("ctr %v", m.CTR)
	}
	if m.ECPMCents != 400 {
		t.Fatalf("ecpm %v", m.ECPMCents)
	}
	if m.FillRate != 0.8 {
		t.Fatalf("fill %v", m.FillRate)
	}
	zero := metricOf(0, 0, 0, 10)
	if zero.CTR != 0 || zero.ECPMCents != 0 || zero.FillRate != 0 {
		t.Fatalf("zero denom %+v", zero)
	}
}

type memRepo struct {
	accounts []*data.Account
	rows     []data.Revenue
	next     uint64
}

func (m *memRepo) CreateTable() error { return nil }
func (m *memRepo) InsertAccount(a *data.Account) (uint64, error) {
	m.next++
	cp := *a
	cp.ID = m.next
	m.accounts = append(m.accounts, &cp)
	return cp.ID, nil
}
func (m *memRepo) UpdateAccount(a *data.Account) error { return nil }
func (m *memRepo) GetAccount(id uint64) (*data.Account, error) {
	for _, a := range m.accounts {
		if a.ID == id && a.DeletedAt == 0 {
			return a, nil
		}
	}
	return nil, nil
}
func (m *memRepo) FindByExternal(network, externalID string) (*data.Account, error) {
	for _, a := range m.accounts {
		if a.DeletedAt == 0 && a.Network == network && a.ExternalID == externalID {
			return a, nil
		}
	}
	return nil, nil
}
func (m *memRepo) ListAccounts() ([]*data.Account, error) { return m.accounts, nil }
func (m *memRepo) SoftDeleteAccount(id, now uint64) error { return nil }
func (m *memRepo) TouchSync(id, now uint64, errMsg string) error {
	for _, a := range m.accounts {
		if a.ID == id {
			a.LastSyncAt = now
			a.LastSyncError = errMsg
		}
	}
	return nil
}
func (m *memRepo) UpsertRevenue(rows []data.Revenue, now uint64) error {
	m.rows = append(m.rows, rows...)
	return nil
}
func (m *memRepo) Totals(q data.RevenueQuery) (data.RevenueAgg, error) {
	var agg data.RevenueAgg
	for _, r := range m.filter(q) {
		agg.Impressions += r.Impressions
		agg.Clicks += r.Clicks
		agg.Requests += r.Requests
		agg.RevenueCents += r.RevenueCents
	}
	return agg, nil
}
func (m *memRepo) ByNetwork(q data.RevenueQuery) ([]data.RevenueAgg, error) { return nil, nil }
func (m *memRepo) ByDay(q data.RevenueQuery) ([]data.RevenueAgg, error)     { return nil, nil }
func (m *memRepo) Details(q data.RevenueQuery, limit int) ([]data.Revenue, error) {
	return nil, nil
}
func (m *memRepo) Currencies(q data.RevenueQuery) ([]string, error) { return []string{"USD"}, nil }
func (m *memRepo) filter(q data.RevenueQuery) []data.Revenue {
	var out []data.Revenue
	for _, r := range m.rows {
		if q.Start != "" && r.StatDate < q.Start {
			continue
		}
		if q.End != "" && r.StatDate > q.End {
			continue
		}
		out = append(out, r)
	}
	return out
}

type fakeFetch struct{}

func (fakeFetch) Fetch(ctx context.Context, network string, cred map[string]string, start, end string) ([]adnetwork.ReportRow, error) {
	return []adnetwork.ReportRow{{
		StatDate: start, Country: "JP", Impressions: 200, Clicks: 4, Requests: 250, RevenueCents: 80, Currency: "USD",
	}}, nil
}

func TestSyncWritesRows(t *testing.T) {
	repo := &memRepo{}
	s := &DefaultService{repo: repo, fetcher: fakeFetch{}}
	saved, err := s.SaveAccount(&SaveAccountReq{
		Network: "meta", DisplayName: "live",
		Credentials: map[string]string{"app_id": "1", "access_token": "tok"},
	})
	if err != nil {
		t.Fatal(err)
	}
	ok, err := s.Sync(&SyncReq{AccountID: saved.ID, Start: "2026-10-01", End: "2026-10-01"})
	if err != nil {
		t.Fatal(err)
	}
	if ok.Rows != 1 || len(repo.rows) != 1 || repo.rows[0].Source != "api" || repo.rows[0].RevenueCents != 80 {
		t.Fatalf("%+v rows %+v", ok, repo.rows)
	}
	sum, err := s.Summary(0, "", "2026-10-01", "2026-10-01")
	if err != nil {
		t.Fatal(err)
	}
	if sum.Totals.CTR != 0.02 || sum.Totals.ECPMCents != 400 {
		t.Fatalf("summary %+v", sum.Totals)
	}
}
