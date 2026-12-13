package service

import (
	"sort"
	"time"
	"unicode/utf8"

	"github.com/glstr/futty_golang/back_end/infra/utils"
	"github.com/glstr/futty_golang/back_end/projects/common/service/svcerr"
	"github.com/glstr/futty_golang/back_end/projects/drama_walker/growth/conf"
	"github.com/glstr/futty_golang/back_end/projects/drama_walker/growth/repo"
	"github.com/glstr/futty_golang/back_end/projects/drama_walker/growth/repo/model"
)

type inputError struct{ msg string }

func (e *inputError) Error() string { return e.msg }
func (e *inputError) Unwrap() error { return svcerr.ErrParamInvalid }

func bad(msg string) error { return &inputError{msg: msg} }

type RecommendService struct {
	store repo.RecommendRepo
	now   func() time.Time
}

func New(path string) *RecommendService {
	return &RecommendService{store: repo.New(path), now: time.Now}
}

func Default() *RecommendService {
	return New(conf.RecommendStorePath(utils.ResolveDataDir()))
}

var defaultSvc = Default()

func GetService() *RecommendService { return defaultSvc }

func (s *RecommendService) millis() int64 { return s.now().UnixMilli() }

type UserView struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type FeedReq struct {
	UserID   string   `json:"user_id"`
	Scene    string   `json:"scene"`
	Category string   `json:"category"`
	AnchorID string   `json:"anchor_id"`
	Exclude  []string `json:"exclude"`
}

type FeedResp struct {
	FeedID  string  `json:"feed_id"`
	Cards   []Row   `json:"cards"`
	Trace   []Row   `json:"trace"`
	Notice  string  `json:"notice"`
	Weights Weights `json:"weights"`
	Profile Profile `json:"profile"`
}

type EventIn struct {
	UserID   string `json:"user_id"`
	ItemID   string `json:"item_id"`
	Type     string `json:"type"`
	Scene    string `json:"scene"`
	Position int    `json:"position"`
	Channel  string `json:"channel"`
}

type ItemIn struct {
	ID       string   `json:"id"`
	Title    string   `json:"title"`
	Category string   `json:"category"`
	Tags     []string `json:"tags"`
	Online   *bool    `json:"online"`
}

func (s *RecommendService) Seed() error {
	return s.store.Update(func(db *model.MemoryDB) error {
		if db.Seeded {
			return nil
		}
		seedInto(db, s.millis())
		return nil
	})
}

func (s *RecommendService) Users() ([]UserView, error) {
	if err := s.Seed(); err != nil {
		return nil, err
	}
	var out []UserView
	err := s.store.View(func(db *model.MemoryDB) error {
		for _, u := range db.Users {
			if u.Hidden {
				continue
			}
			out = append(out, UserView{ID: u.ID, Name: u.Name})
		}
		return nil
	})
	return out, err
}

func (s *RecommendService) Reset(userID string) error {
	if err := s.Seed(); err != nil {
		return err
	}
	return s.store.Update(func(db *model.MemoryDB) error {
		if !hasUser(db, userID) {
			return bad("找不到这个用户")
		}
		src := append([]model.MemoryEvent{}, db.Events...)
		kept := make([]model.MemoryEvent, 0, len(src))
		for _, e := range src {
			if e.UserID != userID {
				kept = append(kept, e)
			}
		}
		db.Events = kept
		return nil
	})
}

func (s *RecommendService) Items() ([]Item, error) {
	if err := s.Seed(); err != nil {
		return nil, err
	}
	var out []Item
	err := s.store.View(func(db *model.MemoryDB) error {
		out = toItems(db.Items)
		sort.Slice(out, func(i, j int) bool { return out[i].Title < out[j].Title })
		return nil
	})
	return out, err
}

