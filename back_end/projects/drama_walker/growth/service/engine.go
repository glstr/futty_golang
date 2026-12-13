package service

import (
	"math"
	"sort"
	"time"
)

const (
	ChHot     = "hot"
	ChLatest  = "latest"
	ChContent = "content"
	ChCF      = "cf"
	ChExplore = "explore"
	ChPin     = "pin"

	SceneHome     = "home"
	SceneCategory = "category"
	SceneSimilar  = "similar"

	EvExpose     = "expose"
	EvClick      = "click"
	EvLike       = "like"
	EvDislike    = "dislike"
	EvCancelLike = "cancel_like"
)

var shanghai = time.FixedZone("CST", 8*3600)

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

type Snapshot struct {
	Items     []Item
	Events    []Event
	Weights   Weights
	Pins      []Pin
	Blacklist []string
}

type Request struct {
	Now      int64
	UserID   string
	Scene    string
	Category string
	AnchorID string
	Exclude  []string
	Limit    int
}

type Scores struct {
	Hot        float64 `json:"hot"`
	Latest     float64 `json:"latest"`
	Content    float64 `json:"content"`
	CF         float64 `json:"cf"`
	HotHit     bool    `json:"hot_hit"`
	LatestHit  bool    `json:"latest_hit"`
	ContentHit bool    `json:"content_hit"`
	CFHit      bool    `json:"cf_hit"`
}

type Row struct {
	Item      Item    `json:"item"`
	Final     float64 `json:"final"`
	Main      string  `json:"main"`
	Reason    string  `json:"reason"`
	Scores    Scores  `json:"scores"`
	SeedTitle string  `json:"seed_title"`
}

type NamedWeight struct {
	Name   string  `json:"name"`
	Weight float64 `json:"weight"`
}

type Profile struct {
	Empty         bool          `json:"empty"`
	Categories    []NamedWeight `json:"categories"`
	Tags          []NamedWeight `json:"tags"`
	NegCategories []string      `json:"neg_categories"`
	NegTags       []string      `json:"neg_tags"`
}

type Result struct {
	Cards  []Row  `json:"cards"`
	Trace  []Row  `json:"trace"`
	Notice string `json:"notice"`
}

func DefaultWeights() Weights {
	return Weights{Hot: 0.35, Latest: 0.15, Content: 0.30, CF: 0.20}
}

type RecommendStrategy struct{}

func (RecommendStrategy) Recommend(snap Snapshot, req Request) (Result, Profile) {
	return Recommend(snap, req)
}

