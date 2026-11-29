package skill

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"github.com/glstr/futty_golang/back_end/projects/common/service/svcerr"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/glstr/futty_golang/back_end/infra/utils"
)

type SkillParamError struct{ Msg string }

func (e *SkillParamError) Error() string { return e.Msg }
func (e *SkillParamError) Unwrap() error { return svcerr.ErrParamInvalid }

func SkillParam(msg string) error { return &SkillParamError{Msg: msg} }

type SkillView struct {
	Name         string  `json:"name"`
	Title        string  `json:"title"`
	Description  string  `json:"description"`
	HasSkillMD   bool    `json:"has_skill_md"`
	SymlinkOK    bool    `json:"symlink_ok"`
	Grade        string  `json:"grade"`
	L0Pass       int     `json:"l0_pass"`
	L0Total      int     `json:"l0_total"`
	L1Pass       int     `json:"l1_pass"`
	L1Total      int     `json:"l1_total"`
	ScoredAt     int64   `json:"scored_at"`
	MtimeMs      int64   `json:"mtime_ms"`
	EvalReady    bool    `json:"eval_ready"`
	EvalRate     float64 `json:"eval_rate"`
	PublishReady bool    `json:"publish_ready"`
}

type SkillDetailView struct {
	*SkillView
	Content string        `json:"content"`
	Checks  []*SkillCheck `json:"checks,omitempty"`
	Hints   []*SkillHint  `json:"hints,omitempty"`
}

type SkillListResp struct {
	Skills []*SkillView `json:"skills"`
}

type SkillOKResp struct {
	Success bool       `json:"success"`
	Skill   *SkillView `json:"skill,omitempty"`
}

type SkillCreateReq struct {
	Name                 string `json:"name"`
	Title                string `json:"title"`
	Description          string `json:"description"`
	ForceWeakDescription bool   `json:"force_weak_description"`
}

type SkillDeleteReq struct {
	Name    string `json:"name"`
	Confirm bool   `json:"confirm"`
}

type SkillValidateReq struct {
	Name string `json:"name"` // skill name or "all"
}

type SkillCheck struct {
	ID      string `json:"id"`
	Level   string `json:"level"`
	Status  string `json:"status"`
	Message string `json:"message"`
}

type SkillHint struct {
	CheckID    string `json:"check_id"`
	Severity   string `json:"severity"`
	Title      string `json:"title"`
	Suggestion string `json:"suggestion"`
	Example    string `json:"example"`
	DocAnchor  string `json:"doc_anchor"`
}

type SkillValidateResult struct {
	Name        string        `json:"name"`
	Grade       string        `json:"grade"`
	L0Pass      int           `json:"l0_pass"`
	L0Total     int           `json:"l0_total"`
	L1Pass      int           `json:"l1_pass"`
	L1Total     int           `json:"l1_total"`
	Checks      []*SkillCheck `json:"checks"`
	Hints       []*SkillHint  `json:"hints"`
	RawExitCode int           `json:"raw_exit_code"`
	ScoredAt    int64         `json:"scored_at"`
}

type SkillValidateResp struct {
	Results []*SkillValidateResult `json:"results"`
}

type skillScoreCache struct {
	Grade    string        `json:"grade"`
	L0Pass   int           `json:"l0_pass"`
	L0Total  int           `json:"l0_total"`
	L1Pass   int           `json:"l1_pass"`
	L1Total  int           `json:"l1_total"`
	ScoredAt int64         `json:"scored_at"`
	Checks   []*SkillCheck `json:"checks"`
	Hints    []*SkillHint  `json:"hints,omitempty"`
}

type scriptJSONRoot struct {
	Skills []scriptJSONSkill `json:"skills"`
}

type scriptJSONSkill struct {
	Name    string `json:"name"`
	L0Pass  int    `json:"l0_pass"`
	L0Total int    `json:"l0_total"`
	L1Pass  int    `json:"l1_pass"`
	L1Total int    `json:"l1_total"`
	L1Warn  int    `json:"l1_warn"`
	Grade   string `json:"grade"`
	Checks  []struct {
		ID      string `json:"id"`
		Level   string `json:"level"`
		Status  string `json:"status"`
		Message string `json:"message"`
	} `json:"checks"`
	ExitCode int `json:"exit_code"`
}