func (s *RecommendService) SaveItem(in ItemIn) (Item, error) {
	if err := s.Seed(); err != nil {
		return Item{}, err
	}
	title := trim(in.Title)
	cat := trim(in.Category)
	tags := cleanTags(in.Tags)
	if n := utf8.RuneCountInString(title); n < 1 || n > 40 {
		return Item{}, bad("标题需要 1 到 40 个字")
	}
	if n := utf8.RuneCountInString(cat); n < 1 || n > 12 {
		return Item{}, bad("类目需要 1 到 12 个字")
	}
	if len(tags) < 1 || len(tags) > 5 {
		return Item{}, bad("标签需要 1 到 5 个")
	}
	for _, t := range tags {
		if n := utf8.RuneCountInString(t); n < 1 || n > 12 {
			return Item{}, bad("每个标签 1 到 12 个字")
		}
	}
	var saved Item
	err := s.store.Update(func(db *model.MemoryDB) error {
		for _, it := range db.Items {
			if it.Title == title && it.ID != in.ID {
				return bad("标题已存在")
			}
		}
		now := s.millis()
		online := true
		if in.Online != nil {
			online = *in.Online
		}
		if in.ID == "" {
			db.NextID++
			it := model.MemoryItem{
				ID: "it" + itoa(db.NextID), Title: title, Category: cat, Tags: tags,
				Online: online, ListedAt: now,
			}
			db.Items = append(db.Items, it)
			saved = fromRepoItem(it)
			return nil
		}
		for i := range db.Items {
			if db.Items[i].ID != in.ID {
				continue
			}
			was := db.Items[i].Online
			db.Items[i].Title = title
			db.Items[i].Category = cat
			db.Items[i].Tags = tags
			db.Items[i].Online = online
			if online && !was {
				db.Items[i].ListedAt = now
			}
			saved = fromRepoItem(db.Items[i])
			return nil
		}
		return bad("找不到这个物品")
	})
	return saved, err
}

func (s *RecommendService) SetStatus(id string, online bool) error {
	if err := s.Seed(); err != nil {
		return err
	}
	return s.store.Update(func(db *model.MemoryDB) error {
		now := s.millis()
		for i := range db.Items {
			if db.Items[i].ID != id {
				continue
			}
			if online && !db.Items[i].Online {
				db.Items[i].ListedAt = now
			}
			db.Items[i].Online = online
			return nil
		}
		return bad("找不到这个物品")
	})
}

func (s *RecommendService) Feed(req FeedReq) (FeedResp, error) {
	if err := s.Seed(); err != nil {
		return FeedResp{}, err
	}
	var resp FeedResp
	err := s.store.View(func(db *model.MemoryDB) error {
		if !hasUser(db, req.UserID) {
			return bad("找不到这个用户")
		}
		scene := req.Scene
		if scene == "" {
			scene = SceneHome
		}
		if scene == SceneCategory && req.Category == "" {
			return bad("请选择类目")
		}
		if scene == SceneSimilar && req.AnchorID == "" {
			return bad("缺少当前物品")
		}
		limit := 10
		if scene == SceneSimilar {
			limit = 6
		}
		snap := snapshot(db)
		out, prof := (RecommendStrategy{}).Recommend(snap, Request{
			Now: s.millis(), UserID: req.UserID, Scene: scene,
			Category: req.Category, AnchorID: req.AnchorID, Exclude: req.Exclude, Limit: limit,
		})
		resp = FeedResp{
			FeedID: itoa(s.millis()), Cards: out.Cards, Trace: out.Trace,
			Notice: out.Notice, Weights: snap.Weights, Profile: prof,
		}
		return nil
	})
	return resp, err
}

