package blog

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/glstr/futty_golang/back_end/infra/global"
	data "github.com/glstr/futty_golang/back_end/projects/blog/repo/blog"
	"github.com/glstr/futty_golang/back_end/projects/common/service/svcerr"
)

type SaveReq struct {
	ID          uint64 `json:"id"`
	Title       string `json:"title"`
	Subtitle    string `json:"subtitle"`
	CoverURL    string `json:"cover_url"`
	ContentJSON string `json:"content_json"`
}

type IDReq struct {
	ID uint64 `json:"id"`
}

type RestoreReq struct {
	ID         uint64 `json:"id"`
	RevisionID uint64 `json:"revision_id"`
}

type ReadingUpsertReq struct {
	PostID      uint64 `json:"post_id"`
	ProgressPct int    `json:"progress_pct"`
	DeviceKey   string `json:"device_key"`
}

type ViewReq struct {
	PostID    uint64 `json:"post_id"`
	DeviceKey string `json:"device_key"`
}

type PostView struct {
	ID          uint64 `json:"id"`
	Slug        string `json:"slug"`
	Title       string `json:"title"`
	Subtitle    string `json:"subtitle"`
	CoverURL    string `json:"cover_url"`
	ContentJSON string `json:"content_json,omitempty"`
	Status      string `json:"status"`
	PublishedAt uint64 `json:"published_at"`
	WordCount   int    `json:"word_count"`
	ReadMinutes int    `json:"read_minutes"`
	PV          uint64 `json:"pv"`
	IsAuthor    bool   `json:"is_author"`
	UpdatedAt   uint64 `json:"updated_at"`
	CreatedAt   uint64 `json:"created_at"`
}

type ListResp struct {
	List []*PostView `json:"list"`
}

type OKResp struct {
	Success bool      `json:"success"`
	Post    *PostView `json:"post,omitempty"`
}

type RevisionView struct {
	ID         uint64 `json:"id"`
	RevisionNo int    `json:"revision_no"`
	Title      string `json:"title"`
	CreatedAt  uint64 `json:"created_at"`
}

type RevisionsResp struct {
	List []*RevisionView `json:"list"`
}

type ReadingView struct {
	PostID      uint64 `json:"post_id"`
	Title       string `json:"title"`
	CoverURL    string `json:"cover_url"`
	ProgressPct int    `json:"progress_pct"`
	LastReadAt  uint64 `json:"last_read_at"`
	Status      string `json:"status"`
}

type ReadingListResp struct {
	List []*ReadingView `json:"list"`
}

type StatsResp struct {
	PostID   uint64 `json:"post_id"`
	PV       uint64 `json:"pv"`
	UVToday  uint64 `json:"uv_today"`
	UV7d     uint64 `json:"uv_7d"`
	UV30d    uint64 `json:"uv_30d"`
}

type BlogService interface {
	InitSchema() error
	List(viewerUserID uint64) (*ListResp, error)
	Detail(viewerUserID, id uint64) (*PostView, error)
	Save(authorID uint64, req *SaveReq) (*OKResp, error)
	Publish(authorID, id uint64) (*OKResp, error)
	Unpublish(authorID, id uint64) (*OKResp, error)
	Delete(authorID, id uint64) (*OKResp, error)
	Revisions(authorID, id uint64) (*RevisionsResp, error)
	Restore(authorID uint64, req *RestoreReq) (*OKResp, error)
	UpsertReading(userID uint64, req *ReadingUpsertReq) (*OKResp, error)
	ListReading(userID uint64, deviceKey string) (*ReadingListResp, error)
	RecordView(userID uint64, req *ViewReq) (*OKResp, error)
	Stats(authorID, id uint64) (*StatsResp, error)
}

var (
	blogOnce sync.Once
	blogSvc  BlogService
)

func GetBlogService() BlogService {
	blogOnce.Do(func() {
		db := global.GCliResource.SqlDB
		blogSvc = &DefaultBlogService{repo: data.NewBlogRepoSql(db)}
	})
	return blogSvc
}