type SkillService struct {
	indexMu sync.Mutex
}

var (
	skillSvc     *SkillService
	skillSvcOnce sync.Once
	skillNameRe  = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]*[a-z0-9])?$`)
	// 与 scripts/validate_skill.sh L0-7 When 规则对齐（勿用过宽的「场景」单字，否则会误判已含 When）
	skillWhenRe = regexp.MustCompile(`(?i)(Invoke when|Use when|Triggers on|when user asks|Invoke.*用于|Invoke.*场景|当.*要求|触发.*场景|当.*场景|何时.*使用|用于.*场景)`)
)

func GetSkillService() *SkillService {
	skillSvcOnce.Do(func() { skillSvc = &SkillService{} })
	return skillSvc
}

func (s *SkillService) projectRoot() (string, error) {
	return utils.FindProjectRoot()
}

func (s *SkillService) skillRoot(root string) string {
	return filepath.Join(root, "doc", ".agent", "skills")
}

func (s *SkillService) indexPath(root string) string {
	return filepath.Join(s.skillRoot(root), "agent-skills-index.md")
}

func (s *SkillService) validateName(name string) error {
	name = strings.TrimSpace(name)
	if name == "" || name == "all" {
		return SkillParam("name 不能为空")
	}
	if len(name) > 64 {
		return SkillParam("name 不能超过 64 字符")
	}
	if strings.Contains(name, "..") || strings.ContainsAny(name, `/\`) {
		return SkillParam("name 含非法路径字符")
	}
	if strings.Contains(name, "--") || !skillNameRe.MatchString(name) {
		return SkillParam("name 须为 kebab-case（小写字母/数字/连字符）")
	}
	return nil
}

func (s *SkillService) safeSkillDir(root, name string) (string, error) {
	if err := s.validateName(name); err != nil {
		return "", err
	}
	base := s.skillRoot(root)
	absBase, err := filepath.Abs(base)
	if err != nil {
		return "", err
	}
	dir := filepath.Join(absBase, name)
	absDir, err := filepath.Abs(dir)
	if err != nil {
		return "", err
	}
	if !strings.HasPrefix(absDir, absBase+string(os.PathSeparator)) && absDir != absBase {
		return "", SkillParam("非法 skill 路径")
	}
	return absDir, nil
}

func parseFrontmatter(content string) (name, desc, title string) {
	lines := strings.Split(content, "\n")
	if len(lines) == 0 || strings.TrimSpace(lines[0]) != "---" {
		return "", "", ""
	}
	var fm []string
	closed := false
	for i := 1; i < len(lines); i++ {
		if strings.TrimSpace(lines[i]) == "---" {
			closed = true
			rest := strings.Join(lines[i+1:], "\n")
			for _, ln := range strings.Split(rest, "\n") {
				t := strings.TrimSpace(ln)
				if strings.HasPrefix(t, "# ") {
					title = strings.TrimSpace(strings.TrimPrefix(t, "# "))
					break
				}
			}
			break
		}
		fm = append(fm, lines[i])
	}
	if !closed {
		return "", "", ""
	}
	for _, ln := range fm {
		ln = strings.TrimSpace(ln)
		if strings.HasPrefix(ln, "name:") {
			name = strings.TrimSpace(strings.TrimPrefix(ln, "name:"))
			name = strings.Trim(name, `"'`)
		}
		if strings.HasPrefix(ln, "description:") {
			desc = strings.TrimSpace(strings.TrimPrefix(ln, "description:"))
			desc = strings.Trim(desc, `"'`)
		}
	}
	return name, desc, title
}

func hasWhen(desc string) bool {
	return skillWhenRe.MatchString(desc)
}

