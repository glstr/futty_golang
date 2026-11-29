package backup

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"github.com/glstr/futty_golang/back_end/projects/baby-journal/service/identity"
	"github.com/glstr/futty_golang/back_end/projects/common/service/svcerr"
	"io"
	"os"
	"path"
	"strings"
	"sync"
	"time"

	"github.com/glstr/futty_golang/back_end/infra/global"
	data "github.com/glstr/futty_golang/back_end/projects/baby-journal/repo/backup"
)

type BackupExportReq struct {
	UserID    uint64 `json:"-"`
	BabyID    uint64 `json:"baby_id"`
	WithMedia bool   `json:"with_media"`
}

type BackupStatus struct {
	TaskID     uint64 `json:"task_id"`
	Status     string `json:"status"`
	Progress   uint8  `json:"progress_pct"`
	SHA256     string `json:"sha256,omitempty"`
	FailReason string `json:"fail_reason,omitempty"`
	Added      int    `json:"added,omitempty"`
	Skipped    int    `json:"skipped,omitempty"`
	Conflict   int    `json:"conflicts,omitempty"`
}

type manifestFile struct {
	Path string `json:"path"`
	SHA  string `json:"sha256"`
	Size int64  `json:"size_bytes"`
}

type manifestDoc struct {
	Meta struct {
		BabyID      uint64 `json:"baby_id"`
		ExportedAt  string `json:"exported_at"`
		Schema      int    `json:"schema_version"`
		RecordCount int    `json:"record_count"`
		MediaCount  int    `json:"media_count"`
		Scope       string `json:"scope"`
	} `json:"meta"`
	Files []manifestFile `json:"files"`
}

type zipRecord struct {
	ID        uint64     `json:"id"`
	Type      uint8      `json:"type"`
	Title     string     `json:"title"`
	Content   string     `json:"content"`
	PublishAt uint64     `json:"publish_at"`
	Publisher uint64     `json:"publisher_user_id"`
	Location  string     `json:"location"`
	Mood      string     `json:"mood"`
	Weather   string     `json:"weather"`
	Media     []zipMedia `json:"media"`
}

type zipMedia struct {
	ID        uint64 `json:"id"`
	MediaType uint8  `json:"media_type"`
	SHA       string `json:"sha256"`
	Mime      string `json:"mime"`
	Path      string `json:"path"`
	Size      uint64 `json:"size_bytes"`
}

type zipGrowth struct {
	Date   string   `json:"date"`
	Height *float64 `json:"height_cm,omitempty"`
	Weight *float64 `json:"weight_kg,omitempty"`
	Head   *float64 `json:"head_circumference_cm,omitempty"`
	Note   string   `json:"note"`
}

type zipMile struct {
	MilestoneID uint64 `json:"milestone_id"`
	AchievedAt  uint64 `json:"achieved_at"`
	CreatedBy   uint64 `json:"created_by"`
}

type zipData struct {
	SchemaVersion int         `json:"schema_version"`
	BabyID        uint64      `json:"baby_id"`
	Records       []zipRecord `json:"records"`
	Growth        []zipGrowth `json:"growth"`
	Milestones    []zipMile   `json:"milestones"`
}

type BackupService interface {
	InitSchema() error
	StartExport(req *BackupExportReq) (uint64, error)
	Status(userID, taskID uint64) (*BackupStatus, error)
	ZipPath(userID, taskID uint64) (string, error)
	Import(userID, babyID uint64, zipPath string) (*BackupStatus, error)
}

var (
	backupOnce sync.Once
	backupSvc  BackupService
)

func GetBackupService() BackupService {
	backupOnce.Do(func() {
		db := global.GCliResource.SqlDB
		backupSvc = &DefaultBackupService{db: db, repo: data.NewBackupRepoSql(db)}
	})
	return backupSvc
}

type DefaultBackupService struct {
	db   *sql.DB
	repo data.BackupRepo
}

func (s *DefaultBackupService) ready() bool { return s != nil && s.db != nil && s.repo != nil }

