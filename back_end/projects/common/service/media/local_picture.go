package media

import (
	"crypto/md5"
	"database/sql"
	"encoding/hex"
	"fmt"
	"github.com/glstr/futty_golang/back_end/projects/common/service/svcerr"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/glstr/futty_golang/back_end/infra/global"
	"github.com/glstr/futty_golang/back_end/infra/logger"
	data "github.com/glstr/futty_golang/back_end/projects/common/repo/media"
	"github.com/glstr/futty_golang/back_end/infra/utils"
)

// 备注：如需扩展支持 bmp/tiff/webp 解析分辨率，需额外 go get golang.org/x/image，并启用以下 import：
//	_ "golang.org/x/image/bmp"
//	_ "golang.org/x/image/tiff"
//	_ "golang.org/x/image/webp"
// 当前默认仅用标准库 jpeg/png/gif 解码器，其它格式解析失败时记录 errors[].code=3 后继续，不整体报错。

type LocalPictureInfo = data.LocalPictureInfo

type GetLocalPictureListReq struct {
	Page     int    `json:"page"`
	PageSize int    `json:"page_size"`
	Keyword  string `json:"keyword"`
	Ext      string `json:"ext"`
	Status   int8   `json:"status"`
	OrderBy  string `json:"order_by"`
}

type GetLocalPictureListResp struct {
	Total    int64               `json:"total"`
	Page     int                 `json:"page"`
	PageSize int                 `json:"page_size"`
	List     []*LocalPictureInfo `json:"list"`
}

type ImportPictureErrorItem struct {
	FilePath string `json:"file_path"`
	Code     int    `json:"code"`
	Msg      string `json:"msg"`
}

type ImportLocalPictureReq struct {
	ScanPath    string   `json:"scan_path"`
	Recursive   bool     `json:"recursive"`
	ForceRescan bool     `json:"force_rescan"`
	AllowedExts []string `json:"allowed_exts"`
	DryRun      bool     `json:"dry_run"`
}

type ImportLocalPictureResp struct {
	ScanPath     string                    `json:"scan_path"`
	TotalScanned int                       `json:"total_scanned"`
	Total        int64                     `json:"total"`
	Inserted     int64                     `json:"inserted"`
	Updated      int64                     `json:"updated"`
	Skipped      int64                     `json:"skipped"`
	Errors       []*ImportPictureErrorItem `json:"errors"`
	ElapsedMs    int64                     `json:"elapsed_ms"`
	DryRun       bool                      `json:"dry_run"`
}

type LocalPictureService interface {
	GetLocalPictureList(req *GetLocalPictureListReq) (*GetLocalPictureListResp, error)
	ImportLocalPicture(req *ImportLocalPictureReq) (*ImportLocalPictureResp, error)
	InitSchema() error
}

var (
	localPictureOnce sync.Once
	localPictureSvc  LocalPictureService
)

func GetLocalPictureService() LocalPictureService {
	localPictureOnce.Do(func() {
		db := global.GCliResource.SqlDB
		localPictureSvc = &DefaultLocalPictureService{
			db:   db,
			repo: data.NewLocalPictureRepoSql(db),
		}
	})
	return localPictureSvc
}

type DefaultLocalPictureService struct {
	db   *sql.DB
	repo data.LocalPictureRepo
}

func (s *DefaultLocalPictureService) ready() bool {
	return s != nil && s.db != nil && s.repo != nil
}

func (s *DefaultLocalPictureService) InitSchema() error {
	if !s.ready() {
		return svcerr.ErrPictureDBNotReady
	}
	return s.repo.CreateTable()
}

var defaultAllowedExts = []string{"jpg", "jpeg", "png", "gif", "webp", "bmp", "tiff", "tif"}

func allowedExtSet(exts []string) map[string]struct{} {
	if len(exts) == 0 {
		exts = defaultAllowedExts
	}
	m := make(map[string]struct{}, len(exts))
	for _, e := range exts {
		e = strings.ToLower(strings.TrimLeft(e, "."))
		if e != "" {
			m[e] = struct{}{}
		}
	}
	return m
}

func (s *DefaultLocalPictureService) resolveScanPath(reqScan string) (string, error) {
	if reqScan == "" {
		reqScan = filepath.Join(utils.ResolveDataDir(), "picture")
	}
	if strings.Contains(reqScan, "..") {
		return "", fmt.Errorf("scan_path contains '..' which is not allowed: %s", reqScan)
	}
	resolved := filepath.Clean(reqScan)
	if !filepath.IsAbs(resolved) {
		root, err := utils.FindProjectRoot()
		if err != nil || root == "" {
			cwd, _ := os.Getwd()
			root = cwd
		}
		resolved = filepath.Join(root, resolved)
	}
	st, err := os.Stat(resolved)
	if err != nil {
		return "", fmt.Errorf("scan_path stat failed: %v", err)
	}
	if !st.IsDir() {
		return "", fmt.Errorf("scan_path is not a directory: %s", reqScan)
	}
	return resolved, nil
}