type DefaultBlogService struct {
	repo data.BlogRepo
}

func (s *DefaultBlogService) InitSchema() error {
	if s == nil || s.repo == nil {
		return nil
	}
	return s.repo.CreateTables()
}

func nowMS() uint64 { return uint64(time.Now().UnixMilli()) }

func statusStr(s uint8) string {
	if s == data.StatusPublished {
		return "published"
	}
	return "draft"
}

func hashContent(title, subtitle, cover, content string) string {
	h := sha256.Sum256([]byte(title + "\n" + subtitle + "\n" + cover + "\n" + content))
	return hex.EncodeToString(h[:])
}

func countWords(contentJSON string) int {
	var doc map[string]any
	if err := json.Unmarshal([]byte(contentJSON), &doc); err != nil {
		return utf8.RuneCountInString(contentJSON)
	}
	var b strings.Builder
	var walk func(any)
	walk = func(n any) {
		m, ok := n.(map[string]any)
		if !ok {
			return
		}
		if t, _ := m["type"].(string); t == "text" {
			if txt, _ := m["text"].(string); txt != "" {
				b.WriteString(txt)
			}
		}
		if arr, ok := m["content"].([]any); ok {
			for _, c := range arr {
				walk(c)
			}
		}
	}
	walk(doc)
	n := utf8.RuneCountInString(b.String())
	if n == 0 {
		return 0
	}
	return n
}

func readMinutes(words int) int {
	if words <= 0 {
		return 1
	}
	m := (words + 399) / 400
	if m < 1 {
		m = 1
	}
	return m
}

func toView(p *data.Post, viewerUserID uint64, withContent bool) *PostView {
	if p == nil {
		return nil
	}
	v := &PostView{
		ID:          p.ID,
		Slug:        p.Slug,
		Title:       p.Title,
		Subtitle:    p.Subtitle,
		CoverURL:    p.CoverURL,
		Status:      statusStr(p.Status),
		PublishedAt: p.PublishedAt,
		WordCount:   p.WordCount,
		ReadMinutes: readMinutes(p.WordCount),
		PV:          p.PV,
		IsAuthor:    viewerUserID > 0 && viewerUserID == p.AuthorID,
		UpdatedAt:   p.UpdatedAt,
		CreatedAt:   p.CreatedAt,
	}
	if withContent {
		v.ContentJSON = p.ContentJSON
	}
	return v
}

func (s *DefaultBlogService) requireAuthor(authorID, postID uint64) (*data.Post, error) {
	if authorID == 0 {
		return nil, svcerr.ErrUnauthorized
	}
	p, err := s.repo.GetPost(postID)
	if err != nil {
		return nil, err
	}
	if p == nil {
		return nil, svcerr.ErrNotFound
	}
	if p.AuthorID != authorID {
		return nil, svcerr.ErrPermissionDenied
	}
	return p, nil
}

func (s *DefaultBlogService) List(viewerUserID uint64) (*ListResp, error) {
	if s == nil || s.repo == nil {
		return nil, svcerr.ErrPictureDBNotReady
	}
	rows, err := s.repo.ListPosts(viewerUserID)
	if err != nil {
		return nil, err
	}
	list := make([]*PostView, 0, len(rows))
	for _, p := range rows {
		list = append(list, toView(p, viewerUserID, false))
	}
	return &ListResp{List: list}, nil
}

func (s *DefaultBlogService) Detail(viewerUserID, id uint64) (*PostView, error) {
	if s == nil || s.repo == nil {
		return nil, svcerr.ErrPictureDBNotReady
	}
	if id == 0 {
		return nil, svcerr.PayParam("缺少文章 id")
	}
	p, err := s.repo.GetPost(id)
	if err != nil {
		return nil, err
	}
	if p == nil {
		return nil, svcerr.ErrNotFound
	}
	isAuthor := viewerUserID > 0 && viewerUserID == p.AuthorID
	if p.Status != data.StatusPublished && !isAuthor {
		return nil, svcerr.ErrNotFound
	}
	return toView(p, viewerUserID, true), nil
}