func (s *DefaultBackupService) InitSchema() error {
	if !s.ready() {
		return svcerr.ErrPictureDBNotReady
	}
	return s.repo.CreateTable()
}

func (s *DefaultBackupService) StartExport(req *BackupExportReq) (uint64, error) {
	if !s.ready() || req == nil {
		return 0, svcerr.ErrPictureDBNotReady
	}
	role, err := identity.LookupBabyRole(req.UserID, req.BabyID)
	if err != nil {
		return 0, err
	}
	if role == identity.RoleReadonly {
		return 0, svcerr.ErrPermissionDenied
	}
	params, _ := json.Marshal(map[string]any{"with_media": req.WithMedia, "role": role})
	id, err := s.repo.InsertTask(req.BabyID, req.UserID, "export", string(params), uint64(time.Now().UnixMilli()))
	if err != nil {
		return 0, err
	}
	go s.runExport(id, req.BabyID, req.UserID, role, req.WithMedia)
	return id, nil
}

func (s *DefaultBackupService) runExport(taskID, babyID, userID uint64, role uint8, withMedia bool) {
	_ = s.repo.UpdateTask(taskID, "progress", 10, "", "", 0)
	onlyPub := uint64(0)
	scope := "full"
	if role == identity.RoleMember {
		onlyPub = userID
		scope = "own_media"
	}
	recs, err := s.repo.ListRecords(babyID, onlyPub)
	if err != nil {
		s.fail(taskID, err)
		return
	}
	ids := make([]uint64, len(recs))
	for i, r := range recs {
		ids[i] = r.ID
	}
	media, err := s.repo.ListMedia(ids)
	if err != nil {
		s.fail(taskID, err)
		return
	}
	var growth []data.BackupGrowth
	var miles []data.BackupMilestone
	if scope == "full" {
		growth, err = s.repo.ListGrowth(babyID)
		if err != nil {
			s.fail(taskID, err)
			return
		}
		miles, err = s.repo.ListMilestones(babyID)
		if err != nil {
			s.fail(taskID, err)
			return
		}
	}
	dir := path.Join("data", "backup")
	_ = os.MkdirAll(dir, 0o755)
	cleanOldBackups(dir)
	zipPath := path.Join(dir, fmt.Sprintf("task_%d.zip", taskID))
	sum, err := writeBackupZip(zipPath, babyID, scope, recs, media, growth, miles, withMedia)
	if err != nil {
		s.fail(taskID, err)
		return
	}
	result, _ := json.Marshal(map[string]any{
		"sha256": sum, "record_count": len(recs), "media_count": len(media), "path": zipPath,
	})
	_ = s.repo.UpdateTask(taskID, "done", 100, string(result), "", uint64(time.Now().UnixMilli()))
}

func (s *DefaultBackupService) fail(taskID uint64, err error) {
	_ = s.repo.UpdateTask(taskID, "failed", 0, "", err.Error(), uint64(time.Now().UnixMilli()))
}

func cleanOldBackups(dir string) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	cut := time.Now().Add(-24 * time.Hour)
	for _, e := range entries {
		info, err := e.Info()
		if err != nil || info.ModTime().After(cut) {
			continue
		}
		_ = os.Remove(path.Join(dir, e.Name()))
	}
}

