package gift

import (
	"database/sql"
	idrepo "github.com/glstr/futty_golang/back_end/projects/baby-journal/repo/identity"
	"github.com/glstr/futty_golang/back_end/projects/baby-journal/service/identity"
	"github.com/glstr/futty_golang/back_end/projects/common/service/svcerr"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"os"
	"path"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/glstr/futty_golang/back_end/infra/global"
	data "github.com/glstr/futty_golang/back_end/projects/baby-journal/repo/gift"
	"github.com/glstr/futty_golang/back_end/infra/utils"
)

type CountdownItem struct {
	Code     string `json:"code"`
	Label    string `json:"label"`
	Date     string `json:"date"`
	DaysLeft int    `json:"days_left"`
	Passed   bool   `json:"passed"`
	Remind   bool   `json:"remind"`
	Message  string `json:"message"`
}

type CountdownResp struct {
	BabyID uint64          `json:"baby_id"`
	Items  []CountdownItem `json:"items"`
}

type CareAddReq struct {
	UserID    uint64 `json:"-"`
	BabyID    uint64 `json:"baby_id"`
	Kind      string `json:"kind"`
	Subtype   string `json:"subtype"`
	StartedAt uint64 `json:"started_at"`
	EndedAt   uint64 `json:"ended_at"`
	Note      string `json:"note"`
}

type CareItem struct {
	ID        uint64 `json:"id"`
	Kind      string `json:"kind"`
	Subtype   string `json:"subtype"`
	StartedAt uint64 `json:"started_at"`
	EndedAt   uint64 `json:"ended_at"`
	Minutes   int    `json:"minutes"`
	Note      string `json:"note"`
}

type CareListResp struct {
	Items []CareItem `json:"items"`
}

type CareReportResp struct {
	Markdown string `json:"markdown"`
}

type CapsuleSaveReq struct {
	UserID   uint64 `json:"-"`
	ID       uint64 `json:"id"`
	BabyID   uint64 `json:"baby_id"`
	Title    string `json:"title"`
	Body     string `json:"body"`
	MediaKey string `json:"media_key"`
	UnlockAt string `json:"unlock_at"`
}

type CapsuleItem struct {
	ID       uint64 `json:"id"`
	Title    string `json:"title"`
	Body     string `json:"body,omitempty"`
	MediaKey string `json:"media_key,omitempty"`
	UnlockAt string `json:"unlock_at"`
	Locked   bool   `json:"locked"`
	Mine     bool   `json:"mine"`
}

type CapsuleListResp struct {
	Items []CapsuleItem `json:"items"`
}

type AlbumMedia struct {
	ID         uint64 `json:"id"`
	StorageKey string `json:"storage_key"`
	SizeBytes  uint64 `json:"size_bytes"`
	WidthPx    uint32 `json:"width_px"`
	HeightPx   uint32 `json:"height_px"`
}

type AlbumGroup struct {
	Count int        `json:"count"`
	Keep  AlbumMedia `json:"keep"`
}

type AlbumResp struct {
	Groups []AlbumGroup `json:"groups"`
	Weekly []AlbumMedia `json:"weekly"`
}

type CommentAddReq struct {
	UserID   uint64 `json:"-"`
	RecordID uint64 `json:"record_id"`
	Content  string `json:"content"`
}

type CommentItem struct {
	ID        uint64 `json:"id"`
	UserID    uint64 `json:"user_id"`
	Username  string `json:"username"`
	Content   string `json:"content"`
	CreatedAt uint64 `json:"created_at"`
	Mine      bool   `json:"mine"`
}

type AuditItem struct {
	CommentID uint64 `json:"comment_id"`
	UserID    uint64 `json:"user_id"`
	Username  string `json:"username"`
	Action    string `json:"action"`
	CreatedAt uint64 `json:"created_at"`
}

type CommentListResp struct {
	CanComment bool          `json:"can_comment"`
	CanDelete  bool          `json:"can_delete_any"`
	Likes      int           `json:"likes"`
	Liked      bool          `json:"liked"`
	Comments   []CommentItem `json:"comments"`
	Audits     []AuditItem   `json:"audits"`
}

