package datacollect

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"time"
)

type Record struct {
	ID         int64           `json:"id"`
	Category   string          `json:"category"`
	Kind       string          `json:"kind"`
	Source     string          `json:"source"`
	SourceKey  string          `json:"source_key"`
	OccurredAt time.Time       `json:"occurred_at"`
	Payload    json.RawMessage `json:"payload"`
	CreatedAt  time.Time       `json:"created_at"`
	UpdatedAt  time.Time       `json:"updated_at"`
}

type Schedule struct {
	Mode        string    `json:"mode"`
	ProductType string    `json:"product_type"`
	NextRunAt   time.Time `json:"next_run_at"`
}

type Run struct {
	RanAt   time.Time `json:"ran_at"`
	OK      bool      `json:"ok"`
	Added   int       `json:"added"`
	Updated int       `json:"updated"`
	Dropped int       `json:"dropped"`
	Message string    `json:"message"`
}

type State struct {
	NextID    int64               `json:"next_id"`
	Records   []Record            `json:"records"`
	Schedules map[string]Schedule `json:"schedules"`
	Runs      map[string]Run      `json:"runs"`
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

func (s *FileStore) Save(st State) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.save(st)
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
	st := State{Schedules: map[string]Schedule{}, Runs: map[string]Run{}}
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
	if st.Schedules == nil {
		st.Schedules = map[string]Schedule{}
	}
	if st.Runs == nil {
		st.Runs = map[string]Run{}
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