func (s *RecommendService) Record(in EventIn) error {
	if err := s.Seed(); err != nil {
		return err
	}
	switch in.Type {
	case EvExpose, EvClick, EvLike, EvDislike, EvCancelLike:
	default:
		return bad("不认识的行为")
	}
	return s.store.Update(func(db *model.MemoryDB) error {
		if !hasUser(db, in.UserID) {
			return bad("找不到这个用户")
		}
		var item *model.MemoryItem
		for i := range db.Items {
			if db.Items[i].ID == in.ItemID {
				item = &db.Items[i]
				break
			}
		}
		if item == nil {
			return bad("找不到这个物品")
		}
		now := s.millis()
		if in.Type == EvLike || in.Type == EvDislike || in.Type == EvCancelLike {
			pref := preferences(toEvents(db.Events), in.UserID)
			if in.Type == EvLike && pref[in.ItemID] == EvLike {
				in.Type = EvCancelLike
			}
			if in.Type == EvDislike && pref[in.ItemID] == EvDislike {
				return nil
			}
		}
		db.NextEvent++
		db.Events = append(db.Events, model.MemoryEvent{
			ID: db.NextEvent, UserID: in.UserID, ItemID: in.ItemID, Type: in.Type,
			Scene: in.Scene, Position: in.Position, Channel: in.Channel, At: now,
		})
		return nil
	})
}

func (s *RecommendService) Profile(userID string) (Profile, error) {
	if err := s.Seed(); err != nil {
		return Profile{}, err
	}
	var prof Profile
	err := s.store.View(func(db *model.MemoryDB) error {
		if !hasUser(db, userID) {
			return bad("找不到这个用户")
		}
		items := map[string]Item{}
		for _, it := range toItems(db.Items) {
			items[it.ID] = it
		}
		ev := toEvents(db.Events)
		prof = buildProfile(ev, items, userID, s.millis(), preferences(ev, userID))
		return nil
	})
	return prof, err
}

type Activity struct {
	ID      int64  `json:"id"`
	Type    string `json:"type"`
	Scene   string `json:"scene"`
	ItemID  string `json:"item_id"`
	Title   string `json:"title"`
	At      int64  `json:"at"`
	Channel string `json:"channel"`
}

func (s *RecommendService) Activity(userID string) ([]Activity, error) {
	if err := s.Seed(); err != nil {
		return nil, err
	}
	var out []Activity
	err := s.store.View(func(db *model.MemoryDB) error {
		if !hasUser(db, userID) {
			return bad("找不到这个用户")
		}
		title := map[string]string{}
		for _, it := range db.Items {
			title[it.ID] = it.Title
		}
		for i := len(db.Events) - 1; i >= 0 && len(out) < 50; i-- {
			e := db.Events[i]
			if e.UserID != userID {
				continue
			}
			out = append(out, Activity{
				ID: e.ID, Type: e.Type, Scene: e.Scene, ItemID: e.ItemID,
				Title: title[e.ItemID], At: e.At, Channel: e.Channel,
			})
		}
		return nil
	})
	return out, err
}

func (s *RecommendService) SetWeights(w Weights) error {
	if w.Hot < 0 || w.Hot > 1 || w.Latest < 0 || w.Latest > 1 || w.Content < 0 || w.Content > 1 || w.CF < 0 || w.CF > 1 {
		return bad("权重需要在 0 到 1 之间")
	}
	return s.store.Update(func(db *model.MemoryDB) error {
		if !db.Seeded {
			seedInto(db, s.millis())
		}
		db.Weights = model.MemoryWeights{Hot: w.Hot, Latest: w.Latest, Content: w.Content, CF: w.CF}
		return nil
	})
}

func (s *RecommendService) Weights() (Weights, error) {
	if err := s.Seed(); err != nil {
		return Weights{}, err
	}
	var w Weights
	err := s.store.View(func(db *model.MemoryDB) error {
		w = Weights{Hot: db.Weights.Hot, Latest: db.Weights.Latest, Content: db.Weights.Content, CF: db.Weights.CF}
		return nil
	})
	return w, err
}

func (s *RecommendService) SetPin(itemID string, position int) error {
	if position < 1 || position > 10 {
		return bad("置顶位置是 1 到 10")
	}
	return s.store.Update(func(db *model.MemoryDB) error {
		if !db.Seeded {
			seedInto(db, s.millis())
		}
		found := false
		for _, it := range db.Items {
			if it.ID == itemID && it.Online {
				found = true
			}
		}
		if !found {
			return bad("只能置顶在架物品")
		}
		next := []model.MemoryPin{{ItemID: itemID, Position: position}}
		for _, p := range db.Pins {
			if p.ItemID != itemID {
				next = append(next, p)
			}
		}
		db.Pins = next
		return nil
	})
}