type LikeResp struct {
	Liked bool `json:"liked"`
	Likes int  `json:"likes"`
}

type PrintMedia struct {
	StorageKey string `json:"storage_key"`
	MediaType  uint8  `json:"media_type"`
}

type PrintPage struct {
	ID        uint64       `json:"id"`
	Title     string       `json:"title"`
	Content   string       `json:"content"`
	PublishAt uint64       `json:"publish_at"`
	Type      uint8        `json:"type"`
	Media     []PrintMedia `json:"media"`
}

type PrintBookResp struct {
	BabyName  string      `json:"baby_name"`
	BirthDate string      `json:"birth_date"`
	Records   []PrintPage `json:"records"`
}

type GiftService interface {
	InitSchema() error
	Countdown(userID, babyID uint64) (*CountdownResp, error)
	SaveGreeting(userID, babyID uint64, code, message string) error
	AddCare(req *CareAddReq) error
	ListCare(userID, babyID uint64, day string) (*CareListResp, error)
	CareReport(userID, babyID uint64, day string) (*CareReportResp, error)
	SaveCapsule(req *CapsuleSaveReq) (uint64, error)
	ListCapsules(userID, babyID uint64) (*CapsuleListResp, error)
	EditCapsule(userID, id uint64) (*CapsuleItem, error)
	Album(userID, babyID uint64) (*AlbumResp, error)
	AddComment(req *CommentAddReq) error
	DeleteComment(userID, commentID uint64) error
	ListComments(userID, recordID uint64) (*CommentListResp, error)
	ToggleLike(userID, recordID uint64) (*LikeResp, error)
	PrintBook(userID, babyID uint64, start, end string) (*PrintBookResp, error)
}

var (
	giftOnce sync.Once
	giftSvc  GiftService
)

func GetGiftService() GiftService {
	giftOnce.Do(func() {
		db := global.GCliResource.SqlDB
		giftSvc = &DefaultGiftService{db: db, repo: data.NewGiftRepoSql(db)}
	})
	return giftSvc
}

type DefaultGiftService struct {
	db   *sql.DB
	repo data.GiftRepo
}

func (s *DefaultGiftService) ready() bool { return s != nil && s.db != nil && s.repo != nil }

func (s *DefaultGiftService) InitSchema() error {
	if !s.ready() {
		return svcerr.ErrPictureDBNotReady
	}
	return s.repo.CreateTable()
}

var countdownMeta = []struct {
	code, label, greeting string
}{
	{"d100", "100 天", "一百天啦，愿你被世界轻轻接住。"},
	{"m6", "半岁", "半岁快乐，牙牙学语的日子到了。"},
	{"y1", "1 岁", "一周岁，谢谢你来到我们身边。"},
	{"lunar", "农历生日", "农历生日又到了，慢慢长大就好。"},
	{"zhuazhou", "周岁抓周", "抓周这天，看看你最先抓住什么。"},
	{"kindergarten", "上幼儿园", "上幼儿园啦，书包很小，勇气很大。"},
}

func (s *DefaultGiftService) loadBaby(userID, babyID uint64, write bool) (*idrepo.BabyProfile, error) {
	if !s.ready() {
		return nil, svcerr.ErrPictureDBNotReady
	}
	if babyID == 0 || userID == 0 {
		return nil, svcerr.ErrParamInvalid
	}
	svc := identity.GetBabyService()
	if svc == nil || !svc.Ready() {
		return nil, svcerr.ErrPictureDBNotReady
	}
	baby, err := svc.GetByID(babyID)
	if err != nil {
		return nil, err
	}
	if baby == nil {
		return nil, svcerr.ErrNotFound
	}
	if baby.OwnerUserID == userID {
		return baby, nil
	}
	role, err := identity.GetFamilyService().Role(baby.JournalID, userID)
	if err != nil {
		return nil, err
	}
	if role == identity.RoleOwner {
		return baby, nil
	}
	if role == identity.RoleMember {
		return baby, nil
	}
	if !write && role == identity.RoleReadonly {
		return baby, nil
	}
	return nil, svcerr.ErrPermissionDenied
}