func validateSave(req *SaveReq) (title, subtitle, cover, content string, err error) {
	if req == nil {
		return "", "", "", "", svcerr.PayParam("参数错误")
	}
	title = strings.TrimSpace(req.Title)
	if utf8.RuneCountInString(title) > 120 {
		return "", "", "", "", svcerr.PayParam("标题最长 120 字")
	}
	subtitle = strings.TrimSpace(req.Subtitle)
	if utf8.RuneCountInString(subtitle) > 200 {
		return "", "", "", "", svcerr.PayParam("副标题最长 200 字")
	}
	cover = strings.TrimSpace(req.CoverURL)
	if utf8.RuneCountInString(cover) > 512 {
		return "", "", "", "", svcerr.PayParam("封面地址过长")
	}
	content = strings.TrimSpace(req.ContentJSON)
	if content == "" {
		content = `{"type":"doc","content":[{"type":"paragraph"}]}`
	}
	if !json.Valid([]byte(content)) {
		return "", "", "", "", svcerr.PayParam("正文格式无效")
	}
	return title, subtitle, cover, content, nil
}

func (s *DefaultBlogService) appendRevision(p *data.Post) error {
	if p.ContentHash != "" {
		revs, err := s.repo.ListRevisions(p.ID)
		if err == nil && len(revs) > 0 && revs[0].ContentHash == p.ContentHash {
			return nil
		}
	}
	maxNo, err := s.repo.MaxRevisionNo(p.ID)
	if err != nil {
		return err
	}
	rev := &data.Revision{
		PostID:      p.ID,
		RevisionNo:  maxNo + 1,
		Title:       p.Title,
		Subtitle:    p.Subtitle,
		CoverURL:    p.CoverURL,
		ContentJSON: p.ContentJSON,
		ContentHash: p.ContentHash,
		CreatedAt:   nowMS(),
	}
	if _, err := s.repo.InsertRevision(rev); err != nil {
		return err
	}
	return s.repo.TrimRevisions(p.ID, data.MaxRevisions)
}

func (s *DefaultBlogService) Save(authorID uint64, req *SaveReq) (*OKResp, error) {
	if s == nil || s.repo == nil {
		return nil, svcerr.ErrPictureDBNotReady
	}
	if authorID == 0 {
		return nil, svcerr.ErrUnauthorized
	}
	title, subtitle, cover, content, err := validateSave(req)
	if err != nil {
		return nil, err
	}
	if title == "" {
		title = "无标题"
	}
	wc := countWords(content)
	ch := hashContent(title, subtitle, cover, content)
	now := nowMS()

	if req.ID == 0 {
		row := &data.Post{
			AuthorID:    authorID,
			Slug:        "",
			Title:       title,
			Subtitle:    subtitle,
			CoverURL:    cover,
			ContentJSON: content,
			Status:      data.StatusDraft,
			WordCount:   wc,
			ContentHash: ch,
			CreatedAt:   now,
			UpdatedAt:   now,
		}
		id, ierr := s.repo.InsertPost(row)
		if ierr != nil {
			return nil, ierr
		}
		row.ID = id
		row.Slug = fmt.Sprintf("%d", id)
		_ = s.repo.SavePost(row)
		_ = s.appendRevision(row)
		return &OKResp{Success: true, Post: toView(row, authorID, true)}, nil
	}

	existing, err := s.requireAuthor(authorID, req.ID)
	if err != nil {
		return nil, err
	}
	existing.Title = title
	existing.Subtitle = subtitle
	existing.CoverURL = cover
	existing.ContentJSON = content
	existing.WordCount = wc
	existing.ContentHash = ch
	existing.UpdatedAt = now
	if existing.Slug == "" {
		existing.Slug = fmt.Sprintf("%d", existing.ID)
	}
	if err := s.repo.SavePost(existing); err != nil {
		return nil, err
	}
	_ = s.appendRevision(existing)
	return &OKResp{Success: true, Post: toView(existing, authorID, true)}, nil
}

