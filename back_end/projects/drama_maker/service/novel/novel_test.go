package novel

import (
	"os"
	"path/filepath"
	"testing"

	repo "github.com/glstr/futty_golang/back_end/projects/drama_maker/repo/novel"
	"github.com/glstr/futty_golang/back_end/infra/utils"
)

func TestTwoEndingsAndIssues(t *testing.T) {
	s := New(t.TempDir())
	created, err := s.Create("雨夜车站")
	if err != nil {
		t.Fatal(err)
	}
	n := created.Novel
	n.Summary = "末班车"
	n.World = "雨一直下"
	n.Tone = "悬疑"
	n.Characters = []*repo.Character{{Name: "林夏", Role: "主角"}}
	n.Chapters = []*repo.Chapter{{Title: "第一章", Order: 1}}
	n.Stats = []*repo.Stat{{Name: "好感", Initial: 0}}
	n.Nodes = []*repo.Node{
		{Title: "站台", Body: "车灯靠近", IsStart: true, ChapterID: ""},
		{Title: "赶上", IsEnding: true, EndingName: "赶上末班车"},
		{Title: "留下", IsEnding: true, EndingName: "留在雨里"},
		{Title: "没人指向", Body: "空"},
	}
	saved, err := s.Save(n)
	if err != nil {
		t.Fatal(err)
	}
	if saved.Chapters[0].ID == "" {
		t.Fatal("chapter id")
	}
	saved.Nodes[0].ChapterID = saved.Chapters[0].ID
	saved.Nodes[0].Choices = []*repo.Choice{
		{Text: "上车", TargetID: saved.Nodes[1].ID, Effects: []*repo.Effect{{StatID: saved.Stats[0].ID, Op: "add", Value: 5}}},
		{Text: "不走", TargetID: saved.Nodes[2].ID},
	}
	saved, err = s.Save(saved.Novel)
	if err != nil {
		t.Fatal(err)
	}
	var dead, far bool
	for _, iss := range saved.Issues {
		if iss.Kind == "dead_end" {
			dead = true
		}
		if iss.Kind == "unreachable" {
			far = true
		}
	}
	if !dead || !far {
		t.Fatalf("issues=%v", saved.Issues)
	}
	again, err := s.Detail(saved.ID)
	if err != nil || again.Title != "雨夜车站" || again.World != "雨一直下" {
		t.Fatalf("reload %+v %v", again, err)
	}
}

func TestRejectDeleteReferencedViaSave(t *testing.T) {
	s := New(t.TempDir())
	created, err := s.Create("引用")
	if err != nil {
		t.Fatal(err)
	}
	n := created.Novel
	n.Nodes = []*repo.Node{
		{Title: "起点", IsStart: true},
		{Title: "结局", IsEnding: true, EndingName: "完"},
	}
	saved, err := s.Save(n)
	if err != nil {
		t.Fatal(err)
	}
	saved.Nodes[0].Choices = []*repo.Choice{{Text: "去结局", TargetID: saved.Nodes[1].ID}}
	saved, err = s.Save(saved.Novel)
	if err != nil {
		t.Fatal(err)
	}
	// 删掉仍被选项指向的节点，保存必须失败。
	saved.Nodes = saved.Nodes[:1]
	if _, err := s.Save(saved.Novel); err == nil {
		t.Fatal("expected reject when choice target missing")
	}
}

func TestRejectMissingTargetAndDuplicateName(t *testing.T) {
	s := New(t.TempDir())
	created, err := s.Create("测试")
	if err != nil {
		t.Fatal(err)
	}
	n := created.Novel
	n.Characters = []*repo.Character{{Name: "甲"}, {Name: "甲"}}
	if _, err := s.Save(n); err == nil {
		t.Fatal("expected duplicate name")
	}
	n.Characters = nil
	n.Nodes = []*repo.Node{{Title: "起点", IsStart: true, Choices: []*repo.Choice{{Text: "走", TargetID: "missing"}}}}
	if _, err := s.Save(n); err == nil {
		t.Fatal("expected missing target")
	}
}