func parseBirth(s string) (time.Time, error) {
	return time.ParseInLocation("2006-01-02", strings.TrimSpace(s), time.Local)
}

func dayStart(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())
}

func daysLeft(now, target time.Time) int {
	a := dayStart(now)
	b := dayStart(target)
	return int(b.Sub(a).Hours() / 24)
}

func kindergartenDate(birth time.Time) time.Time {
	year := birth.Year() + 3
	cutoff := time.Date(birth.Year(), 8, 31, 0, 0, 0, 0, birth.Location())
	if birth.After(cutoff) {
		year = birth.Year() + 4
	}
	return time.Date(year, 9, 1, 0, 0, 0, 0, birth.Location())
}

func countdownDates(birth, now time.Time) map[string]time.Time {
	return map[string]time.Time{
		"d100":         birth.AddDate(0, 0, 100),
		"m6":           birth.AddDate(0, 6, 0),
		"y1":           birth.AddDate(1, 0, 0),
		"lunar":        NextLunarAnniversary(birth, now),
		"zhuazhou":     birth.AddDate(1, 0, 0),
		"kindergarten": kindergartenDate(birth),
	}
}

func (s *DefaultGiftService) Countdown(userID, babyID uint64) (*CountdownResp, error) {
	baby, err := s.loadBaby(userID, babyID, false)
	if err != nil {
		return nil, err
	}
	birth, err := parseBirth(baby.BirthDate)
	if err != nil {
		return nil, svcerr.ErrParamInvalid
	}
	notes, err := s.repo.ListNotes(babyID)
	if err != nil {
		return nil, err
	}
	now := time.Now()
	dates := countdownDates(birth, now)
	items := make([]CountdownItem, 0, len(countdownMeta))
	for _, m := range countdownMeta {
		d := dates[m.code]
		left := daysLeft(now, d)
		msg := m.greeting
		if notes[m.code] != "" {
			msg = notes[m.code]
		}
		items = append(items, CountdownItem{
			Code: m.code, Label: m.label, Date: d.Format("2006-01-02"),
			DaysLeft: left, Passed: left < 0, Remind: left == 0 || left == 3 || left == 7, Message: msg,
		})
	}
	return &CountdownResp{BabyID: babyID, Items: items}, nil
}

func (s *DefaultGiftService) SaveGreeting(userID, babyID uint64, code, message string) error {
	if _, err := s.loadBaby(userID, babyID, true); err != nil {
		return err
	}
	ok := false
	for _, m := range countdownMeta {
		if m.code == code {
			ok = true
			break
		}
	}
	if !ok {
		return svcerr.ErrParamInvalid
	}
	message = strings.TrimSpace(message)
	if message == "" || utf8.RuneCountInString(message) > 200 {
		return svcerr.ErrParamInvalid
	}
	return s.repo.UpsertNote(babyID, code, message, uint64(time.Now().UnixMilli()))
}

func validCare(kind, subtype string) bool {
	switch kind {
	case "feeding":
		return subtype == "breast" || subtype == "formula" || subtype == "solid"
	case "sleep":
		return subtype == "" || subtype == "sleep"
	case "diaper":
		return subtype == "dry" || subtype == "wet" || subtype == "stool"
	default:
		return false
	}
}

