package novel

import (
	"strings"
	"time"

	repo "github.com/glstr/futty_golang/back_end/projects/drama_maker/repo/novel"
)

const (
	DemoQinglanID   = "demo-qinglan"
	qinglanSeedFile = "qinglan.json"
	// 主线正文按每分钟约 700 字估算，需超过 30 分钟（含一次结局）。
	qinglanMinRunes = 700 * 30
)

// EnsureDemo 把同目录下尚未入库的故事 JSON 导入作品库。已有作品不覆盖，游玩进度保留。
func (s *Service) EnsureDemo() error {
	names, err := s.store.ListSeeds()
	if err != nil {
		return err
	}
	var first error
	for _, name := range names {
		n, err := s.store.LoadSeed(name)
		if err != nil {
			if first == nil {
				first = err
			}
			continue
		}
		if n == nil || strings.TrimSpace(n.ID) == "" {
			continue
		}
		if s.store.Get(n.ID) != nil {
			continue
		}
		normalize(n)
		if err := Validate(n); err != nil {
			if first == nil {
				first = err
			}
			continue
		}
		n.UpdatedAt = time.Now().UnixMilli()
		if err := s.store.Upsert(n); err != nil && first == nil {
			first = err
		}
	}
	return first
}

// ResetDemo 用种子文件覆盖默认小说（游玩进度一并重置）。
func (s *Service) ResetDemo() error {
	return s.loadQinglanSeed(true)
}

func (s *Service) loadQinglanSeed(overwrite bool) error {
	n, err := s.store.LoadSeed(qinglanSeedFile)
	if err != nil {
		return err
	}
	n.ID = DemoQinglanID
	normalize(n)
	if err := Validate(n); err != nil {
		return err
	}
	if !overwrite {
		if old := s.store.Get(DemoQinglanID); old != nil {
			n.Play = old.Play
		}
	} else {
		n.Play = nil
	}
	n.UpdatedAt = time.Now().UnixMilli()
	return s.store.Upsert(n)
}

func (s *Service) IsDemo(id string) bool {
	return strings.TrimSpace(id) == DemoQinglanID
}

func qinglanMainRunes(n *repo.Novel) int {
	index := map[string]*repo.Node{}
	var start *repo.Node
	for _, node := range n.Nodes {
		index[node.ID] = node
		if node.IsStart {
			start = node
		}
	}
	seen := map[string]bool{}
	total := 0
	cur := start
	for cur != nil && !seen[cur.ID] {
		seen[cur.ID] = true
		total += len([]rune(cur.Body)) + len([]rune(cur.Title))
		if cur.IsEnding || len(cur.Choices) == 0 {
			break
		}
		total += len([]rune(cur.Choices[0].Text))
		cur = index[cur.Choices[0].TargetID]
	}
	return total
}
