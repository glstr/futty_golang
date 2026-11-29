package novel

import (
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/glstr/futty_golang/back_end/projects/drama_maker/repo/novel"
	"github.com/glstr/futty_golang/back_end/projects/common/service/svcerr"
	"github.com/glstr/futty_golang/back_end/infra/utils"
)

// 供 handler 绑参，避免 handler 直接依赖 repo。
type Novel = novel.Novel
type PlayState = novel.PlayState

type Issue struct {
	Kind    string `json:"kind"`
	NodeID  string `json:"node_id,omitempty"`
	Message string `json:"message"`
}

type Summary struct {
	ID        string `json:"id"`
	Title     string `json:"title"`
	Summary   string `json:"summary"`
	Tone      string `json:"tone"`
	NodeCount int    `json:"node_count"`
	Endings   int    `json:"endings"`
	UpdatedAt int64  `json:"updated_at"`
	IsDemo    bool   `json:"is_demo,omitempty"`
}

type Detail struct {
	*novel.Novel
	Issues []*Issue `json:"issues"`
}

type ListResp struct {
	List []*Summary `json:"list"`
}

type Service struct {
	store *novel.Store
}

var (
	svc  *Service
	once sync.Once
)

func GetService() *Service {
	once.Do(func() {
		dir := filepath.Join(utils.ResolveDataDir(), "interactive-novel")
		svc = New(dir)
		_ = svc.EnsureDemo()
	})
	return svc
}

func New(dir string) *Service {
	return &Service{store: novel.Open(dir)}
}

type paramError struct{ Msg string }

func (e *paramError) Error() string { return e.Msg }
func (e *paramError) Unwrap() error { return svcerr.ErrParamInvalid }

func bad(msg string) error { return &paramError{Msg: msg} }

var tones = map[string]struct{}{"轻松": {}, "悬疑": {}, "恋爱": {}, "奇幻": {}, "其他": {}}

func (s *Service) List() *ListResp {
	_ = s.EnsureDemo()
	items := s.store.List()
	out := make([]*Summary, 0, len(items))
	for _, n := range items {
		ends := 0
		for _, node := range n.Nodes {
			if node.IsEnding {
				ends++
			}
		}
		out = append(out, &Summary{
			ID: n.ID, Title: n.Title, Summary: n.Summary, Tone: n.Tone,
			NodeCount: len(n.Nodes), Endings: ends, UpdatedAt: n.UpdatedAt,
			IsDemo: n.ID == DemoQinglanID,
		})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].IsDemo != out[j].IsDemo {
			return out[i].IsDemo
		}
		return out[i].UpdatedAt > out[j].UpdatedAt
	})
	return &ListResp{List: out}
}

func (s *Service) Create(title string) (*Detail, error) {
	title = strings.TrimSpace(title)
	if title == "" || utf8.RuneCountInString(title) > 40 {
		return nil, bad("标题需要 1～40 字")
	}
	n := &novel.Novel{
		ID: s.store.Alloc(), Title: title, Tone: "其他",
		Characters: []*novel.Character{}, Chapters: []*novel.Chapter{},
		Stats: []*novel.Stat{}, Nodes: []*novel.Node{},
		UpdatedAt: time.Now().UnixMilli(),
	}
	if err := s.store.Upsert(n); err != nil {
		return nil, err
	}
	return &Detail{Novel: n, Issues: []*Issue{}}, nil
}

func (s *Service) Detail(id string) (*Detail, error) {
	id = strings.TrimSpace(id)
	if id == DemoQinglanID {
		_ = s.EnsureDemo()
	}
	n := s.store.Get(id)
	if n == nil {
		return nil, bad("作品不存在")
	}
	normalize(n)
	return &Detail{Novel: n, Issues: Analyze(n)}, nil
}

func (s *Service) Save(n *novel.Novel) (*Detail, error) {
	if n == nil || strings.TrimSpace(n.ID) == "" {
		return nil, bad("缺少作品 id")
	}
	old := s.store.Get(n.ID)
	if old == nil {
		return nil, bad("作品不存在")
	}
	normalize(n)
	s.fillIDs(n)
	if err := Validate(n); err != nil {
		return nil, err
	}
	n.Play = old.Play
	n.UpdatedAt = time.Now().UnixMilli()
	if err := s.store.Upsert(n); err != nil {
		return nil, err
	}
	return &Detail{Novel: n, Issues: Analyze(n)}, nil
}