func computeGrade(l0Pass, l0Total, l1Pass, l1Total int) string {
	l0Fail := l0Total - l0Pass
	if l0Total <= 0 {
		return "D"
	}
	l1Den := l1Total
	if l1Den <= 0 {
		l1Den = 8
	}
	// normalize L1 to /8 scale for PRD thresholds
	l1Score8 := float64(l1Pass) * 8.0 / float64(l1Den)
	if l0Fail == 0 && l1Score8 >= 7 {
		return "A+"
	}
	if l0Fail == 0 && l1Score8 >= 6 {
		return "A"
	}
	if l0Fail == 0 && l1Score8 >= 5 {
		return "A-"
	}
	if l0Fail == 0 {
		return "B"
	}
	if l0Fail <= 2 {
		return "C"
	}
	return "D"
}

func (s *SkillService) readScore(dir string) *skillScoreCache {
	b, err := os.ReadFile(filepath.Join(dir, ".score.json"))
	if err != nil {
		return nil
	}
	var sc skillScoreCache
	if json.Unmarshal(b, &sc) != nil {
		return nil
	}
	return &sc
}

func (s *SkillService) writeScore(dir string, sc *skillScoreCache) {
	b, err := json.MarshalIndent(sc, "", "  ")
	if err != nil {
		return
	}
	_ = os.WriteFile(filepath.Join(dir, ".score.json"), b, 0o644)
}

func (s *SkillService) symlinkOK(root, name string) bool {
	p := filepath.Join(root, ".trae", "skills", name, "SKILL.md")
	_, err := os.Stat(p)
	return err == nil
}

func (s *SkillService) buildView(root, name string) (*SkillView, error) {
	dir, err := s.safeSkillDir(root, name)
	if err != nil {
		return nil, err
	}
	st, err := os.Stat(dir)
	if err != nil || !st.IsDir() {
		return nil, svcerr.ErrSkillMissing
	}
	v := &SkillView{Name: name, MtimeMs: st.ModTime().UnixMilli()}
	skillFile := filepath.Join(dir, "SKILL.md")
	if _, err := os.Stat(skillFile); err != nil {
		skillFile = filepath.Join(dir, "skill.md")
	}
	if b, err := os.ReadFile(skillFile); err == nil {
		v.HasSkillMD = true
		_, desc, title := parseFrontmatter(string(b))
		v.Description = desc
		v.Title = title
		if v.Title == "" {
			v.Title = name
		}
	}
	v.SymlinkOK = s.symlinkOK(root, name)
	if sc := s.readScore(dir); sc != nil {
		v.Grade = sc.Grade
		v.L0Pass = sc.L0Pass
		v.L0Total = sc.L0Total
		v.L1Pass = sc.L1Pass
		v.L1Total = sc.L1Total
		v.ScoredAt = sc.ScoredAt
	}
	if ev := buildEvalView(name, s.readEval(dir)); ev != nil {
		v.EvalReady = ev.Ready
		v.EvalRate = ev.OverallRate
		v.PublishReady = ev.PublishReady
	}
	return v, nil
}

func (s *SkillService) List(q string) (*SkillListResp, error) {
	root, err := s.projectRoot()
	if err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(s.skillRoot(root))
	if err != nil {
		return nil, err
	}
	q = strings.TrimSpace(strings.ToLower(q))
	var list []*SkillView
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		name := e.Name()
		if err := s.validateName(name); err != nil {
			continue
		}
		v, err := s.buildView(root, name)
		if err != nil {
			continue
		}
		if q != "" {
			blob := strings.ToLower(v.Name + " " + v.Title + " " + v.Description)
			if !strings.Contains(blob, q) {
				continue
			}
		}
		list = append(list, v)
	}
	sort.SliceStable(list, func(i, j int) bool {
		gi, gj := gradeRank(list[i].Grade), gradeRank(list[j].Grade)
		if gi != gj {
			return gi < gj
		}
		return list[i].Name < list[j].Name
	})
	return &SkillListResp{Skills: list}, nil
}

func gradeRank(g string) int {
	switch g {
	case "D":
		return 0
	case "C":
		return 1
	case "B":
		return 2
	case "A-":
		return 3
	case "A":
		return 4
	case "A+":
		return 5
	default:
		return -1 // unscored first
	}
}

