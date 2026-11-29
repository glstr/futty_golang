package airesume

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"time"
)

type HistoryItem struct {
	ID          int64     `json:"id"`
	Name        string    `json:"name"`
	TargetRole  string    `json:"target_role"`
	Experience  string    `json:"experience"`
	Skills      string    `json:"skills"`
	Result      string    `json:"result"`
	CreatedAt   time.Time `json:"created_at"`
}

type State struct {
	NextID  int64         `json:"next_id"`
	Credits int           `json:"credits"`
	IsPro   bool          `json:"is_pro"`
	History []HistoryItem `json:"history"`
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
	st := State{Credits: 5, History: []HistoryItem{}}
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
	if st.History == nil {
		st.History = []HistoryItem{}
	}
	if st.Credits == 0 && st.NextID == 0 && !st.IsPro && len(st.History) == 0 {
		st.Credits = 5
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
