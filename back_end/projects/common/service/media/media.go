package media

import (
	"errors"
	"io"
	"net/http"
	"os"
	"path"
	"strings"

	"github.com/glstr/futty_golang/back_end/infra/db/seaweedfs"
	"github.com/glstr/futty_golang/back_end/infra/utils"
)

var (
	ErrMediaNotFound    = errors.New("media not found")
	ErrMediaUnavailable = errors.New("media unavailable")
	ErrMediaPathInvalid = errors.New("media path invalid")
)

type MediaImportReq struct {
	LocalDir    string
	RemoteDir   string
	Recursive   *bool
	DryRun      bool
	SkipExist   *bool
	Flatten     bool
	Concurrency int
	AllowedExts []string
	OnlyImages  *bool
}

type MediaImportError struct {
	LocalPath  string
	RemotePath string
	Code       int
	Msg        string
}

type MediaImportResult struct {
	LocalDir     string
	RemoteDir    string
	TotalScanned int
	TotalImages  int
	Imported     int
	Skipped      int
	Failed       int
	Errors       []*MediaImportError
	ElapsedMs    int64
	DryRun       bool
}

type MediaOpenResult struct {
	LocalPath     string
	Status        int
	ContentLength int64
	ContentType   string
	ContentRange  string
	Body          io.ReadCloser
}

func SaveUploadedMedia(container, key string, body []byte, contentType string) (string, error) {
	fsPath := path.Join("/", container, key)
	if contentType == "" {
		contentType = http.DetectContentType(body)
	}
	if seaweedfs.GetClient() == nil {
		if err := saveMediaLocal(container, key, body); err != nil {
			return "", err
		}
		return path.Join(container, key), nil
	}
	if err := seaweedfs.Upload(fsPath, body, contentType); err != nil {
		return "", err
	}
	return path.Join(container, key), nil
}

func ImportMediaDir(req MediaImportReq, forceDryRun bool) (*MediaImportResult, error) {
	opt := &seaweedfs.ImportDirOptions{
		Recursive:   true,
		SkipExist:   true,
		OnlyImages:  true,
		DryRun:      req.DryRun || forceDryRun,
		Flatten:     req.Flatten,
		Concurrency: req.Concurrency,
		AllowedExts: req.AllowedExts,
	}
	if req.Recursive != nil {
		opt.Recursive = *req.Recursive
	}
	if req.SkipExist != nil {
		opt.SkipExist = *req.SkipExist
	}
	if req.OnlyImages != nil {
		opt.OnlyImages = *req.OnlyImages
	}

	custom := req.Recursive != nil || req.SkipExist != nil || req.OnlyImages != nil ||
		req.Flatten || req.Concurrency != 0 || len(req.AllowedExts) > 0
	var (
		in  *seaweedfs.ImportDirResult
		err error
	)
	if forceDryRun || custom {
		in, err = seaweedfs.ImportLocalDirWithOpt(req.LocalDir, req.RemoteDir, opt)
	} else {
		in, err = seaweedfs.ImportLocalDir(req.LocalDir, req.RemoteDir)
	}
	if err != nil {
		return nil, err
	}
	return mapImportResult(in), nil
}

func OpenMedia(container, key, rangeHeader string) (*MediaOpenResult, error) {
	if !safeMediaPart(container) || !safeMediaPart(key) {
		return nil, ErrMediaPathInvalid
	}
	local := path.Join(utils.ResolveDataDir(), container, key)
	if st, err := os.Stat(local); err == nil && !st.IsDir() {
		return &MediaOpenResult{LocalPath: local}, nil
	}
	resp, err := seaweedfs.Open(path.Join("/", container, key), rangeHeader)
	if err != nil {
		if err == seaweedfs.ErrNotFound || err == seaweedfs.ErrSeaweedFSNotInitialized {
			return nil, ErrMediaNotFound
		}
		return nil, ErrMediaUnavailable
	}
	contentType := resp.Header.Get("Content-Type")
	out := &MediaOpenResult{
		Status:        resp.StatusCode,
		ContentLength: resp.ContentLength,
		ContentType:   contentType,
		ContentRange:  resp.Header.Get("Content-Range"),
		Body:          resp.Body,
	}
	return out, nil
}

func DataDir() string {
	return utils.ResolveDataDir()
}

func LocalMediaPath(container, key string) string {
	return path.Join(utils.ResolveDataDir(), container, key)
}

func saveMediaLocal(container, key string, body []byte) error {
	dst := LocalMediaPath(container, key)
	if err := os.MkdirAll(path.Dir(dst), 0o755); err != nil {
		return err
	}
	return os.WriteFile(dst, body, 0o644)
}

func safeMediaPart(s string) bool {
	if s == "" || strings.Contains(s, "..") || strings.Contains(s, "\\") {
		return false
	}
	if strings.HasPrefix(s, "/") {
		return false
	}
	return true
}

func mapImportResult(in *seaweedfs.ImportDirResult) *MediaImportResult {
	if in == nil {
		return nil
	}
	out := &MediaImportResult{
		LocalDir:     in.LocalDir,
		RemoteDir:    in.RemoteDir,
		TotalScanned: in.TotalScanned,
		TotalImages:  in.TotalImages,
		Imported:     in.Imported,
		Skipped:      in.Skipped,
		Failed:       in.Failed,
		ElapsedMs:    in.ElapsedMs,
		DryRun:       in.DryRun,
	}
	if len(in.Errors) == 0 {
		return out
	}
	maxErrs := len(in.Errors)
	if maxErrs > 100 {
		maxErrs = 100
	}
	out.Errors = make([]*MediaImportError, 0, maxErrs)
	for i := 0; i < maxErrs; i++ {
		e := in.Errors[i]
		if e == nil {
			continue
		}
		out.Errors = append(out.Errors, &MediaImportError{
			LocalPath:  e.LocalPath,
			RemotePath: e.RemotePath,
			Code:       e.Code,
			Msg:        e.Msg,
		})
	}
	return out
}