func shaOf(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

func mediaZipPath(m data.BackupMedia) string {
	ext := path.Ext(m.StorageKey)
	if ext == "" {
		if m.MediaType == 2 {
			ext = ".mp4"
		} else {
			ext = ".jpg"
		}
	}
	folder := "images"
	if m.MediaType == 2 {
		folder = "videos"
	}
	return fmt.Sprintf("%s/%d%s", folder, m.ID, ext)
}

func writeZipEntry(zw *zip.Writer, name string, src io.Reader) (manifestFile, error) {
	w, err := zw.Create(name)
	if err != nil {
		return manifestFile{}, err
	}
	h := sha256.New()
	n, err := io.Copy(w, io.TeeReader(src, h))
	if err != nil {
		return manifestFile{}, err
	}
	return manifestFile{Path: name, SHA: hex.EncodeToString(h.Sum(nil)), Size: n}, nil
}

func writeBackupZip(dst string, babyID uint64, scope string, recs []data.BackupRecord, media []data.BackupMedia, growth []data.BackupGrowth, miles []data.BackupMilestone, withMedia bool) (string, error) {
	f, err := os.Create(dst)
	if err != nil {
		return "", err
	}
	defer f.Close()
	sum := sha256.New()
	zw := zip.NewWriter(io.MultiWriter(f, sum))

	byRec := map[uint64][]data.BackupMedia{}
	for _, m := range media {
		byRec[m.RecordID] = append(byRec[m.RecordID], m)
	}
	payload := zipData{SchemaVersion: 1, BabyID: babyID, Records: []zipRecord{}, Growth: []zipGrowth{}, Milestones: []zipMile{}}
	for _, r := range recs {
		item := zipRecord{
			ID: r.ID, Type: r.Type, Title: r.Title, Content: r.Content, PublishAt: r.PublishAt,
			Publisher: r.Publisher, Location: r.Location, Mood: r.Mood, Weather: r.Weather,
		}
		for _, m := range byRec[r.ID] {
			rel := mediaZipPath(m)
			item.Media = append(item.Media, zipMedia{ID: m.ID, MediaType: m.MediaType, SHA: m.Sha256, Mime: m.Mime, Path: rel, Size: m.SizeBytes})
		}
		payload.Records = append(payload.Records, item)
	}
	for _, g := range growth {
		item := zipGrowth{Date: g.Date, Note: g.Note}
		if g.HeightCm.Valid {
			v := g.HeightCm.Float64
			item.Height = &v
		}
		if g.WeightKg.Valid {
			v := g.WeightKg.Float64
			item.Weight = &v
		}
		if g.HeadCm.Valid {
			v := g.HeadCm.Float64
			item.Head = &v
		}
		payload.Growth = append(payload.Growth, item)
	}
	for _, m := range miles {
		payload.Milestones = append(payload.Milestones, zipMile{MilestoneID: m.MilestoneID, AchievedAt: m.AchievedAt, CreatedBy: m.CreatedBy})
	}
	raw, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		return "", err
	}
	man := manifestDoc{}
	man.Meta.BabyID = babyID
	man.Meta.ExportedAt = time.Now().Format(time.RFC3339)
	man.Meta.Schema = 1
	man.Meta.RecordCount = len(payload.Records)
	man.Meta.MediaCount = len(media)
	man.Meta.Scope = scope
	dataEntry, err := writeZipEntry(zw, "data.json", bytes.NewReader(raw))
	if err != nil {
		return "", err
	}
	man.Files = append(man.Files, dataEntry)
	readme, err := writeZipEntry(zw, "README.txt", strings.NewReader("宝宝手账备份。导入前不要改里面的文件。改 1 个字节，导入会失败。\n"))
	if err != nil {
		return "", err
	}
	man.Files = append(man.Files, readme)
	if withMedia {
		for _, m := range media {
			rel := mediaZipPath(m)
			rf, rerr := os.Open(path.Join("data", m.StorageKey))
			if rerr != nil {
				continue
			}
			entry, werr := writeZipEntry(zw, rel, rf)
			rf.Close()
			if werr != nil {
				return "", werr
			}
			man.Files = append(man.Files, entry)
		}
	}
	manRaw, err := json.MarshalIndent(man, "", "  ")
	if err != nil {
		return "", err
	}
	w, err := zw.Create("manifest.json")
	if err != nil {
		return "", err
	}
	if _, err := w.Write(manRaw); err != nil {
		return "", err
	}
	if err := zw.Close(); err != nil {
		return "", err
	}
	return hex.EncodeToString(sum.Sum(nil)), nil
}

func verifyHashed(got map[string]manifestFile, man manifestDoc) error {
	for _, item := range man.Files {
		body, ok := got[item.Path]
		if !ok || body.Size != item.Size || body.SHA != item.SHA {
			return fmt.Errorf("%w: %s", svcerr.ErrHashMismatch, item.Path)
		}
	}
	return nil
}