func resolveRel(path string) string {
	cwd, err := os.Getwd()
	if err != nil {
		return path
	}
	cwd = filepath.Clean(cwd)
	path = filepath.Clean(path)
	rel, err := filepath.Rel(cwd, path)
	if err != nil {
		return path
	}
	return filepath.ToSlash(rel)
}

func picFpEqual(a, b string) bool {
	a = filepath.ToSlash(filepath.Clean(a))
	b = filepath.ToSlash(filepath.Clean(b))
	return a == b
}

type accessURLMapping struct {
	AbsDir    string
	URLPrefix string
}

func buildAccessURLMappings() []accessURLMapping {
	defaultLocal := filepath.Join(utils.ResolveDataDir(), "picture")
	return []accessURLMapping{
		{AbsDir: "/Users/sweetie/Pictures/pic", URLPrefix: "/static/user_picture/"},
		{AbsDir: "/Users/sweetie/Pictures/pic/", URLPrefix: "/static/user_picture/"},
		{AbsDir: defaultLocal, URLPrefix: "/static/picture/"},
		{AbsDir: filepath.Clean("data/picture"), URLPrefix: "/static/picture/"},
	}
}

func accessURLFor(absFilePath string, filename string, mappings []accessURLMapping) string {
	absClean := filepath.Clean(absFilePath)
	var best *accessURLMapping
	bestLen := -1
	for i := range mappings {
		d := filepath.Clean(mappings[i].AbsDir)
		if len(d) > bestLen {
			rel, err := filepath.Rel(d, absClean)
			if err == nil && !strings.HasPrefix(rel, "..") && rel != ".." {
				bestLen = len(d)
				best = &mappings[i]
			}
		}
	}
	if best != nil {
		return best.URLPrefix + filename
	}
	return "/static/picture/" + filename
}

func fileMD5(absPath string) (string, error) {
	f, err := os.Open(absPath)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := md5.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

func detectSizeAndMime(absPath string) (int64, string, error) {
	f, err := os.Open(absPath)
	if err != nil {
		return 0, "", err
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		return 0, "", err
	}
	var head [512]byte
	n, _ := f.Read(head[:])
	mime := http.DetectContentType(head[:n])
	return st.Size(), mime, nil
}

func imageDimension(absPath string) (int, int, error) {
	f, err := os.Open(absPath)
	if err != nil {
		return 0, 0, err
	}
	defer f.Close()
	cfg, _, err := image.DecodeConfig(f)
	if err != nil {
		return 0, 0, err
	}
	return cfg.Width, cfg.Height, nil
}

func (s *DefaultLocalPictureService) GetLocalPictureList(req *GetLocalPictureListReq) (*GetLocalPictureListResp, error) {
	if !s.ready() {
		return nil, svcerr.ErrPictureDBNotReady
	}
	if req == nil {
		req = &GetLocalPictureListReq{}
	}
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.PageSize <= 0 {
		req.PageSize = 20
	}
	if req.PageSize > 500 {
		req.PageSize = 500
	}
	if req.Status == 0 {
		req.Status = 1
	}
	cond := map[string]interface{}{
		"status": uint8(req.Status),
	}
	total, err := s.repo.Count(cond, req.Keyword, req.Ext)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, svcerr.ErrPictureDBNotReady
		}
		return nil, err
	}
	list, err := s.repo.List(cond, req.Keyword, req.Ext, req.OrderBy, req.Page, req.PageSize)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, svcerr.ErrPictureDBNotReady
		}
		return nil, err
	}
	return &GetLocalPictureListResp{
		Total:    total,
		Page:     req.Page,
		PageSize: req.PageSize,
		List:     list,
	}, nil
}