func Recommend(snap Snapshot, req Request) (Result, Profile) {
	if req.Limit <= 0 {
		req.Limit = 10
	}
	if req.Scene == "" {
		req.Scene = SceneHome
	}
	items := map[string]Item{}
	for _, it := range snap.Items {
		items[it.ID] = it
	}
	pref := preferences(snap.Events, req.UserID)
	prof := buildProfile(snap.Events, items, req.UserID, req.Now, pref)
	exposeN := exposureCount(snap.Events)
	black := map[string]bool{}
	for _, id := range snap.Blacklist {
		black[id] = true
	}
	exclude := map[string]bool{}
	for _, id := range req.Exclude {
		exclude[id] = true
	}

	online := onlineItems(snap.Items, req.Category, req.Scene)
	var hotRaw map[string]float64
	var hotIsLatest bool
	var latestIDs []string
	if req.Scene != SceneSimilar {
		hotRaw, hotIsLatest = hotScores(snap.Events, online, req.Now)
		latestIDs = topLatest(online, 50)
	}
	var contentRaw map[string]float64
	var contentTags []string
	var contentCat string
	if req.Scene == SceneSimilar {
		if anchor, ok := items[req.AnchorID]; ok {
			contentTags = append([]string{}, anchor.Tags...)
			contentCat = anchor.Category
			contentRaw = contentScores(online, contentTags, contentCat, req.AnchorID)
		}
	} else {
		contentTags, contentCat = profileSeeds(prof)
		if len(contentTags) > 0 || contentCat != "" {
			contentRaw = contentScores(online, contentTags, contentCat, "")
		}
	}
	seeds := cfSeeds(snap.Events, pref, req, items)
	cfRaw, cfSeed := cfScores(snap.Events, pref, req.UserID, seeds, online)

	hotNorm := normalizeRaw(hotRaw)
	if hotIsLatest {
		hotNorm = positionalLatest(latestIDs)
		for id := range hotNorm {
			hotRaw[id] = hotNorm[id]
		}
	}
	latestNorm := positionalLatest(latestIDs)
	contentNorm := normalizeRaw(contentRaw)
	cfNorm := normalizeRaw(cfRaw)

	negTags := map[string]bool{}
	for _, t := range prof.NegTags {
		negTags[t] = true
	}

	var pool []Row
	for _, it := range online {
		if black[it.ID] || exclude[it.ID] {
			continue
		}
		if pref[it.ID] == EvDislike {
			continue
		}
		if req.Scene != SceneSimilar && pref[it.ID] == EvLike {
			continue
		}
		if req.Scene != SceneSimilar && fatigued(snap.Events, req.UserID, it.ID, pref) {
			continue
		}
		if req.Scene == SceneSimilar && it.ID == req.AnchorID {
			continue
		}
		if req.Scene == SceneSimilar && !hit(contentNorm, it.ID) && !hit(cfNorm, it.ID) {
			continue
		}
		sc := Scores{
			Hot:        round2(hotNorm[it.ID]),
			Latest:     round2(latestNorm[it.ID]),
			Content:    round2(contentNorm[it.ID]),
			CF:         round2(cfNorm[it.ID]),
			HotHit:     hit(hotNorm, it.ID),
			LatestHit:  hit(latestNorm, it.ID),
			ContentHit: hit(contentNorm, it.ID),
			CFHit:      hit(cfNorm, it.ID),
		}
		final := sc.Hot*snap.Weights.Hot + sc.Latest*snap.Weights.Latest + sc.Content*snap.Weights.Content + sc.CF*snap.Weights.CF
		if hasNegTag(it, negTags) {
			final -= 0.5
		}
		final = round2(final)
		main := mainChannel(sc, snap.Weights)
		if req.Scene == SceneSimilar {
			main = similarMain(sc, snap.Weights)
		}
		seedTitle := ""
		if title, ok := cfSeed[it.ID]; ok {
			if src, ok := items[title]; ok {
				seedTitle = src.Title
			}
		}
		pool = append(pool, Row{
			Item:      it,
			Final:     final,
			Main:      main,
			Reason:    reasonText(main, req.Scene, it, prof, contentTags, seedTitle),
			Scores:    sc,
			SeedTitle: seedTitle,
		})
	}
	sortRows(pool)
	trace := append([]Row{}, pool...)

	var cards []Row
	if req.Scene == SceneSimilar {
		cards = append([]Row{}, pool...)
	} else {
		cards = diversify(pool)
		cards = applyExplore(cards, pool, req.Now, exposeN)
		cards = applyPins(cards, pool, items, snap.Pins, black, pref, req)
		cards = repairDiversity(cards)
	}
	if len(cards) > req.Limit {
		cards = cards[:req.Limit]
	}
	notice := ""
	if len(cards) < req.Limit {
		notice = "暂时没有更多"
	}
	return Result{Cards: cards, Trace: trace, Notice: notice}, prof
}

func preferences(events []Event, user string) map[string]string {
	cp := append([]Event{}, events...)
	sort.Slice(cp, func(i, j int) bool {
		if cp[i].At == cp[j].At {
			return cp[i].ID < cp[j].ID
		}
		return cp[i].At < cp[j].At
	})
	pref := map[string]string{}
	for _, e := range cp {
		if e.UserID != user {
			continue
		}
		switch e.Type {
		case EvLike:
			pref[e.ItemID] = EvLike
		case EvDislike:
			pref[e.ItemID] = EvDislike
		case EvCancelLike:
			if pref[e.ItemID] == EvLike {
				delete(pref, e.ItemID)
			}
		}
	}
	return pref
}