func (s *SkillService) Detail(name string) (*SkillDetailView, error) {
	root, err := s.projectRoot()
	if err != nil {
		return nil, err
	}
	dir, err := s.safeSkillDir(root, name)
	if err != nil {
		return nil, err
	}
	v, err := s.buildView(root, name)
	if err != nil {
		if os.IsNotExist(err) || err == svcerr.ErrSkillMissing {
			return nil, svcerr.ErrSkillMissing
		}
		return nil, err
	}
	content := ""
	for _, fn := range []string{"SKILL.md", "skill.md"} {
		b, err := os.ReadFile(filepath.Join(dir, fn))
		if err == nil {
			content = string(b)
			break
		}
	}
	dv := &SkillDetailView{SkillView: v, Content: content}
	if sc := s.readScore(dir); sc != nil {
		dv.Checks = sc.Checks
		if len(sc.Hints) > 0 {
			dv.Hints = sc.Hints
		} else {
			for _, c := range sc.Checks {
				if h := hintForCheck(c); h != nil {
					dv.Hints = append(dv.Hints, h)
				}
			}
		}
	}
	return dv, nil
}

func skeletonContent(name, title, description string) string {
	if title == "" {
		title = name
	}
	var b strings.Builder
	b.WriteString("---\n")
	b.WriteString(fmt.Sprintf("name: %q\n", name))
	b.WriteString(fmt.Sprintf("description: %q\n", description))
	b.WriteString("---\n\n")
	b.WriteString("# " + title + "\n\n")
	b.WriteString("> 本 Skill 由 Skill 管理面板生成骨架。请按规范补全触发边界、前置检查与执行步骤。\n")
	b.WriteString("> 与其他 Skill 的边界请在此写清，避免路由冲突。\n\n")
	b.WriteString("---\n\n")
	b.WriteString("## 0. 核心原则 / 不可违背的硬约束（1~5 条，≤ 1 屏）\n\n")
	b.WriteString("1. **禁止直接写 .trae/skills/ 真实文件**：真实路径一律在 doc/.agent/skills/<name>/。\n")
	b.WriteString("2. **知识库同步清单必须等用户明确确认后再写入 doc/**。\n\n")
	b.WriteString("## 1. 作用与触发时机（必须用表格，Agent 才会快速扫到）\n\n")
	b.WriteString("| 场景关键词 / 用户可能会说的原话 | 是否必须 Invoke | 备注 / 边界说明 |\n")
	b.WriteString("|-------------------------------|----------------|----------------|\n")
	b.WriteString("| 「待补充触发词」 | ✅ 是 | |\n")
	b.WriteString("| 「易混淆场景」 | ❌ 否 | 应走其他 Skill |\n\n")
	b.WriteString("## 2. 前置检查清单（执行任何步骤前先做这 1~3 件，避免 80% 低级错误）\n\n")
	b.WriteString("- [ ] 读取相关知识库文档\n")
	b.WriteString("- [ ] 确认目标路径存在\n\n")
	b.WriteString("## 3. 执行流程（编号步骤，细化到 Agent 可以逐字照做的操作级）\n\n")
	b.WriteString("### 3.1 主流程\n\n")
	b.WriteString("1. **步骤 1**：确认输入参数。\n")
	b.WriteString("2. **步骤 2**：执行核心动作并产出结果。\n")
	b.WriteString("3. **步骤 3**：输出结果摘要。\n\n")
	b.WriteString("## 4. 常见失败 → 处理映射\n\n")
	b.WriteString("| 现象 / 错误信息原文 | 可能原因（Top 3） | 处理方式（操作级） |\n")
	b.WriteString("|-------------------|------------------|------------------|\n")
	b.WriteString("| 路径不存在 | 参数错误 | 提示用户检查路径后重试 |\n\n")
	b.WriteString("## 5. 代码 / 文档位置（硬链接跳转）\n\n")
	b.WriteString("- Skill 索引：[agent-skills-index.md](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/back_end/doc/.agent/skills/agent-skills-index.md)\n")
	b.WriteString("- 构建规范：[skill-build-and-validate.md](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/back_end/doc/knowledge/base/skill-build-and-validate.md)\n")
	return b.String()
}