func TestJumpBranchImageAndPlayKept(t *testing.T) {
	s := New(t.TempDir())
	created, err := s.Create("分歧")
	if err != nil {
		t.Fatal(err)
	}
	n := created.Novel
	n.Characters = []*repo.Character{{Name: "甲"}}
	n.Stats = []*repo.Stat{{Name: "勇气", Initial: 1, NewGame: true}}
	n.Nodes = []*repo.Node{
		{Title: "起点", IsStart: true},
		{Title: "满足", IsEnding: true, EndingName: "走过去"},
		{Title: "否则", IsEnding: true, EndingName: "留下"},
	}
	saved, err := s.Save(n)
	if err != nil {
		t.Fatal(err)
	}
	statID := saved.Stats[0].ID
	saved.Nodes[0].SpeakerID = "gone"
	saved.Nodes[0].JumpID = ""
	saved.Nodes[0].Branch = &repo.Branch{
		Condition: repo.Condition{StatID: statID, Op: "gte", Value: 1},
		ThenID:    saved.Nodes[1].ID,
		ElseID:    saved.Nodes[2].ID,
	}
	saved.Nodes[1].Choices = []*repo.Choice{{ImageURL: "https://example.com/a.png", TargetID: saved.Nodes[2].ID}}
	saved.Nodes[1].IsEnding = false
	saved.Nodes[1].EndingName = ""
	saved, err = s.Save(saved.Novel)
	if err != nil {
		t.Fatal(err)
	}
	if saved.Nodes[0].SpeakerID != "" {
		t.Fatal("speaker should clear")
	}
	for _, iss := range saved.Issues {
		if iss.Kind == "dead_end" && iss.NodeID == saved.Nodes[0].ID {
			t.Fatal("branch is not a dead end")
		}
	}
	play, err := s.UpdatePlay(saved.ID, &repo.PlayState{
		Slots: []*repo.SaveSlot{{Index: 0, NodeID: saved.Nodes[1].ID, Title: "满足", Stats: map[string]int{statID: 3}}},
	})
	if err != nil || len(play.Slots) != 1 {
		t.Fatal(err)
	}
	saved.Title = "分歧改"
	saved, err = s.Save(saved.Novel)
	if err != nil {
		t.Fatal(err)
	}
	if saved.Play == nil || len(saved.Play.Slots) != 1 || saved.Play.Slots[0].Title != "满足" {
		t.Fatalf("play wiped %+v", saved.Play)
	}
	jump := saved.Novel
	jump.Nodes[0].Branch = nil
	jump.Nodes[0].JumpID = jump.Nodes[2].ID
	jump.Nodes[1].IsEnding = true
	jump.Nodes[1].EndingName = "走过去"
	jump.Nodes[1].Choices = nil
	saved, err = s.Save(jump)
	if err != nil {
		t.Fatal(err)
	}
	for _, iss := range saved.Issues {
		if iss.Kind == "dead_end" {
			t.Fatalf("jump counted as dead end: %s", iss.Message)
		}
	}
}

func TestCallSubplotAndSetEffect(t *testing.T) {
	s := New(t.TempDir())
	created, err := s.Create("子剧情")
	if err != nil {
		t.Fatal(err)
	}
	n := created.Novel
	n.Stats = []*repo.Stat{{Name: "好感", Initial: 0}}
	n.Nodes = []*repo.Node{
		{Title: "主线", IsStart: true},
		{Title: "支线", Body: "去跳舞"},
		{Title: "支线结局", IsEnding: true, EndingName: "跳完了", EndCall: true},
	}
	saved, err := s.Save(n)
	if err != nil {
		t.Fatal(err)
	}
	statID := saved.Stats[0].ID
	saved.Nodes[0].CallID = saved.Nodes[1].ID
	saved.Nodes[0].Effects = []*repo.Effect{{StatID: statID, Op: "set", Value: 0}}
	saved.Nodes[1].Choices = []*repo.Choice{{
		Text: "结束", TargetID: saved.Nodes[2].ID,
		Effects: []*repo.Effect{{StatID: statID, Op: "set", Value: 10}},
	}}
	saved, err = s.Save(saved.Novel)
	if err != nil {
		t.Fatal(err)
	}
	for _, iss := range saved.Issues {
		if iss.Kind == "dead_end" && iss.NodeID == saved.Nodes[0].ID {
			t.Fatal("call is not a dead end")
		}
		if iss.Kind == "unreachable" && iss.NodeID == saved.Nodes[1].ID {
			t.Fatal("call target should be reachable")
		}
	}
	bad := saved.Novel
	bad.Nodes[0].Effects = []*repo.Effect{{StatID: statID, Op: "set", Value: 20000}}
	if _, err := s.Save(bad); err == nil {
		t.Fatal("expected set value out of range")
	}
}

