package novel

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"sync"
)

type Store struct {
	mu   sync.Mutex
	path string
	file File
}

type File struct {
	NextID int      `json:"next_id"`
	Novels []*Novel `json:"novels"`
}

type Novel struct {
	ID         string       `json:"id"`
	Title      string       `json:"title"`
	Summary    string       `json:"summary"`
	World      string       `json:"world"`
	Tone       string       `json:"tone"`
	Characters []*Character `json:"characters"`
	Chapters   []*Chapter   `json:"chapters"`
	Stats      []*Stat      `json:"stats"`
	Nodes      []*Node      `json:"nodes"`
	StoryMap   *StoryMap    `json:"story_map,omitempty"`
	Play       *PlayState   `json:"play_state,omitempty"`
	UpdatedAt  int64        `json:"updated_at"`
}

// StoryMap 作品内嵌小说地图（F35～F41），不含 RD018 战斗字段。
type StoryMap struct {
	Width     int                     `json:"width"`
	Height    int                     `json:"height"`
	Grid      string                  `json:"grid"`
	Layers    map[string]*LayerFlag   `json:"layers"`
	Terrain   []*StoryTerrain         `json:"terrain"`
	Stamps    []*StoryStamp           `json:"stamps"`
	Polylines []*StoryPolyline        `json:"polylines"`
	Polygons  []*StoryPolygon         `json:"polygons"`
	Labels    []*StoryLabel           `json:"labels"`
	Strokes   []*StoryStroke          `json:"strokes"`
}

type LayerFlag struct {
	Visible bool `json:"visible"`
	Locked  bool `json:"locked"`
}

type StoryPoint struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

type StoryTerrain struct {
	ID     string       `json:"id"`
	Kind   string       `json:"kind"`
	Shape  string       `json:"shape"`
	X      float64      `json:"x,omitempty"`
	Y      float64      `json:"y,omitempty"`
	R      float64      `json:"r,omitempty"`
	Width  float64      `json:"width,omitempty"`
	Points []StoryPoint `json:"points,omitempty"`
}

type StoryStamp struct {
	ID     string  `json:"id"`
	Kind   string  `json:"kind"`
	X      float64 `json:"x"`
	Y      float64 `json:"y"`
	Scale  float64 `json:"scale"`
	FlipX  bool    `json:"flip_x,omitempty"`
	Locked bool    `json:"locked,omitempty"`
	NodeID string  `json:"node_id,omitempty"`
}

type StoryPolyline struct {
	ID     string       `json:"id"`
	Points []StoryPoint `json:"points"`
	Color  string       `json:"color"`
	Width  float64      `json:"width"`
	Dashed bool         `json:"dashed,omitempty"`
	Locked bool         `json:"locked,omitempty"`
}

type StoryPolygon struct {
	ID     string       `json:"id"`
	Points []StoryPoint `json:"points"`
	Fill   string       `json:"fill"`
	Locked bool         `json:"locked,omitempty"`
}

type StoryLabel struct {
	ID     string  `json:"id"`
	Text   string  `json:"text"`
	X      float64 `json:"x"`
	Y      float64 `json:"y"`
	Size   float64 `json:"size"`
	Locked bool    `json:"locked,omitempty"`
}

type StoryStroke struct {
	ID     string       `json:"id"`
	Points []StoryPoint `json:"points"`
	Color  string       `json:"color"`
	Width  float64      `json:"width"`
}

type Character struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Role string `json:"role"`
	Bio  string `json:"bio"`
}

type Chapter struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Order int    `json:"order"`
}

type Stat struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Initial int    `json:"initial"`
	NewGame bool   `json:"new_game"`
}

type PlayState struct {
	Carry map[string]int `json:"carry"`
	Seen  []string       `json:"seen"`
	Slots []*SaveSlot    `json:"slots"`
}

type SaveSlot struct {
	Index   int            `json:"index"`
	NodeID  string         `json:"node_id"`
	Title   string         `json:"title"`
	Stats   map[string]int `json:"stats"`
	Seen    []string       `json:"seen"`
	SavedAt int64          `json:"saved_at"`
}