func verifyFiles(files map[string][]byte, man manifestDoc) error {
	for _, item := range man.Files {
		body, ok := files[item.Path]
		if !ok {
			return fmt.Errorf("%w: missing %s", svcerr.ErrHashMismatch, item.Path)
		}
		if int64(len(body)) != item.Size || shaOf(body) != item.SHA {
			return fmt.Errorf("%w: %s", svcerr.ErrHashMismatch, item.Path)
		}
	}
	return nil
}

func importDecision(found bool, existingBaby, target uint64) string {
	if !found {
		return "add"
	}
	if existingBaby == target {
		return "skip"
	}
	return "conflict"
}

func (s *DefaultBackupService) Status(userID, taskID uint64) (*BackupStatus, error) {
	t, err := s.repo.GetTask(taskID)
	if err != nil {
		return nil, err
	}
	if t == nil || t.UserID != userID {
		return nil, svcerr.ErrPermissionDenied
	}
	st := &BackupStatus{TaskID: t.ID, Status: t.Status, Progress: t.Progress, FailReason: t.ErrorMsg}
	if t.ResultJSON != "" {
		var extra struct {
			SHA      string `json:"sha256"`
			Added    int    `json:"added"`
			Skipped  int    `json:"skipped"`
			Conflict int    `json:"conflicts"`
		}
		_ = json.Unmarshal([]byte(t.ResultJSON), &extra)
		st.SHA256 = extra.SHA
		st.Added = extra.Added
		st.Skipped = extra.Skipped
		st.Conflict = extra.Conflict
	}
	return st, nil
}

func (s *DefaultBackupService) ZipPath(userID, taskID uint64) (string, error) {
	t, err := s.repo.GetTask(taskID)
	if err != nil {
		return "", err
	}
	if t == nil || t.UserID != userID || t.Status != "done" || t.TaskType != "export" {
		return "", svcerr.ErrPermissionDenied
	}
	p := path.Join("data", "backup", fmt.Sprintf("task_%d.zip", taskID))
	if _, err := os.Stat(p); err != nil {
		return "", svcerr.ErrNotFound
	}
	return p, nil
}

func safeZipName(name string) bool {
	if name == "manifest.json" || name == "data.json" || name == "README.txt" {
		return true
	}
	if strings.Contains(name, "..") || strings.HasPrefix(name, "/") {
		return false
	}
	return strings.HasPrefix(name, "images/") || strings.HasPrefix(name, "videos/")
}