func (s *Service) UpdatePlay(id string, play *PlayState) (*PlayState, error) {
	n := s.store.Get(strings.TrimSpace(id))
	if n == nil {
		return nil, bad("作品不存在")
	}
	if play == nil {
		play = &novel.PlayState{}
	}
	if play.Carry == nil {
		play.Carry = map[string]int{}
	}
	if play.Seen == nil {
		play.Seen = []string{}
	}
	known := map[string]struct{}{}
	for _, node := range n.Nodes {
		known[node.ID] = struct{}{}
	}
	if len(play.Slots) > 6 {
		return nil, bad("最多 6 个存档")
	}
	for _, slot := range play.Slots {
		if slot == nil {
			continue
		}
		if slot.Index < 0 || slot.Index > 5 {
			return nil, bad("存档槽只能是 0 到 5")
		}
		if _, ok := known[slot.NodeID]; !ok {
			return nil, bad("存档指向的节点不存在")
		}
	}
	n.Play = play
	if err := s.store.Upsert(n); err != nil {
		return nil, err
	}
	return play, nil
}

func (s *Service) Delete(id string, confirm bool) error {
	if !confirm {
		return bad("删除需要确认")
	}
	id = strings.TrimSpace(id)
	if id == DemoQinglanID {
		return bad("默认小说不能删除。需要时可重置为种子稿")
	}
	if !s.store.Delete(id) {
		return bad("作品不存在")
	}
	return nil
}

func (s *Service) fillIDs(n *novel.Novel) {
	for _, c := range n.Characters {
		if c.ID == "" {
			c.ID = "c" + s.store.Alloc()
		}
	}
	for _, c := range n.Chapters {
		if c.ID == "" {
			c.ID = "h" + s.store.Alloc()
		}
	}
	for _, st := range n.Stats {
		if st.ID == "" {
			st.ID = "s" + s.store.Alloc()
		}
	}
	for _, node := range n.Nodes {
		if node.ID == "" {
			node.ID = "n" + s.store.Alloc()
		}
		for _, ch := range node.Choices {
			if ch.ID == "" {
				ch.ID = "o" + s.store.Alloc()
			}
		}
	}
}

func normalize(n *novel.Novel) {
	if n.Characters == nil {
		n.Characters = []*novel.Character{}
	}
	if n.Chapters == nil {
		n.Chapters = []*novel.Chapter{}
	}
	if n.Stats == nil {
		n.Stats = []*novel.Stat{}
	}
	if n.Nodes == nil {
		n.Nodes = []*novel.Node{}
	}
	for _, node := range n.Nodes {
		if node.Choices == nil {
			node.Choices = []*novel.Choice{}
		}
		for _, ch := range node.Choices {
			if ch.Effects == nil {
				ch.Effects = []*novel.Effect{}
			}
		}
	}
	if strings.TrimSpace(n.Tone) == "" {
		n.Tone = "其他"
	}
	normalizeStoryMap(n.StoryMap)
}

func normalizeStoryMap(m *novel.StoryMap) {
	if m == nil {
		return
	}
	if m.Terrain == nil {
		m.Terrain = []*novel.StoryTerrain{}
	}
	if m.Stamps == nil {
		m.Stamps = []*novel.StoryStamp{}
	}
	if m.Polylines == nil {
		m.Polylines = []*novel.StoryPolyline{}
	}
	if m.Polygons == nil {
		m.Polygons = []*novel.StoryPolygon{}
	}
	if m.Labels == nil {
		m.Labels = []*novel.StoryLabel{}
	}
	if m.Strokes == nil {
		m.Strokes = []*novel.StoryStroke{}
	}
	if m.Layers == nil {
		m.Layers = defaultLayers()
	} else {
		for _, key := range []string{"terrain", "stamps", "vectors", "labels", "strokes"} {
			if m.Layers[key] == nil {
				m.Layers[key] = &novel.LayerFlag{Visible: true, Locked: false}
			}
		}
	}
	if strings.TrimSpace(m.Grid) == "" {
		m.Grid = "none"
	}
}