type Node struct {
	ID            string    `json:"id"`
	Title         string    `json:"title"`
	Body          string    `json:"body"`
	Note          string    `json:"note"`
	IsStart       bool      `json:"is_start"`
	IsEnding      bool      `json:"is_ending"`
	EndingName    string    `json:"ending_name"`
	ChapterID     string    `json:"chapter_id"`
	SpeakerID     string    `json:"speaker_id"`
	ImageURL      string    `json:"image_url"`
	FarURL        string    `json:"far_url"`
	ForeURL       string    `json:"fore_url"`
	PortraitL     string    `json:"portrait_l"`
	PortraitC     string    `json:"portrait_c"`
	PortraitR     string    `json:"portrait_r"`
	InheritVisual bool      `json:"inherit_visual"`
	Effects       []*Effect `json:"effects"`
	Branch        *Branch   `json:"branch,omitempty"`
	JumpID        string    `json:"jump_id"`
	CallID        string    `json:"call_id"`
	EndCall       bool      `json:"end_call"`
	ForceSave     bool      `json:"force_save"`
	ReturnTitle   bool      `json:"return_title"`
	BGM           string    `json:"bgm"`
	StopBGM       bool      `json:"stop_bgm"`
	SFX           string    `json:"sfx"`
	Weather       string    `json:"weather"`
	PauseMs       int       `json:"pause_ms"`
	Flash         bool      `json:"flash"`
	FlashColor    string    `json:"flash_color"`
	Shake         bool      `json:"shake"`
	ShakeLevel    int       `json:"shake_level"`
	UnlockCG      bool      `json:"unlock_cg"`
	UnlockBGM     bool      `json:"unlock_bgm"`
	Choices       []*Choice `json:"choices"`
}

type Branch struct {
	Condition Condition `json:"condition"`
	ThenID    string    `json:"then_id"`
	ElseID    string    `json:"else_id"`
}

type Choice struct {
	ID        string     `json:"id"`
	Text      string     `json:"text"`
	ImageURL  string     `json:"image_url"`
	TargetID  string     `json:"target_id"`
	Effects   []*Effect  `json:"effects"`
	Condition *Condition `json:"condition,omitempty"`
}

type Effect struct {
	StatID string `json:"stat_id"`
	Op     string `json:"op"`
	Value  int    `json:"value"`
}

type Condition struct {
	StatID string `json:"stat_id"`
	Op     string `json:"op"`
	Value  int    `json:"value"`
}

func Open(dir string) *Store {
	_ = os.MkdirAll(dir, 0o755)
	s := &Store{path: filepath.Join(dir, "library.json")}
	s.load()
	return s
}

// ListSeeds 列出同目录下的故事文件。library.json 是作品库，不算故事底稿。
func (s *Store) ListSeeds() ([]string, error) {
	matches, err := filepath.Glob(filepath.Join(filepath.Dir(s.path), "*.json"))
	if err != nil {
		return nil, err
	}
	var names []string
	for _, p := range matches {
		base := filepath.Base(p)
		if base == "library.json" {
			continue
		}
		names = append(names, base)
	}
	sort.Strings(names)
	return names, nil
}

// LoadSeed 读取与 library.json 同目录的故事文件，文件本身就是一部作品。
func (s *Store) LoadSeed(name string) (*Novel, error) {
	b, err := os.ReadFile(filepath.Join(filepath.Dir(s.path), name))
	if err != nil {
		return nil, err
	}
	var n Novel
	if err := json.Unmarshal(b, &n); err != nil {
		return nil, err
	}
	return &n, nil
}

func (s *Store) load() {
	b, err := os.ReadFile(s.path)
	if err != nil || len(b) == 0 {
		s.file = File{NextID: 1, Novels: []*Novel{}}
		_ = s.persist()
		return
	}
	_ = json.Unmarshal(b, &s.file)
	if s.file.NextID < 1 {
		s.file.NextID = 1
	}
	if s.file.Novels == nil {
		s.file.Novels = []*Novel{}
	}
}

func (s *Store) persist() error {
	b, err := json.MarshalIndent(s.file, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(s.path, b, 0o644)
}

func (s *Store) List() []*Novel {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]*Novel, len(s.file.Novels))
	copy(out, s.file.Novels)
	return out
}

func (s *Store) Get(id string) *Novel {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, n := range s.file.Novels {
		if n.ID == id {
			return clone(n)
		}
	}
	return nil
}

func (s *Store) Alloc() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	id := s.file.NextID
	s.file.NextID++
	_ = s.persist()
	return itoa(id)
}

func (s *Store) Upsert(n *Novel) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i, old := range s.file.Novels {
		if old.ID == n.ID {
			s.file.Novels[i] = clone(n)
			return s.persist()
		}
	}
	s.file.Novels = append(s.file.Novels, clone(n))
	return s.persist()
}

func (s *Store) Delete(id string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i, n := range s.file.Novels {
		if n.ID == id {
			s.file.Novels = append(s.file.Novels[:i], s.file.Novels[i+1:]...)
			_ = s.persist()
			return true
		}
	}
	return false
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b [16]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	return string(b[i:])
}

func clone(n *Novel) *Novel {
	b, _ := json.Marshal(n)
	var out Novel
	_ = json.Unmarshal(b, &out)
	return &out
}
