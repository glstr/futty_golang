package courses

import (
	"path/filepath"
	"sync"
	"time"

	"github.com/glstr/futty_golang/back_end/infra/utils"
	"github.com/glstr/futty_golang/back_end/projects/common/service/svcerr"
	stored "github.com/glstr/futty_golang/back_end/projects/courses/repo/courses"
)

type paramError struct{ msg string }

func (e paramError) Error() string { return e.msg }
func (e paramError) Unwrap() error { return svcerr.ErrParamInvalid }
func invalid(msg string) error     { return paramError{msg: msg} }

type Service struct {
	store *stored.FileStore
}

func New(dataDir string) *Service {
	dir := filepath.Join(dataDir, "courses")
	return &Service{store: stored.NewFileStore(filepath.Join(dir, "state.json"))}
}

var defaultOnce sync.Once
var defaultSvc *Service

func GetService() *Service {
	defaultOnce.Do(func() {
		defaultSvc = New(utils.ResolveDataDir())
	})
	return defaultSvc
}

type LessonView struct {
	ID      string `json:"id"`
	Title   string `json:"title"`
	Content string `json:"content"`
	Order   int    `json:"order"`
	Done    bool   `json:"done"`
}

type CourseCard struct {
	ID            string `json:"id"`
	Title         string `json:"title"`
	Summary       string `json:"summary"`
	Price         int    `json:"price"`
	EarlyBird     int    `json:"early_bird"`
	EarlyBirdEnd  string `json:"early_bird_end"`
	DisplayPrice  int    `json:"display_price"`
	IsEarlyBird   bool   `json:"is_early_bird"`
	LessonCount   int    `json:"lesson_count"`
	DoneCount     int    `json:"done_count"`
}

type CourseDetail struct {
	CourseCard
	Lessons []LessonView `json:"lessons"`
	IsPro   bool         `json:"is_pro"`
}

type ListPage struct {
	Items []CourseCard `json:"items"`
	IsPro bool         `json:"is_pro"`
}

func earlyBirdActive(end string, now time.Time) bool {
	if end == "" {
		return false
	}
	t, err := time.ParseInLocation("2006-01-02", end, time.Local)
	if err != nil {
		return false
	}
	// end of day
	endDay := t.Add(24*time.Hour - time.Nanosecond)
	return !now.After(endDay)
}

func cardOf(c stored.Course, prog map[string]bool, now time.Time) CourseCard {
	eb := earlyBirdActive(c.EarlyBirdEnd, now)
	price := c.Price
	if eb {
		price = c.EarlyBird
	}
	done := 0
	for _, l := range c.Lessons {
		if prog[l.ID] {
			done++
		}
	}
	return CourseCard{
		ID: c.ID, Title: c.Title, Summary: c.Summary,
		Price: c.Price, EarlyBird: c.EarlyBird, EarlyBirdEnd: c.EarlyBirdEnd,
		DisplayPrice: price, IsEarlyBird: eb,
		LessonCount: len(c.Lessons), DoneCount: done,
	}
}

func (s *Service) List() (ListPage, error) {
	st, err := s.store.Load()
	if err != nil {
		return ListPage{}, err
	}
	now := time.Now()
	items := make([]CourseCard, 0, len(st.Courses))
	for _, c := range st.Courses {
		prog := st.Progress[c.ID]
		if prog == nil {
			prog = map[string]bool{}
		}
		items = append(items, cardOf(c, prog, now))
	}
	return ListPage{Items: items, IsPro: st.IsPro}, nil
}

func (s *Service) Detail(id string) (CourseDetail, error) {
	st, err := s.store.Load()
	if err != nil {
		return CourseDetail{}, err
	}
	now := time.Now()
	for _, c := range st.Courses {
		if c.ID != id {
			continue
		}
		prog := st.Progress[c.ID]
		if prog == nil {
			prog = map[string]bool{}
		}
		lessons := make([]LessonView, 0, len(c.Lessons))
		for _, l := range c.Lessons {
			lessons = append(lessons, LessonView{
				ID: l.ID, Title: l.Title, Content: l.Content, Order: l.Order, Done: prog[l.ID],
			})
		}
		return CourseDetail{CourseCard: cardOf(c, prog, now), Lessons: lessons, IsPro: st.IsPro}, nil
	}
	return CourseDetail{}, invalid("课程不存在")
}

func (s *Service) MarkLesson(courseID, lessonID string, done bool) error {
	return s.store.Update(func(st *stored.State) error {
		foundCourse := false
		foundLesson := false
		for _, c := range st.Courses {
			if c.ID != courseID {
				continue
			}
			foundCourse = true
			for _, l := range c.Lessons {
				if l.ID == lessonID {
					foundLesson = true
					break
				}
			}
		}
		if !foundCourse || !foundLesson {
			return invalid("课程或课时不存在")
		}
		if st.Progress == nil {
			st.Progress = stored.Progress{}
		}
		if st.Progress[courseID] == nil {
			st.Progress[courseID] = map[string]bool{}
		}
		st.Progress[courseID][lessonID] = done
		return nil
	})
}

func (s *Service) SetPro(on bool) error {
	return s.store.Update(func(st *stored.State) error {
		st.IsPro = on
		return nil
	})
}