func buildProfile(events []Event, items map[string]Item, user string, now int64, pref map[string]string) Profile {
	catW := map[string]float64{}
	tagW := map[string]float64{}
	seenExpose := map[string]bool{}
	likedAt := map[string]int64{}
	for _, e := range events {
		if e.UserID != user || now-e.At > 30*24*int64(time.Hour/time.Millisecond) || e.At > now {
			continue
		}
		it, ok := items[e.ItemID]
		if !ok {
			continue
		}
		w := 0.0
		switch e.Type {
		case EvExpose:
			key := e.ItemID + "@" + dayKey(e.At)
			if seenExpose[key] {
				continue
			}
			seenExpose[key] = true
			w = 0.2
		case EvClick:
			w = 1
		case EvLike:
			if pref[e.ItemID] != EvLike {
				continue
			}
			if e.At >= likedAt[e.ItemID] {
				likedAt[e.ItemID] = e.At
			}
			continue
		default:
			continue
		}
		if pref[e.ItemID] == EvDislike {
			continue
		}
		addWeight(catW, tagW, it, w*decay(now, e.At))
	}
	for id, at := range likedAt {
		it, ok := items[id]
		if !ok || pref[id] == EvDislike {
			continue
		}
		addWeight(catW, tagW, it, 3*decay(now, at))
	}
	negCat := map[string]bool{}
	negTag := map[string]bool{}
	for id, p := range pref {
		if p != EvDislike {
			continue
		}
		it, ok := items[id]
		if !ok {
			continue
		}
		if it.Category != "" {
			negCat[it.Category] = true
		}
		for _, t := range it.Tags {
			negTag[t] = true
		}
	}
	prof := Profile{
		Categories:    topN(catW, 5),
		Tags:          topN(tagW, 8),
		NegCategories: keys(negCat),
		NegTags:       keys(negTag),
	}
	prof.Empty = len(prof.Categories) == 0 && len(prof.Tags) == 0 && len(prof.NegCategories) == 0 && len(prof.NegTags) == 0
	return prof
}

func addWeight(catW, tagW map[string]float64, it Item, w float64) {
	if w == 0 {
		return
	}
	if it.Category != "" {
		catW[it.Category] += w
	}
	for _, t := range it.Tags {
		tagW[t] += w
	}
}

func decay(now, at int64) float64 {
	days := float64(now-at) / float64(24*time.Hour/time.Millisecond)
	if days < 0 {
		days = 0
	}
	return math.Pow(0.5, days/7)
}

func dayKey(ms int64) string {
	return time.UnixMilli(ms).In(shanghai).Format("2006-01-02")
}

func profileSeeds(p Profile) (tags []string, cat string) {
	for i, t := range p.Tags {
		if i >= 3 {
			break
		}
		tags = append(tags, t.Name)
	}
	if len(tags) == 0 && len(p.Categories) > 0 {
		cat = p.Categories[0].Name
	}
	return tags, cat
}

func onlineItems(items []Item, category, scene string) []Item {
	var out []Item
	for _, it := range items {
		if !it.Online {
			continue
		}
		if scene == SceneCategory && category != "" && it.Category != category {
			continue
		}
		out = append(out, it)
	}
	return out
}

func hotScores(events []Event, online []Item, now int64) (map[string]float64, bool) {
	allow := map[string]bool{}
	for _, it := range online {
		allow[it.ID] = true
	}
	score := func(window int64) map[string]float64 {
		m := map[string]float64{}
		for _, e := range events {
			if !allow[e.ItemID] {
				continue
			}
			if window > 0 && (now-e.At > window || e.At > now) {
				continue
			}
			switch e.Type {
			case EvClick:
				m[e.ItemID] += 1
			case EvLike:
				m[e.ItemID] += 3
			}
		}
		return m
	}
	week := int64(7 * 24 * time.Hour / time.Millisecond)
	m := score(week)
	if sum(m) == 0 {
		m = score(0)
	}
	if sum(m) == 0 {
		return map[string]float64{}, true
	}
	top := topKeys(m, 50)
	out := map[string]float64{}
	for _, id := range top {
		out[id] = m[id]
	}
	return out, false
}

func topLatest(online []Item, n int) []string {
	cp := append([]Item{}, online...)
	sort.Slice(cp, func(i, j int) bool {
		if cp[i].ListedAt == cp[j].ListedAt {
			return cp[i].ID < cp[j].ID
		}
		return cp[i].ListedAt > cp[j].ListedAt
	})
	if len(cp) > n {
		cp = cp[:n]
	}
	ids := make([]string, len(cp))
	for i, it := range cp {
		ids[i] = it.ID
	}
	return ids
}