func defaultLayers() map[string]*novel.LayerFlag {
	return map[string]*novel.LayerFlag{
		"terrain": {Visible: true},
		"stamps":  {Visible: true},
		"vectors": {Visible: true},
		"labels":  {Visible: true},
		"strokes": {Visible: true},
	}
}

func clampMapSize(n int) int {
	if n < 600 {
		return 600
	}
	if n > 1600 {
		return 1600
	}
	stepped := ((n + 25) / 50) * 50
	if stepped < 600 {
		return 600
	}
	if stepped > 1600 {
		return 1600
	}
	return stepped
}

var stampKinds = map[string]struct{}{
	"city": {}, "peak": {}, "tree": {}, "monster": {}, "mark": {},
}

func validateStoryMap(m *novel.StoryMap, nodeIDs map[string]*novel.Node) error {
	if m == nil {
		return nil
	}
	m.Width = clampMapSize(m.Width)
	m.Height = clampMapSize(m.Height)
	switch m.Grid {
	case "none", "square", "hex":
	default:
		return bad("地图格网只能是无、方格或六边格")
	}
	for _, s := range m.Stamps {
		if s == nil {
			continue
		}
		if _, ok := stampKinds[s.Kind]; !ok {
			return bad("地图印章种类不支持")
		}
		if s.Scale <= 0 {
			s.Scale = 1
		}
		if s.NodeID != "" {
			if _, ok := nodeIDs[s.NodeID]; !ok {
				s.NodeID = ""
			}
		}
	}
	return nil
}

