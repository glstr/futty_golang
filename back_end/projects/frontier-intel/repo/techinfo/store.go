package techinfo

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"time"
)

const (
	StatusPending = "pending"
	StatusDone    = "done"
)

type Record struct {
	ID            int64     `json:"id"`
	Title         string    `json:"title"`
	Category      string    `json:"category"`
	Side          string    `json:"side"`
	SourceName    string    `json:"source_name"`
	SourceURL     string    `json:"source_url"`
	SourceKey     string    `json:"source_key"`
	FetchedAt     time.Time `json:"fetched_at"`
	Application   string    `json:"application"`
	Principle     string    `json:"principle"`
	Metrics       string    `json:"metrics"`
	Limits        string    `json:"limits"`
	SummaryStatus string    `json:"summary_status"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type Schedule struct {
	Mode      string    `json:"mode"`
	NextRunAt time.Time `json:"next_run_at"`
}

type Run struct {
	RanAt   time.Time `json:"ran_at"`
	OK      bool      `json:"ok"`
	Added   int       `json:"added"`
	Skipped int       `json:"skipped"`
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