func contentScores(online []Item, tags []string, cat, skip string) map[string]float64 {
	tagSet := map[string]bool{}
	for _, t := range tags {
		tagSet[t] = true
	}
	out := map[string]float64{}
	for _, it := range online {
		if it.ID == skip {
			continue
		}
		overlap := 0
		for _, t := range it.Tags {
			if tagSet[t] {
				overlap++
			}
		}
		raw := float64(overlap)
		if raw == 0 && cat != "" && it.Category == cat {
			raw = 0.2
		}
		if raw > 0 {
			out[it.ID] = raw
		}
	}
	return trimTop(out, 50)
}

func cfSeeds(events []Event, pref map[string]string, req Request, items map[string]Item) []string {
	if req.Scene == SceneSimilar {
		if req.AnchorID == "" {
			return nil
		}
		if it, ok := items[req.AnchorID]; ok && it.Online {
			return []string{req.AnchorID}
		}
		return nil
	}
	cp := append([]Event{}, events...)
	sort.Slice(cp, func(i, j int) bool {
		if cp[i].At == cp[j].At {
			return cp[i].ID > cp[j].ID
		}
		return cp[i].At > cp[j].At
	})
	seen := map[string]bool{}
	var seeds []string
	for _, e := range cp {
		if e.UserID != req.UserID {
			continue
		}
		if e.Type != EvClick && e.Type != EvLike {
			continue
		}
		if pref[e.ItemID] == EvDislike || seen[e.ItemID] {
			continue
		}
		seen[e.ItemID] = true
		seeds = append(seeds, e.ItemID)
		if len(seeds) == 5 {
			break
		}
	}
	return seeds
}

func cfScores(events []Event, pref map[string]string, user string, seeds []string, online []Item) (map[string]float64, map[string]string) {
	if len(seeds) == 0 {
		return nil, nil
	}
	allow := map[string]bool{}
	for _, it := range online {
		allow[it.ID] = true
	}
	seedSet := map[string]bool{}
	for _, id := range seeds {
		seedSet[id] = true
	}
	byUser := map[string][]Event{}
	for _, e := range events {
		byUser[e.UserID] = append(byUser[e.UserID], e)
	}
	userPref := map[string]map[string]string{}
	for uid, ev := range byUser {
		userPref[uid] = preferences(ev, uid)
	}
	users := map[string]map[string]bool{}
	for _, e := range events {
		if e.UserID == user {
			continue
		}
		if e.Type == EvClick {
			if users[e.UserID] == nil {
				users[e.UserID] = map[string]bool{}
			}
			users[e.UserID][e.ItemID] = true
			continue
		}
		if e.Type == EvLike && userPref[e.UserID][e.ItemID] == EvLike {
			if users[e.UserID] == nil {
				users[e.UserID] = map[string]bool{}
			}
			users[e.UserID][e.ItemID] = true
		}
	}
	raw := map[string]float64{}
	bestSeed := map[string]string{}
	bestN := map[string]int{}
	common := map[string]map[string]bool{}
	for uid, set := range users {
		var shared []string
		for _, s := range seeds {
			if set[s] {
				shared = append(shared, s)
			}
		}
		if len(shared) == 0 {
			continue
		}
		for cand := range set {
			if seedSet[cand] || !allow[cand] {
				continue
			}
			for _, s := range shared {
				raw[cand]++
				bestN[cand+s]++
				if bestN[cand+s] >= bestN[cand] {
					bestN[cand] = bestN[cand+s]
					bestSeed[cand] = s
				}
			}
			if common[cand] == nil {
				common[cand] = map[string]bool{}
			}
			common[cand][uid] = true
		}
	}
	out := map[string]float64{}
	seedOut := map[string]string{}
	for id, n := range common {
		if len(n) < 2 {
			continue
		}
		out[id] = raw[id]
		seedOut[id] = bestSeed[id]
	}
	return trimTop(out, 50), seedOut
}

func normalizeRaw(m map[string]float64) map[string]float64 {
	if len(m) == 0 {
		return map[string]float64{}
	}
	maxV := 0.0
	for _, v := range m {
		if v > maxV {
			maxV = v
		}
	}
	out := map[string]float64{}
	if maxV == 0 {
		return out
	}
	for id, v := range m {
		out[id] = v / maxV
	}
	return out
}

func positionalLatest(ids []string) map[string]float64 {
	out := map[string]float64{}
	n := len(ids)
	if n == 0 {
		return out
	}
	if n == 1 {
		out[ids[0]] = 1
		return out
	}
	for i, id := range ids {
		out[id] = 1 - 0.9*float64(i)/float64(n-1)
	}
	return out
}