func (s *DefaultBlogService) Publish(authorID, id uint64) (*OKResp, error) {
	if s == nil || s.repo == nil {
		return nil, svcerr.ErrPictureDBNotReady
	}
	p, err := s.requireAuthor(authorID, id)
	if err != nil {
		return nil, err
	}
	title := strings.TrimSpace(p.Title)
	if title == "" || title == "无标题" {
		return nil, svcerr.PayParam("发布前请填写标题")
	}
	if p.WordCount <= 0 {
		return nil, svcerr.PayParam("发布前请填写正文")
	}
	now := nowMS()
	p.Status = data.StatusPublished
	if p.PublishedAt == 0 {
		p.PublishedAt = now
	}
	p.UpdatedAt = now
	if err := s.repo.SavePost(p); err != nil {
		return nil, err
	}
	return &OKResp{Success: true, Post: toView(p, authorID, true)}, nil
}

func (s *DefaultBlogService) Unpublish(authorID, id uint64) (*OKResp, error) {
	if s == nil || s.repo == nil {
		return nil, svcerr.ErrPictureDBNotReady
	}
	p, err := s.requireAuthor(authorID, id)
	if err != nil {
		return nil, err
	}
	p.Status = data.StatusDraft
	p.UpdatedAt = nowMS()
	if err := s.repo.SavePost(p); err != nil {
		return nil, err
	}
	return &OKResp{Success: true, Post: toView(p, authorID, true)}, nil
}

func (s *DefaultBlogService) Delete(authorID, id uint64) (*OKResp, error) {
	if s == nil || s.repo == nil {
		return nil, svcerr.ErrPictureDBNotReady
	}
	if _, err := s.requireAuthor(authorID, id); err != nil {
		return nil, err
	}
	if err := s.repo.SoftDeletePost(id, nowMS()); err != nil {
		return nil, err
	}
	return &OKResp{Success: true}, nil
}

func (s *DefaultBlogService) Revisions(authorID, id uint64) (*RevisionsResp, error) {
	if s == nil || s.repo == nil {
		return nil, svcerr.ErrPictureDBNotReady
	}
	if _, err := s.requireAuthor(authorID, id); err != nil {
		return nil, err
	}
	rows, err := s.repo.ListRevisions(id)
	if err != nil {
		return nil, err
	}
	list := make([]*RevisionView, 0, len(rows))
	for _, r := range rows {
		list = append(list, &RevisionView{ID: r.ID, RevisionNo: r.RevisionNo, Title: r.Title, CreatedAt: r.CreatedAt})
	}
	return &RevisionsResp{List: list}, nil
}

func (s *DefaultBlogService) Restore(authorID uint64, req *RestoreReq) (*OKResp, error) {
	if s == nil || s.repo == nil {
		return nil, svcerr.ErrPictureDBNotReady
	}
	if req == nil || req.ID == 0 || req.RevisionID == 0 {
		return nil, svcerr.PayParam("缺少文章或修订 id")
	}
	p, err := s.requireAuthor(authorID, req.ID)
	if err != nil {
		return nil, err
	}
	rev, err := s.repo.GetRevision(req.RevisionID)
	if err != nil {
		return nil, err
	}
	if rev == nil || rev.PostID != p.ID {
		return nil, svcerr.ErrNotFound
	}
	p.Title = rev.Title
	p.Subtitle = rev.Subtitle
	p.CoverURL = rev.CoverURL
	p.ContentJSON = rev.ContentJSON
	p.ContentHash = rev.ContentHash
	p.WordCount = countWords(rev.ContentJSON)
	p.UpdatedAt = nowMS()
	if err := s.repo.SavePost(p); err != nil {
		return nil, err
	}
	_ = s.appendRevision(p)
	return &OKResp{Success: true, Post: toView(p, authorID, true)}, nil
}

