package intel

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"time"
)

type Rule struct {
	ID        int64     `json:"id"`
	Keyword   string    `json:"keyword"`
	Enabled   bool      `json:"enabled"`
	CreatedAt time.Time `json:"created_at"`
}

type Item struct {
	ID        int64     `json:"id"`
	Title     string    `json:"title"`
	Summary   string    `json:"summary"`
	SourceURL string    `json:"source_url"`
	Keyword   string    `json:"keyword"`
	FetchedAt time.Time `json:"fetched_at"`
}

type State struct {
	NextRuleID int64  `json:"next_rule_id"`
	NextItemID int64  `json:"next_item_id"`
	IsPro      bool   `json:"is_pro"`
	Rules      []Rule `json:"rules"`
	Items      []Item `json:"items"`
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

func seedState() State {
	now := time.Now()
	return State{
		NextRuleID: 2,
		NextItemID: 3,
		Rules: []Rule{
			{ID: 1, Keyword: "golang", Enabled: true, CreatedAt: now},
			{ID: 2, Keyword: "openai", Enabled: true, CreatedAt: now},
		},
		Items: []Item{
			{
				ID: 1, Title: "Go 1.x release notes", Summary: "Seed: Go runtime and toolchain updates.",
				SourceURL: "https://go.dev/doc/devel/release", Keyword: "golang", FetchedAt: now.Add(-2 * time.Hour),
			},
			{
				ID: 2, Title: "OpenAI API changelog (seed)", Summary: "Seed item for intel radar board.",
				SourceURL: "https://platform.openai.com/docs/changelog", Keyword: "openai", FetchedAt: now.Add(-time.Hour),
			},
		},
	}
}

func (s *FileStore) load() (State, error) {
	st := seedState()
	b, err := os.ReadFile(s.path)
	if err != nil {
		if os.IsNotExist(err) {
			_ = s.save(st)
			return st, nil
		}
		return st, err
	}
	if len(b) == 0 {
		return st, nil
	}
	var loaded State
	if err = json.Unmarshal(b, &loaded); err != nil {
		return st, err
	}
	if loaded.Rules == nil {
		loaded.Rules = []Rule{}
	}
	if loaded.Items == nil {
		loaded.Items = []Item{}
	}
	return loaded, nil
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
