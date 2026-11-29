package contract

import (
	"encoding/csv"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/glstr/futty_golang/back_end/infra/utils"
	"github.com/glstr/futty_golang/back_end/projects/common/service/svcerr"
	stored "github.com/glstr/futty_golang/back_end/projects/contract/repo/contract"
)

const FreeLimit = 20

type paramError struct{ msg string }

func (e paramError) Error() string { return e.msg }
func (e paramError) Unwrap() error { return svcerr.ErrParamInvalid }

func invalid(msg string) error { return paramError{msg: msg} }

type Service struct {
	store *stored.FileStore
}

func New(dataDir string) *Service {
	dir := filepath.Join(dataDir, "contract")
	return &Service{store: stored.NewFileStore(filepath.Join(dir, "state.json"))}
}

var defaultOnce sync.Once
var defaultSvc *Service

func GetService() *Service {
	defaultOnce.Do(func() {
		defaultSvc = New(utils.ResolveDataDir())
	})
	return defaultSvc
}

type WorkspaceView struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Count     int    `json:"count"`
	FreeLimit int    `json:"free_limit"`
	IsPro     bool   `json:"is_pro"`
	Locked    bool   `json:"locked"`
}

type ContractView struct {
	ID           int64  `json:"id"`
	Title        string `json:"title"`
	Counterparty string `json:"counterparty"`
	DueDate      string `json:"due_date"`
	Status       string `json:"status"`
	Tags         string `json:"tags"`
	Note         string `json:"note"`
	DaysLeft     int    `json:"days_left"`
	CreatedAt    string `json:"created_at"`
	UpdatedAt    string `json:"updated_at"`
}

type ListPage struct {
	Workspace WorkspaceView  `json:"workspace"`
	Items     []ContractView `json:"items"`
	Reminders []ContractView `json:"reminders"`
}

func daysLeft(due string, now time.Time) int {
	t, err := time.ParseInLocation("2006-01-02", due, time.Local)
	if err != nil {
		return 9999
	}
	d := t.Truncate(24 * time.Hour).Sub(now.Truncate(24 * time.Hour))
	return int(d.Hours() / 24)
}

func toView(c stored.Contract, now time.Time) ContractView {
	return ContractView{
		ID: c.ID, Title: c.Title, Counterparty: c.Counterparty, DueDate: c.DueDate,
		Status: c.Status, Tags: c.Tags, Note: c.Note, DaysLeft: daysLeft(c.DueDate, now),
		CreatedAt: c.CreatedAt.Format(time.RFC3339), UpdatedAt: c.UpdatedAt.Format(time.RFC3339),
	}
}

func (s *Service) workspaceView(st stored.State) WorkspaceView {
	n := len(st.Contracts)
	return WorkspaceView{
		ID: st.Workspace.ID, Name: st.Workspace.Name, Count: n,
		FreeLimit: FreeLimit, IsPro: st.IsPro, Locked: !st.IsPro && n >= FreeLimit,
	}
}

func (s *Service) Workspace() (WorkspaceView, error) {
	st, err := s.store.Load()
	if err != nil {
		return WorkspaceView{}, err
	}
	return s.workspaceView(st), nil
}

func (s *Service) List(remindDays int) (ListPage, error) {
	if remindDays <= 0 {
		remindDays = 30
	}
	st, err := s.store.Load()
	if err != nil {
		return ListPage{}, err
	}
	now := time.Now()
	items := make([]ContractView, 0, len(st.Contracts))
	rems := make([]ContractView, 0)
	for _, c := range st.Contracts {
		v := toView(c, now)
		items = append(items, v)
		if v.DaysLeft >= 0 && v.DaysLeft <= remindDays {
			rems = append(rems, v)
		}
	}
	return ListPage{Workspace: s.workspaceView(st), Items: items, Reminders: rems}, nil
}

type UpsertInput struct {
	Title        string `json:"title"`
	Counterparty string `json:"counterparty"`
	DueDate      string `json:"due_date"`
	Status       string `json:"status"`
	Tags         string `json:"tags"`
	Note         string `json:"note"`
}