func (s *DefaultLocalPictureService) ImportLocalPicture(req *ImportLocalPictureReq) (*ImportLocalPictureResp, error) {
	if req == nil {
		req = &ImportLocalPictureReq{}
	}
	if !req.DryRun && !s.ready() {
		return nil, svcerr.ErrPictureDBNotReady
	}
	startMs := utils.NowMs()
	resp := &ImportLocalPictureResp{DryRun: req.DryRun}
	extSet := allowedExtSet(req.AllowedExts)
	scanRoot, err := s.resolveScanPath(req.ScanPath)
	if err != nil {
		return nil, err
	}
	resp.ScanPath = filepath.ToSlash(resolveRel(scanRoot))
	mappings := buildAccessURLMappings()
	var toInsert []*LocalPictureInfo
	errs := make([]*ImportPictureErrorItem, 0, 4)
	var totalScanned int
	var skipped int64

	walkFn := func(absPath string, info os.FileInfo, werr error) error {
		if werr != nil {
			errs = append(errs, &ImportPictureErrorItem{FilePath: absPath, Code: 1, Msg: truncate(werr.Error())})
			return nil
		}
		if info.IsDir() {
			if absPath == scanRoot {
				return nil
			}
			if !req.Recursive {
				return filepath.SkipDir
			}
			return nil
		}
		ext := strings.ToLower(strings.TrimLeft(filepath.Ext(absPath), "."))
		if _, ok := extSet[ext]; !ok {
			return nil
		}
		totalScanned++
		sizeBytes := info.Size()
		mtimeMs := uint64(info.ModTime().UnixNano() / 1e6)
		relPath := filepath.ToSlash(resolveRel(absPath))
		if !req.ForceRescan {
			exist, gerr := s.repo.GetByFilePath(relPath)
			if gerr == sql.ErrNoRows {
				gerr = nil
				exist = nil
			}
			if gerr != nil {
				errs = append(errs, &ImportPictureErrorItem{FilePath: relPath, Code: 4, Msg: truncate(gerr.Error())})
			} else if exist != nil && uint64(sizeBytes) == exist.SizeBytes && mtimeMs == exist.MtimeMs && exist.MD5 != "" &&
				picFpEqual(resolveRel(absPath), exist.FilePath) {
				skipped++
				return nil
			}
		}
		_, mime, mErr := detectSizeAndMime(absPath)
		if mErr != nil {
			errs = append(errs, &ImportPictureErrorItem{FilePath: relPath, Code: 1, Msg: truncate(mErr.Error())})
			return nil
		}
		md5Hex, md5Err := fileMD5(absPath)
		if md5Err != nil {
			errs = append(errs, &ImportPictureErrorItem{FilePath: relPath, Code: 2, Msg: truncate(md5Err.Error())})
			return nil
		}
		w, h, dimErr := imageDimension(absPath)
		var dimCode = ""
		if dimErr != nil {
			errs = append(errs, &ImportPictureErrorItem{FilePath: relPath, Code: 3, Msg: truncate(dimErr.Error())})
			dimCode = truncate(dimErr.Error())
		}
		filename := filepath.Base(absPath)
		now := uint64(utils.NowMs())
		pic := &LocalPictureInfo{
			Filename:    filename,
			Ext:         ext,
			MimeType:    mime,
			SizeBytes:   uint64(sizeBytes),
			Width:       uint(w),
			Height:      uint(h),
			MD5:         md5Hex,
			FilePath:    relPath,
			FilePathAbs: absPath,
			AccessURL:   accessURLFor(absPath, filename, mappings),
			Status:      1,
			MtimeMs:     mtimeMs,
			CreatedAt:   now,
			UpdatedAt:   now,
			Remark:      dimCode,
		}
		toInsert = append(toInsert, pic)
		return nil
	}

	if req.Recursive {
		_ = filepath.Walk(scanRoot, walkFn)
	} else {
		entries, rerr := os.ReadDir(scanRoot)
		if rerr != nil {
			return nil, rerr
		}
		for _, en := range entries {
			info, ierr := en.Info()
			if ierr != nil {
				continue
			}
			_ = walkFn(filepath.Join(scanRoot, en.Name()), info, nil)
		}
	}
	resp.TotalScanned = totalScanned
	resp.Skipped = skipped
	resp.Errors = errs
	if req.DryRun {
		total, _ := s.repo.Count(map[string]interface{}{"status": uint8(1)}, "", "")
		resp.Total = total
		resp.Inserted = int64(len(toInsert))
		resp.ElapsedMs = utils.NowMs() - startMs
		return resp, nil
	}
	ins, upd, uperr := s.repo.Upsert(toInsert)
	if uperr != nil {
		if uperr == sql.ErrNoRows {
			return nil, svcerr.ErrPictureDBNotReady
		}
		return nil, uperr
	}
	resp.Inserted = ins
	resp.Updated = upd
	total, cerr := s.repo.Count(map[string]interface{}{"status": uint8(1)}, "", "")
	if cerr == nil {
		resp.Total = total
	}
	resp.ElapsedMs = utils.NowMs() - startMs
	logger.Notice("ImportLocalPicture scan[%s] scanned[%d] inserted[%d] updated[%d] skipped[%d] errors[%d]",
		resp.ScanPath, totalScanned, ins, upd, skipped, len(errs))
	return resp, nil
}

func truncate(s string) string {
	if len(s) <= 200 {
		return s
	}
	return s[:200]
}
