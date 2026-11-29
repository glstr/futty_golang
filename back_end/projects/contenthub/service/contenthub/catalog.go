package contenthub

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/glstr/futty_golang/back_end/infra/utils"
)

var (
	ErrNotFound     = errors.New("内容不存在")
	ErrBadType      = errors.New("内容类型不匹配")
	ErrParamInvalid = errors.New("参数无效")
)

type Chapter struct {
	ID        string `json:"id"`
	Title     string `json:"title"`
	Content   string `json:"content"`
	Access    string `json:"access,omitempty"` // free | coin | vip
	CoinPrice int    `json:"coin_price,omitempty"`
}

type ComicPage struct {
	ID        string `json:"id"`
	Title     string `json:"title"`
	ImageURL  string `json:"image_url"`
	Access    string `json:"access,omitempty"`
	CoinPrice int    `json:"coin_price,omitempty"`
}

type Episode struct {
	ID          string      `json:"id"`
	Title       string      `json:"title"`
	PlayURL     string      `json:"play_url,omitempty"`
	Access      string      `json:"access,omitempty"`
	CoinPrice   int         `json:"coin_price,omitempty"`
	DurationSec int         `json:"duration_sec,omitempty"`
	Pages       []ComicPage `json:"pages,omitempty"`
}

type Item struct {
	ID           string      `json:"id"`
	Type         string      `json:"type"` // video | novel | comic
	Genre        string      `json:"genre,omitempty"` // short_drama | short | long | series
	Heat         int         `json:"heat,omitempty"`
	Title        string      `json:"title"`
	CoverURL     string      `json:"cover_url"`
	Summary      string      `json:"summary"`
	DurationSec  int         `json:"duration_sec,omitempty"`
	PlayURL      string      `json:"play_url,omitempty"`
	Access       string      `json:"access,omitempty"`
	CoinPrice    int         `json:"coin_price,omitempty"`
	Tags         []string    `json:"tags,omitempty"`
	ReleasedAt   string      `json:"released_at,omitempty"`
	Chapters     []Chapter   `json:"chapters,omitempty"`
	ChapterCount int         `json:"chapter_count,omitempty"`
	Pages        []ComicPage `json:"pages,omitempty"`
	PageCount    int         `json:"page_count,omitempty"`
	Episodes     []Episode   `json:"episodes,omitempty"`
	EpisodeCount int         `json:"episode_count,omitempty"`
	FreeCount    int         `json:"free_count,omitempty"`
}

type catalogFile struct {
	Items []Item `json:"items"`
}

type CatalogService struct {
	once  sync.Once
	items []Item
	err   error
}

var defaultCatalog = &CatalogService{}

func GetCatalogService() *CatalogService { return defaultCatalog }

func fillCounts(it *Item) {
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
func normalizeShortDrama(it *Item) {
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
		path := filepath.Join(root, "data", "content_hub", "catalog.json")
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

func (s *CatalogService) List(typ, q string) ([]Item, error) {
	s.load()
	if s.err != nil {
		return nil, s.err
	}
	typ = strings.TrimSpace(strings.ToLower(typ))
	q = strings.TrimSpace(strings.ToLower(q))
	out := make([]Item, 0, len(s.items))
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

func (s *CatalogService) Detail(typ, id string) (*Item, error) {
	s.load()
	if s.err != nil {
		return nil, s.err
	}
	typ = strings.TrimSpace(strings.ToLower(typ))
	id = strings.TrimSpace(id)
	if typ == "" || id == "" {
		return nil, ErrParamInvalid
	}
	if typ != "video" && typ != "novel" && typ != "comic" {
		return nil, ErrParamInvalid
	}
	for i := range s.items {
		it := s.items[i]
		if it.ID != id {
			continue
		}
		if it.Type != typ {
			return nil, ErrBadType
		}
		cp := it
		fillCounts(&cp)
		return &cp, nil
	}
	return nil, ErrNotFound
}
