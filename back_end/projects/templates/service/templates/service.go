package templates

import (
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/glstr/futty_golang/back_end/infra/utils"
	"github.com/glstr/futty_golang/back_end/projects/common/service/svcerr"
	stored "github.com/glstr/futty_golang/back_end/projects/templates/repo/templates"
)

type paramError struct{ msg string }

func (e paramError) Error() string { return e.msg }
func (e paramError) Unwrap() error { return svcerr.ErrParamInvalid }
func invalid(msg string) error     { return paramError{msg: msg} }

var catalog = []stored.CatalogItem{
	{ID: "meeting-notes", Title: "会议纪要模板", Description: "议程、决议、待办三栏", Tier: "free", File: "meeting-notes.md"},
	{ID: "prd-outline", Title: "PRD 大纲", Description: "背景、场景、功能列表骨架", Tier: "free", File: "prd-outline.md"},
	{ID: "weekly-report", Title: "周报全文包", Description: "完整周报结构与示例", Tier: "paid", File: "weekly-report.md"},
}

type Service struct {
	store *stored.FileStore
}

func New(dataDir string) *Service {
	dir := filepath.Join(dataDir, "templates")
	return &Service{store: stored.NewFileStore(filepath.Join(dir, "state.json"), dir)}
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
	ID          string `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Tier        string `json:"tier"`
	Unlocked    bool   `json:"unlocked"`
}

type ListPage struct {
	HasPack bool       `json:"has_pack"`
	Items   []ItemView `json:"items"`
}

func (s *Service) isUnlocked(st stored.State, id, tier string) bool {
	if tier == "free" {
		return true
	}
	if st.HasPack {
		return true
	}
	for _, u := range st.Unlocked {
		if u == id {
			return true
		}
	}
	return false
}

func (s *Service) List() (ListPage, error) {
	st, err := s.store.Load()
	if err != nil {
		return ListPage{}, err
	}
	items := make([]ItemView, 0, len(catalog))
	for _, c := range catalog {
		items = append(items, ItemView{
			ID: c.ID, Title: c.Title, Description: c.Description, Tier: c.Tier,
			Unlocked: s.isUnlocked(st, c.ID, c.Tier),
		})
	}
	return ListPage{HasPack: st.HasPack, Items: items}, nil
}

func (s *Service) Detail(id string) (ItemView, string, error) {
	st, err := s.store.Load()
	if err != nil {
		return ItemView{}, "", err
	}
	for _, c := range catalog {
		if c.ID != id {
			continue
		}
		v := ItemView{
			ID: c.ID, Title: c.Title, Description: c.Description, Tier: c.Tier,
			Unlocked: s.isUnlocked(st, c.ID, c.Tier),
		}
		preview := ""
		if v.Unlocked {
			b, _ := os.ReadFile(filepath.Join(s.store.DataDir(), c.File))
			preview = string(b)
		} else {
			preview = "（付费模板，解锁后可下载全文）"
		}
		return v, preview, nil
	}
	return ItemView{}, "", invalid("模板不存在")
}

func (s *Service) Unlock(id string, fullPack bool) error {
	return s.store.Update(func(st *stored.State) error {
		if fullPack {
			st.HasPack = true
			return nil
		}
		found := false
		for _, c := range catalog {
			if c.ID == id {
				found = true
				break
			}
		}
		if !found {
			return invalid("模板不存在")
		}
		for _, u := range st.Unlocked {
			if u == id {
				return nil
			}
		}
		st.Unlocked = append(st.Unlocked, id)
		return nil
	})
}

func (s *Service) Download(id string) (string, string, error) {
	st, err := s.store.Load()
	if err != nil {
		return "", "", err
	}
	for _, c := range catalog {
		if c.ID != id {
			continue
		}
		if !s.isUnlocked(st, c.ID, c.Tier) {
			return "", "", invalid("未解锁，请先购买或开通完整包")
		}
		b, err := os.ReadFile(filepath.Join(s.store.DataDir(), c.File))
		if err != nil {
			return "", "", invalid("模板文件缺失")
		}
		name := c.File
		if !strings.HasSuffix(name, ".md") {
			name += ".md"
		}
		return name, string(b), nil
	}
	return "", "", invalid("模板不存在")
}