func (s *DefaultGiftService) AddCare(req *CareAddReq) error {
	if _, err := s.loadBaby(req.UserID, req.BabyID, true); err != nil {
		return err
	}
	if !validCare(req.Kind, req.Subtype) {
		return svcerr.ErrParamInvalid
	}
	now := uint64(time.Now().UnixMilli())
	if req.StartedAt == 0 {
		req.StartedAt = now
	}
	if req.EndedAt != 0 && req.EndedAt < req.StartedAt {
		return svcerr.ErrParamInvalid
	}
	note := strings.TrimSpace(req.Note)
	if utf8.RuneCountInString(note) > 200 {
		return svcerr.ErrParamInvalid
	}
	return s.repo.InsertCare(&data.CareRow{
		BabyID: req.BabyID, UserID: req.UserID, Kind: req.Kind, Subtype: req.Subtype,
		StartedAt: req.StartedAt, EndedAt: req.EndedAt, Note: note, CreatedAt: now,
	})
}

func dayRange(day string) (uint64, uint64, string, error) {
	if strings.TrimSpace(day) == "" {
		day = time.Now().Format("2006-01-02")
	}
	t, err := parseBirth(day)
	if err != nil {
		return 0, 0, "", svcerr.ErrParamInvalid
	}
	start := uint64(t.UnixMilli())
	end := uint64(t.AddDate(0, 0, 1).UnixMilli())
	return start, end, t.Format("2006-01-02"), nil
}

func careMinutes(start, end uint64) int {
	if end == 0 || end < start {
		return 0
	}
	return int((end - start) / 60000)
}

func (s *DefaultGiftService) ListCare(userID, babyID uint64, day string) (*CareListResp, error) {
	if _, err := s.loadBaby(userID, babyID, false); err != nil {
		return nil, err
	}
	start, end, _, err := dayRange(day)
	if err != nil {
		return nil, err
	}
	rows, err := s.repo.ListCare(babyID, start, end)
	if err != nil {
		return nil, err
	}
	items := make([]CareItem, 0, len(rows))
	for _, r := range rows {
		items = append(items, CareItem{
			ID: r.ID, Kind: r.Kind, Subtype: r.Subtype, StartedAt: r.StartedAt, EndedAt: r.EndedAt,
			Minutes: careMinutes(r.StartedAt, r.EndedAt), Note: r.Note,
		})
	}
	return &CareListResp{Items: items}, nil
}

func careLabel(kind, subtype string) string {
	switch kind + "/" + subtype {
	case "feeding/breast":
		return "母乳"
	case "feeding/formula":
		return "配方"
	case "feeding/solid":
		return "辅食"
	case "sleep/sleep", "sleep/":
		return "睡眠"
	case "diaper/dry":
		return "干"
	case "diaper/wet":
		return "湿"
	case "diaper/stool":
		return "便"
	default:
		return kind
	}
}

func fmtHM(ms uint64) string {
	if ms == 0 {
		return ""
	}
	return time.UnixMilli(int64(ms)).Format("15:04")
}

func (s *DefaultGiftService) CareReport(userID, babyID uint64, day string) (*CareReportResp, error) {
	baby, err := s.loadBaby(userID, babyID, false)
	if err != nil {
		return nil, err
	}
	list, err := s.ListCare(userID, babyID, day)
	if err != nil {
		return nil, err
	}
	_, _, date, err := dayRange(day)
	if err != nil {
		return nil, err
	}
	name := baby.Nickname
	if name == "" {
		name = baby.Name
	}
	var b strings.Builder
	b.WriteString("# " + name + " 儿保日报 " + date + "\n\n")
	sections := []struct{ kind, title string }{{"feeding", "喂养"}, {"sleep", "睡眠"}, {"diaper", "尿布"}}
	for _, sec := range sections {
		b.WriteString("## " + sec.title + "\n\n")
		n := 0
		for _, it := range list.Items {
			if it.Kind != sec.kind {
				continue
			}
			n++
			line := "- " + fmtHM(it.StartedAt) + " " + careLabel(it.Kind, it.Subtype)
			if it.EndedAt > 0 {
				line += "–" + fmtHM(it.EndedAt)
			}
			if it.Minutes > 0 {
				line += "（" + itoa(it.Minutes) + " 分钟）"
			}
			if it.Note != "" {
				line += " " + it.Note
			}
			b.WriteString(line + "\n")
		}
		if n == 0 {
			b.WriteString("- 无\n")
		}
		b.WriteString("\n")
	}
	return &CareReportResp{Markdown: b.String()}, nil
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var buf [16]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	return string(buf[i:])
}

