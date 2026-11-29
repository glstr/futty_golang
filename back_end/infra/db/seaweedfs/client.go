package seaweedfs

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

var (
	defaultClient *seaweedFSClient
)

const (
	defaultHTTPTimeout = 60 * time.Second
	defaultListLimit   = 100
)

type seaweedFSClient struct {
	filerURL  string
	masterURL string
	http      *http.Client
}

type filerEntryJSON struct {
	FullPath        string          `json:"FullPath"`
	Mtime           int64           `json:"Mtime"`
	Crtime          int64           `json:"Crtime"`
	Mode            uint32          `json:"Mode"`
	FileSize        int64           `json:"FileSize"`
	Name            string          `json:"Name"`
	Mime            string          `json:"Mime"`
	IsDirectory     bool            `json:"IsDirectory"`
	Chunks          json.RawMessage `json:"Chunks,omitempty"`
	HardLinkCounter int64           `json:"HardLinkCounter,omitempty"`
}

type filerListJSON struct {
	Path                  string           `json:"Path"`
	Entries               []filerEntryJSON `json:"Entries"`
	Limit                 int              `json:"Limit"`
	LastFileName          string           `json:"LastFileName,omitempty"`
	ShouldDisplayLoadMore bool             `json:"ShouldDisplayLoadMore,omitempty"`
	Total                 int64            `json:"Total,omitempty"`
	Error                 string           `json:"error,omitempty"`
}

func InitSeaweedFSClient(cfg *SeaweedFSConfig) error {
	if cfg == nil {
		return errorsNew("seaweedfs: nil config")
	}
	if cfg.FilerURL == "" {
		return errorsNew("seaweedfs: empty FilerURL")
	}
	filerURL := strings.TrimRight(cfg.FilerURL, "/")
	masterURL := strings.TrimRight(cfg.MasterURL, "/")
	defaultClient = &seaweedFSClient{
		filerURL:  filerURL,
		masterURL: masterURL,
		http: &http.Client{
			Timeout: defaultHTTPTimeout,
		},
	}
	return nil
}

func errorsNew(s string) error { return fmt.Errorf("%s", s) }

func normalizePath(p string) (string, error) {
	if p == "" {
		p = "/"
	}
	if !strings.HasPrefix(p, "/") {
		return "", ErrInvalidPath
	}
	cleaned := path.Clean(p)
	if strings.Contains(cleaned, "..") {
		return "", ErrInvalidPath
	}
	return cleaned, nil
}

func (c *seaweedFSClient) Upload(path string, content []byte, contentType string) error {
	if content == nil {
		content = []byte{}
	}
	return c.UploadReader(path, &byteReader{b: content}, int64(len(content)), contentType)
}

type byteReader struct {
	b   []byte
	off int
}

func (r *byteReader) Read(p []byte) (int, error) {
	if r.off >= len(r.b) {
		return 0, io.EOF
	}
	n := copy(p, r.b[r.off:])
	r.off += n
	return n, nil
}

func (c *seaweedFSClient) UploadReader(fsPath string, reader io.Reader, size int64, contentType string) error {
	normalized, err := normalizePath(fsPath)
	if err != nil {
		return err
	}
	reqURL := c.filerURL + normalized
	req, err := http.NewRequest(http.MethodPost, reqURL, reader)
	if err != nil {
		return err
	}
	if size > 0 {
		req.ContentLength = size
	}
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	} else {
		req.Header.Set("Content-Type", "application/octet-stream")
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		b, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("seaweedfs upload %s failed: HTTP %d %s", normalized, resp.StatusCode, strings.TrimSpace(string(b)))
	}
	return nil
}

func (c *seaweedFSClient) Download(fsPath string) ([]byte, error) {
	rc, err := c.DownloadReader(fsPath)
	if err != nil {
		return nil, err
	}
	defer rc.Close()
	return io.ReadAll(rc)
}