func (s *SkillService) Create(req *SkillCreateReq) (*SkillOKResp, error) {
	if req == nil {
		return nil, SkillParam("请求为空")
	}
	name := strings.TrimSpace(req.Name)
	if err := s.validateName(name); err != nil {
		return nil, err
	}
	desc := strings.TrimSpace(req.Description)
	if desc == "" {
		return nil, SkillParam("description 不能为空")
	}
	if utf8.RuneCountInString(desc) > 1024 {
		return nil, SkillParam("description 不能超过 1024 字符")
	}
	if strings.ContainsAny(desc, "<>") {
		return nil, SkillParam("description 不能包含 < >")
	}
	if !req.ForceWeakDescription && !hasWhen(desc) {
		return nil, SkillParam("description 须包含 When 触发词（如 Invoke when）")
	}

	root, err := s.projectRoot()
	if err != nil {
		return nil, err
	}
	dir, err := s.safeSkillDir(root, name)
	if err != nil {
		return nil, err
	}

	s.indexMu.Lock()
	defer s.indexMu.Unlock()

	if st, err := os.Stat(dir); err == nil && st.IsDir() {
		return nil, svcerr.ErrSkillExists
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	content := skeletonContent(name, strings.TrimSpace(req.Title), desc)
	if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte(content), 0o644); err != nil {
		_ = os.RemoveAll(dir)
		return nil, err
	}
	if err := s.indexAdd(root, name, desc); err != nil {
		_ = os.RemoveAll(dir)
		return nil, err
	}
	v, err := s.buildView(root, name)
	if err != nil {
		return nil, err
	}
	return &SkillOKResp{Success: true, Skill: v}, nil
}

func (s *SkillService) Delete(req *SkillDeleteReq) (*SkillOKResp, error) {
	if req == nil || !req.Confirm {
		return nil, SkillParam("删除需要 confirm=true")
	}
	name := strings.TrimSpace(req.Name)
	root, err := s.projectRoot()
	if err != nil {
		return nil, err
	}
	dir, err := s.safeSkillDir(root, name)
	if err != nil {
		return nil, err
	}
	s.indexMu.Lock()
	defer s.indexMu.Unlock()

	if _, err := os.Stat(dir); err != nil {
		return nil, svcerr.ErrSkillMissing
	}
	newIndex, err := s.indexRemoveDraft(root, name)
	if err != nil {
		return nil, err
	}
	if err := os.RemoveAll(dir); err != nil {
		return nil, err
	}
	if err := os.WriteFile(s.indexPath(root), []byte(newIndex), 0o644); err != nil {
		return nil, fmt.Errorf("目录已删除但索引写回失败，请手动检查: %w", err)
	}
	return &SkillOKResp{Success: true}, nil
}

func (s *SkillService) indexAdd(root, name, desc string) error {
	path := s.indexPath(root)
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	text := string(b)
	if strings.Contains(text, "**"+name+"**") || strings.Contains(text, "├── "+name+"/") {
		return svcerr.ErrSkillExists
	}
	// insert tree line before closing ``` of skill tree if possible
	treeLine := fmt.Sprintf("├── %s/                          # 由管理面板新增\n│   └── SKILL.md\n", name)
	if idx := strings.Index(text, "└── stripe-cli/"); idx >= 0 {
		text = text[:idx] + treeLine + text[idx:]
	} else if idx := strings.LastIndex(text, "```\n\n## Skill 详细清单"); idx >= 0 {
		text = text[:idx] + treeLine + text[idx:]
	}

	// next table number
	maxN := 0
	for _, line := range strings.Split(text, "\n") {
		if !strings.HasPrefix(strings.TrimSpace(line), "|") {
			continue
		}
		cols := strings.Split(line, "|")
		if len(cols) < 3 {
			continue
		}
		n, err := strconv.Atoi(strings.TrimSpace(cols[1]))
		if err == nil && n > maxN {
			maxN = n
		}
	}
	trigger := desc
	if utf8.RuneCountInString(trigger) > 80 {
		r := []rune(trigger)
		trigger = string(r[:80]) + "…"
	}
	abs := filepath.Join(root, "doc", ".agent", "skills", name, "SKILL.md")
	row := fmt.Sprintf("| %d | **%s** | %s | [%s/SKILL.md](file://%s) |\n",
		maxN+1, name, trigger, name, abs)

	marker := "## 关键说明"
	if i := strings.Index(text, marker); i >= 0 {
		// insert before 关键说明, after last table row
		text = text[:i] + row + "\n" + text[i:]
	} else {
		text += "\n" + row
	}
	return os.WriteFile(path, []byte(text), 0o644)
}

