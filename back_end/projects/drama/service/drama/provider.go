package drama

import (
	"fmt"
	"strings"
	"time"
)

// MockLLM generates outline + episode scripts from title/genre.
func MockGenerateScript(p *Project) (outline string, eps []Episode) {
	outline = fmt.Sprintf("【%s】题材：%s。开局钩子：主角卷入意外契约，每集结尾反转。", p.Title, p.Genre)
	n := p.EpisodeCount
	if n <= 0 {
		n = 3
	}
	if n > 40 {
		n = 40
	}
	eps = make([]Episode, 0, n)
	for i := 1; i <= n; i++ {
		eps = append(eps, Episode{
			EpNo:  i,
			Title: fmt.Sprintf("第%d集", i),
			ScriptText: fmt.Sprintf(
				"第%d集剧本（Mock）\n场景：都市夜景\n角色：主角、对手\n冲突：真相逼近，倒计时加剧。\n结尾钩子：门外传来敲门声。",
				i,
			),
			Status: StatusPending,
			Shots:  nil,
		})
	}
	return outline, eps
}

// MockSplitShots builds a short shot list from episode script.
func MockSplitShots(ep *Episode, defaultProvider string) []Shot {
	lines := strings.Split(ep.ScriptText, "\n")
	var prompts []string
	for _, ln := range lines {
		ln = strings.TrimSpace(ln)
		if ln == "" {
			continue
		}
		prompts = append(prompts, ln)
		if len(prompts) >= 3 {
			break
		}
	}
	if len(prompts) == 0 {
		prompts = []string{fmt.Sprintf("%s 开场镜头", ep.Title)}
	}
	out := make([]Shot, 0, len(prompts))
	for i, pr := range prompts {
		out = append(out, Shot{
			ShotNo:      i + 1,
			DurationSec: 5,
			Prompt:      pr,
			Provider:    defaultProvider,
			Status:      StatusPending,
		})
	}
	return out
}

// MockRenderShot simulates video generation latency + result URL.
func MockRenderShot(shot *Shot) (resultURL string, cost float64, err error) {
	time.Sleep(800 * time.Millisecond)
	if strings.TrimSpace(shot.Prompt) == "" {
		return "", 0, fmt.Errorf("prompt 为空")
	}
	// Placeholder: public sample or local static path marker.
	resultURL = fmt.Sprintf("mock://drama/shot/%d.mp4", shot.ID)
	return resultURL, 0.5, nil
}

func MockComposePack(p *Project) string {
	return fmt.Sprintf("mock://drama/project/%d/export_pack.json", p.ID)
}

func MockTTSDone(_ *Project) bool {
	return true
}