func (c *seaweedFSClient) DownloadReader(fsPath string) (io.ReadCloser, error) {
	normalized, err := normalizePath(fsPath)
	if err != nil {
		return nil, err
	}
	reqURL := c.filerURL + normalized
	req, err := http.NewRequest(http.MethodGet, reqURL, nil)
	if err != nil {
		return nil, err
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode == http.StatusNotFound {
		resp.Body.Close()
		return nil, ErrNotFound
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		b, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		return nil, fmt.Errorf("seaweedfs download %s failed: HTTP %d %s", normalized, resp.StatusCode, strings.TrimSpace(string(b)))
	}
	return resp.Body, nil
}

func (c *seaweedFSClient) Open(fsPath, rangeHeader string) (*http.Response, error) {
	normalized, err := normalizePath(fsPath)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequest(http.MethodGet, c.filerURL+normalized, nil)
	if err != nil {
		return nil, err
	}
	if rangeHeader != "" {
		req.Header.Set("Range", rangeHeader)
	}
	// 视频播放会持续读响应，不能套上传用的 60 秒总超时。
	cli := &http.Client{Transport: c.http.Transport}
	resp, err := cli.Do(req)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode == http.StatusNotFound {
		resp.Body.Close()
		return nil, ErrNotFound
	}
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusPartialContent {
		b, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		return nil, fmt.Errorf("seaweedfs open %s failed: HTTP %d %s", normalized, resp.StatusCode, strings.TrimSpace(string(b)))
	}
	return resp, nil
}

func (c *seaweedFSClient) Stat(fsPath string) (*FileEntry, error) {
	normalized, err := normalizePath(fsPath)
	if err != nil {
		return nil, err
	}
	parent := path.Dir(normalized)
	name := path.Base(normalized)
	if parent == "." {
		parent = "/"
	}
	if normalized == "/" {
		return &FileEntry{
			Name:     "/",
			FullPath: "/",
			IsDir:    true,
			Modified: time.Unix(0, 0),
		}, nil
	}
	res, err := c.listDir(parent, 0, "")
	if err != nil {
		return nil, err
	}
	for _, e := range res.Entries {
		if e.Name == name {
			return &e, nil
		}
	}
	return nil, ErrNotFound
}

func (c *seaweedFSClient) Delete(fsPath string, recursive bool) error {
	normalized, err := normalizePath(fsPath)
	if err != nil {
		return err
	}
	reqURL := c.filerURL + normalized
	if recursive {
		u := reqURL + "?recursive=true"
		reqURL = u
	}
	req, err := http.NewRequest(http.MethodDelete, reqURL, nil)
	if err != nil {
		return err
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotFound {
		return ErrNotFound
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		b, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("seaweedfs delete %s failed: HTTP %d %s", normalized, resp.StatusCode, strings.TrimSpace(string(b)))
	}
	return nil
}

func (c *seaweedFSClient) List(fsPath string, limit int, lastFileName string) (*ListResult, error) {
	return c.listDir(fsPath, limit, lastFileName)
}

func (c *seaweedFSClient) listDir(fsPath string, limit int, lastFileName string) (*ListResult, error) {
	normalized, err := normalizePath(fsPath)
	if err != nil {
		return nil, err
	}
	if limit <= 0 {
		limit = defaultListLimit
	}
	q := url.Values{}
	q.Set("limit", fmt.Sprintf("%d", limit))
	if lastFileName != "" {
		q.Set("lastFileName", lastFileName)
	}
	q.Set("pretty", "y")
	reqURL := c.filerURL + normalized
	if strings.Contains(reqURL, "?") {
		reqURL += "&" + q.Encode()
	} else {
		reqURL += "?" + q.Encode()
	}
	req, err := http.NewRequest(http.MethodGet, reqURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotFound {
		return nil, ErrNotFound
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		b, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("seaweedfs list %s failed: HTTP %d %s", normalized, resp.StatusCode, strings.TrimSpace(string(b)))
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	var jr filerListJSON
	if err := json.Unmarshal(body, &jr); err != nil {
		return nil, fmt.Errorf("seaweedfs list %s response parse failed: %w (raw: %s)", normalized, err, truncateStr(string(body), 512))
	}
	if jr.Error != "" {
		return nil, fmt.Errorf("seaweedfs list %s error: %s", normalized, jr.Error)
	}
	entries := make([]FileEntry, 0, len(jr.Entries))
	for _, e := range jr.Entries {
		entries = append(entries, *toFileEntry(e, jr.Path))
	}
	return &ListResult{
		Path:     normalized,
		Entries:  entries,
		LastFile: jr.LastFileName,
		Limit:    jr.Limit,
	}, nil
}

func (c *seaweedFSClient) Mkdir(fsPath string) error {
	normalized, err := normalizePath(fsPath)
	if err != nil {
		return err
	}
	reqURL := c.filerURL + normalized + "/?pretty=y"
	req, err := http.NewRequest(http.MethodPost, reqURL, strings.NewReader("{}"))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		b, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("seaweedfs mkdir %s failed: HTTP %d %s", normalized, resp.StatusCode, strings.TrimSpace(string(b)))
	}
	return nil
}

func (c *seaweedFSClient) Rename(srcPath, dstPath string) error {
	src, err := normalizePath(srcPath)
	if err != nil {
		return err
	}
	dst, err := normalizePath(dstPath)
	if err != nil {
		return err
	}
	srcDir := path.Dir(src)
	dstDir := path.Dir(dst)
	dstName := path.Base(dst)
	if srcDir == dstDir {
		reqURL := c.filerURL + src + "?mv.filename=" + url.QueryEscape(dstName)
		req, err := http.NewRequest(http.MethodPost, reqURL, nil)
		if err != nil {
			return err
		}
		resp, err := c.http.Do(req)
		if err != nil {
			return err
		}
		defer resp.Body.Close()
		if resp.StatusCode == http.StatusNotFound {
			return ErrNotFound
		}
		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			b, _ := io.ReadAll(resp.Body)
			return fmt.Errorf("seaweedfs rename %s -> %s failed: HTTP %d %s", src, dst, resp.StatusCode, strings.TrimSpace(string(b)))
		}
		return nil
	}
	srcBytes, err := c.Download(src)
	if err != nil {
		return err
	}
	entry, err := c.Stat(src)
	if err != nil {
		return err
	}
	if entry.IsDir {
		return errorsNew("seaweedfs: cross-directory directory rename not supported via Filer HTTP; use Delete+Mkdir+RecursiveCopy manually")
	}
	if err := c.Upload(dst, srcBytes, entry.ContentType); err != nil {
		return err
	}
	if err := c.Delete(src, false); err != nil && err != ErrNotFound {
		return err
	}
	return nil
}

func toFileEntry(e filerEntryJSON, parentPath string) *FileEntry {
	full := e.FullPath
	if full == "" {
		if strings.HasSuffix(parentPath, "/") {
			full = parentPath + e.Name
		} else {
			full = parentPath + "/" + e.Name
		}
	}
	ct := e.Mime
	if ct == "" && !e.IsDirectory {
		ct = guessContentType(e.Name)
	}
	mtime := time.Unix(e.Mtime, 0)
	return &FileEntry{
		Name:        e.Name,
		FullPath:    full,
		IsDir:       e.IsDirectory,
		Size:        e.FileSize,
		Mode:        e.Mode,
		Modified:    mtime,
		ContentType: ct,
		FileID:      "",
	}
}

func guessContentType(name string) string {
	switch strings.ToLower(path.Ext(name)) {
	case ".txt":
		return "text/plain; charset=utf-8"
	case ".html", ".htm":
		return "text/html; charset=utf-8"
	case ".css":
		return "text/css"
	case ".js", ".mjs":
		return "application/javascript"
	case ".json":
		return "application/json"
	case ".xml":
		return "application/xml"
	case ".png":
		return "image/png"
	case ".jpg", ".jpeg":
		return "image/jpeg"
	case ".gif":
		return "image/gif"
	case ".webp":
		return "image/webp"
	case ".svg":
		return "image/svg+xml"
	case ".pdf":
		return "application/pdf"
	case ".zip":
		return "application/zip"
	case ".gz":
		return "application/gzip"
	case ".mp3":
		return "audio/mpeg"
	case ".m4a", ".aac":
		return "audio/mp4"
	case ".wav":
		return "audio/wav"
	case ".ogg", ".oga":
		return "audio/ogg"
	case ".flac":
		return "audio/flac"
	case ".amr":
		return "audio/amr"
	case ".mp4":
		return "video/mp4"
	case ".mov":
		return "video/quicktime"
	case ".csv":
		return "text/csv"
	case ".md":
		return "text/markdown"
	case ".go":
		return "text/x-go"
	case ".ts":
		return "text/typescript"
	case ".tsx":
		return "text/tsx"
	case ".py":
		return "text/x-python"
	case ".yaml", ".yml":
		return "application/x-yaml"
	}
	return "application/octet-stream"
}

func truncateStr(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "...<truncated>"
}

func (c *seaweedFSClient) ImportLocalDir(localDir, remoteDir string) (*ImportDirResult, error) {
	return c.ImportLocalDirWithOpt(localDir, remoteDir, nil)
}

func (c *seaweedFSClient) ImportLocalDirWithOpt(localDir, remoteDir string, opt *ImportDirOptions) (*ImportDirResult, error) {
	start := time.Now()
	if localDir == "" {
		return nil, errorsNew("seaweedfs import: empty localDir")
	}
	absLocal, err := filepath.Abs(localDir)
	if err != nil {
		return nil, fmt.Errorf("seaweedfs import: local dir abs failed: %w", err)
	}
	st, err := os.Stat(absLocal)
	if err != nil {
		return nil, fmt.Errorf("seaweedfs import: local dir stat failed: %w", err)
	}
	if !st.IsDir() {
		return nil, fmt.Errorf("seaweedfs import: localDir is not a directory: %s", absLocal)
	}
	normalizedRemote, err := normalizePath(remoteDir)
	if err != nil {
		return nil, err
	}
	options := resolveImportOptions(opt)
	allowedSet := buildExtSet(options.AllowedExts)

	type fileItem struct {
		absPath    string
		relPath    string
		size       int64
		mtime      time.Time
		isImageHit bool
	}
	var (
		mu           sync.Mutex
		totalScanned int
		totalImages  int
		imported     int
		skipped      int
		failed       int
		errs         []*ImportFileError
	)
	var files []fileItem
	walkErr := filepath.WalkDir(absLocal, func(p string, d fsDirEntry, werr error) error {
		if werr != nil {
			return werr
		}
		if d.IsDir() {
			if !options.Recursive && p != absLocal {
				return filepath.SkipDir
			}
			return nil
		}
		mu.Lock()
		totalScanned++
		mu.Unlock()
		info, ierr := d.Info()
		if ierr != nil {
			mu.Lock()
			failed++
			errs = append(errs, &ImportFileError{LocalPath: p, RemotePath: "", Code: 2, Msg: ierr.Error()})
			mu.Unlock()
			return nil
		}
		if info.Size() <= 0 {
			return nil
		}
		rel, rerr := filepath.Rel(absLocal, p)
		if rerr != nil {
			return nil
		}
		rel = filepath.ToSlash(rel)
		lowerName := strings.ToLower(p)
		ext := strings.TrimPrefix(strings.ToLower(filepath.Ext(p)), ".")
		extOk := allowedSet == nil || (ext != "" && containsKey(allowedSet, ext))
		if !extOk {
			return nil
		}
		if options.OnlyImages {
			if !isImageExt(ext) {
				return nil
			}
			mu.Lock()
			totalImages++
			mu.Unlock()
			_ = lowerName
		} else {
			mu.Lock()
			totalImages++
			mu.Unlock()
		}
		files = append(files, fileItem{
			absPath: p,
			relPath: rel,
			size:    info.Size(),
			mtime:   info.ModTime(),
		})
		return nil
	})
	if walkErr != nil {
		return nil, fmt.Errorf("seaweedfs import: walk failed: %w", walkErr)
	}
	workers := options.Concurrency
	if workers <= 0 {
		workers = 1
	}
	if workers > len(files) && len(files) > 0 {
		workers = len(files)
	}
	jobs := make(chan fileItem)
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for item := range jobs {
				remoteFilePath := buildRemoteFilePath(normalizedRemote, item.relPath, options.Flatten)
				if options.SkipExist && !options.DryRun {
					if _, serr := c.Stat(remoteFilePath); serr == nil {
						mu.Lock()
						skipped++
						mu.Unlock()
						continue
					} else if serr != nil && serr != ErrNotFound {
						mu.Lock()
						failed++
						errs = append(errs, &ImportFileError{LocalPath: item.absPath, RemotePath: remoteFilePath, Code: 5, Msg: serr.Error()})
						mu.Unlock()
						continue
					}
				}
				if options.DryRun {
					mu.Lock()
					imported++
					mu.Unlock()
					continue
				}
				mimeSniffed, upErr := uploadSingleImageFile(c, item.absPath, remoteFilePath, item.size)
				if upErr != nil {
					_ = mimeSniffed
					mu.Lock()
					failed++
					errs = append(errs, &ImportFileError{LocalPath: item.absPath, RemotePath: remoteFilePath, Code: 6, Msg: upErr.Error()})
					mu.Unlock()
					continue
				}
				if options.OnlyImages {
					if !strings.HasPrefix(mimeSniffed, "image/") {
						_ = c.Delete(remoteFilePath, false)
						mu.Lock()
						failed++
						errs = append(errs, &ImportFileError{LocalPath: item.absPath, RemotePath: remoteFilePath, Code: 7, Msg: "mime sniffed non-image: " + mimeSniffed})
						mu.Unlock()
						continue
					}
				}
				mu.Lock()
				imported++
				mu.Unlock()
			}
		}()
	}
	for _, it := range files {
		jobs <- it
	}
	close(jobs)
	wg.Wait()
	return &ImportDirResult{
		LocalDir:     absLocal,
		RemoteDir:    normalizedRemote,
		TotalScanned: totalScanned,
		TotalImages:  totalImages,
		Imported:     imported,
		Skipped:      skipped,
		Failed:       failed,
		Errors:       errs,
		ElapsedMs:    time.Since(start).Milliseconds(),
		DryRun:       options.DryRun,
	}, nil
}

