package db

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"

	"github.com/glstr/futty_golang/back_end/projects/drama_walker/growth/repo/model"
)

type Store struct {
	mu   sync.Mutex
	path string
}

func NewStore(path string) *Store {
	return &Store{path: path}
}

func (s *Store) Update(fn func(*model.MemoryDB) error) error {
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

func (s *Store) View(fn func(*model.MemoryDB) error) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	db, err := s.read()
	if err != nil {
		return err
	}
	return fn(db)
}

func (s *Store) read() (*model.MemoryDB, error) {
	b, err := os.ReadFile(s.path)
	if err != nil {
		if os.IsNotExist(err) {
			return &model.MemoryDB{}, nil
		}
		return nil, err
	}
	db := &model.MemoryDB{}
	if len(b) == 0 {
		return db, nil
	}
	if err := json.Unmarshal(b, db); err != nil {
		return nil, err
	}
	return db, nil
}

func (s *Store) write(db *model.MemoryDB) error {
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
