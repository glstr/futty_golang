package portrait

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
)

type User struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	Gender       string `json:"gender"`
	AgeBand      string `json:"age_band"`
	City         string `json:"city"`
	Language     string `json:"language"`
	Device       string `json:"device"`
	Channel      string `json:"channel"`
	RegisteredAt int64  `json:"registered_at"`
}

type Event struct {
	UserID string `json:"user_id"`
	Type   string `json:"type"`
	Genre  string `json:"genre,omitempty"`
	At     int64  `json:"at"`
}

type ManualTag struct {
	UserID string `json:"user_id"`
	Name   string `json:"name"`
}

type Segment struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Lifecycle string `json:"lifecycle"`
	PayStatus string `json:"pay_status"`
	Interest  string `json:"interest"`
	Language  string `json:"language"`
	City      string `json:"city"`
}

type DB struct {
	Seeded      bool        `json:"seeded"`
	NextSegment int         `json:"next_segment"`
	Users       []User      `json:"users"`
	Events      []Event     `json:"events"`
	Tags        []ManualTag `json:"tags"`
	Segments    []Segment   `json:"segments"`
}

type Store struct {
	mu   sync.Mutex
	path string
}

func NewStore(path string) *Store {
	return &Store{path: path}
}

func (s *Store) Update(fn func(*DB) error) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	db, err := s.read()
	if err != nil {
		return err
	}
	if err := fn(db); err != nil {
		return err
	}
	return s.write(db)
}

func (s *Store) View(fn func(*DB) error) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	db, err := s.read()
	if err != nil {
		return err
	}
	return fn(db)
}

func (s *Store) read() (*DB, error) {
	b, err := os.ReadFile(s.path)
	if err != nil {
		if os.IsNotExist(err) {
			return &DB{}, nil
		}
		return nil, err
	}
	db := &DB{}
	if len(b) == 0 {
		return db, nil
	}
	if err := json.Unmarshal(b, db); err != nil {
		return nil, err
	}
	return db, nil
}

func (s *Store) write(db *DB) error {
	if err := os.MkdirAll(filepath.Dir(s.path), 0o755); err != nil {
		return err
	}
	b, err := json.MarshalIndent(db, "", "  ")
	if err != nil {
		return err
	}
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, s.path)
}
