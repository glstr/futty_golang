package explore

import (
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	bak "github.com/glstr/futty_golang/back_end/projects/baby-journal/repo/backup"
	"github.com/glstr/futty_golang/back_end/projects/baby-journal/service/identity"
	"github.com/glstr/futty_golang/back_end/projects/common/service/svcerr"
	"os"
	"path"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/glstr/futty_golang/back_end/infra/global"
	data "github.com/glstr/futty_golang/back_end/projects/baby-journal/repo/explore"
)

type WeeklyResp struct {
	WeekStart string `json:"week_start"`
	Body      string `json:"body"`
	Source    string `json:"source"`
}

type WeeklySaveReq struct {
	UserID    uint64 `json:"-"`
	BabyID    uint64 `json:"baby_id"`
	WeekStart string `json:"week_start"`
	Body      string `json:"body"`
}

type TreeNodeResp struct {
	ID       uint64 `json:"id"`
	ParentID uint64 `json:"parent_id"`
	Name     string `json:"name"`
	Relation string `json:"relation"`
	PhotoKey string `json:"photo_key"`
	BackText string `json:"back_text"`
}

type TreeSaveReq struct {
	UserID   uint64 `json:"-"`
	BabyID   uint64 `json:"baby_id"`
	ParentID uint64 `json:"parent_id"`
	Name     string `json:"name"`
	Relation string `json:"relation"`
	PhotoKey string `json:"photo_key"`
	BackText string `json:"back_text"`
}

type PhysicalItem struct {
	ID         uint64 `json:"id"`
	Kind       string `json:"kind"`
	Title      string `json:"title"`
	Note       string `json:"note"`
	StorageKey string `json:"storage_key"`
	SHA256     string `json:"sha256"`
	CreatedAt  uint64 `json:"created_at"`
}

type PhysicalSaveReq struct {
	UserID     uint64 `json:"-"`
	BabyID     uint64 `json:"baby_id"`
	Kind       string `json:"kind"`
	Title      string `json:"title"`
	Note       string `json:"note"`
	StorageKey string `json:"storage_key"`
}

type ExploreService interface {
	InitSchema() error
	GenerateWeekly(userID, babyID uint64, week string) (*WeeklyResp, error)
	GetWeekly(userID, babyID uint64, week string) (*WeeklyResp, error)
	SaveWeekly(req *WeeklySaveReq) error
	ListTree(userID, babyID uint64) ([]TreeNodeResp, error)
	AddTree(req *TreeSaveReq) (uint64, error)
	ListPhysical(userID, babyID uint64) ([]PhysicalItem, error)
	AddPhysical(req *PhysicalSaveReq) (*PhysicalItem, error)
}

var (
	exploreOnce sync.Once
	exploreSvc  ExploreService
)

func GetExploreService() ExploreService {
	exploreOnce.Do(func() {
		db := global.GCliResource.SqlDB
		exploreSvc = &DefaultExploreService{db: db, repo: data.NewExploreRepoSql(db), backup: bak.NewBackupRepoSql(db)}
	})
	return exploreSvc
}

type DefaultExploreService struct {
	db     *sql.DB
	repo   data.ExploreRepo
	backup bak.BackupRepo
}

func (s *DefaultExploreService) ready() bool {
	return s != nil && s.db != nil && s.repo != nil
}

func (s *DefaultExploreService) InitSchema() error {
	if !s.ready() {
		return svcerr.ErrPictureDBNotReady
	}
	return s.repo.CreateTable()
}

func weekStartOf(day string) (string, error) {
	t, err := time.ParseInLocation("2006-01-02", strings.TrimSpace(day), time.Local)
	if err != nil {
		if strings.TrimSpace(day) == "" {
			t = time.Now()
		} else {
			return "", svcerr.ErrParamInvalid
		}
	}
	wd := int(t.Weekday())
	if wd == 0 {
		wd = 7
	}
	start := t.AddDate(0, 0, -(wd - 1))
	return start.Format("2006-01-02"), nil
}

func (s *DefaultExploreService) GenerateWeekly(userID, babyID uint64, week string) (*WeeklyResp, error) {
	if _, err := identity.LookupBabyRole(userID, babyID); err != nil {
		return nil, err
	}
	start, err := weekStartOf(week)
	if err != nil {
		return nil, err
	}
	startAt, _ := time.ParseInLocation("2006-01-02", start, time.Local)
	endAt := startAt.AddDate(0, 0, 7).UnixMilli()
	recs, err := s.backup.ListRecords(babyID, 0)
	if err != nil {
		return nil, err
	}
	var lines []string
	for _, r := range recs {
		if r.PublishAt < uint64(startAt.UnixMilli()) || r.PublishAt >= uint64(endAt) {
			continue
		}
		text := strings.TrimSpace(r.Title + " " + r.Content)
		if text != "" {
			lines = append(lines, "- "+text)
		}
	}
	body := "这周还没有写下记录。"
	if len(lines) > 0 {
		body = "本周记下了这些：\n" + strings.Join(lines, "\n")
	}
	row := data.WeeklyRow{BabyID: babyID, WeekStart: start, Body: body, Source: "local", UpdatedAt: uint64(time.Now().UnixMilli())}
	if err := s.repo.UpsertWeekly(row); err != nil {
		return nil, err
	}
	return &WeeklyResp{WeekStart: start, Body: body, Source: "local"}, nil
}