func (s *SkillService) indexRemoveDraft(root, name string) (string, error) {
	b, err := os.ReadFile(s.indexPath(root))
	if err != nil {
		return "", err
	}
	var out []string
	lines := strings.Split(string(b), "\n")
	skipNext := false
	for i := 0; i < len(lines); i++ {
		line := lines[i]
		if skipNext {
			if strings.Contains(line, "SKILL.md") || strings.HasPrefix(strings.TrimSpace(line), "│") {
				skipNext = false
				continue
			}
			skipNext = false
		}
		if strings.Contains(line, "├── "+name+"/") || strings.Contains(line, "└── "+name+"/") {
			skipNext = true
			continue
		}
		if strings.Contains(line, "**"+name+"**") && strings.HasPrefix(strings.TrimSpace(line), "|") {
			continue
		}
		out = append(out, line)
	}
	res := strings.Join(out, "\n")
	if !strings.Contains(res, "# .agent-skills 索引") {
		return "", fmt.Errorf("索引解析失败，拒绝写入")
	}
	return res, nil
}

func hintForCheck(c *SkillCheck) *SkillHint {
	if c == nil || (c.Status != "fail" && c.Status != "warn") {
		return nil
	}
	hints := map[string]SkillHint{
		"L0-7": {
			CheckID: "L0-7", Severity: "fail", Title: "description 缺 When 双要素",
			Suggestion: "在 description 末尾补上 Invoke when user asks for …",
			Example:    `description: "导出报表。Invoke when user asks to export report."`,
			DocAnchor:  "skill-build-and-validate.md §3.2",
		},
		"L0-6": {
			CheckID: "L0-6", Severity: "fail", Title: "description 非法",
			Suggestion: "去掉 < >，并控制在 1~1024 字符",
			Example:    "使用中文括号或引号代替尖括号",
			DocAnchor:  "skill-build-and-validate.md §3.1",
		},
		"L1-1": {
			CheckID: "L1-1", Severity: "warn", Title: "缺少触发时机表",
			Suggestion: "增加「作用与触发时机」表格",
			Example:    "| 场景关键词 | 是否必须 Invoke |",
			DocAnchor:  "skill-build-and-validate.md §5.0 L1",
		},
		"L1-2": {
			CheckID: "L1-2", Severity: "warn", Title: "缺少前置检查",
			Suggestion: "增加「前置检查清单」至少 1 条",
			Example:    "- [ ] 读取对应知识库文档",
			DocAnchor:  "skill-build-and-validate.md §5.0 L1",
		},
		"L1-3": {
			CheckID: "L1-3", Severity: "fail", Title: "缺少编号执行流程",
			Suggestion: "用 ## 1. / 1. 2. 3. 写出可执行步骤",
			Example:    "1. **步骤 1**：用 Read 工具读取…",
			DocAnchor:  "skill-build-and-validate.md §5.0 L1",
		},
		"L1-4": {
			CheckID: "L1-4", Severity: "warn", Title: "缺少 file:/// 硬链接",
			Suggestion: "补一条关联代码或知识库的绝对路径链接",
			Example:    "[http-api.md](file:///…/doc/knowledge/base/http-api.md)",
			DocAnchor:  "skill-build-and-validate.md §5.0 L1",
		},
		"L0-8": {
			CheckID: "L0-8", Severity: "warn", Title: "正文过长",
			Suggestion: "把深度内容拆到 references/ 或 scripts/",
			Example:    "正文控制在 ≤500 行",
			DocAnchor:  "skill-build-and-validate.md §1.1",
		},
		"L0-9": {
			CheckID: "L0-9", Severity: "fail", Title: "存在禁止文件",
			Suggestion: "删除 README.md/CHANGELOG.md，或迁到 references/",
			Example:    "rm doc/.agent/skills/<name>/README.md",
			DocAnchor:  "skill-build-and-validate.md §2",
		},
	}
	if h, ok := hints[c.ID]; ok {
		h.Severity = c.Status
		cp := h
		return &cp
	}
	return &SkillHint{
		CheckID:    c.ID,
		Severity:   c.Status,
		Title:      "校验未通过：" + c.ID,
		Suggestion: "对照 skill-build-and-validate.md §5.0 逐项修复：" + c.Message,
		Example:    "",
		DocAnchor:  "skill-build-and-validate.md §5.0",
	}
}

