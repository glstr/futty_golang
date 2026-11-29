package clipper

import (
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/glstr/futty_golang/back_end/infra/utils"
	"github.com/glstr/futty_golang/back_end/projects/common/service/svcerr"
	stored "github.com/glstr/futty_golang/back_end/projects/clipper/repo/clipper"
)

const FreeLimit = 50

type paramError struct{ msg string }

func (e paramError) Error() string { return e.msg }
func (e paramError) Unwrap() error { return svcerr.ErrParamInvalid }
func invalid(msg string) error     { return paramError{msg: msg} }

type Service struct {
	store *stored.FileStore
}

func New(dataDir string) *Service {
	dir := filepath.Join(dataDir, "clipper")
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

type ClipView struct {
	ID        int64  `json:"id"`
	URL       string `json:"url"`
	Title     string `json:"title"`
	Content   string `json:"content"`
	CreatedAt string `json:"created_at"`
}

type ListPage struct {
	Count     int        `json:"count"`
	FreeLimit int        `json:"free_limit"`
	IsPro     bool       `json:"is_pro"`
	Locked    bool       `json:"locked"`
	Items     []ClipView `json:"items"`
}

func toView(c stored.Clip) ClipView {
	return ClipView{
		ID: c.ID, URL: c.URL, Title: c.Title, Content: c.Content,
		CreatedAt: c.CreatedAt.Format(time.RFC3339),
	}
}

func (s *Service) List() (ListPage, error) {
	st, err := s.store.Load()
	if err != nil {
		return ListPage{}, err
	}
	items := make([]ClipView, 0, len(st.Clips))
	for i := len(st.Clips) - 1; i >= 0; i-- {
		items = append(items, toView(st.Clips[i]))
	}
	n := len(st.Clips)
	return ListPage{
		Count: n, FreeLimit: FreeLimit, IsPro: st.IsPro,
		Locked: !st.IsPro && n >= FreeLimit, Items: items,
	}, nil
}

type CreateInput struct {
	URL     string `json:"url"`
	Title   string `json:"title"`
	Content string `json:"content"`
}

func (s *Service) Create(in CreateInput) (ClipView, error) {
	in.URL = strings.TrimSpace(in.URL)
	in.Title = strings.TrimSpace(in.Title)
	if in.URL == "" && in.Title == "" && strings.TrimSpace(in.Content) == "" {
		return ClipView{}, invalid("请至少填写 URL、标题或正文")
	}
	if in.Title == "" {
		in.Title = in.URL
		if in.Title == "" {
			in.Title = "未命名剪藏"
		}
	}
	var out ClipView
	err := s.store.Update(func(st *stored.State) error {
		if !st.IsPro && len(st.Clips) >= FreeLimit {
			return invalid("已达免费上限 50 条，请开启 Pro 云同步")
		}
		st.NextID++
		now := time.Now()
		c := stored.Clip{
			ID: st.NextID, URL: in.URL, Title: in.Title, Content: in.Content, CreatedAt: now,
		}
		st.Clips = append(st.Clips, c)
		out = toView(c)
		return nil
	})
	return out, err
}

func (s *Service) Delete(id int64) error {
	return s.store.Update(func(st *stored.State) error {
		for i := range st.Clips {
			if st.Clips[i].ID != id {
				continue
			}
			st.Clips = append(st.Clips[:i], st.Clips[i+1:]...)
			return nil
		}
		return invalid("剪藏不存在")
	})
}

func (s *Service) SetPro(on bool) error {
	return s.store.Update(func(st *stored.State) error {
		st.IsPro = on
		return nil
	})
}
