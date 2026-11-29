package portrait

import (
	"path/filepath"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/glstr/futty_golang/back_end/projects/drama_operations/repo/portrait"
	"github.com/glstr/futty_golang/back_end/projects/common/service/svcerr"
	"github.com/glstr/futty_golang/back_end/infra/utils"
)

type inputError struct{ msg string }

func (e *inputError) Error() string { return e.msg }
func (e *inputError) Unwrap() error { return svcerr.ErrParamInvalid }

func bad(msg string) error { return &inputError{msg: msg} }

var genres = map[string]bool{"甜宠": true, "逆袭": true, "悬疑": true, "战神": true, "古装": true}

var eventNeedsGenre = map[string]bool{
	"play": true, "follow": true,
}

var eventTypes = map[string]bool{
	"open": true, "play": true, "pay_coin": true, "subscribe": true, "ad_unlock": true, "follow": true,
}

type Service struct {
	store *portrait.Store
	now   func() time.Time
}

func New(path string) *Service {
	return &Service{store: portrait.NewStore(path), now: time.Now}
}

func Default() *Service {
	return New(filepath.Join(utils.ResolveDataDir(), "portrait", "store.json"))
}

var defaultSvc = Default()

func GetService() *Service { return defaultSvc }

type Summary struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	City      string `json:"city"`
	Language  string `json:"language"`
	Lifecycle string `json:"lifecycle"`
	PayStatus string `json:"pay_status"`
	Interest  string `json:"interest"`
}

type EventView struct {
	Type  string `json:"type"`
	Genre string `json:"genre,omitempty"`
	Text  string `json:"text"`
	At    int64  `json:"at"`
}

type Detail struct {
	User       portrait.User `json:"user"`
	Tags       Tags          `json:"tags"`
	ManualTags []string      `json:"manual_tags"`
	Events     []EventView   `json:"events"`
}

type SegmentView struct {
	portrait.Segment
	Count int `json:"count"`
}

type SegmentDetail struct {
	Segment SegmentView `json:"segment"`
	Members []Summary   `json:"members"`
}

func (s *Service) ensure() error {
	return s.store.Update(func(db *portrait.DB) error {
		if db.Seeded {
			return nil
		}
		seedInto(db, s.now())
		return nil
	})
}

func (s *Service) Reset() error {
	return s.store.Update(func(db *portrait.DB) error {
		seedInto(db, s.now())
		return nil
	})
}

func (s *Service) Users(q string) ([]Summary, error) {
	if err := s.ensure(); err != nil {
		return nil, err
	}
	q = strings.TrimSpace(q)
	var out []Summary
	err := s.store.View(func(db *portrait.DB) error {
		now := s.now()
		for _, u := range db.Users {
			if q != "" && !strings.Contains(u.Name, q) && !strings.Contains(u.ID, q) {
				continue
			}
			tags := buildTags(u, eventsOf(db, u.ID), now)
			out = append(out, summaryOf(u, tags))
		}
		return nil
	})
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, err
}

func (s *Service) Detail(id string) (Detail, error) {
	if err := s.ensure(); err != nil {
		return Detail{}, err
	}
	var d Detail
	var found bool
	err := s.store.View(func(db *portrait.DB) error {
		u, ok := userByID(db, id)
		if !ok {
			return nil
		}
		found = true
		d = s.detailFrom(db, u)
		return nil
	})
	if err != nil {
		return Detail{}, err
	}
	if !found {
		return Detail{}, bad("找不到这个用户")
	}
	return d, nil
}

func (s *Service) AddEvent(userID, typ, genre string) (Detail, error) {
	if err := s.ensure(); err != nil {
		return Detail{}, err
	}
	if !eventTypes[typ] {
		return Detail{}, bad("不认识这种行为")
	}
	genre = strings.TrimSpace(genre)
	if eventNeedsGenre[typ] {
		if !genres[genre] {
			return Detail{}, bad("播放和追剧要选择题材")
		}
	} else {
		genre = ""
	}
	var d Detail
	err := s.store.Update(func(db *portrait.DB) error {
		u, ok := userByID(db, userID)
		if !ok {
			return bad("找不到这个用户")
		}
		db.Events = append(db.Events, portrait.Event{
			UserID: userID,
			Type:   typ,
			Genre:  genre,
			At:     s.now().UnixMilli(),
		})
		d = s.detailFrom(db, u)
		return nil
	})
	return d, err
}

func (s *Service) SetTag(userID, name, op string) (Detail, error) {
	if err := s.ensure(); err != nil {
		return Detail{}, err
	}
	name = strings.TrimSpace(name)
	if op != "add" && op != "remove" {
		return Detail{}, bad("只能添加或取消")
	}
	if op == "add" {
		n := utf8.RuneCountInString(name)
		if n < 1 || n > 12 {
			return Detail{}, bad("手工标签要在 1 到 12 个字")
		}
	}
	var d Detail
	err := s.store.Update(func(db *portrait.DB) error {
		u, ok := userByID(db, userID)
		if !ok {
			return bad("找不到这个用户")
		}
		if op == "add" {
			count := 0
			for _, t := range db.Tags {
				if t.UserID != userID {
					continue
				}
				count++
				if t.Name == name {
					d = s.detailFrom(db, u)
					return nil
				}
			}
			if count >= 8 {
				return bad("手工标签最多 8 个")
			}
			db.Tags = append(db.Tags, portrait.ManualTag{UserID: userID, Name: name})
		} else {
			kept := make([]portrait.ManualTag, 0, len(db.Tags))
			for _, t := range db.Tags {
				if t.UserID == userID && t.Name == name {
					continue
				}
				kept = append(kept, t)
			}
			db.Tags = kept
		}
		d = s.detailFrom(db, u)
		return nil
	})
	return d, err
}