func (s *SkillService) Validate(req *SkillValidateReq) (*SkillValidateResp, error) {
	if req == nil || strings.TrimSpace(req.Name) == "" {
		return nil, SkillParam("name 不能为空（skill 名或 all）")
	}
	target := strings.TrimSpace(req.Name)
	if target != "all" {
		if err := s.validateName(target); err != nil {
			return nil, err
		}
	}
	root, err := s.projectRoot()
	if err != nil {
		return nil, err
	}
	script := filepath.Join(root, "scripts", "validate_skill.sh")
	if _, err := os.Stat(script); err != nil {
		return nil, fmt.Errorf("找不到校验脚本: %s", script)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "bash", script, target, "--json")
	cmd.Dir = root
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	runErr := cmd.Run()

	out := strings.TrimSpace(stdout.String())
	// take last JSON object line
	lines := strings.Split(out, "\n")
	jsonLine := ""
	for i := len(lines) - 1; i >= 0; i-- {
		ln := strings.TrimSpace(lines[i])
		if strings.HasPrefix(ln, "{") && strings.Contains(ln, `"skills"`) {
			jsonLine = ln
			break
		}
	}
	if jsonLine == "" {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = out
		}
		if ctx.Err() != nil {
			return nil, fmt.Errorf("评分超时（30s）")
		}
		return nil, fmt.Errorf("评分脚本未输出 JSON: %s", truncateStr(msg, 300))
	}
	var rootJSON scriptJSONRoot
	if err := json.Unmarshal([]byte(jsonLine), &rootJSON); err != nil {
		return nil, fmt.Errorf("解析评分 JSON 失败: %w", err)
	}

	now := time.Now().UnixMilli()
	exitCode := 0
	if runErr != nil {
		if ee, ok := runErr.(*exec.ExitError); ok {
			exitCode = ee.ExitCode()
		} else {
			exitCode = 1
		}
	}
	var results []*SkillValidateResult
	for _, sk := range rootJSON.Skills {
		checks := make([]*SkillCheck, 0, len(sk.Checks))
		var hints []*SkillHint
		for _, c := range sk.Checks {
			ch := &SkillCheck{ID: c.ID, Level: c.Level, Status: c.Status, Message: c.Message}
			checks = append(checks, ch)
			if h := hintForCheck(ch); h != nil {
				hints = append(hints, h)
			}
		}
		grade := computeGrade(sk.L0Pass, sk.L0Total, sk.L1Pass, sk.L1Total)
		r := &SkillValidateResult{
			Name:        sk.Name,
			Grade:       grade,
			L0Pass:      sk.L0Pass,
			L0Total:     sk.L0Total,
			L1Pass:      sk.L1Pass,
			L1Total:     sk.L1Total,
			Checks:      checks,
			Hints:       hints,
			RawExitCode: exitCode,
			ScoredAt:    now,
		}
		if dir, err := s.safeSkillDir(root, sk.Name); err == nil {
			s.writeScore(dir, &skillScoreCache{
				Grade: grade, L0Pass: sk.L0Pass, L0Total: sk.L0Total,
				L1Pass: sk.L1Pass, L1Total: sk.L1Total, ScoredAt: now, Checks: checks, Hints: hints,
			})
		}
		results = append(results, r)
	}
	return &SkillValidateResp{Results: results}, nil
}

func truncateStr(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "…"
}
