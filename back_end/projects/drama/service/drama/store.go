package drama

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"

	"github.com/glstr/futty_golang/back_end/infra/utils"
)

type jsonStore struct {
	mu   sync.Mutex
	path string
	data StoreFile
}

func newJSONStore() *jsonStore {
	dir := filepath.Join(utils.ResolveDataDir(), "drama_studio")
	_ = os.MkdirAll(dir, 0o755)
	s := &jsonStore{path: filepath.Join(dir, "store.json")}
	s.load()
	return s
}

func (s *jsonStore) load() {
	b, err := os.ReadFile(s.path)
	if err != nil || len(b) == 0 {
		s.data = StoreFile{
			NextProjectID: 1,
			NextEpisodeID: 1,
			NextShotID:    1,
			NextAssetID:   1,
			NextJobID:     1,
			Projects:      []Project{},
			MockMode:      true,
			UnitCostVideo: 0.5,
		}
		_ = s.persistUnlocked()
		return
	}
	_ = json.Unmarshal(b, &s.data)
	if s.data.NextProjectID == 0 {
		s.data.NextProjectID = 1
	}
	if s.data.NextEpisodeID == 0 {
		s.data.NextEpisodeID = 1
	}
	if s.data.NextShotID == 0 {
		s.data.NextShotID = 1
	}
	if s.data.NextAssetID == 0 {
		s.data.NextAssetID = 1
	}
	if s.data.NextJobID == 0 {
		s.data.NextJobID = 1
	}
	if s.data.UnitCostVideo == 0 {
		s.data.UnitCostVideo = 0.5
	}
}

func (s *jsonStore) persistUnlocked() error {
	b, err := json.MarshalIndent(&s.data, "", "  ")
	if err != nil {
		return err
	}
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, s.path)
}

func (s *jsonStore) withLock(fn func() error) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := fn(); err != nil {
		return err
	}
	return s.persistUnlocked()
}

func (s *jsonStore) snapshot() StoreFile {
	s.mu.Lock()
	defer s.mu.Unlock()
	b, _ := json.Marshal(s.data)
	var out StoreFile
	_ = json.Unmarshal(b, &out)
	return out
}