func similarMain(sc Scores, w Weights) string {
	content := sc.Content * w.Content
	cf := sc.CF * w.CF
	if sc.CFHit && cf > content {
		return ChCF
	}
	if sc.ContentHit && (content > 0 || !sc.CFHit) {
		return ChContent
	}
	if sc.CFHit {
		return ChCF
	}
	return ChContent
}

func mainChannel(sc Scores, w Weights) string {
	type opt struct {
		name    string
		contrib float64
		pri     int
	}
	opts := []opt{
		{ChCF, sc.CF * w.CF, 4},
		{ChContent, sc.Content * w.Content, 3},
		{ChHot, sc.Hot * w.Hot, 2},
		{ChLatest, sc.Latest * w.Latest, 1},
	}
	best := opts[2]
	allZero := true
	for _, o := range opts {
		if o.contrib > 0 {
			allZero = false
		}
		if o.contrib > best.contrib || (o.contrib == best.contrib && o.contrib > 0 && o.pri > best.pri) {
			best = o
		}
	}
	if allZero {
		return ChHot
	}
	return best.name
}

func reasonText(main, scene string, it Item, prof Profile, contentTags []string, seedTitle string) string {
	switch main {
	case ChHot:
		return "热门"
	case ChLatest:
		return "最新"
	case ChContent:
		if scene == SceneSimilar {
			return "和当前内容相似"
		}
		tag := bestTag(it, prof, contentTags)
		if tag != "" {
			return "因为你喜欢" + tag
		}
		if it.Category != "" {
			return "因为你喜欢" + it.Category
		}
		return "因为你喜欢"
	case ChCF:
		if seedTitle == "" {
			return "看过这篇的人也看了"
		}
		return "看过《" + seedTitle + "》的人也看了"
	default:
		return "热门"
	}
}

func bestTag(it Item, prof Profile, seeds []string) string {
	seed := map[string]bool{}
	for _, t := range seeds {
		seed[t] = true
	}
	weight := map[string]float64{}
	for _, t := range prof.Tags {
		weight[t.Name] = t.Weight
	}
	best := ""
	bestW := -1.0
	for _, t := range it.Tags {
		if len(seed) > 0 && !seed[t] {
			continue
		}
		w := weight[t]
		if w > bestW {
			bestW = w
			best = t
		}
	}
	return best
}

func diversify(pool []Row) []Row {
	rest := append([]Row{}, pool...)
	var out []Row
	for len(rest) > 0 {
		picked := -1
		for i, row := range rest {
			if len(out) == 0 || row.Item.Category != out[len(out)-1].Item.Category {
				picked = i
				break
			}
		}
		if picked < 0 {
			out = append(out, rest...)
			break
		}
		out = append(out, rest[picked])
		rest = append(rest[:picked], rest[picked+1:]...)
	}
	return out
}

func applyExplore(cards, pool []Row, now int64, exposeN map[string]int) []Row {
	var picks []Row
	for _, row := range pool {
		if !exploreEligible(row.Item, now, exposeN[row.Item.ID]) {
			continue
		}
		cp := row
		cp.Main = ChExplore
		cp.Reason = "新品探索"
		picks = append(picks, cp)
		if len(picks) == 2 {
			break
		}
	}
	for _, p := range picks {
		cards = removeID(cards, p.Item.ID)
	}
	if len(picks) > 0 {
		cards = insertAt(cards, 2, picks[0])
	}
	if len(picks) > 1 {
		cards = insertAt(cards, 6, picks[1])
	}
	return cards
}

func exploreEligible(it Item, now int64, exposes int) bool {
	if !it.Online || exposes >= 20 || it.ListedAt > now {
		return false
	}
	return now-it.ListedAt <= int64(7*24*time.Hour/time.Millisecond)
}

func applyPins(cards []Row, pool []Row, items map[string]Item, pins []Pin, black map[string]bool, pref map[string]string, req Request) []Row {
	return applyPinsRows(cards, indexRows(pool), items, pins, black, pref, req)
}