func (s *DefaultBlogService) UpsertReading(userID uint64, req *ReadingUpsertReq) (*OKResp, error) {
	if s == nil || s.repo == nil {
		return nil, svcerr.ErrPictureDBNotReady
	}
	if req == nil || req.PostID == 0 {
		return nil, svcerr.PayParam("缺少文章 id")
	}
	pct := req.ProgressPct
	if pct < 0 {
		pct = 0
	}
	if pct > 100 {
		pct = 100
	}
	p, err := s.repo.GetPost(req.PostID)
	if err != nil {
		return nil, err
	}
	if p == nil || p.Status != data.StatusPublished {
		return nil, svcerr.ErrNotFound
	}
	if err := s.repo.UpsertReading(userID, req.DeviceKey, req.PostID, pct, nowMS()); err != nil {
		return nil, err
	}
	return &OKResp{Success: true}, nil
}

func (s *DefaultBlogService) ListReading(userID uint64, deviceKey string) (*ReadingListResp, error) {
	if s == nil || s.repo == nil {
		return nil, svcerr.ErrPictureDBNotReady
	}
	rows, err := s.repo.ListReading(userID, deviceKey, 50)
	if err != nil {
		return nil, err
	}
	list := make([]*ReadingView, 0, len(rows))
	for _, h := range rows {
		if h.Status != data.StatusPublished && !(userID > 0) {
			continue
		}
		list = append(list, &ReadingView{
			PostID:      h.PostID,
			Title:       h.Title,
			CoverURL:    h.CoverURL,
			ProgressPct: h.ProgressPct,
			LastReadAt:  h.LastReadAt,
			Status:      statusStr(h.Status),
		})
	}
	return &ReadingListResp{List: list}, nil
}

func dayInt(t time.Time) int {
	y, m, d := t.Date()
	return y*10000 + int(m)*100 + d
}

func (s *DefaultBlogService) RecordView(userID uint64, req *ViewReq) (*OKResp, error) {
	if s == nil || s.repo == nil {
		return nil, svcerr.ErrPictureDBNotReady
	}
	if req == nil || req.PostID == 0 {
		return nil, svcerr.PayParam("缺少文章 id")
	}
	p, err := s.repo.GetPost(req.PostID)
	if err != nil {
		return nil, err
	}
	if p == nil || p.Status != data.StatusPublished {
		return nil, svcerr.ErrNotFound
	}
	fp := data.ViewerKey(userID, req.DeviceKey)
	if userID == 0 && strings.TrimSpace(req.DeviceKey) == "" {
		fp = fmt.Sprintf("anon:%d", nowMS()/60000) // coarse bucket if no device
	}
	day := dayInt(time.Now())
	inserted, err := s.repo.TryInsertFingerprint(req.PostID, day, fp)
	if err != nil {
		return nil, err
	}
	addUV := uint64(0)
	if inserted {
		addUV = 1
	}
	if err := s.repo.UpsertViewDaily(req.PostID, day, 1, addUV); err != nil {
		return nil, err
	}
	_ = s.repo.IncrPV(req.PostID)
	return &OKResp{Success: true}, nil
}

func (s *DefaultBlogService) Stats(authorID, id uint64) (*StatsResp, error) {
	if s == nil || s.repo == nil {
		return nil, svcerr.ErrPictureDBNotReady
	}
	p, err := s.requireAuthor(authorID, id)
	if err != nil {
		return nil, err
	}
	today := dayInt(time.Now())
	d7 := dayInt(time.Now().AddDate(0, 0, -6))
	d30 := dayInt(time.Now().AddDate(0, 0, -29))
	uvToday, _ := s.repo.SumUV(id, today, today)
	uv7, _ := s.repo.SumUV(id, d7, today)
	uv30, _ := s.repo.SumUV(id, d30, today)
	return &StatsResp{PostID: id, PV: p.PV, UVToday: uvToday, UV7d: uv7, UV30d: uv30}, nil
}
