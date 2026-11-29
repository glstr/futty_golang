package newsletter

import (
	"fmt"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/glstr/futty_golang/back_end/infra/utils"
	"github.com/glstr/futty_golang/back_end/projects/common/service/svcerr"
	stored "github.com/glstr/futty_golang/back_end/projects/newsletter/repo/newsletter"
)

type paramError struct{ msg string }

func (e paramError) Error() string { return e.msg }
func (e paramError) Unwrap() error { return svcerr.ErrParamInvalid }
func invalid(msg string) error     { return paramError{msg: msg} }

type Service struct {
	store *stored.FileStore
}

func New(dataDir string) *Service {
	dir := filepath.Join(dataDir, "newsletter")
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

type ArticleView struct {
	ID          int64  `json:"id"`
	Title       string `json:"title"`
	Body        string `json:"body"`
	Excerpt     string `json:"excerpt"`
	Topic       string `json:"topic"`
	Status      string `json:"status"`
	Paid        bool   `json:"paid"`
	Paywalled   bool   `json:"paywalled"`
	CreatedAt   string `json:"created_at"`
	UpdatedAt   string `json:"updated_at"`
	PublishedAt string `json:"published_at,omitempty"`
}

type ListPage struct {
	Items       []ArticleView `json:"items"`
	SubCount    int           `json:"subscriber_count"`
	Topics      []string      `json:"topics"`
}

func toView(a stored.Article, full bool) ArticleView {
	v := ArticleView{
		ID: a.ID, Title: a.Title, Excerpt: a.Excerpt, Topic: a.Topic,
		Status: a.Status, Paid: a.Paid,
		CreatedAt: a.CreatedAt.Format(time.RFC3339), UpdatedAt: a.UpdatedAt.Format(time.RFC3339),
	}
	if a.PublishedAt != nil {
		v.PublishedAt = a.PublishedAt.Format(time.RFC3339)
	}
	if a.Excerpt == "" && a.Body != "" {
		r := []rune(a.Body)
		if len(r) > 120 {
			v.Excerpt = string(r[:120]) + "…"
		} else {
			v.Excerpt = a.Body
		}
	}
	if full || !a.Paid {
		v.Body = a.Body
		v.Paywalled = false
	} else {
		v.Body = v.Excerpt
		v.Paywalled = true
	}
	return v
}

func (s *Service) List(includeDraft bool, topic string) (ListPage, error) {
	st, err := s.store.Load()
	if err != nil {
		return ListPage{}, err
	}
	topic = strings.TrimSpace(topic)
	topicSet := map[string]struct{}{}
	items := make([]ArticleView, 0)
	for i := len(st.Articles) - 1; i >= 0; i-- {
		a := st.Articles[i]
		if a.Topic != "" {
			topicSet[a.Topic] = struct{}{}
		}
		if !includeDraft && a.Status != "published" {
			continue
		}
		if topic != "" && a.Topic != topic {
			continue
		}
		items = append(items, toView(a, includeDraft))
	}
	topics := make([]string, 0, len(topicSet))
	for t := range topicSet {
		topics = append(topics, t)
	}
	return ListPage{Items: items, SubCount: len(st.Subscribers), Topics: topics}, nil
}

func (s *Service) Detail(id int64, author bool) (ArticleView, error) {
	st, err := s.store.Load()
	if err != nil {
		return ArticleView{}, err
	}
	for _, a := range st.Articles {
		if a.ID == id {
			if !author && a.Status != "published" {
				return ArticleView{}, invalid("文章未发布")
			}
			return toView(a, author), nil
		}
	}
	return ArticleView{}, invalid("文章不存在")
}

type SaveInput struct {
	ID      int64  `json:"id"`
	Title   string `json:"title"`
	Body    string `json:"body"`
	Excerpt string `json:"excerpt"`
	Topic   string `json:"topic"`
	Paid    bool   `json:"paid"`
}

func (s *Service) Save(in SaveInput) (ArticleView, error) {
	in.Title = strings.TrimSpace(in.Title)
	if in.Title == "" {
		return ArticleView{}, invalid("标题不能为空")
	}
	var out ArticleView
	err := s.store.Update(func(st *stored.State) error {
		now := time.Now()
		if in.ID == 0 {
			st.NextID++
			a := stored.Article{
				ID: st.NextID, Title: in.Title, Body: in.Body, Excerpt: in.Excerpt,
				Topic: in.Topic, Status: "draft", Paid: in.Paid, CreatedAt: now, UpdatedAt: now,
			}
			st.Articles = append(st.Articles, a)
			out = toView(a, true)
			return nil
		}
		for i := range st.Articles {
			if st.Articles[i].ID != in.ID {
				continue
			}
			st.Articles[i].Title = in.Title
			st.Articles[i].Body = in.Body
			st.Articles[i].Excerpt = in.Excerpt
			st.Articles[i].Topic = in.Topic
			st.Articles[i].Paid = in.Paid
			st.Articles[i].UpdatedAt = now
			out = toView(st.Articles[i], true)
			return nil
		}
		return invalid("文章不存在")
	})
	return out, err
}

func (s *Service) Publish(id int64) (ArticleView, error) {
	var out ArticleView
	err := s.store.Update(func(st *stored.State) error {
		for i := range st.Articles {
			if st.Articles[i].ID != id {
				continue
			}
			now := time.Now()
			st.Articles[i].Status = "published"
			st.Articles[i].PublishedAt = &now
			st.Articles[i].UpdatedAt = now
			out = toView(st.Articles[i], true)
			return nil
		}
		return invalid("文章不存在")
	})
	return out, err
}

func (s *Service) Subscribe(email string) error {
	email = strings.TrimSpace(strings.ToLower(email))
	if email == "" || !strings.Contains(email, "@") {
		return invalid("邮箱无效")
	}
	return s.store.Update(func(st *stored.State) error {
		for _, sub := range st.Subscribers {
			if sub.Email == email {
				return nil
			}
		}
		st.Subscribers = append(st.Subscribers, stored.Subscriber{Email: email, CreatedAt: time.Now()})
		return nil
	})
}

func (s *Service) RSS() (string, error) {
	st, err := s.store.Load()
	if err != nil {
		return "", err
	}
	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n")
	b.WriteString(`<rss version="2.0"><channel>` + "\n")
	b.WriteString("<title>Snow Newsletter</title>\n")
	b.WriteString("<description>Local newsletter feed</description>\n")
	for i := len(st.Articles) - 1; i >= 0; i-- {
		a := st.Articles[i]
		if a.Status != "published" {
			continue
		}
		desc := a.Excerpt
		if desc == "" {
			desc = toView(a, false).Excerpt
		}
		b.WriteString("<item>\n")
		b.WriteString("<title>" + xmlEscape(a.Title) + "</title>\n")
		b.WriteString("<description>" + xmlEscape(desc) + "</description>\n")
		b.WriteString(fmt.Sprintf("<guid>newsletter-%d</guid>\n", a.ID))
		if a.PublishedAt != nil {
			b.WriteString("<pubDate>" + a.PublishedAt.Format(time.RFC1123Z) + "</pubDate>\n")
		}
		b.WriteString("</item>\n")
	}
	b.WriteString("</channel></rss>\n")
	return b.String(), nil
}

func xmlEscape(s string) string {
	r := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;", "'", "&apos;")
	return r.Replace(s)
}
