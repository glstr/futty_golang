package contract

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"time"
)

type Contract struct {
	ID           int64     `json:"id"`
	Title        string    `json:"title"`
	Counterparty string    `json:"counterparty"`
	DueDate      string    `json:"due_date"` // YYYY-MM-DD
	Status       string    `json:"status"`
	Tags         string    `json:"tags"`
	Note         string    `json:"note"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type Workspace struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type State struct {
	NextID    int64     `json:"next_id"`
	Workspace Workspace `json:"workspace"`
	Contracts []Contract `json:"contracts"`
	IsPro     bool      `json:"is_pro"`
}

type FileStore struct {
	path string
	mu   sync.Mutex
}

func NewFileStore(path string) *FileStore {
	return &FileStore{path: path}
}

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
	st := State{
		Workspace: Workspace{ID: "default", Name: "默认工作区"},
		Contracts: []Contract{},
	}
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
	if st.Workspace.ID == "" {
		st.Workspace = Workspace{ID: "default", Name: "默认工作区"}
	}
	if st.Contracts == nil {
		st.Contracts = []Contract{}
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