type fsDirEntry = os.DirEntry

func resolveImportOptions(opt *ImportDirOptions) *ImportDirOptions {
	if opt == nil {
		return &ImportDirOptions{
			Recursive:   true,
			DryRun:      false,
			SkipExist:   true,
			Flatten:     false,
			Concurrency: 4,
			AllowedExts: copyStringSlice(defaultImageExts),
			OnlyImages:  true,
		}
	}
	o := &ImportDirOptions{
		Recursive:   opt.Recursive,
		DryRun:      opt.DryRun,
		SkipExist:   opt.SkipExist,
		Flatten:     opt.Flatten,
		Concurrency: opt.Concurrency,
		AllowedExts: copyStringSlice(opt.AllowedExts),
		OnlyImages:  opt.OnlyImages,
	}
	if o.Concurrency <= 0 {
		o.Concurrency = 4
	}
	if len(o.AllowedExts) == 0 && o.OnlyImages {
		o.AllowedExts = copyStringSlice(defaultImageExts)
	}
	return o
}

func copyStringSlice(src []string) []string {
	if len(src) == 0 {
		return nil
	}
	out := make([]string, len(src))
	copy(out, src)
	return out
}

func buildExtSet(exts []string) map[string]struct{} {
	if len(exts) == 0 {
		return nil
	}
	m := make(map[string]struct{}, len(exts))
	for _, e := range exts {
		e = strings.TrimPrefix(strings.ToLower(strings.TrimSpace(e)), ".")
		if e != "" {
			m[e] = struct{}{}
		}
	}
	return m
}