func (s *RecommendService) ClearPin(itemID string) error {
	return s.store.Update(func(db *model.MemoryDB) error {
		next := make([]model.MemoryPin, 0, len(db.Pins))
		for _, p := range db.Pins {
			if p.ItemID != itemID {
				next = append(next, p)
			}
		}
		db.Pins = next
		return nil
	})
}

func (s *RecommendService) Pins() ([]Pin, error) {
	if err := s.Seed(); err != nil {
		return nil, err
	}
	var out []Pin
	err := s.store.View(func(db *model.MemoryDB) error {
		for _, p := range db.Pins {
			out = append(out, Pin{ItemID: p.ItemID, Position: p.Position})
		}
		return nil
	})
	return out, err
}

func (s *RecommendService) SetBlack(itemID string, on bool) error {
	return s.store.Update(func(db *model.MemoryDB) error {
		if !db.Seeded {
			seedInto(db, s.millis())
		}
		found := false
		for _, it := range db.Items {
			if it.ID == itemID {
				found = true
			}
		}
		if !found {
			return bad("找不到这个物品")
		}
		next := []string{}
		for _, id := range db.Blacklist {
			if id != itemID {
				next = append(next, id)
			}
		}
		if on {
			next = append(next, itemID)
		}
		db.Blacklist = next
		return nil
	})
}

func (s *RecommendService) Blacklist() ([]string, error) {
	if err := s.Seed(); err != nil {
		return nil, err
	}
	var out []string
	err := s.store.View(func(db *model.MemoryDB) error {
		out = append([]string{}, db.Blacklist...)
		return nil
	})
	return out, err
}

type ChannelStat struct {
	Channel string `json:"channel"`
	Expose  int    `json:"expose"`
}

type Metrics struct {
	Day             string        `json:"day"`
	Expose          int           `json:"expose"`
	Click           int           `json:"click"`
	CTR             *float64      `json:"ctr"`
	Coverage        float64       `json:"coverage"`
	Online          int           `json:"online"`
	DistinctExposed int           `json:"distinct_exposed"`
	ByChannel       []ChannelStat `json:"by_channel"`
}

func (s *RecommendService) Metrics(day string) (Metrics, error) {
	if err := s.Seed(); err != nil {
		return Metrics{}, err
	}
	if day == "" {
		day = s.now().In(shanghai).Format("2006-01-02")
	}
	if _, err := time.ParseInLocation("2006-01-02", day, shanghai); err != nil {
		return Metrics{}, bad("日期格式应为 YYYY-MM-DD")
	}
	var m Metrics
	err := s.store.View(func(db *model.MemoryDB) error {
		online := map[string]bool{}
		for _, it := range db.Items {
			if it.Online {
				online[it.ID] = true
			}
		}
		ch := map[string]int{}
		seen := map[string]bool{}
		expose, click := 0, 0
		for _, e := range db.Events {
			if dayKey(e.At) != day {
				continue
			}
			if e.Type == EvExpose {
				expose++
				if online[e.ItemID] {
					seen[e.ItemID] = true
				}
				name := e.Channel
				if name == "" {
					name = ChHot
				}
				ch[name]++
			}
			if e.Type == EvClick {
				click++
			}
		}
		m = Metrics{Day: day, Expose: expose, Click: click, Online: len(online), DistinctExposed: len(seen)}
		if expose > 0 {
			v := round2(float64(click) / float64(expose))
			m.CTR = &v
		}
		if len(online) > 0 {
			m.Coverage = round2(float64(len(seen)) / float64(len(online)))
		}
		for name, n := range ch {
			m.ByChannel = append(m.ByChannel, ChannelStat{Channel: name, Expose: n})
		}
		sort.Slice(m.ByChannel, func(i, j int) bool { return m.ByChannel[i].Channel < m.ByChannel[j].Channel })
		return nil
	})
	return m, err
}