func Validate(n *novel.Novel) error {
	title := strings.TrimSpace(n.Title)
	if title == "" || utf8.RuneCountInString(title) > 40 {
		return bad("标题需要 1～40 字")
	}
	n.Title = title
	if utf8.RuneCountInString(n.Summary) > 120 {
		return bad("简介最多 120 字")
	}
	if utf8.RuneCountInString(n.World) > 4000 {
		return bad("世界观最多 4000 字")
	}
	if _, ok := tones[n.Tone]; !ok {
		return bad("基调必须是轻松、悬疑、恋爱、奇幻或其他")
	}
	names := map[string]struct{}{}
	for _, c := range n.Characters {
		c.Name = strings.TrimSpace(c.Name)
		if c.Name == "" || utf8.RuneCountInString(c.Name) > 20 {
			return bad("角色姓名需要 1～20 字")
		}
		if _, ok := names[c.Name]; ok {
			return bad("角色姓名不能重复：" + c.Name)
		}
		names[c.Name] = struct{}{}
		if utf8.RuneCountInString(c.Bio) > 200 {
			return bad("角色简介最多 200 字")
		}
	}
	chapters := map[string]struct{}{}
	for _, c := range n.Chapters {
		c.Title = strings.TrimSpace(c.Title)
		if c.Title == "" || utf8.RuneCountInString(c.Title) > 40 {
			return bad("章节标题需要 1～40 字")
		}
		chapters[c.ID] = struct{}{}
	}
	stats := map[string]*novel.Stat{}
	statNames := map[string]struct{}{}
	for _, st := range n.Stats {
		st.Name = strings.TrimSpace(st.Name)
		if st.Name == "" || utf8.RuneCountInString(st.Name) > 20 {
			return bad("数值名称需要 1～20 字")
		}
		if _, ok := statNames[st.Name]; ok {
			return bad("数值名称不能重复：" + st.Name)
		}
		statNames[st.Name] = struct{}{}
		if st.Initial < -9999 || st.Initial > 9999 {
			return bad("数值初始值需在 -9999～9999")
		}
		stats[st.ID] = st
	}
	ids := map[string]*novel.Node{}
	starts := 0
	for _, node := range n.Nodes {
		node.Title = strings.TrimSpace(node.Title)
		if node.Title == "" || utf8.RuneCountInString(node.Title) > 40 {
			return bad("节点标题需要 1～40 字")
		}
		if utf8.RuneCountInString(node.Body) > 8000 {
			return bad("节点正文最多 8000 字")
		}
		if utf8.RuneCountInString(node.Note) > 500 {
			return bad("节点注释最多 500 字")
		}
		for _, u := range []string{node.ImageURL, node.FarURL, node.ForeURL, node.PortraitL, node.PortraitC, node.PortraitR, node.BGM, node.SFX} {
			if utf8.RuneCountInString(u) > 500 {
				return bad("素材地址最多 500 字")
			}
		}
		switch node.Weather {
		case "", "none", "wind", "rain", "snow":
		default:
			return bad("天气只能是无、风、雨、雪")
		}
		if node.PauseMs < 0 || node.PauseMs > 3000 {
			return bad("停顿不能超过 3 秒")
		}
		if node.Shake {
			if node.ShakeLevel == 0 {
				node.ShakeLevel = 3
			}
			if node.ShakeLevel < 1 || node.ShakeLevel > 9 {
				return bad("震动强度只能是 1～9")
			}
		} else {
			node.ShakeLevel = 0
		}
		if utf8.RuneCountInString(node.FlashColor) > 32 {
			return bad("闪烁颜色最多 32 字")
		}
		if node.UnlockCG && strings.TrimSpace(node.ImageURL) == "" {
			return bad("解锁 CG 需要先填写背景图")
		}
		if node.UnlockBGM && (strings.TrimSpace(node.BGM) == "" || node.StopBGM) {
			return bad("解锁曲目需要填写背景音乐")
		}
		if node.ChapterID != "" {
			if _, ok := chapters[node.ChapterID]; !ok {
				return bad("节点「" + node.Title + "」的章节不存在")
			}
		}
		if node.IsStart {
			starts++
		}
		if node.IsEnding {
			node.EndingName = strings.TrimSpace(node.EndingName)
			if node.EndingName == "" || utf8.RuneCountInString(node.EndingName) > 20 {
				return bad("结局名需要 1～20 字")
			}
		} else {
			node.EndingName = ""
		}
		if len(node.Choices) > 6 {
			return bad("节点「" + node.Title + "」最多 6 个选项")
		}
		if _, ok := ids[node.ID]; ok {
			return bad("节点 id 重复")
		}
		ids[node.ID] = node
	}
	if starts > 1 {
		return bad("一部作品只能有一个起点")
	}
	charIDs := map[string]struct{}{}
	for _, c := range n.Characters {
		charIDs[c.ID] = struct{}{}
	}
	for _, node := range n.Nodes {
		if node.SpeakerID != "" {
			if _, ok := charIDs[node.SpeakerID]; !ok {
				node.SpeakerID = ""
			}
		}
		if err := checkEffects(node.Title, node.Effects, stats); err != nil {
			return err
		}
		modes := 0
		if node.IsEnding {
			modes++
		}
		if node.ReturnTitle {
			modes++
		}
		if node.JumpID != "" {
			modes++
		}
		if node.Branch != nil {
			modes++
		}
		if node.CallID != "" {
			modes++
		}
		if modes > 1 {
			return bad("节点「" + node.Title + "」不能同时是结局、跳转、条件分歧、返回标题或呼叫子剧情")
		}
		if node.JumpID != "" {
			if _, ok := ids[node.JumpID]; !ok {
				return bad("节点「" + node.Title + "」的跳转目标不存在")
			}
		}
		if node.CallID != "" {
			if len(node.Choices) > 0 {
				return bad("呼叫子剧情的节点不能再挂选项")
			}
			if _, ok := ids[node.CallID]; !ok {
				return bad("节点「" + node.Title + "」的子剧情入口不存在")
			}
			if node.CallID == node.ID {
				return bad("节点「" + node.Title + "」不能呼叫自己")
			}
		}
		if node.Branch != nil {
			if len(node.Choices) > 0 {
				return bad("条件分歧节点不能再挂选项")
			}
			if _, ok := ids[node.Branch.ThenID]; !ok || node.Branch.ThenID == "" {
				return bad("条件分歧的「满足」去向不存在")
			}
			if _, ok := ids[node.Branch.ElseID]; !ok || node.Branch.ElseID == "" {
				return bad("条件分歧的「除此之外」去向不存在")
			}
			if err := checkCond(node.Branch.Condition, stats); err != nil {
				return err
			}
		}
		for _, ch := range node.Choices {
			ch.Text = strings.TrimSpace(ch.Text)
			ch.ImageURL = strings.TrimSpace(ch.ImageURL)
			if ch.Text == "" && ch.ImageURL == "" {
				return bad("选项要有文字或图片")
			}
			if utf8.RuneCountInString(ch.Text) > 80 {
				return bad("选项文案最多 80 字")
			}
			if utf8.RuneCountInString(ch.ImageURL) > 500 {
				return bad("选项图片地址最多 500 字")
			}
			if _, ok := ids[ch.TargetID]; !ok {
				return bad("节点「" + node.Title + "」的选项「" + ch.Text + "」还指向已删除或不存在的节点，请先改掉这条选项")
			}
			if err := checkEffects(node.Title, ch.Effects, stats); err != nil {
				return err
			}
			if ch.Condition != nil {
				if err := checkCond(*ch.Condition, stats); err != nil {
					return err
				}
			}
		}
	}
	if err := validateStoryMap(n.StoryMap, ids); err != nil {
		return err
	}
	return nil
}