func (s *DefaultGiftService) SaveCapsule(req *CapsuleSaveReq) (uint64, error) {
	if _, err := s.loadBaby(req.UserID, req.BabyID, true); err != nil {
		return 0, err
	}
	title := strings.TrimSpace(req.Title)
	body := strings.TrimSpace(req.Body)
	if title == "" || utf8.RuneCountInString(title) > 40 || body == "" || utf8.RuneCountInString(body) > 4000 {
		return 0, svcerr.ErrParamInvalid
	}
	unlock, err := parseBirth(req.UnlockAt)
	if err != nil {
		return 0, svcerr.ErrParamInvalid
	}
	now := uint64(time.Now().UnixMilli())
	row := &data.CapsuleRow{
		ID: req.ID, BabyID: req.BabyID, UserID: req.UserID, Title: title, Body: body,
		MediaKey: strings.TrimSpace(req.MediaKey), UnlockAt: uint64(unlock.UnixMilli()), UpdatedAt: now,
	}
	if req.ID == 0 {
		row.CreatedAt = now
		return s.repo.InsertCapsule(row)
	}
	existing, err := s.repo.GetCapsule(req.ID)
	if err != nil {
		return 0, err
	}
	if existing == nil || existing.UserID != req.UserID || existing.BabyID != req.BabyID {
		return 0, svcerr.ErrPermissionDenied
	}
	if err := s.repo.UpdateCapsule(row); err != nil {
		if err == sql.ErrNoRows {
			return 0, svcerr.ErrPermissionDenied
		}
		return 0, err
	}
	return req.ID, nil
}

func capsuleView(c data.CapsuleRow, userID uint64, reveal bool) CapsuleItem {
	unlock := time.UnixMilli(int64(c.UnlockAt))
	locked := time.Now().Before(unlock)
	item := CapsuleItem{
		ID: c.ID, Title: c.Title, UnlockAt: unlock.Format("2006-01-02"), Locked: locked, Mine: c.UserID == userID,
	}
	if !locked || reveal {
		item.Body = c.Body
		item.MediaKey = c.MediaKey
	}
	return item
}

func (s *DefaultGiftService) ListCapsules(userID, babyID uint64) (*CapsuleListResp, error) {
	if _, err := s.loadBaby(userID, babyID, false); err != nil {
		return nil, err
	}
	rows, err := s.repo.ListCapsules(babyID)
	if err != nil {
		return nil, err
	}
	items := make([]CapsuleItem, 0, len(rows))
	for _, c := range rows {
		items = append(items, capsuleView(c, userID, false))
	}
	return &CapsuleListResp{Items: items}, nil
}

func (s *DefaultGiftService) EditCapsule(userID, id uint64) (*CapsuleItem, error) {
	c, err := s.repo.GetCapsule(id)
	if err != nil {
		return nil, err
	}
	if c == nil {
		return nil, svcerr.ErrNotFound
	}
	if _, err := s.loadBaby(userID, c.BabyID, true); err != nil {
		return nil, err
	}
	if c.UserID != userID {
		return nil, svcerr.ErrPermissionDenied
	}
	item := capsuleView(*c, userID, true)
	return &item, nil
}

func aHashFile(storageKey string) (uint64, bool) {
	p := path.Join(utils.ResolveDataDir(), storageKey)
	f, err := os.Open(p)
	if err != nil {
		return 0, false
	}
	defer f.Close()
	img, _, err := image.Decode(f)
	if err != nil {
		return 0, false
	}
	return aHash(img), true
}