func (s *Service) Create(in UpsertInput) (ContractView, error) {
	in.Title = strings.TrimSpace(in.Title)
	if in.Title == "" {
		return ContractView{}, invalid("标题不能为空")
	}
	if _, err := time.ParseInLocation("2006-01-02", in.DueDate, time.Local); err != nil {
		return ContractView{}, invalid("到期日格式应为 YYYY-MM-DD")
	}
	if in.Status == "" {
		in.Status = "active"
	}
	var out ContractView
	err := s.store.Update(func(st *stored.State) error {
		if !st.IsPro && len(st.Contracts) >= FreeLimit {
			return invalid("已达免费上限 20 条，请升级 Pro")
		}
		st.NextID++
		now := time.Now()
		c := stored.Contract{
			ID: st.NextID, Title: in.Title, Counterparty: in.Counterparty, DueDate: in.DueDate,
			Status: in.Status, Tags: in.Tags, Note: in.Note, CreatedAt: now, UpdatedAt: now,
		}
		st.Contracts = append(st.Contracts, c)
		out = toView(c, now)
		return nil
	})
	return out, err
}

func (s *Service) Update(id int64, in UpsertInput) (ContractView, error) {
	in.Title = strings.TrimSpace(in.Title)
	if in.Title == "" {
		return ContractView{}, invalid("标题不能为空")
	}
	if _, err := time.ParseInLocation("2006-01-02", in.DueDate, time.Local); err != nil {
		return ContractView{}, invalid("到期日格式应为 YYYY-MM-DD")
	}
	var out ContractView
	err := s.store.Update(func(st *stored.State) error {
		for i := range st.Contracts {
			if st.Contracts[i].ID != id {
				continue
			}
			st.Contracts[i].Title = in.Title
			st.Contracts[i].Counterparty = in.Counterparty
			st.Contracts[i].DueDate = in.DueDate
			if in.Status != "" {
				st.Contracts[i].Status = in.Status
			}
			st.Contracts[i].Tags = in.Tags
			st.Contracts[i].Note = in.Note
			st.Contracts[i].UpdatedAt = time.Now()
			out = toView(st.Contracts[i], time.Now())
			return nil
		}
		return invalid("合同不存在")
	})
	return out, err
}

func (s *Service) Delete(id int64) error {
	return s.store.Update(func(st *stored.State) error {
		for i := range st.Contracts {
			if st.Contracts[i].ID != id {
				continue
			}
			st.Contracts = append(st.Contracts[:i], st.Contracts[i+1:]...)
			return nil
		}
		return invalid("合同不存在")
	})
}

func (s *Service) ExportCSV() (string, error) {
	st, err := s.store.Load()
	if err != nil {
		return "", err
	}
	var b strings.Builder
	w := csv.NewWriter(&b)
	_ = w.Write([]string{"title", "counterparty", "due_date", "status", "tags", "note"})
	for _, c := range st.Contracts {
		_ = w.Write([]string{c.Title, c.Counterparty, c.DueDate, c.Status, c.Tags, c.Note})
	}
	w.Flush()
	return b.String(), w.Error()
}

func (s *Service) ImportCSV(raw string) (added int, skipped int, err error) {
	r := csv.NewReader(strings.NewReader(raw))
	rows, err := r.ReadAll()
	if err != nil {
		return 0, 0, invalid("CSV 解析失败")
	}
	err = s.store.Update(func(st *stored.State) error {
		start := 0
		if len(rows) > 0 && strings.EqualFold(rows[0][0], "title") {
			start = 1
		}
		for _, row := range rows[start:] {
			if len(row) < 3 || strings.TrimSpace(row[0]) == "" {
				skipped++
				continue
			}
			due := strings.TrimSpace(row[2])
			if _, e := time.ParseInLocation("2006-01-02", due, time.Local); e != nil {
				skipped++
				continue
			}
			if !st.IsPro && len(st.Contracts) >= FreeLimit {
				return invalid("已达免费上限 20 条，请升级 Pro")
			}
			status, tags, note := "active", "", ""
			if len(row) > 3 && row[3] != "" {
				status = row[3]
			}
			if len(row) > 4 {
				tags = row[4]
			}
			if len(row) > 5 {
				note = row[5]
			}
			st.NextID++
			now := time.Now()
			st.Contracts = append(st.Contracts, stored.Contract{
				ID: st.NextID, Title: strings.TrimSpace(row[0]), Counterparty: strings.TrimSpace(row[1]),
				DueDate: due, Status: status, Tags: tags, Note: note, CreatedAt: now, UpdatedAt: now,
			})
			added++
		}
		return nil
	})
	return added, skipped, err
}

func (s *Service) SetPro(on bool) error {
	return s.store.Update(func(st *stored.State) error {
		st.IsPro = on
		return nil
	})
}
