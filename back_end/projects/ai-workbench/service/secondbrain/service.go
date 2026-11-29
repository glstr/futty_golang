package secondbrain

import (
	"crypto/rand"
	"encoding/hex"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/glstr/futty_golang/back_end/infra/utils"
	"github.com/glstr/futty_golang/back_end/projects/common/service/svcerr"
	stored "github.com/glstr/futty_golang/back_end/projects/ai-workbench/repo/secondbrain"
)

type paramError struct{ msg string }

func (e paramError) Error() string { return e.msg }
func (e paramError) Unwrap() error { return svcerr.ErrParamInvalid }
func invalid(msg string) error     { return paramError{msg: msg} }

type Service struct {
	store *stored.FileStore
}

func New(dataDir string) *Service {
	dir := filepath.Join(dataDir, "secondbrain")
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

type NoteView struct {
	ID         int64    `json:"id"`
	Title      string   `json:"title"`
	Body       string   `json:"body"`
	Tags       []string `json:"tags"`
	ShareToken string   `json:"share_token,omitempty"`
	CreatedAt  string   `json:"created_at"`
	UpdatedAt  string   `json:"updated_at"`
}

type ListPage struct {
	Credits int        `json:"credits"`
	Items   []NoteView `json:"items"`
}

func toView(n stored.Note) NoteView {
	tags := n.Tags
	if tags == nil {
		tags = []string{}
	}
	return NoteView{
		ID: n.ID, Title: n.Title, Body: n.Body, Tags: tags, ShareToken: n.ShareTok,
		CreatedAt: n.CreatedAt.Format(time.RFC3339), UpdatedAt: n.UpdatedAt.Format(time.RFC3339),
	}
}

func (s *Service) List(q, tag string) (ListPage, error) {
	st, err := s.store.Load()
	if err != nil {
		return ListPage{}, err
	}
	q = strings.ToLower(strings.TrimSpace(q))
	tag = strings.TrimSpace(tag)
	items := make([]NoteView, 0)
	for i := len(st.Notes) - 1; i >= 0; i-- {
		n := st.Notes[i]
		if tag != "" {
			ok := false
			for _, t := range n.Tags {
				if t == tag {
					ok = true
					break
				}
			}
			if !ok {
				continue
			}
		}
		if q != "" {
			blob := strings.ToLower(n.Title + " " + n.Body + " " + strings.Join(n.Tags, " "))
			if !strings.Contains(blob, q) {
				continue
			}
		}
		items = append(items, toView(n))
	}
	return ListPage{Credits: st.Credits, Items: items}, nil
}

type UpsertInput struct {
	Title string   `json:"title"`
	Body  string   `json:"body"`
	Tags  []string `json:"tags"`
}

func (s *Service) Create(in UpsertInput) (NoteView, error) {
	in.Title = strings.TrimSpace(in.Title)
	if in.Title == "" {
		return NoteView{}, invalid("标题不能为空")
	}
	if in.Tags == nil {
		in.Tags = []string{}
	}
	var out NoteView
	err := s.store.Update(func(st *stored.State) error {
		st.NextID++
		now := time.Now()
		n := stored.Note{
			ID: st.NextID, Title: in.Title, Body: in.Body, Tags: in.Tags,
			CreatedAt: now, UpdatedAt: now,
		}
		st.Notes = append(st.Notes, n)
		out = toView(n)
		return nil
	})
	return out, err
}

func (s *Service) Patch(id int64, in UpsertInput) (NoteView, error) {
	in.Title = strings.TrimSpace(in.Title)
	if in.Title == "" {
		return NoteView{}, invalid("标题不能为空")
	}
	var out NoteView
	err := s.store.Update(func(st *stored.State) error {
		for i := range st.Notes {
			if st.Notes[i].ID != id {
				continue
			}
			st.Notes[i].Title = in.Title
			st.Notes[i].Body = in.Body
			if in.Tags != nil {
				st.Notes[i].Tags = in.Tags
			}
			st.Notes[i].UpdatedAt = time.Now()
			out = toView(st.Notes[i])
			return nil
		}
		return invalid("笔记不存在")
	})
	return out, err
}

func (s *Service) Delete(id int64) error {
	return s.store.Update(func(st *stored.State) error {
		for i := range st.Notes {
			if st.Notes[i].ID != id {
				continue
			}
			st.Notes = append(st.Notes[:i], st.Notes[i+1:]...)
			return nil
		}
		return invalid("笔记不存在")
	})
}

func randTok() string {
	b := make([]byte, 12)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func (s *Service) Share(id int64) (NoteView, error) {
	var out NoteView
	err := s.store.Update(func(st *stored.State) error {
		for i := range st.Notes {
			if st.Notes[i].ID != id {
				continue
			}
			if st.Notes[i].ShareTok == "" {
				st.Notes[i].ShareTok = randTok()
			}
			out = toView(st.Notes[i])
			return nil
		}
		return invalid("笔记不存在")
	})
	return out, err
}

func (s *Service) GetByShare(token string) (NoteView, error) {
	st, err := s.store.Load()
	if err != nil {
		return NoteView{}, err
	}
	for _, n := range st.Notes {
		if n.ShareTok != "" && n.ShareTok == token {
			return toView(n), nil
		}
	}
	return NoteView{}, invalid("分享链接无效")
}