func aHash(img image.Image) uint64 {
	b := img.Bounds()
	var sum uint64
	var px [64]uint8
	for y := 0; y < 8; y++ {
		for x := 0; x < 8; x++ {
			sx := b.Min.X + (x*b.Dx())/8
			sy := b.Min.Y + (y*b.Dy())/8
			r, g, bl, _ := img.At(sx, sy).RGBA()
			lum := uint8((r*299 + g*587 + bl*114) / 1000 >> 8)
			px[y*8+x] = lum
			sum += uint64(lum)
		}
	}
	avg := uint8(sum / 64)
	var h uint64
	for i := 0; i < 64; i++ {
		if px[i] >= avg {
			h |= 1 << uint(i)
		}
	}
	return h
}

func hamming64(a, b uint64) int {
	x := a ^ b
	n := 0
	for x != 0 {
		n++
		x &= x - 1
	}
	return n
}

func toAlbum(p data.AlbumPhoto) AlbumMedia {
	return AlbumMedia{ID: p.ID, StorageKey: p.StorageKey, SizeBytes: p.SizeBytes, WidthPx: p.WidthPx, HeightPx: p.HeightPx}
}

func (s *DefaultGiftService) Album(userID, babyID uint64) (*AlbumResp, error) {
	if _, err := s.loadBaby(userID, babyID, false); err != nil {
		return nil, err
	}
	photos, err := s.repo.ListImages(babyID, 400)
	if err != nil {
		return nil, err
	}
	type hashed struct {
		photo data.AlbumPhoto
		hash  uint64
		ok    bool
	}
	rows := make([]hashed, 0, len(photos))
	for _, p := range photos {
		h, ok := aHashFile(p.StorageKey)
		rows = append(rows, hashed{photo: p, hash: h, ok: ok})
	}
	type group struct {
		hash  uint64
		ok    bool
		items []data.AlbumPhoto
	}
	var groups []group
	for _, row := range rows {
		placed := false
		if row.ok {
			for i := range groups {
				if groups[i].ok && hamming64(groups[i].hash, row.hash) <= 10 {
					groups[i].items = append(groups[i].items, row.photo)
					placed = true
					break
				}
			}
		}
		if !placed {
			groups = append(groups, group{hash: row.hash, ok: row.ok, items: []data.AlbumPhoto{row.photo}})
		}
	}
	out := AlbumResp{Groups: []AlbumGroup{}, Weekly: []AlbumMedia{}}
	weekCut := uint64(time.Now().Add(-7 * 24 * time.Hour).UnixMilli())
	for _, g := range groups {
		keep := g.items[0]
		for _, it := range g.items[1:] {
			if it.SizeBytes > keep.SizeBytes {
				keep = it
			}
		}
		out.Groups = append(out.Groups, AlbumGroup{Count: len(g.items), Keep: toAlbum(keep)})
		for _, it := range g.items {
			if it.CreatedAt >= weekCut && len(out.Weekly) < 9 {
				out.Weekly = append(out.Weekly, toAlbum(it))
				break
			}
		}
	}
	return &out, nil
}

func (s *DefaultGiftService) recordAccess(userID, recordID uint64, write bool) (*idrepo.BabyProfile, error) {
	if recordID == 0 {
		return nil, svcerr.ErrParamInvalid
	}
	babyID, _, err := s.repo.RecordBaby(recordID)
	if err != nil {
		return nil, err
	}
	if babyID == 0 {
		return nil, svcerr.ErrNotFound
	}
	return s.loadBaby(userID, babyID, write)
}

func (s *DefaultGiftService) AddComment(req *CommentAddReq) error {
	if _, err := s.recordAccess(req.UserID, req.RecordID, true); err != nil {
		return err
	}
	content := strings.TrimSpace(req.Content)
	if content == "" || utf8.RuneCountInString(content) > 200 {
		return svcerr.ErrParamInvalid
	}
	_, err := s.repo.InsertComment(req.RecordID, req.UserID, content, uint64(time.Now().UnixMilli()))
	return err
}

