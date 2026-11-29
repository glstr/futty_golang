package seaweedfs

import (
	"errors"
	"io"
	"net/http"
	"time"
)

var (
	ErrSeaweedFSNotInitialized = errors.New("seaweedfs client not initialized")
	ErrInvalidPath             = errors.New("seaweedfs: invalid path (must be absolute starting with /, no .. allowed)")
	ErrNotFound                = errors.New("seaweedfs: file or directory not found")
)

type SeaweedFSConfig struct {
	FilerURL  string
	MasterURL string
}

type FileEntry struct {
	Name        string
	FullPath    string
	IsDir       bool
	Size        int64
	Mode        uint32
	Modified    time.Time
	ContentType string
	FileID      string
}

type ListResult struct {
	Path     string
	Entries  []FileEntry
	LastFile string
	Limit    int
}

type ImportFileError struct {
	LocalPath  string `json:"local_path"`
	RemotePath string `json:"remote_path"`
	Code       int    `json:"code"`
	Msg        string `json:"msg"`
}

type ImportDirResult struct {
	LocalDir     string             `json:"local_dir"`
	RemoteDir    string             `json:"remote_dir"`
	TotalScanned int                `json:"total_scanned"`
	TotalImages  int                `json:"total_images"`
	Imported     int                `json:"imported"`
	Skipped      int                `json:"skipped"`
	Failed       int                `json:"failed"`
	Errors       []*ImportFileError `json:"errors,omitempty"`
	ElapsedMs    int64              `json:"elapsed_ms"`
	DryRun       bool               `json:"dry_run"`
}

type ImportDirOptions struct {
	Recursive   bool
	DryRun      bool
	SkipExist   bool
	Flatten     bool
	Concurrency int
	AllowedExts []string
	OnlyImages  bool
}

var defaultImageExts = []string{"jpg", "jpeg", "png", "gif", "webp", "bmp", "tiff", "tif", "svg"}

type SeaweedFSClient interface {
	Upload(path string, content []byte, contentType string) error
	UploadReader(path string, reader io.Reader, size int64, contentType string) error
	Download(path string) ([]byte, error)
	DownloadReader(path string) (io.ReadCloser, error)
	Open(path, rangeHeader string) (*http.Response, error)
	Stat(path string) (*FileEntry, error)
	Delete(path string, recursive bool) error
	List(path string, limit int, lastFileName string) (*ListResult, error)
	Mkdir(path string) error
	Rename(srcPath, dstPath string) error
	ImportLocalDir(localDir, remoteDir string) (*ImportDirResult, error)
	ImportLocalDirWithOpt(localDir, remoteDir string, opt *ImportDirOptions) (*ImportDirResult, error)
}

func GetClient() SeaweedFSClient {
	if defaultClient == nil {
		return nil
	}
	return defaultClient
}

func Init(cfg *SeaweedFSConfig) error {
	return InitSeaweedFSClient(cfg)
}

func Upload(path string, content []byte, contentType string) error {
	cli := GetClient()
	if cli == nil {
		return ErrSeaweedFSNotInitialized
	}
	return cli.Upload(path, content, contentType)
}

func UploadReader(path string, reader io.Reader, size int64, contentType string) error {
	cli := GetClient()
	if cli == nil {
		return ErrSeaweedFSNotInitialized
	}
	return cli.UploadReader(path, reader, size, contentType)
}

func Download(path string) ([]byte, error) {
	cli := GetClient()
	if cli == nil {
		return nil, ErrSeaweedFSNotInitialized
	}
	return cli.Download(path)
}

func DownloadReader(path string) (io.ReadCloser, error) {
	cli := GetClient()
	if cli == nil {
		return nil, ErrSeaweedFSNotInitialized
	}
	return cli.DownloadReader(path)
}

func Open(path, rangeHeader string) (*http.Response, error) {
	cli := GetClient()
	if cli == nil {
		return nil, ErrSeaweedFSNotInitialized
	}
	return cli.Open(path, rangeHeader)
}

func Stat(path string) (*FileEntry, error) {
	cli := GetClient()
	if cli == nil {
		return nil, ErrSeaweedFSNotInitialized
	}
	return cli.Stat(path)
}

func Delete(path string, recursive bool) error {
	cli := GetClient()
	if cli == nil {
		return ErrSeaweedFSNotInitialized
	}
	return cli.Delete(path, recursive)
}

func List(path string, limit int, lastFileName string) (*ListResult, error) {
	cli := GetClient()
	if cli == nil {
		return nil, ErrSeaweedFSNotInitialized
	}
	return cli.List(path, limit, lastFileName)
}

func Mkdir(path string) error {
	cli := GetClient()
	if cli == nil {
		return ErrSeaweedFSNotInitialized
	}
	return cli.Mkdir(path)
}

func Rename(srcPath, dstPath string) error {
	cli := GetClient()
	if cli == nil {
		return ErrSeaweedFSNotInitialized
	}
	return cli.Rename(srcPath, dstPath)
}

func ImportLocalDir(localDir, remoteDir string) (*ImportDirResult, error) {
	cli := GetClient()
	if cli == nil {
		return nil, ErrSeaweedFSNotInitialized
	}
	return cli.ImportLocalDir(localDir, remoteDir)
}

func ImportLocalDirWithOpt(localDir, remoteDir string, opt *ImportDirOptions) (*ImportDirResult, error) {
	cli := GetClient()
	if cli == nil {
		return nil, ErrSeaweedFSNotInitialized
	}
	return cli.ImportLocalDirWithOpt(localDir, remoteDir, opt)
}
