package recommend

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
)

type User struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Hidden bool   `json:"hidden"`
}

type Item struct {
	ID       string   `json:"id"`
	Title    string   `json:"title"`
	Category string   `json:"category"`
	Tags     []string `json:"tags"`
	Online   bool     `json:"online"`
	ListedAt int64    `json:"listed_at"`
}

type Event struct {
	ID       int64  `json:"id"`
	UserID   string `json:"user_id"`
	ItemID   string `json:"item_id"`
	Type     string `json:"type"`
	Scene    string `json:"scene"`
	Position int    `json:"position"`
	Channel  string `json:"channel"`
	At       int64  `json:"at"`
}

type Weights struct {
	Hot     float64 `json:"hot"`
	Latest  float64 `json:"latest"`
	Content float64 `json:"content"`
	CF      float64 `json:"cf"`
}

type Pin struct {
	ItemID   string `json:"item_id"`
	Position int    `json:"position"`
}

type DB struct {
	NextID    int64    `json:"next_id"`
	NextEvent int64    `json:"next_event"`
	Seeded    bool     `json:"seeded"`
	Users     []User   `json:"users"`
	Items     []Item   `json:"items"`
	Events    []Event  `json:"events"`
	Weights   Weights  `json:"weights"`
	Pins      []Pin    `json:"pins"`
	Blacklist []string `json:"blacklist"`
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