func (s *DefaultGiftService) DeleteComment(userID, commentID uint64) error {
	c, err := s.repo.GetComment(commentID)
	if err != nil {
		return err
	}
	if c == nil {
		return svcerr.ErrNotFound
	}
	baby, err := s.recordAccess(userID, c.RecordID, false)
	if err != nil {
		return err
	}
	if c.UserID != userID && baby.OwnerUserID != userID {
		role, rerr := identity.GetFamilyService().Role(baby.JournalID, userID)
		if rerr != nil {
			return rerr
		}
		if role != identity.RoleOwner {
			return svcerr.ErrPermissionDenied
		}
	}
	now := uint64(time.Now().UnixMilli())
	if err := s.repo.SoftDeleteComment(commentID, now); err != nil {
		return err
	}
	return s.repo.InsertAudit(commentID, c.RecordID, userID, "delete", now)
}

func (s *DefaultGiftService) ListComments(userID, recordID uint64) (*CommentListResp, error) {
	baby, err := s.recordAccess(userID, recordID, false)
	if err != nil {
		return nil, err
	}
	rows, err := s.repo.ListComments(recordID)
	if err != nil {
		return nil, err
	}
	likes, liked, err := s.repo.LikeState(recordID, userID)
	if err != nil {
		return nil, err
	}
	audits, err := s.repo.ListAudits(recordID)
	if err != nil {
		return nil, err
	}
	canWrite := baby.OwnerUserID == userID
	if !canWrite {
		role, rerr := identity.GetFamilyService().Role(baby.JournalID, userID)
		if rerr != nil {
			return nil, rerr
		}
		canWrite = role == identity.RoleOwner || role == identity.RoleMember
	}
	resp := &CommentListResp{
		CanComment: canWrite,
		CanDelete:  baby.OwnerUserID == userID,
		Likes:      likes,
		Liked:      liked,
		Comments:   []CommentItem{},
		Audits:     []AuditItem{},
	}
	for _, c := range rows {
		resp.Comments = append(resp.Comments, CommentItem{
			ID: c.ID, UserID: c.UserID, Username: c.Username, Content: c.Content, CreatedAt: c.CreatedAt, Mine: c.UserID == userID,
		})
	}
	for _, a := range audits {
		resp.Audits = append(resp.Audits, AuditItem{
			CommentID: a.CommentID, UserID: a.UserID, Username: a.Username, Action: a.Action, CreatedAt: a.CreatedAt,
		})
	}
	return resp, nil
}

func (s *DefaultGiftService) ToggleLike(userID, recordID uint64) (*LikeResp, error) {
	if _, err := s.recordAccess(userID, recordID, false); err != nil {
		return nil, err
	}
	liked, n, err := s.repo.ToggleLike(recordID, userID, uint64(time.Now().UnixMilli()))
	if err != nil {
		return nil, err
	}
	return &LikeResp{Liked: liked, Likes: n}, nil
}

func (s *DefaultGiftService) PrintBook(userID, babyID uint64, start, end string) (*PrintBookResp, error) {
	baby, err := s.loadBaby(userID, babyID, false)
	if err != nil {
		return nil, err
	}
	st, err := parseBirth(start)
	if err != nil {
		return nil, svcerr.ErrParamInvalid
	}
	en, err := parseBirth(end)
	if err != nil || en.Before(st) {
		return nil, svcerr.ErrParamInvalid
	}
	rows, err := s.repo.ListPrint(babyID, uint64(st.UnixMilli()), uint64(en.AddDate(0, 0, 1).UnixMilli()))
	if err != nil {
		return nil, err
	}
	name := baby.Nickname
	if name == "" {
		name = baby.Name
	}
	resp := &PrintBookResp{BabyName: name, BirthDate: baby.BirthDate, Records: []PrintPage{}}
	for _, r := range rows {
		page := PrintPage{ID: r.ID, Title: r.Title, Content: r.Content, PublishAt: r.PublishAt, Type: r.Type, Media: []PrintMedia{}}
		for _, m := range r.Media {
			page.Media = append(page.Media, PrintMedia{StorageKey: m.StorageKey, MediaType: m.MediaType})
		}
		resp.Records = append(resp.Records, page)
	}
	return resp, nil
}