type ReplayResp struct {
	HeldID    string   `json:"held_id"`
	HeldTitle string   `json:"held_title"`
	Titles    []string `json:"titles"`
	Hit       bool     `json:"hit"`
}

func (s *RecommendService) Replay(userID string) (ReplayResp, error) {
	if err := s.Seed(); err != nil {
		return ReplayResp{}, err
	}
	var resp ReplayResp
	err := s.store.View(func(db *model.MemoryDB) error {
		if !hasUser(db, userID) {
			return bad("找不到这个用户")
		}
		var held *model.MemoryEvent
		for i := len(db.Events) - 1; i >= 0; i-- {
			e := db.Events[i]
			if e.UserID == userID && (e.Type == EvClick || e.Type == EvLike) {
				cp := e
				held = &cp
				break
			}
		}
		if held == nil {
			return bad("没有可留出的点击或喜欢")
		}
		title := held.ItemID
		for _, it := range db.Items {
			if it.ID == held.ItemID {
				title = it.Title
			}
		}
		cp := *db
		cp.Events = nil
		for _, e := range db.Events {
			if e.ID != held.ID {
				cp.Events = append(cp.Events, e)
			}
		}
		out, _ := Recommend(snapshot(&cp), Request{Now: s.millis(), UserID: userID, Scene: SceneHome, Limit: 10})
		resp.HeldID = held.ItemID
		resp.HeldTitle = title
		for _, c := range out.Cards {
			resp.Titles = append(resp.Titles, c.Item.Title)
			if c.Item.ID == held.ItemID {
				resp.Hit = true
			}
		}
		return nil
	})
	return resp, err
}

func snapshot(db *model.MemoryDB) Snapshot {
	return Snapshot{
		Items: toItems(db.Items), Events: toEvents(db.Events),
		Weights:   Weights{Hot: db.Weights.Hot, Latest: db.Weights.Latest, Content: db.Weights.Content, CF: db.Weights.CF},
		Pins:      toPins(db.Pins),
		Blacklist: append([]string{}, db.Blacklist...),
	}
}

func toItems(in []model.MemoryItem) []Item {
	out := make([]Item, len(in))
	for i, it := range in {
		out[i] = fromRepoItem(it)
	}
	return out
}

func fromRepoItem(it model.MemoryItem) Item {
	return Item{ID: it.ID, Title: it.Title, Category: it.Category, Tags: append([]string{}, it.Tags...), Online: it.Online, ListedAt: it.ListedAt}
}

func toEvents(in []model.MemoryEvent) []Event {
	out := make([]Event, len(in))
	for i, e := range in {
		out[i] = Event{ID: e.ID, UserID: e.UserID, ItemID: e.ItemID, Type: e.Type, Scene: e.Scene, Position: e.Position, Channel: e.Channel, At: e.At}
	}
	return out
}

func toPins(in []model.MemoryPin) []Pin {
	out := make([]Pin, len(in))
	for i, p := range in {
		out[i] = Pin{ItemID: p.ItemID, Position: p.Position}
	}
	return out
}

func hasUser(db *model.MemoryDB, id string) bool {
	for _, u := range db.Users {
		if u.ID == id && !u.Hidden {
			return true
		}
	}
	return false
}

func trim(s string) string {
	for len(s) > 0 && (s[0] == ' ' || s[0] == '\n' || s[0] == '\t') {
		s = s[1:]
	}
	for len(s) > 0 && (s[len(s)-1] == ' ' || s[len(s)-1] == '\n' || s[len(s)-1] == '\t') {
		s = s[:len(s)-1]
	}
	return s
}

func cleanTags(tags []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, t := range tags {
		t = trim(t)
		if t == "" || seen[t] {
			continue
		}
		seen[t] = true
		out = append(out, t)
	}
	return out
}

func itoa(n int64) string {
	if n == 0 {
		return "0"
	}
	var b [20]byte
	i := len(b)
	neg := n < 0
	if neg {
		n = -n
	}
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		b[i] = '-'
	}
	return string(b[i:])
}