func checkEffects(title string, effects []*novel.Effect, stats map[string]*novel.Stat) error {
	if len(effects) > 3 {
		return bad("「" + title + "」最多改 3 个数值")
	}
	for _, ef := range effects {
		if ef == nil {
			continue
		}
		if _, ok := stats[ef.StatID]; !ok {
			return bad("数值变化指向的数值不存在")
		}
		switch ef.Op {
		case "add", "sub":
			if ef.Value < 1 || ef.Value > 9999 {
				return bad("加减的变化量需在 1～9999")
			}
		case "set":
			if ef.Value < -9999 || ef.Value > 9999 {
				return bad("设为的值需在 -9999～9999")
			}
		default:
			return bad("数值变化只能是加、减或设为")
		}
	}
	return nil
}

func checkCond(cond novel.Condition, stats map[string]*novel.Stat) error {
	if _, ok := stats[cond.StatID]; !ok {
		return bad("条件指向的数值不存在")
	}
	switch cond.Op {
	case "gte", "lte", "eq":
		return nil
	default:
		return bad("条件只能是 ≥、≤ 或 =")
	}
}

func Analyze(n *novel.Novel) []*Issue {
	var issues []*Issue
	if len(n.Nodes) == 0 {
		return issues
	}
	var start *novel.Node
	for _, node := range n.Nodes {
		if node.IsStart {
			start = node
			break
		}
	}
	if start == nil {
		issues = append(issues, &Issue{Kind: "no_start", Message: "还没有起点。可以先玩，页面会说明原因并回到编写"})
	}
	for _, node := range n.Nodes {
		if !node.IsEnding && !node.ReturnTitle && node.JumpID == "" && node.Branch == nil && node.CallID == "" && len(node.Choices) == 0 {
			issues = append(issues, &Issue{Kind: "dead_end", NodeID: node.ID, Message: "「" + node.Title + "」没有出口，也不是结局"})
		}
	}
	if start != nil {
		seen := map[string]bool{start.ID: true}
		queue := []string{start.ID}
		index := map[string]*novel.Node{}
		for _, node := range n.Nodes {
			index[node.ID] = node
		}
		for len(queue) > 0 {
			id := queue[0]
			queue = queue[1:]
			node := index[id]
			if node == nil {
				continue
			}
			for _, id := range outgoing(node) {
				if seen[id] {
					continue
				}
				seen[id] = true
				queue = append(queue, id)
			}
		}
		for _, node := range n.Nodes {
			if !seen[node.ID] {
				issues = append(issues, &Issue{Kind: "unreachable", NodeID: node.ID, Message: "从起点走不到「" + node.Title + "」"})
			}
		}
	}
	return issues
}

func outgoing(node *novel.Node) []string {
	var ids []string
	for _, ch := range node.Choices {
		if ch != nil && ch.TargetID != "" {
			ids = append(ids, ch.TargetID)
		}
	}
	if node.JumpID != "" {
		ids = append(ids, node.JumpID)
	}
	if node.CallID != "" {
		ids = append(ids, node.CallID)
	}
	if node.Branch != nil {
		if node.Branch.ThenID != "" {
			ids = append(ids, node.Branch.ThenID)
		}
		if node.Branch.ElseID != "" {
			ids = append(ids, node.Branch.ElseID)
		}
	}
	return ids
}
