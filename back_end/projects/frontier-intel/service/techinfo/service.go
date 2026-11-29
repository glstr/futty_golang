package techinfo

import (
	"errors"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	rpc "github.com/glstr/futty_golang/back_end/infra/rpc/techinfo"
	"github.com/glstr/futty_golang/back_end/infra/utils"
	stored "github.com/glstr/futty_golang/back_end/projects/frontier-intel/repo/techinfo"
	"github.com/glstr/futty_golang/back_end/projects/common/service/svcerr"
)

const (
	CatCompute = "compute"
	CatNetwork = "network"
	CatStorage = "storage"
	CatAI      = "ai"
	MinPerCat  = 5
)

var Categories = []string{CatCompute, CatNetwork, CatStorage, CatAI}

var ErrBusy = errors.New("正在获取")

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
	dir := filepath.Join(dataDir, "tech_info")
	return &Service{
		store:  stored.NewFileStore(filepath.Join(dir, "state.json")),
		client: rpc.NewClient(filepath.Join(dir, "channels.json")),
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

type ItemView struct {
	ID            int64  `json:"id"`
	Title         string `json:"title"`
	Category      string `json:"category"`
	Side          string `json:"side"`
	SourceName    string `json:"source_name"`
	SourceURL     string `json:"source_url"`
	FetchedAt     string `json:"fetched_at"`
	Application   string `json:"application"`
	Principle     string `json:"principle"`
	Metrics       string `json:"metrics"`
	Limits        string `json:"limits"`
	SummaryStatus string `json:"summary_status"`
}

type Page struct {
	Category string          `json:"category"`
	Items    []ItemView      `json:"items"`
	Schedule stored.Schedule `json:"schedule"`
	Run      *stored.Run     `json:"run"`
}

type RunResult struct {
	Category string `json:"category"`
	Added    int    `json:"added"`
	Skipped  int    `json:"skipped"`
	Message  string `json:"message"`
}

type SummaryInput struct {
	Application string `json:"application"`
	Principle   string `json:"principle"`
	Metrics     string `json:"metrics"`
	Limits      string `json:"limits"`
}

func validCategory(c string) bool {
	switch c {
	case CatCompute, CatNetwork, CatStorage, CatAI:
		return true
	default:
		return false
	}
}

func (s *Service) Page(category string) (Page, error) {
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
	items := make([]ItemView, 0)
	for _, r := range st.Records {
		if r.Category != category {
			continue
		}
		items = append(items, toView(r))
	}
	sort.Slice(items, func(i, j int) bool {
		return items[i].FetchedAt > items[j].FetchedAt
	})
	page := Page{Category: category, Items: items, Schedule: sch}
	if run, ok := st.Runs[category]; ok {
		cp := run
		page.Run = &cp
	}
	return page, nil
}

func toView(r stored.Record) ItemView {
	status := r.SummaryStatus
	if status == "" {
		status = stored.StatusPending
	}
	return ItemView{
		ID: r.ID, Title: r.Title, Category: r.Category, Side: r.Side,
		SourceName: r.SourceName, SourceURL: r.SourceURL,
		FetchedAt: r.FetchedAt.Format(time.RFC3339),
		Application: r.Application, Principle: r.Principle,
		Metrics: r.Metrics, Limits: r.Limits, SummaryStatus: status,
	}
}

func (s *Service) PendingSummary(limit int) ([]ItemView, error) {
	if limit <= 0 {
		limit = 40
	}
	st, err := s.store.Load()
	if err != nil {
		return nil, err
	}
	var out []ItemView
	for _, r := range st.Records {
		if r.SummaryStatus == stored.StatusDone {
			continue
		}
		out = append(out, toView(r))
		if len(out) >= limit {
			break
		}
	}
	return out, nil
}

func (s *Service) SetSummary(id int64, in SummaryInput) error {
	if id <= 0 {
		return invalid("id 不正确")
	}
	app := strings.TrimSpace(in.Application)
	pri := strings.TrimSpace(in.Principle)
	met := strings.TrimSpace(in.Metrics)
	lim := strings.TrimSpace(in.Limits)
	if app == "" || pri == "" || met == "" || lim == "" {
		return invalid("四维摘要不能为空")
	}
	now := time.Now()
	return s.store.Update(func(st *stored.State) error {
		for i := range st.Records {
			if st.Records[i].ID != id {
				continue
			}
			st.Records[i].Application = app
			st.Records[i].Principle = pri
			st.Records[i].Metrics = met
			st.Records[i].Limits = lim
			st.Records[i].SummaryStatus = stored.StatusDone
			st.Records[i].UpdatedAt = now
			return nil
		}
		return svcerr.ErrNotFound
	})
}

func (s *Service) SetSchedule(category, mode string, now time.Time) error {
	if !validCategory(category) {
		return invalid("分类不正确")
	}
	switch mode {
	case "off", "24h", "7d":
	default:
		return invalid("调度模式不正确")
	}
	return s.store.Update(func(st *stored.State) error {
		sch := st.Schedules[category]
		sch.Mode = mode
		if mode == "off" {
			sch.NextRunAt = time.Time{}
		} else {
			sch.NextRunAt = now.Add(interval(mode))
		}
		st.Schedules[category] = sch
		return nil
	})
}

func interval(mode string) time.Duration {
	switch mode {
	case "24h":
		return 24 * time.Hour
	case "7d":
		return 7 * 24 * time.Hour
	default:
		return 7 * 24 * time.Hour
	}
}

func (s *Service) Run(category string, now time.Time) (RunResult, error) {
	if category == "" {
		var last RunResult
		var firstErr error
		for _, cat := range Categories {
			r, err := s.Run(cat, now)
			if err != nil && firstErr == nil {
				firstErr = err
			}
			last = r
		}
		return last, firstErr
	}
	if !validCategory(category) {
		return RunResult{}, invalid("分类不正确")
	}
	s.mu.Lock()
	if s.busy[category] {
		s.mu.Unlock()
		return RunResult{}, ErrBusy
	}
	s.busy[category] = true
	s.mu.Unlock()
	defer func() {
		s.mu.Lock()
		delete(s.busy, category)
		s.mu.Unlock()
	}()

	st, err := s.store.Load()
	if err != nil {
		return RunResult{}, err
	}
	existing := map[string]struct{}{}
	for _, r := range st.Records {
		if r.Category == category && r.SourceKey != "" {
			existing[r.SourceKey] = struct{}{}
		}
	}
	entries, note, ferr := s.client.FetchCategory(category, MinPerCat, existing)
	res := RunResult{Category: category, Message: note}
	run := stored.Run{RanAt: now, Message: note}
	if ferr != nil && len(entries) == 0 {
		run.Message = ferr.Error()
		_ = s.store.Update(func(cur *stored.State) error {
			cur.Runs[category] = run
			return nil
		})
		return res, ferr
	}
	err = s.store.Update(func(cur *stored.State) error {
		index := map[string]struct{}{}
		for _, r := range cur.Records {
			if r.Category == category && r.SourceKey != "" {
				index[r.SourceKey] = struct{}{}
			}
		}
		added := 0
		skipped := 0
		for _, e := range entries {
			key := strings.TrimSpace(strings.ToLower(e.URL))
			if key == "" {
				skipped++
				continue
			}
			if _, ok := index[key]; ok {
				skipped++
				continue
			}
			if added >= MinPerCat {
				break
			}
			cur.NextID++
			cur.Records = append(cur.Records, stored.Record{
				ID: cur.NextID, Title: e.Title, Category: category, Side: e.Side,
				SourceName: e.SourceName, SourceURL: e.URL, SourceKey: key,
				FetchedAt: now, SummaryStatus: stored.StatusPending,
				CreatedAt: now, UpdatedAt: now,
			})
			index[key] = struct{}{}
			added++
		}
		run.OK = true
		run.Added = added
		run.Skipped = skipped
		if note != "" {
			run.Message = note
		}
		if ferr != nil && note == "" {
			run.Message = ferr.Error()
		}
		cur.Runs[category] = run
		res.Added = added
		res.Skipped = skipped
		res.Message = run.Message
		return nil
	})
	return res, err
}

func (s *Service) Tick(now time.Time) {
	st, err := s.store.Load()
	if err != nil {
		return
	}
	for _, cat := range Categories {
		sch := st.Schedules[cat]
		if sch.Mode == "off" || sch.Mode == "" || sch.NextRunAt.IsZero() || sch.NextRunAt.After(now) {
			continue
		}
		_, _ = s.Run(cat, now)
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
