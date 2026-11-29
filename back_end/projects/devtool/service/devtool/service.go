package devtool

import (
	"crypto/rand"
	"encoding/hex"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/glstr/futty_golang/back_end/infra/utils"
	"github.com/glstr/futty_golang/back_end/projects/common/service/svcerr"
	stored "github.com/glstr/futty_golang/back_end/projects/devtool/repo/devtool"
)

type paramError struct{ msg string }

func (e paramError) Error() string { return e.msg }
func (e paramError) Unwrap() error { return svcerr.ErrParamInvalid }
func invalid(msg string) error     { return paramError{msg: msg} }

type Service struct {
	store *stored.FileStore
}

func New(dataDir string) *Service {
	dir := filepath.Join(dataDir, "devtool")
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

func genKey() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return "dt_" + hex.EncodeToString(b)
}

type UsageView struct {
	APIKey     string `json:"api_key"`
	UsageDate  string `json:"usage_date"`
	UsageCount int    `json:"usage_count"`
	DailyQuota int    `json:"daily_quota"`
	Remaining  int    `json:"remaining"`
}

func (s *Service) EnsureKey() (UsageView, error) {
	var out UsageView
	err := s.store.Update(func(st *stored.State) error {
		if st.APIKey == "" {
			st.APIKey = genKey()
		}
		today := time.Now().Format("2006-01-02")
		if st.UsageDate != today {
			st.UsageDate = today
			st.UsageCount = 0
		}
		out = usageFrom(st)
		return nil
	})
	return out, err
}

func usageFrom(st *stored.State) UsageView {
	rem := st.DailyQuota - st.UsageCount
	if rem < 0 {
		rem = 0
	}
	return UsageView{
		APIKey: st.APIKey, UsageDate: st.UsageDate, UsageCount: st.UsageCount,
		DailyQuota: st.DailyQuota, Remaining: rem,
	}
}

func (s *Service) Usage() (UsageView, error) {
	return s.EnsureKey()
}

type ConvertResult struct {
	HTML  string    `json:"html"`
	Usage UsageView `json:"usage"`
}

var (
	reH1   = regexp.MustCompile(`(?m)^# (.+)$`)
	reH2   = regexp.MustCompile(`(?m)^## (.+)$`)
	reH3   = regexp.MustCompile(`(?m)^### (.+)$`)
	reBold = regexp.MustCompile(`\*\*(.+?)\*\*`)
	reCode = regexp.MustCompile("`([^`]+)`")
	reLink = regexp.MustCompile(`\[([^\]]+)\]\(([^)]+)\)`)
)

func mdToHTML(md string) string {
	lines := strings.Split(md, "\n")
	var b strings.Builder
	inList := false
	flushList := func() {
		if inList {
			b.WriteString("</ul>\n")
			inList = false
		}
	}
	for _, line := range lines {
		trim := strings.TrimSpace(line)
		if strings.HasPrefix(trim, "- ") || strings.HasPrefix(trim, "* ") {
			if !inList {
				b.WriteString("<ul>\n")
				inList = true
			}
			item := inline(trim[2:])
			b.WriteString("<li>" + item + "</li>\n")
			continue
		}
		flushList()
		if trim == "" {
			continue
		}
		switch {
		case strings.HasPrefix(trim, "### "):
			b.WriteString("<h3>" + inline(trim[4:]) + "</h3>\n")
		case strings.HasPrefix(trim, "## "):
			b.WriteString("<h2>" + inline(trim[3:]) + "</h2>\n")
		case strings.HasPrefix(trim, "# "):
			b.WriteString("<h1>" + inline(trim[2:]) + "</h1>\n")
		default:
			b.WriteString("<p>" + inline(trim) + "</p>\n")
		}
	}
	flushList()
	_ = reH1
	_ = reH2
	_ = reH3
	return b.String()
}

func inline(s string) string {
	s = reBold.ReplaceAllString(s, "<strong>$1</strong>")
	s = reCode.ReplaceAllString(s, "<code>$1</code>")
	s = reLink.ReplaceAllString(s, `<a href="$2">$1</a>`)
	return s
}

func (s *Service) Convert(markdown, apiKey string) (ConvertResult, error) {
	var out ConvertResult
	err := s.store.Update(func(st *stored.State) error {
		if st.APIKey == "" {
			st.APIKey = genKey()
		}
		if apiKey != "" && apiKey != st.APIKey {
			return invalid("API Key 无效")
		}
		today := time.Now().Format("2006-01-02")
		if st.UsageDate != today {
			st.UsageDate = today
			st.UsageCount = 0
		}
		if st.UsageCount >= st.DailyQuota {
			return invalid("已达今日免费额度 100 次")
		}
		st.UsageCount++
		out.HTML = mdToHTML(markdown)
		out.Usage = usageFrom(st)
		return nil
	})
	return out, err
}