func (s *DefaultExploreService) GetWeekly(userID, babyID uint64, week string) (*WeeklyResp, error) {
	if _, err := identity.LookupBabyRole(userID, babyID); err != nil {
		return nil, err
	}
	start, err := weekStartOf(week)
	if err != nil {
		return nil, err
	}
	row, err := s.repo.GetWeekly(babyID, start)
	if err != nil {
		return nil, err
	}
	if row == nil {
		return &WeeklyResp{WeekStart: start, Source: "empty"}, nil
	}
	return &WeeklyResp{WeekStart: row.WeekStart, Body: row.Body, Source: row.Source}, nil
}

func (s *DefaultExploreService) SaveWeekly(req *WeeklySaveReq) error {
	if _, err := identity.LookupBabyRole(req.UserID, req.BabyID); err != nil {
		return err
	}
	start, err := weekStartOf(req.WeekStart)
	if err != nil {
		return err
	}
	body := strings.TrimSpace(req.Body)
	if body == "" || utf8.RuneCountInString(body) > 4000 {
		return svcerr.ErrParamInvalid
	}
	return s.repo.UpsertWeekly(data.WeeklyRow{
		BabyID: req.BabyID, WeekStart: start, Body: body, Source: "edited", UpdatedAt: uint64(time.Now().UnixMilli()),
	})
}

func (s *DefaultExploreService) ListTree(userID, babyID uint64) ([]TreeNodeResp, error) {
	role, err := identity.LookupBabyRole(userID, babyID)
	if err != nil {
		return nil, err
	}
	if role != identity.RoleOwner {
		return nil, svcerr.ErrPermissionDenied
	}
	journalID, _, err := identity.JournalIDOfBaby(babyID)
	if err != nil {
		return nil, err
	}
	rows, err := s.repo.ListNodes(journalID)
	if err != nil {
		return nil, err
	}
	out := make([]TreeNodeResp, 0, len(rows))
	for _, n := range rows {
		out = append(out, TreeNodeResp{ID: n.ID, ParentID: n.ParentID, Name: n.Name, Relation: n.Relation, PhotoKey: n.PhotoKey, BackText: n.BackText})
	}
	return out, nil
}

func (s *DefaultExploreService) AddTree(req *TreeSaveReq) (uint64, error) {
	role, err := identity.LookupBabyRole(req.UserID, req.BabyID)
	if err != nil {
		return 0, err
	}
	if role != identity.RoleOwner {
		return 0, svcerr.ErrPermissionDenied
	}
	name := strings.TrimSpace(req.Name)
	if name == "" || utf8.RuneCountInString(name) > 32 {
		return 0, svcerr.ErrParamInvalid
	}
	journalID, _, err := identity.JournalIDOfBaby(req.BabyID)
	if err != nil {
		return 0, err
	}
	return s.repo.InsertNode(&data.TreeNode{
		JournalID: journalID, ParentID: req.ParentID, Name: name,
		Relation: strings.TrimSpace(req.Relation), PhotoKey: strings.TrimSpace(req.PhotoKey),
		BackText: strings.TrimSpace(req.BackText),
	}, uint64(time.Now().UnixMilli()))
}

func validPhysical(kind string) bool {
	switch kind {
	case "footprint", "hair", "birth_cert", "vaccine", "other":
		return true
	default:
		return false
	}
}

func hashFile(storageKey string) (string, error) {
	b, err := os.ReadFile(path.Join("data", storageKey))
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:]), nil
}

func (s *DefaultExploreService) ListPhysical(userID, babyID uint64) ([]PhysicalItem, error) {
	if _, err := identity.LookupBabyRole(userID, babyID); err != nil {
		return nil, err
	}
	rows, err := s.repo.ListPhysical(babyID)
	if err != nil {
		return nil, err
	}
	out := make([]PhysicalItem, 0, len(rows))
	for _, p := range rows {
		out = append(out, PhysicalItem{ID: p.ID, Kind: p.Kind, Title: p.Title, Note: p.Note, StorageKey: p.StorageKey, SHA256: p.SHA256, CreatedAt: p.CreatedAt})
	}
	return out, nil
}

func (s *DefaultExploreService) AddPhysical(req *PhysicalSaveReq) (*PhysicalItem, error) {
	if _, err := identity.LookupBabyRole(req.UserID, req.BabyID); err != nil {
		return nil, err
	}
	role, err := identity.LookupBabyRole(req.UserID, req.BabyID)
	if err != nil {
		return nil, err
	}
	if !identity.RoleAllows(identity.AccessWrite, role) {
		return nil, svcerr.ErrPermissionDenied
	}
	if !validPhysical(req.Kind) || strings.TrimSpace(req.Title) == "" {
		return nil, svcerr.ErrParamInvalid
	}
	key := strings.TrimSpace(req.StorageKey)
	sum := ""
	if key != "" {
		sum, err = hashFile(key)
		if err != nil {
			return nil, svcerr.ErrParamInvalid
		}
	}
	row := &data.PhysicalRow{
		BabyID: req.BabyID, UserID: req.UserID, Kind: req.Kind, Title: strings.TrimSpace(req.Title),
		Note: strings.TrimSpace(req.Note), StorageKey: key, SHA256: sum, CreatedAt: uint64(time.Now().UnixMilli()),
	}
	if err := s.repo.InsertPhysical(row); err != nil {
		return nil, err
	}
	return &PhysicalItem{ID: row.ID, Kind: row.Kind, Title: row.Title, Note: row.Note, StorageKey: row.StorageKey, SHA256: row.SHA256, CreatedAt: row.CreatedAt}, nil
}
