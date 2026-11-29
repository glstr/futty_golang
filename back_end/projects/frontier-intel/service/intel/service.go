package intel

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/glstr/futty_golang/back_end/infra/utils"
	"github.com/glstr/futty_golang/back_end/projects/common/service/svcerr"
	stored "github.com/glstr/futty_golang/back_end/projects/frontier-intel/repo/intel"
)

const FreeDailyLimit = 3

type paramError struct{ msg string }

func (e paramError) Error() string { return e.msg }
func (e paramError) Unwrap() error { return svcerr.ErrParamInvalid }
func invalid(msg string) error     { return paramError{msg: msg} }

type Service struct {
	store  *stored.FileStore
	client *http.Client
}

func New(dataDir string) *Service {
	dir := filepath.Join(dataDir, "intel")
	return &Service{
		store:  stored.NewFileStore(filepath.Join(dir, "state.json")),
		client: &http.Client{Timeout: 8 * time.Second},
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

type RuleView struct {
	ID        int64  `json:"id"`
	Keyword   string `json:"keyword"`
	Enabled   bool   `json:"enabled"`
	CreatedAt string `json:"created_at"`
}

type ItemView struct {
	ID        int64  `json:"id"`
	Title     string `json:"title"`
	Summary   string `json:"summary"`
	SourceURL string `json:"source_url"`
	Keyword   string `json:"keyword"`
	FetchedAt string `json:"fetched_at"`
}

type ListPage struct {
	Items         []ItemView `json:"items"`
	Rules         []RuleView `json:"rules"`
	IsPro         bool       `json:"is_pro"`
	TodayNew      int        `json:"today_new"`
	FreeDailyLimit int       `json:"free_daily_limit"`
	Locked        bool       `json:"locked"`
}

func toRule(r stored.Rule) RuleView {
	return RuleView{ID: r.ID, Keyword: r.Keyword, Enabled: r.Enabled, CreatedAt: r.CreatedAt.Format(time.RFC3339)}
}

func toItem(it stored.Item) ItemView {
	return ItemView{
		ID: it.ID, Title: it.Title, Summary: it.Summary, SourceURL: it.SourceURL,
		Keyword: it.Keyword, FetchedAt: it.FetchedAt.Format(time.RFC3339),
	}
}

func sameDay(a, b time.Time) bool {
	ay, am, ad := a.In(time.Local).Date()
	by, bm, bd := b.In(time.Local).Date()
	return ay == by && am == bm && ad == bd
}

func (s *Service) List() (ListPage, error) {
	st, err := s.store.Load()
	if err != nil {
		return ListPage{}, err
	}
	now := time.Now()
	today := 0
	items := make([]ItemView, 0, len(st.Items))
	for i := len(st.Items) - 1; i >= 0; i-- {
		it := st.Items[i]
		if sameDay(it.FetchedAt, now) {
			today++
		}
		items = append(items, toItem(it))
	}
	rules := make([]RuleView, 0, len(st.Rules))
	for _, r := range st.Rules {
		rules = append(rules, toRule(r))
	}
	locked := !st.IsPro && today >= FreeDailyLimit
	return ListPage{
		Items: items, Rules: rules, IsPro: st.IsPro,
		TodayNew: today, FreeDailyLimit: FreeDailyLimit, Locked: locked,
	}, nil
}

func (s *Service) CreateRule(keyword string) (RuleView, error) {
	keyword = strings.TrimSpace(strings.ToLower(keyword))
	if keyword == "" {
		return RuleView{}, invalid("关键词不能为空")
	}
	var out RuleView
	err := s.store.Update(func(st *stored.State) error {
		for _, r := range st.Rules {
			if strings.EqualFold(r.Keyword, keyword) {
				return invalid("关键词已存在")
			}
		}
		st.NextRuleID++
		r := stored.Rule{ID: st.NextRuleID, Keyword: keyword, Enabled: true, CreatedAt: time.Now()}
		st.Rules = append(st.Rules, r)
		out = toRule(r)
		return nil
	})
	return out, err
}

func (s *Service) UpdateRule(id int64, keyword string, enabled bool) error {
	return s.store.Update(func(st *stored.State) error {
		for i := range st.Rules {
			if st.Rules[i].ID != id {
				continue
			}
			if kw := strings.TrimSpace(keyword); kw != "" {
				st.Rules[i].Keyword = strings.ToLower(kw)
			}
			st.Rules[i].Enabled = enabled
			return nil
		}
		return invalid("规则不存在")
	})
}

func (s *Service) DeleteRule(id int64) error {
	return s.store.Update(func(st *stored.State) error {
		for i := range st.Rules {
			if st.Rules[i].ID != id {
				continue
			}
			st.Rules = append(st.Rules[:i], st.Rules[i+1:]...)
			return nil
		}
		return invalid("规则不存在")
	})
}

type RunResult struct {
	Added   int    `json:"added"`
	Message string `json:"message"`
}

func (s *Service) Run() (RunResult, error) {
	st, err := s.store.Load()
	if err != nil {
		return RunResult{}, err
	}
	now := time.Now()
	today := 0
	for _, it := range st.Items {
		if sameDay(it.FetchedAt, now) {
			today++
		}
	}
	if !st.IsPro && today >= FreeDailyLimit {
		return RunResult{}, invalid(fmt.Sprintf("今日免费额度 %d 条已用完，请开启 Pro", FreeDailyLimit))
	}

	cands := []candidate{}
	for _, r := range st.Rules {
		if !r.Enabled {
			continue
		}
		fetched, note := s.fetchHN(r.Keyword)
		if note != "" && len(fetched) == 0 {
			cands = append(cands, candidate{
				Title:   fmt.Sprintf("[seed] %s 情报快讯", r.Keyword),
				Summary: "离线种子：未拉到公开源时写入本地示例。",
				URL:     "https://news.ycombinator.com/",
				Keyword: r.Keyword,
			})
			continue
		}
		cands = append(cands, fetched...)
	}
	if len(cands) == 0 {
		return RunResult{Message: "无启用规则或无可写入条目"}, nil
	}

	added := 0
	err = s.store.Update(func(cur *stored.State) error {
		exist := map[string]struct{}{}
		for _, it := range cur.Items {
			exist[strings.ToLower(it.SourceURL+"|"+it.Title)] = struct{}{}
		}
		todayNow := 0
		for _, it := range cur.Items {
			if sameDay(it.FetchedAt, now) {
				todayNow++
			}
		}
		for _, c := range cands {
			if !cur.IsPro && todayNow >= FreeDailyLimit {
				break
			}
			key := strings.ToLower(c.URL + "|" + c.Title)
			if _, ok := exist[key]; ok {
				continue
			}
			cur.NextItemID++
			cur.Items = append(cur.Items, stored.Item{
				ID: cur.NextItemID, Title: c.Title, Summary: c.Summary,
				SourceURL: c.URL, Keyword: c.Keyword, FetchedAt: now,
			})
			exist[key] = struct{}{}
			todayNow++
			added++
		}
		return nil
	})
	msg := fmt.Sprintf("新增 %d 条", added)
	return RunResult{Added: added, Message: msg}, err
}

type candidate struct {
	Title, Summary, URL, Keyword string
}

func (s *Service) fetchHN(keyword string) ([]candidate, string) {
	type hit struct {
		Title    string `json:"title"`
		URL      string `json:"url"`
		ObjectID string `json:"objectID"`
	}
	type resp struct {
		Hits []hit `json:"hits"`
	}
	out := []candidate{}
	reqURL := "https://hn.algolia.com/api/v1/search?tags=story&hitsPerPage=3&query=" + strings.ReplaceAll(keyword, " ", "+")
	res, err := s.client.Get(reqURL)
	if err != nil {
		return out, "hn unreachable"
	}
	defer res.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	if res.StatusCode >= 300 {
		return out, "hn status"
	}
	var parsed resp
	if json.Unmarshal(body, &parsed) != nil {
		return out, "hn parse"
	}
	for _, h := range parsed.Hits {
		u := h.URL
		if u == "" {
			u = "https://news.ycombinator.com/item?id=" + h.ObjectID
		}
		title := h.Title
		if title == "" {
			continue
		}
		out = append(out, candidate{
			Title: title, Summary: "HN: " + keyword, URL: u, Keyword: keyword,
		})
	}
	return out, ""
}

func (s *Service) SetPro(on bool) error {
	return s.store.Update(func(st *stored.State) error {
		st.IsPro = on
		return nil
	})
}