func TestQinglanDemoLoadsFromSeedFile(t *testing.T) {
	src := filepath.Join(utils.ResolveDataDir(), "interactive-novel", qinglanSeedFile)
	b, err := os.ReadFile(src)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, qinglanSeedFile), b, 0o644); err != nil {
		t.Fatal(err)
	}
	s := New(dir)
	list := s.List()
	if len(list.List) == 0 || !list.List[0].IsDemo || list.List[0].ID != DemoQinglanID {
		t.Fatalf("list should lead with demo: %+v", list.List)
	}
	got := s.store.Get(DemoQinglanID)
	if got == nil || got.Title != "青岚问剑录" {
		t.Fatalf("missing demo: %+v", got)
	}
	if runes := qinglanMainRunes(got); runes < qinglanMinRunes {
		t.Fatalf("主线约 %d 字，按每分钟 700 字不足 30 分钟（需要至少 %d）", runes, qinglanMinRunes)
	}
	var ends int
	for _, node := range got.Nodes {
		if node.IsEnding {
			ends++
		}
	}
	if ends != 3 {
		t.Fatalf("endings=%d", ends)
	}
	if err := s.Delete(DemoQinglanID, true); err == nil {
		t.Fatal("demo should not be deletable")
	}
	if err := s.EnsureDemo(); err != nil {
		t.Fatal(err)
	}
	if err := s.ResetDemo(); err != nil {
		t.Fatal(err)
	}
}

func walkSaga(n *repo.Novel, bits int) (runes int, endID string) {
	index := map[string]*repo.Node{}
	var cur *repo.Node
	for _, node := range n.Nodes {
		index[node.ID] = node
		if node.IsStart {
			cur = node
		}
	}
	stats := map[string]int{}
	for _, st := range n.Stats {
		stats[st.ID] = st.Initial
	}
	seen := map[string]bool{}
	for cur != nil && !seen[cur.ID] {
		seen[cur.ID] = true
		runes += len([]rune(cur.Body)) + len([]rune(cur.Title))
		if cur.IsEnding {
			return runes, cur.ID
		}
		if cur.JumpID != "" {
			cur = index[cur.JumpID]
			continue
		}
		if cur.Branch != nil {
			val := stats[cur.Branch.Condition.StatID]
			ok := false
			switch cur.Branch.Condition.Op {
			case "gte":
				ok = val >= cur.Branch.Condition.Value
			case "lte":
				ok = val <= cur.Branch.Condition.Value
			default:
				ok = val == cur.Branch.Condition.Value
			}
			if ok {
				cur = index[cur.Branch.ThenID]
			} else {
				cur = index[cur.Branch.ElseID]
			}
			continue
		}
		if len(cur.Choices) == 0 {
			break
		}
		pick := 0
		if len(cur.Choices) == 2 {
			for bit := 0; bit < 8; bit++ {
				for _, ef := range cur.Choices[1].Effects {
					if ef.Value == 1<<bit && bits&(1<<bit) != 0 {
						pick = 1
					}
				}
			}
		}
		ch := cur.Choices[pick]
		runes += len([]rune(ch.Text))
		for _, ef := range ch.Effects {
			if ef.Op == "sub" {
				stats[ef.StatID] -= ef.Value
			} else if ef.Op == "set" {
				stats[ef.StatID] = ef.Value
			} else {
				stats[ef.StatID] += ef.Value
			}
		}
		cur = index[ch.TargetID]
	}
	return runes, ""
}

