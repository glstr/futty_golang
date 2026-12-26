package db

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"

	"github.com/glstr/futty_golang/back_end/infra/utils"
	contentconst "github.com/glstr/futty_golang/back_end/projects/drama_walker/content/const"
	"github.com/glstr/futty_golang/back_end/projects/drama_walker/content/repo/model"
)

type catalogFile struct {
	Items []model.Item `json:"items"`
}

type CatalogService struct {
	once  sync.Once
	items []model.Item
	err   error
}

var defaultCatalog = &CatalogService{}

func GetCatalogService() *CatalogService { return defaultCatalog }

func fillCounts(it *model.Item) {
	switch it.Type {
	case "novel":
		it.ChapterCount = len(it.Chapters)
	case "video":
		if len(it.Episodes) > 0 {
			it.EpisodeCount = len(it.Episodes)
		}
	case "comic":
		if len(it.Episodes) > 0 {
			it.EpisodeCount = len(it.Episodes)
			n := 0
			for _, ep := range it.Episodes {
				n += len(ep.Pages)
			}
			it.PageCount = n
		} else {
			it.PageCount = len(it.Pages)
		}
	}
	if it.Type == "video" {
		normalizeShortDrama(it)
	}
}

// normalizeShortDrama 按序号套免费钩子：前 free_count 集免费，其后为金币集。
// 缺省 free_count=3；付费集未标价时金币价为 10。历史 vip 标记在付费区间内改为可金币解锁。
func normalizeShortDrama(it *model.Item) {
	n := it.FreeCount
	if n <= 0 {
		n = 3
	}
	it.FreeCount = n
	for i := range it.Episodes {
		ep := &it.Episodes[i]
		if i+1 <= n {
			ep.Access = "free"
			ep.CoinPrice = 0
			continue
		}
		if ep.CoinPrice <= 0 {
			ep.CoinPrice = 10
		}
		ep.Access = "coin"
	}
}

func (s *CatalogService) load() {
	s.once.Do(func() {
		root, err := utils.FindProjectRoot()
		if err != nil {
			s.err = err
			return
		}
		path := filepath.Join(root, "data", "gldrama", "catalog.json")
		b, err := os.ReadFile(path)
		if err != nil {
			s.err = err
			return
		}
		var f catalogFile
		if err := json.Unmarshal(b, &f); err != nil {
			s.err = err
			return
		}
		for i := range f.Items {
			fillCounts(&f.Items[i])
		}
		s.items = f.Items
	})
}

func (s *CatalogService) List(typ, q string) ([]model.Item, error) {
	s.load()
	if s.err != nil {
		return nil, s.err
	}
	typ = strings.TrimSpace(strings.ToLower(typ))
	q = strings.TrimSpace(strings.ToLower(q))
	out := make([]model.Item, 0, len(s.items))
	for _, it := range s.items {
		if typ != "" && it.Type != typ {
			continue
		}
		if q != "" {
			blob := strings.ToLower(it.Title + " " + it.Summary + " " + strings.Join(it.Tags, " "))
			if !strings.Contains(blob, q) {
				continue
			}
		}
		sum := it
		fillCounts(&sum)
		sum.Chapters = nil
		sum.Pages = nil
		sum.Episodes = nil
		out = append(out, sum)
	}
	return out, nil
}

// ListPage 在 List 过滤结果上可选按 heat 排序后再切片。limit<=0 时返回从 offset 起的剩余条目。
func (s *CatalogService) ListPage(typ, q, sortKey string, offset, limit int) ([]model.Item, int, error) {
	items, err := s.List(typ, q)
	if err != nil {
		return nil, 0, err
	}
	if sortKey == "heat" {
		sort.SliceStable(items, func(i, j int) bool {
			return items[i].Heat > items[j].Heat
		})
	}
	total := len(items)
	if offset < 0 {
		offset = 0
	}
	if offset >= total {
		return []model.Item{}, total, nil
	}
	end := total
	if limit > 0 {
		end = offset + limit
		if end > total {
			end = total
		}
	}
	return items[offset:end], total, nil
}

func (s *CatalogService) Detail(typ, id string) (*model.Item, error) {
	s.load()
	if s.err != nil {
		return nil, s.err
	}
	typ = strings.TrimSpace(strings.ToLower(typ))
	id = strings.TrimSpace(id)
	if typ == "" || id == "" {
		return nil, contentconst.ErrParamInvalid
	}
	if typ != "video" && typ != "novel" && typ != "comic" {
		return nil, contentconst.ErrParamInvalid
	}
	for i := range s.items {
		it := s.items[i]
		if it.ID != id {
			continue
		}
		if it.Type != typ {
			return nil, contentconst.ErrBadType
		}
		cp := it
		fillCounts(&cp)
		return &cp, nil
	}
	return nil, contentconst.ErrNotFound
}