func containsKey(m map[string]struct{}, k string) bool {
	if m == nil {
		return false
	}
	_, ok := m[k]
	return ok
}

func isImageExt(ext string) bool {
	switch strings.ToLower(ext) {
	case "jpg", "jpeg", "png", "gif", "webp", "bmp", "tiff", "tif", "svg", "avif", "heic":
		return true
	}
	return false
}

func buildRemoteFilePath(remoteDir, relSlash string, flatten bool) string {
	rel := strings.TrimPrefix(relSlash, "./")
	if flatten {
		rel = path.Base(rel)
	}
	return path.Join(remoteDir, rel)
}

func uploadSingleImageFile(c *seaweedFSClient, localPath, remotePath string, size int64) (string, error) {
	f, err := os.Open(localPath)
	if err != nil {
		return "", fmt.Errorf("open local file: %w", err)
	}
	defer f.Close()
	buf := make([]byte, 512)
	n, rerr := f.Read(buf)
	if rerr != nil && rerr != io.EOF {
		return "", fmt.Errorf("read local file head: %w", rerr)
	}
	sniff := http.DetectContentType(buf[:n])
	if _, serr := f.Seek(0, io.SeekStart); serr != nil {
		return "", fmt.Errorf("seek local file: %w", serr)
	}
	mime := sniff
	if mime == "" || mime == "application/octet-stream" {
		mime = guessContentType(localPath)
	}
	if err := c.UploadReader(remotePath, f, size, mime); err != nil {
		return sniff, err
	}
	return sniff, nil
}
