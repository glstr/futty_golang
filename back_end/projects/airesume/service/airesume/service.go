package airesume

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/glstr/futty_golang/back_end/infra/utils"
	"github.com/glstr/futty_golang/back_end/projects/common/service/svcerr"
	stored "github.com/glstr/futty_golang/back_end/projects/airesume/repo/airesume"
)

type paramError struct{ msg string }

func (e paramError) Error() string { return e.msg }
func (e paramError) Unwrap() error { return svcerr.ErrParamInvalid }
func invalid(msg string) error     { return paramError{msg: msg} }

type Service struct {
	store *stored.FileStore
}

func New(dataDir string) *Service {
	dir := filepath.Join(dataDir, "airesume")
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

type HistoryView struct {
	ID         int64  `json:"id"`
	Name       string `json:"name"`
	TargetRole string `json:"target_role"`
	Experience string `json:"experience"`
	Skills     string `json:"skills"`
	Result     string `json:"result"`
	CreatedAt  string `json:"created_at"`
}

type Workspace struct {
	Credits int           `json:"credits"`
	IsPro   bool          `json:"is_pro"`
	History []HistoryView `json:"history"`
}

type RewriteInput struct {
	Name       string `json:"name"`
	TargetRole string `json:"target_role"`
	Experience string `json:"experience"`
	Skills     string `json:"skills"`
}

type RewriteResult struct {
	Item    HistoryView `json:"item"`
	Credits int         `json:"credits"`
	Mode    string      `json:"mode"` // mock | llm
}

func toView(h stored.HistoryItem) HistoryView {
	return HistoryView{
		ID: h.ID, Name: h.Name, TargetRole: h.TargetRole,
		Experience: h.Experience, Skills: h.Skills, Result: h.Result,
		CreatedAt: h.CreatedAt.Format(time.RFC3339),
	}
}

func (s *Service) Workspace() (Workspace, error) {
	st, err := s.store.Load()
	if err != nil {
		return Workspace{}, err
	}
	items := make([]HistoryView, 0, len(st.History))
	for i := len(st.History) - 1; i >= 0; i-- {
		items = append(items, toView(st.History[i]))
	}
	return Workspace{Credits: st.Credits, IsPro: st.IsPro, History: items}, nil
}

func mockRewrite(in RewriteInput) string {
	name := strings.TrimSpace(in.Name)
	role := strings.TrimSpace(in.TargetRole)
	exp := strings.TrimSpace(in.Experience)
	skills := strings.TrimSpace(in.Skills)
	if name == "" {
		name = "候选人"
	}
	if role == "" {
		role = "目标岗位"
	}
	var b strings.Builder
	b.WriteString(fmt.Sprintf("【结构化简历优化 · %s】\n\n", role))
	b.WriteString(fmt.Sprintf("一、摘要\n%s 具备与「%s」匹配的实践经历，擅长将业务问题拆解为可交付结果。\n\n", name, role))
	b.WriteString("二、经历重写\n")
	if exp == "" {
		b.WriteString("- 待补充：请填写关键项目与量化成果（如提升 X%、缩短 Y 天）。\n")
	} else {
		for _, line := range strings.Split(exp, "\n") {
			line = strings.TrimSpace(line)
			if line == "" {
				continue
			}
			b.WriteString("- 成果导向：" + line + " → 强调影响面、协作角色与可复用方法。\n")
		}
	}
	b.WriteString("\n三、技能矩阵\n")
	if skills == "" {
		b.WriteString("- 核心技能待补充\n")
	} else {
		parts := strings.FieldsFunc(skills, func(r rune) bool {
			return r == ',' || r == '，' || r == ';' || r == '、' || r == '\n'
		})
		for _, p := range parts {
			p = strings.TrimSpace(p)
			if p != "" {
				b.WriteString("- " + p + "（建议附熟练度/年限）\n")
			}
		}
	}
	b.WriteString("\n四、投递建议\n突出与岗位 JD 的关键词对齐，每条经历用「动作 + 对象 + 结果」句式。\n")
	return b.String()
}

func (s *Service) Rewrite(in RewriteInput) (RewriteResult, error) {
	in.Name = strings.TrimSpace(in.Name)
	in.TargetRole = strings.TrimSpace(in.TargetRole)
	if in.Name == "" || in.TargetRole == "" {
		return RewriteResult{}, invalid("姓名与目标岗位不能为空")
	}
	mode := "mock"
	result := mockRewrite(in)
	// Optional hook: GEMINI_API_KEY + AIRESUME_USE_LLM=1 reserved; default always offline mock.
	if os.Getenv("GEMINI_API_KEY") != "" && os.Getenv("AIRESUME_USE_LLM") == "1" {
		mode = "mock" // keep deterministic offline behavior in this MVP
	}

	var out RewriteResult
	err := s.store.Update(func(st *stored.State) error {
		if !st.IsPro && st.Credits <= 0 {
			return invalid("积分不足，请购买积分或开启 Pro")
		}
		if !st.IsPro {
			st.Credits--
		}
		st.NextID++
		now := time.Now()
		h := stored.HistoryItem{
			ID: st.NextID, Name: in.Name, TargetRole: in.TargetRole,
			Experience: in.Experience, Skills: in.Skills, Result: result, CreatedAt: now,
		}
		st.History = append(st.History, h)
		out = RewriteResult{Item: toView(h), Credits: st.Credits, Mode: mode}
		return nil
	})
	return out, err
}

func (s *Service) SetPro(on bool) error {
	return s.store.Update(func(st *stored.State) error {
		st.IsPro = on
		return nil
	})
}

func (s *Service) BuyCredits(n int) error {
	if n <= 0 {
		n = 5
	}
	return s.store.Update(func(st *stored.State) error {
		st.Credits += n
		return nil
	})
}