func (s *Service) Segments() ([]SegmentView, error) {
	if err := s.ensure(); err != nil {
		return nil, err
	}
	var out []SegmentView
	err := s.store.View(func(db *portrait.DB) error {
		now := s.now()
		for _, seg := range db.Segments {
			out = append(out, SegmentView{Segment: seg, Count: len(s.members(db, seg, now))})
		}
		return nil
	})
	return out, err
}

func (s *Service) SaveSegment(name, lifecycle, pay, interest, language, city string) (SegmentDetail, error) {
	if err := s.ensure(); err != nil {
		return SegmentDetail{}, err
	}
	name = strings.TrimSpace(name)
	n := utf8.RuneCountInString(name)
	if n < 1 || n > 20 {
		return SegmentDetail{}, bad("人群名称要在 1 到 20 个字")
	}
	var d SegmentDetail
	err := s.store.Update(func(db *portrait.DB) error {
		if len(db.Segments) >= 20 {
			return bad("人群最多保存 20 个")
		}
		if db.NextSegment < 1 {
			db.NextSegment = 1
		}
		seg := portrait.Segment{
			ID:        "s" + itoa(db.NextSegment),
			Name:      name,
			Lifecycle: strings.TrimSpace(lifecycle),
			PayStatus: strings.TrimSpace(pay),
			Interest:  strings.TrimSpace(interest),
			Language:  strings.TrimSpace(language),
			City:      strings.TrimSpace(city),
		}
		db.NextSegment++
		db.Segments = append(db.Segments, seg)
		members := s.members(db, seg, s.now())
		d = SegmentDetail{Segment: SegmentView{Segment: seg, Count: len(members)}, Members: members}
		return nil
	})
	return d, err
}

func (s *Service) DeleteSegment(id string) error {
	if err := s.ensure(); err != nil {
		return err
	}
	return s.store.Update(func(db *portrait.DB) error {
		kept := db.Segments[:0]
		found := false
		for _, seg := range db.Segments {
			if seg.ID == id {
				found = true
				continue
			}
			kept = append(kept, seg)
		}
		if !found {
			return bad("找不到这个人群")
		}
		db.Segments = kept
		return nil
	})
}

func (s *Service) Segment(id string) (SegmentDetail, error) {
	if err := s.ensure(); err != nil {
		return SegmentDetail{}, err
	}
	var d SegmentDetail
	var found bool
	err := s.store.View(func(db *portrait.DB) error {
		for _, seg := range db.Segments {
			if seg.ID != id {
				continue
			}
			found = true
			members := s.members(db, seg, s.now())
			d = SegmentDetail{Segment: SegmentView{Segment: seg, Count: len(members)}, Members: members}
		}
		return nil
	})
	if err != nil {
		return SegmentDetail{}, err
	}
	if !found {
		return SegmentDetail{}, bad("找不到这个人群")
	}
	return d, nil
}

func (s *Service) members(db *portrait.DB, seg portrait.Segment, now time.Time) []Summary {
	var out []Summary
	for _, u := range db.Users {
		tags := buildTags(u, eventsOf(db, u.ID), now)
		if matchSegment(u, tags, seg) {
			out = append(out, summaryOf(u, tags))
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

func (s *Service) detailFrom(db *portrait.DB, u portrait.User) Detail {
	ev := eventsOf(db, u.ID)
	tags := buildTags(u, ev, s.now())
	sort.Slice(ev, func(i, j int) bool { return ev[i].At > ev[j].At })
	if len(ev) > 20 {
		ev = ev[:20]
	}
	views := make([]EventView, 0, len(ev))
	for _, e := range ev {
		views = append(views, EventView{
			Type:  e.Type,
			Genre: e.Genre,
			Text:  eventText(e),
			At:    e.At,
		})
	}
	var manuals []string
	for _, t := range db.Tags {
		if t.UserID == u.ID {
			manuals = append(manuals, t.Name)
		}
	}
	if manuals == nil {
		manuals = []string{}
	}
	return Detail{User: u, Tags: tags, ManualTags: manuals, Events: views}
}

func eventText(e portrait.Event) string {
	t := time.UnixMilli(e.At).In(shanghai).Format("01-02 15:04")
	label := map[string]string{
		"open": "打开", "play": "播放", "pay_coin": "金币付费",
		"subscribe": "开通会员", "ad_unlock": "广告解锁", "follow": "追剧",
	}[e.Type]
	if label == "" {
		label = e.Type
	}
	if e.Genre != "" {
		return t + " " + label + " " + e.Genre
	}
	return t + " " + label
}

func summaryOf(u portrait.User, tags Tags) Summary {
	return Summary{
		ID: u.ID, Name: u.Name, City: u.City, Language: u.Language,
		Lifecycle: tags.Lifecycle, PayStatus: tags.PayStatus, Interest: tags.Interest,
	}
}

func eventsOf(db *portrait.DB, id string) []portrait.Event {
	var out []portrait.Event
	for _, e := range db.Events {
		if e.UserID == id {
			out = append(out, e)
		}
	}
	return out
}

func userByID(db *portrait.DB, id string) (portrait.User, bool) {
	for _, u := range db.Users {
		if u.ID == id {
			return u, true
		}
	}
	return portrait.User{}, false
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b [12]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	return string(b[i:])
}