func applyPinsRows(cards []Row, byID map[string]Row, items map[string]Item, pins []Pin, black map[string]bool, pref map[string]string, req Request) []Row {
	if req.Scene == SceneSimilar {
		return cards
	}
	cp := append([]Pin{}, pins...)
	sort.Slice(cp, func(i, j int) bool { return cp[i].Position < cp[j].Position })
	for _, p := range cp {
		if p.Position < 1 {
			continue
		}
		it, ok := items[p.ItemID]
		if !ok || !it.Online || black[p.ItemID] || pref[p.ItemID] == EvDislike {
			continue
		}
		if req.Scene == SceneCategory && req.Category != "" && it.Category != req.Category {
			continue
		}
		if pref[p.ItemID] == EvLike {
			continue
		}
		row, ok := byID[p.ItemID]
		if !ok {
			row = Row{Item: it}
		}
		row.Main = ChPin
		row.Reason = "编辑推荐"
		cards = removeID(cards, p.ItemID)
		cards = insertAt(cards, p.Position-1, row)
	}
	return cards
}

func repairDiversity(cards []Row) []Row {
	for i := 1; i < len(cards); i++ {
		if cards[i].Item.Category != cards[i-1].Item.Category {
			continue
		}
		if fixed(cards[i]) {
			continue
		}
		for j := i + 1; j < len(cards); j++ {
			if fixed(cards[j]) {
				continue
			}
			if cards[j].Item.Category != cards[i-1].Item.Category {
				cards[i], cards[j] = cards[j], cards[i]
				break
			}
		}
	}
	return cards
}

func fixed(row Row) bool {
	return row.Main == ChExplore || row.Main == ChPin
}

func fatigued(events []Event, user, item string, pref map[string]string) bool {
	if pref[item] == EvLike {
		return false
	}
	for _, e := range events {
		if e.UserID == user && e.ItemID == item && e.Type == EvClick {
			return false
		}
	}
	n := 0
	for _, e := range events {
		if e.UserID == user && e.ItemID == item && e.Type == EvExpose {
			n++
		}
	}
	return n >= 3
}

func exposureCount(events []Event) map[string]int {
	m := map[string]int{}
	for _, e := range events {
		if e.Type == EvExpose {
			m[e.ItemID]++
		}
	}
	return m
}

func hasNegTag(it Item, neg map[string]bool) bool {
	for _, t := range it.Tags {
		if neg[t] {
			return true
		}
	}
	return false
}

func hit(m map[string]float64, id string) bool {
	_, ok := m[id]
	return ok
}

func sum(m map[string]float64) float64 {
	s := 0.0
	for _, v := range m {
		s += v
	}
	return s
}

func topKeys(m map[string]float64, n int) []string {
	type kv struct {
		k string
		v float64
	}
	var list []kv
	for k, v := range m {
		list = append(list, kv{k, v})
	}
	sort.Slice(list, func(i, j int) bool {
		if list[i].v == list[j].v {
			return list[i].k < list[j].k
		}
		return list[i].v > list[j].v
	})
	if len(list) > n {
		list = list[:n]
	}
	out := make([]string, len(list))
	for i, kv := range list {
		out[i] = kv.k
	}
	return out
}

func trimTop(m map[string]float64, n int) map[string]float64 {
	keys := topKeys(m, n)
	out := map[string]float64{}
	for _, k := range keys {
		out[k] = m[k]
	}
	return out
}

func topN(m map[string]float64, n int) []NamedWeight {
	ids := topKeys(m, n)
	out := make([]NamedWeight, 0, len(ids))
	for _, id := range ids {
		out = append(out, NamedWeight{Name: id, Weight: round2(m[id])})
	}
	return out
}

func keys(m map[string]bool) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func sortRows(rows []Row) {
	sort.Slice(rows, func(i, j int) bool {
		if rows[i].Final == rows[j].Final {
			return rows[i].Item.ID < rows[j].Item.ID
		}
		return rows[i].Final > rows[j].Final
	})
}

func removeID(rows []Row, id string) []Row {
	out := rows[:0]
	for _, row := range rows {
		if row.Item.ID != id {
			out = append(out, row)
		}
	}
	return out
}

func insertAt(rows []Row, idx int, row Row) []Row {
	if idx > len(rows) {
		return rows
	}
	if idx == len(rows) {
		return append(rows, row)
	}
	rows = append(rows, Row{})
	copy(rows[idx+1:], rows[idx:])
	rows[idx] = row
	return rows
}

func indexRows(rows []Row) map[string]Row {
	m := map[string]Row{}
	for _, row := range rows {
		m[row.Item.ID] = row
	}
	return m
}

func round2(v float64) float64 {
	return math.Round(v*100) / 100
}
