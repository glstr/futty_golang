package courses

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"time"
)

type Lesson struct {
	ID      string `json:"id"`
	Title   string `json:"title"`
	Content string `json:"content"` // markdown
	Order   int    `json:"order"`
}

type Course struct {
	ID           string   `json:"id"`
	Title        string   `json:"title"`
	Summary      string   `json:"summary"`
	Price        int      `json:"price"`
	EarlyBird    int      `json:"early_bird"`
	EarlyBirdEnd string   `json:"early_bird_end"` // YYYY-MM-DD
	Lessons      []Lesson `json:"lessons"`
}

type Progress map[string]map[string]bool // courseID -> lessonID -> done

type State struct {
	Courses  []Course `json:"courses"`
	Progress Progress `json:"progress"`
	IsPro    bool     `json:"is_pro"`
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

func defaultSeed() State {
	return State{
		Progress: Progress{},
		Courses: []Course{
			{
				ID: "go-basics", Title: "Go 入门实战", Summary: "语法、并发与小项目",
				Price: 19900, EarlyBird: 9900, EarlyBirdEnd: time.Now().AddDate(0, 1, 0).Format("2006-01-02"),
				Lessons: []Lesson{
					{ID: "l1", Title: "环境与 Hello", Order: 1, Content: "# Hello Go\n\n安装 toolchain，写第一个程序。\n"},
					{ID: "l2", Title: "结构体与接口", Order: 2, Content: "# 接口\n\n用接口描述行为，而不是类型。\n"},
					{ID: "l3", Title: "Goroutine 入门", Order: 3, Content: "# 并发\n\n`go func()` 与 channel 基础。\n"},
				},
			},
			{
				ID: "fe-react", Title: "React 作品页", Summary: "路由、状态与作品墙卡片",
				Price: 14900, EarlyBird: 7900, EarlyBirdEnd: time.Now().AddDate(0, 0, 20).Format("2006-01-02"),
				Lessons: []Lesson{
					{ID: "r1", Title: "页面骨架", Order: 1, Content: "# 骨架\n\nApp 路由 + Profile 卡片。\n"},
					{ID: "r2", Title: "调用后端 API", Order: 2, Content: "# API\n\n`api.config.ts` 与 `api.ts` 追加端点。\n"},
				},
			},
		},
	}
}

func (s *FileStore) load() (State, error) {
	st := defaultSeed()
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
	if loaded.Courses == nil || len(loaded.Courses) == 0 {
		loaded.Courses = st.Courses
	}
	if loaded.Progress == nil {
		loaded.Progress = Progress{}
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
