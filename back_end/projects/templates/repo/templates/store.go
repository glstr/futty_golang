package templates

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
)

type CatalogItem struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Tier        string `json:"tier"` // free | paid
	File        string `json:"file"`
}

type State struct {
	Unlocked []string `json:"unlocked"`
	HasPack  bool     `json:"has_pack"`
}

type FileStore struct {
	path    string
	dataDir string
	mu      sync.Mutex
}

func NewFileStore(path, dataDir string) *FileStore {
	return &FileStore{path: path, dataDir: dataDir}
}

func (s *FileStore) DataDir() string { return s.dataDir }

func (s *FileStore) Load() (State, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.load()
}

func (s *FileStore) Update(fn func(*State) error) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	st, err := s.load()
	if err != nil {
		return err
	}
	if err = fn(&st); err != nil {
		return err
	}
	return s.save(st)
}

func (s *FileStore) load() (State, error) {
	st := State{Unlocked: []string{}}
	b, err := os.ReadFile(s.path)
	if err != nil {
		if os.IsNotExist(err) {
			return st, nil
		}
		return st, err
	}
	if len(b) == 0 {
		return st, nil
	}
	if err = json.Unmarshal(b, &st); err != nil {
		return st, err
	}
	if st.Unlocked == nil {
		st.Unlocked = []string{}
	}
	return st, nil
}

func (s *FileStore) save(st State) error {
	if err := os.MkdirAll(filepath.Dir(s.path), 0o755); err != nil {
		return err
	}
	b, err := json.MarshalIndent(st, "", "  ")
	if err != nil {
		return err
	}
	tmp := s.path + ".tmp"
	if err = os.WriteFile(tmp, b, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, s.path)
}