func (s *DefaultBackupService) Import(userID, babyID uint64, zipPath string) (*BackupStatus, error) {
	role, err := identity.LookupBabyRole(userID, babyID)
	if err != nil {
		return nil, err
	}
	if role != identity.RoleOwner {
		return nil, svcerr.ErrPermissionDenied
	}
	zr, err := zip.OpenReader(zipPath)
	if err != nil {
		return nil, svcerr.ErrParamInvalid
	}
	defer zr.Close()
	got := map[string]manifestFile{}
	byName := map[string]*zip.File{}
	var man manifestDoc
	var dataJSON []byte
	for _, f := range zr.File {
		if !safeZipName(f.Name) {
			return nil, svcerr.ErrParamInvalid
		}
		byName[f.Name] = f
		rc, err := f.Open()
		if err != nil {
			return nil, fmt.Errorf("%w: %s", svcerr.ErrHashMismatch, f.Name)
		}
		if f.Name == "manifest.json" {
			body, rerr := io.ReadAll(rc)
			rc.Close()
			if rerr != nil || json.Unmarshal(body, &man) != nil {
				return nil, svcerr.ErrParamInvalid
			}
			continue
		}
		h := sha256.New()
		var buf bytes.Buffer
		dst := io.Writer(h)
		if f.Name == "data.json" {
			dst = io.MultiWriter(h, &buf)
		}
		n, rerr := io.Copy(dst, rc)
		rc.Close()
		if rerr != nil {
			return nil, fmt.Errorf("%w: %s", svcerr.ErrHashMismatch, f.Name)
		}
		got[f.Name] = manifestFile{Path: f.Name, SHA: hex.EncodeToString(h.Sum(nil)), Size: n}
		if f.Name == "data.json" {
			dataJSON = buf.Bytes()
		}
	}
	if err := verifyHashed(got, man); err != nil {
		return &BackupStatus{Status: "failed", FailReason: err.Error()}, err
	}
	if len(dataJSON) == 0 {
		return nil, svcerr.ErrParamInvalid
	}
	var payload zipData
	if err := json.Unmarshal(dataJSON, &payload); err != nil {
		return nil, svcerr.ErrParamInvalid
	}
	now := uint64(time.Now().UnixMilli())
	report := &BackupStatus{Status: "done", Progress: 100}
	for _, rec := range payload.Records {
		existBaby, found, err := s.repo.RecordBaby(rec.ID)
		if err != nil {
			return nil, err
		}
		switch importDecision(found, existBaby, babyID) {
		case "skip":
			report.Skipped++
			continue
		case "conflict":
			report.Conflict++
			continue
		}
		row := data.BackupRecord{
			ID: rec.ID, BabyID: babyID, Publisher: rec.Publisher, Type: rec.Type,
			Title: rec.Title, Content: rec.Content, PublishAt: rec.PublishAt,
			Location: rec.Location, Mood: rec.Mood, Weather: rec.Weather,
		}
		if row.Publisher == 0 {
			row.Publisher = userID
		}
		if err := s.repo.InsertRecord(row, now); err != nil {
			return nil, err
		}
		report.Added++
		for _, m := range rec.Media {
			src := byName[m.Path]
			if src == nil {
				continue
			}
			ext := path.Ext(m.Path)
			key := path.Join("baby-growth", "import", got[m.Path].SHA+ext)
			dst := path.Join("data", key)
			_ = os.MkdirAll(path.Dir(dst), 0o755)
			out, err := os.Create(dst)
			if err != nil {
				return nil, err
			}
			rc, err := src.Open()
			if err != nil {
				out.Close()
				return nil, err
			}
			_, err = io.Copy(out, rc)
			rc.Close()
			out.Close()
			if err != nil {
				return nil, err
			}
			media := data.BackupMedia{MediaType: m.MediaType, Sha256: got[m.Path].SHA, SizeBytes: uint64(got[m.Path].Size), Mime: m.Mime}
			if err := s.repo.InsertMedia(babyID, rec.ID, media, key, now); err != nil {
				if strings.Contains(err.Error(), "Duplicate") {
					continue
				}
				return nil, err
			}
		}
	}
	for _, g := range payload.Growth {
		exists, err := s.repo.GrowthExists(babyID, g.Date)
		if err != nil {
			return nil, err
		}
		if exists {
			report.Skipped++
			continue
		}
		row := data.BackupGrowth{Date: g.Date, Note: g.Note}
		if g.Height != nil {
			row.HeightCm = sql.NullFloat64{Float64: *g.Height, Valid: true}
		}
		if g.Weight != nil {
			row.WeightKg = sql.NullFloat64{Float64: *g.Weight, Valid: true}
		}
		if g.Head != nil {
			row.HeadCm = sql.NullFloat64{Float64: *g.Head, Valid: true}
		}
		if err := s.repo.InsertGrowth(babyID, row, now); err != nil {
			return nil, err
		}
		report.Added++
	}
	for _, m := range payload.Milestones {
		exists, err := s.repo.MilestoneExists(babyID, m.MilestoneID)
		if err != nil {
			return nil, err
		}
		if exists {
			report.Skipped++
			continue
		}
		if err := s.repo.InsertMilestone(babyID, data.BackupMilestone{MilestoneID: m.MilestoneID, AchievedAt: m.AchievedAt, CreatedBy: m.CreatedBy}, now); err != nil {
			return nil, err
		}
		report.Added++
	}
	return report, nil
}