func TestWuxiaSanShiScale(t *testing.T) {
	dir := filepath.Join(utils.ResolveDataDir(), "interactive-novel")
	s := New(dir)
	if err := s.EnsureDemo(); err != nil {
		t.Fatal(err)
	}
	got := s.store.Get("wuxia-san-shi")
	if got == nil {
		t.Fatal("missing wuxia-san-shi")
	}
	if err := Validate(got); err != nil {
		t.Fatal(err)
	}
	var mains, sides, ends int
	for _, c := range got.Characters {
		if c.Role == "主角" {
			mains++
		}
		if c.Role == "配角" {
			sides++
		}
	}
	for _, node := range got.Nodes {
		if node.IsEnding {
			ends++
		}
	}
	if mains <= 7 || sides <= 200 || ends < 100 {
		t.Fatalf("mains=%d sides=%d endings=%d", mains, sides, ends)
	}
	runes, endID := walkSaga(got, 0)
	if runes < 700*180 {
		t.Fatalf("主线约 %d 字，按每分钟 700 字不足 3 小时", runes)
	}
	if endID == "" {
		t.Fatal("main path has no ending")
	}
	for bit := 0; bit < 8; bit++ {
		_, other := walkSaga(got, 1<<bit)
		if other == endID {
			t.Fatalf("bit %d did not change ending", bit)
		}
	}
}

func TestCityAndWarSeeds(t *testing.T) {
	dir := filepath.Join(utils.ResolveDataDir(), "interactive-novel")
	s := New(dir)
	if err := s.EnsureDemo(); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"story-city-love", "story-war-south"} {
		got := s.store.Get(id)
		if got == nil {
			t.Fatalf("missing %s", id)
		}
		if err := Validate(got); err != nil {
			t.Fatal(err)
		}
		var start, ends int
		for _, node := range got.Nodes {
			if node.IsStart {
				start++
			}
			if node.IsEnding {
				ends++
			}
		}
		if start != 1 || ends < 3 {
			t.Fatalf("%s start=%d endings=%d", id, start, ends)
		}
	}
}

func TestStoryMapSaveAndClearBadNode(t *testing.T) {
	s := New(t.TempDir())
	created, err := s.Create("地图")
	if err != nil {
		t.Fatal(err)
	}
	n := created.Novel
	n.Nodes = []*repo.Node{
		{Title: "起点", IsStart: true, IsEnding: true, EndingName: "完"},
	}
	saved, err := s.Save(n)
	if err != nil {
		t.Fatal(err)
	}
	nodeID := saved.Nodes[0].ID
	saved.StoryMap = &repo.StoryMap{
		Width:  1200,
		Height: 800,
		Grid:   "square",
		Stamps: []*repo.StoryStamp{
			{ID: "s1", Kind: "tree", X: 100, Y: 120, Scale: 1, NodeID: nodeID},
			{ID: "s2", Kind: "city", X: 200, Y: 220, Scale: 1, NodeID: "gone"},
		},
	}
	saved, err = s.Save(saved.Novel)
	if err != nil {
		t.Fatal(err)
	}
	if saved.StoryMap == nil || saved.StoryMap.Width != 1200 {
		t.Fatalf("width=%v", saved.StoryMap)
	}
	if saved.StoryMap.Stamps[0].NodeID != nodeID {
		t.Fatal("good node_id cleared")
	}
	if saved.StoryMap.Stamps[1].NodeID != "" {
		t.Fatal("bad node_id should clear")
	}
	bad := saved.Novel
	bad.StoryMap.Width = 50
	again, err := s.Save(bad)
	if err != nil {
		t.Fatal(err)
	}
	if again.StoryMap.Width < 600 {
		t.Fatalf("expected clamp, got %d", again.StoryMap.Width)
	}
}
