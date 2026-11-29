package skill

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/glstr/futty_golang/back_end/projects/common/service/svcerr"
)

func regexpHas(s, pattern string) bool {
	re, err := regexp.Compile(pattern)
	if err != nil {
		return false
	}
	return re.MatchString(s)
}

type SkillApplyHintReq struct {
	Name    string `json:"name"`
	CheckID string `json:"check_id"`
}

type SkillApplyHintResp struct {
	Success bool   `json:"success"`
	Name    string `json:"name"`
	CheckID string `json:"check_id"`
	Message string `json:"message"`
	Content string `json:"content"`
	Diff    string `json:"diff,omitempty"`
}

type SkillEvalCase struct {
	Query     string `json:"query"`
	ActualHit *bool  `json:"actual_hit"` // nil=未勾选；true=会触发 Invoke；false=不会
	Note      string `json:"note,omitempty"`
}

type SkillEvalSet struct {
	TP        []SkillEvalCase `json:"tp"`
	TN        []SkillEvalCase `json:"tn"`
	UpdatedAt int64           `json:"updated_at"`
}

type SkillEvalView struct {
	Name         string          `json:"name"`
	TP           []SkillEvalCase `json:"tp"`
	TN           []SkillEvalCase `json:"tn"`
	UpdatedAt    int64           `json:"updated_at"`
	TPCount      int             `json:"tp_count"`
	TNCount      int             `json:"tn_count"`
	TPMarked     int             `json:"tp_marked"`
	TNMarked     int             `json:"tn_marked"`
	TPCorrect    int             `json:"tp_correct"`
	TNCorrect    int             `json:"tn_correct"`
	TPHitRate    float64         `json:"tp_hit_rate"`
	TNOkRate     float64         `json:"tn_ok_rate"`
	OverallRate  float64         `json:"overall_rate"`
	Ready        bool            `json:"ready"`
	PublishReady bool            `json:"publish_ready"`
}

type SkillEvalSaveReq struct {
	Name string          `json:"name"`
	TP   []SkillEvalCase `json:"tp"`
	TN   []SkillEvalCase `json:"tn"`
}

func (s *SkillService) skillMDPath(dir string) (string, error) {
	for _, fn := range []string{"SKILL.md", "skill.md"} {
		p := filepath.Join(dir, fn)
		if _, err := os.Stat(p); err == nil {
			return p, nil
		}
	}
	return "", svcerr.ErrSkillMissing
}

func (s *SkillService) readSkillContent(dir string) (path, content string, err error) {
	path, err = s.skillMDPath(dir)
	if err != nil {
		return "", "", err
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return "", "", err
	}
	return path, string(b), nil
}

func rewriteFrontmatterDescription(content, newDesc string) (string, error) {
	lines := strings.Split(content, "\n")
	if len(lines) == 0 || strings.TrimSpace(lines[0]) != "---" {
		return "", SkillParam("SKILL.md 缺少合法 frontmatter")
	}
	end := -1
	for i := 1; i < len(lines); i++ {
		if strings.TrimSpace(lines[i]) == "---" {
			end = i
			break
		}
	}
	if end < 0 {
		return "", SkillParam("SKILL.md frontmatter 未闭合")
	}
	found := false
	for i := 1; i < end; i++ {
		if strings.HasPrefix(strings.TrimSpace(lines[i]), "description:") {
			lines[i] = fmt.Sprintf("description: %q", newDesc)
			found = true
			break
		}
	}
	if !found {
		// insert before closing ---
		ins := make([]string, 0, len(lines)+1)
		ins = append(ins, lines[:end]...)
		ins = append(ins, fmt.Sprintf("description: %q", newDesc))
		ins = append(ins, lines[end:]...)
		return strings.Join(ins, "\n"), nil
	}
	return strings.Join(lines, "\n"), nil
}

func appendSectionIfAbsent(content, marker, section string) string {
	if strings.Contains(content, marker) {
		return content
	}
	trimmed := strings.TrimRight(content, "\n")
	return trimmed + "\n\n" + section + "\n"
}

func (s *SkillService) ApplyHint(req *SkillApplyHintReq) (*SkillApplyHintResp, error) {
	if req == nil {
		return nil, SkillParam("请求为空")
	}
	name := strings.TrimSpace(req.Name)
	checkID := strings.TrimSpace(req.CheckID)
	if err := s.validateName(name); err != nil {
		return nil, err
	}
	if checkID == "" {
		return nil, SkillParam("check_id 不能为空")
	}
	root, err := s.projectRoot()
	if err != nil {
		return nil, err
	}
	dir, err := s.safeSkillDir(root, name)
	if err != nil {
		return nil, err
	}
	path, content, err := s.readSkillContent(dir)
	if err != nil {
		return nil, err
	}
	orig := content
	msg := ""

	switch checkID {
	case "L0-7":
		_, desc, _ := parseFrontmatter(content)
		newDesc := strings.TrimSpace(desc)
		changed := false
		// What：校验脚本要求 description 长度 ≥ 30
		if utf8.RuneCountInString(newDesc) < 30 {
			pad := "提供" + strings.ReplaceAll(name, "-", " ") + "相关能力与操作指引。"
			if newDesc == "" {
				newDesc = pad
			} else {
				newDesc = newDesc + pad
			}
			changed = true
		}
		if !hasWhen(newDesc) {
			newDesc = strings.TrimSpace(newDesc) + " Invoke when user asks for " + strings.ReplaceAll(name, "-", " ") + "."
			changed = true
		}
		if !changed {
			return &SkillApplyHintResp{
				Success: true, Name: name, CheckID: checkID,
				Message: "description 已满足 What+When，无需再改", Content: content,
			}, nil
		}
		content, err = rewriteFrontmatterDescription(content, newDesc)
		if err != nil {
			return nil, err
		}
		msg = "已补齐 description 的 What（≥30字）与 Invoke when …"
	case "L0-6":
		_, desc, _ := parseFrontmatter(content)
		cleaned := strings.ReplaceAll(desc, "<", "「")
		cleaned = strings.ReplaceAll(cleaned, ">", "」")
		if cleaned == desc {
			return &SkillApplyHintResp{
				Success: true, Name: name, CheckID: checkID,
				Message: "description 未发现需清理的尖括号", Content: content,
			}, nil
		}
		content, err = rewriteFrontmatterDescription(content, cleaned)
		if err != nil {
			return nil, err
		}
		msg = "已将 description 中的 <> 替换为中文括号"
	case "L1-1":
		// 与 validate_skill.sh L1-1 关键词对齐
		if regexpHas(content, `(?i)(触发时机|何时.*触发|作用与触发|When.*Use|场景.*Invoke|Invoke.*场景|触发场景)`) {
			return &SkillApplyHintResp{
				Success: true, Name: name, CheckID: checkID,
				Message: "正文已含触发时机关键词，无需再改", Content: content,
			}, nil
		}
		section := "## 1. 作用与触发时机\n\n| 场景关键词 / 用户可能会说的原话 | 是否必须 Invoke | 备注 / 边界说明 |\n|-------------------------------|----------------|----------------|\n| 「" + name + "」相关请求 | ✅ 是 | |\n| 易混淆的其他领域请求 | ❌ 否 | 走对应领域 Skill |\n"
		content = appendSectionIfAbsent(content, "## 1. 作用与触发时机", section)
		msg = "已追加「作用与触发时机」表格"
	case "L1-2":
		if regexpHas(content, `(?i)(前置检查|检查清单|Prerequisite|Before you start|执行前)`) ||
			regexpHas(content, `(?m)^- \[ \]`) {
			return &SkillApplyHintResp{
				Success: true, Name: name, CheckID: checkID,
				Message: "正文已含前置检查，无需再改", Content: content,
			}, nil
		}
		section := "## 2. 前置检查清单\n\n- [ ] 读取相关知识库文档\n- [ ] 确认目标路径与权限\n"
		content = appendSectionIfAbsent(content, "## 2. 前置检查清单", section)
		msg = "已追加前置检查清单"
	case "L1-3":
		if regexpHas(content, `(?m)(^## [0-9]+\.|^### [0-9]+\.[0-9]+|^[[:space:]]*[0-9]+\. )`) {
			return &SkillApplyHintResp{
				Success: true, Name: name, CheckID: checkID,
				Message: "正文已含编号执行流程，无需再改", Content: content,
			}, nil
		}
		section := "## 3. 执行流程\n\n### 3.1 主流程\n\n1. **步骤 1**：确认输入参数。\n2. **步骤 2**：执行核心动作并产出结果。\n3. **步骤 3**：输出结果摘要并校验。\n"
		content = appendSectionIfAbsent(content, "## 3. 执行流程", section)
		msg = "已追加编号执行流程"
	case "L1-4":
		if strings.Contains(content, "file:///") {
			return &SkillApplyHintResp{
				Success: true, Name: name, CheckID: checkID,
				Message: "正文已含 file:/// 链接，无需再改", Content: content,
			}, nil
		}
		rootPath := filepath.ToSlash(filepath.Join(root, "doc", "knowledge", "base", "skill-build-and-validate.md"))
		idxPath := filepath.ToSlash(filepath.Join(root, "doc", ".agent", "skills", "agent-skills-index.md"))
		// file:// + 绝对路径 → file:///Users/...（勿再拼一个 /，否则变成 file:////）
		section := "## 5. 代码 / 文档位置（硬链接跳转）\n\n- 构建规范：[skill-build-and-validate.md](file://" + rootPath + ")\n- Skill 索引：[agent-skills-index.md](file://" + idxPath + ")\n"
		content = appendSectionIfAbsent(content, "## 5. 代码 / 文档位置", section)
		msg = "已追加 file:/// 硬链接"
	case "L0-9":
		removed := []string{}
		for _, fn := range []string{"README.md", "CHANGELOG.md", "readme.md", "changelog.md"} {
			p := filepath.Join(dir, fn)
			if _, err := os.Stat(p); err == nil {
				if err := os.Remove(p); err != nil {
					return nil, err
				}
				removed = append(removed, fn)
			}
		}
		if len(removed) == 0 {
			return &SkillApplyHintResp{
				Success: true, Name: name, CheckID: checkID,
				Message: "未发现 README.md/CHANGELOG.md，无需再改", Content: content,
			}, nil
		}
		msg = "已删除禁止文件：" + strings.Join(removed, ", ")
	default:
		return nil, SkillParam("该校验项暂不支持一键应用：" + checkID + "（请按建议手工修改）")
	}

	if content != orig {
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			return nil, err
		}
	}
	diff := ""
	if content != orig {
		diff = summarizeDiff(orig, content)
	}
	return &SkillApplyHintResp{
		Success: true,
		Name:    name,
		CheckID: checkID,
		Message: msg,
		Content: content,
		Diff:    diff,
	}, nil
}

func summarizeDiff(before, after string) string {
	bl, al := strings.Split(before, "\n"), strings.Split(after, "\n")
	var added []string
	set := map[string]struct{}{}
	for _, ln := range bl {
		set[ln] = struct{}{}
	}
	for _, ln := range al {
		if _, ok := set[ln]; !ok && strings.TrimSpace(ln) != "" {
			added = append(added, "+ "+ln)
			if len(added) >= 12 {
				break
			}
		}
	}
	if len(added) == 0 {
		return "（frontmatter 或局部替换）"
	}
	return strings.Join(added, "\n")
}

func (s *SkillService) evalPath(dir string) string {
	return filepath.Join(dir, ".eval.json")
}

func (s *SkillService) readEval(dir string) *SkillEvalSet {
	b, err := os.ReadFile(s.evalPath(dir))
	if err != nil {
		return &SkillEvalSet{TP: []SkillEvalCase{}, TN: []SkillEvalCase{}}
	}
	var es SkillEvalSet
	if json.Unmarshal(b, &es) != nil {
		return &SkillEvalSet{TP: []SkillEvalCase{}, TN: []SkillEvalCase{}}
	}
	if es.TP == nil {
		es.TP = []SkillEvalCase{}
	}
	if es.TN == nil {
		es.TN = []SkillEvalCase{}
	}
	return &es
}

func (s *SkillService) writeEval(dir string, es *SkillEvalSet) error {
	es.UpdatedAt = time.Now().UnixMilli()
	b, err := json.MarshalIndent(es, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(s.evalPath(dir), b, 0o644)
}

func normalizeEvalCases(in []SkillEvalCase) []SkillEvalCase {
	out := make([]SkillEvalCase, 0, len(in))
	for _, c := range in {
		q := strings.TrimSpace(c.Query)
		if q == "" {
			continue
		}
		if utf8.RuneCountInString(q) > 500 {
			q = string([]rune(q)[:500])
		}
		out = append(out, SkillEvalCase{Query: q, ActualHit: c.ActualHit, Note: strings.TrimSpace(c.Note)})
	}
	return out
}

func buildEvalView(name string, es *SkillEvalSet) *SkillEvalView {
	v := &SkillEvalView{
		Name: name, TP: es.TP, TN: es.TN, UpdatedAt: es.UpdatedAt,
		TPCount: len(es.TP), TNCount: len(es.TN),
	}
	for _, c := range es.TP {
		if c.ActualHit == nil {
			continue
		}
		v.TPMarked++
		if *c.ActualHit {
			v.TPCorrect++
		}
	}
	for _, c := range es.TN {
		if c.ActualHit == nil {
			continue
		}
		v.TNMarked++
		// TN 正确：不应触发 → actual_hit == false
		if !*c.ActualHit {
			v.TNCorrect++
		}
	}
	if v.TPMarked > 0 {
		v.TPHitRate = float64(v.TPCorrect) / float64(v.TPMarked)
	}
	if v.TNMarked > 0 {
		v.TNOkRate = float64(v.TNCorrect) / float64(v.TNMarked)
	}
	marked := v.TPMarked + v.TNMarked
	if marked > 0 {
		v.OverallRate = float64(v.TPCorrect+v.TNCorrect) / float64(marked)
	}
	v.Ready = v.TPCount >= 10 && v.TNCount >= 10
	v.PublishReady = v.Ready && v.TPMarked >= 10 && v.TNMarked >= 10 && v.OverallRate >= 0.8
	return v
}

func (s *SkillService) GetEval(name string) (*SkillEvalView, error) {
	if err := s.validateName(name); err != nil {
		return nil, err
	}
	root, err := s.projectRoot()
	if err != nil {
		return nil, err
	}
	dir, err := s.safeSkillDir(root, name)
	if err != nil {
		return nil, err
	}
	if _, err := os.Stat(dir); err != nil {
		return nil, svcerr.ErrSkillMissing
	}
	return buildEvalView(name, s.readEval(dir)), nil
}

func (s *SkillService) SaveEval(req *SkillEvalSaveReq) (*SkillEvalView, error) {
	if req == nil {
		return nil, SkillParam("请求为空")
	}
	name := strings.TrimSpace(req.Name)
	if err := s.validateName(name); err != nil {
		return nil, err
	}
	root, err := s.projectRoot()
	if err != nil {
		return nil, err
	}
	dir, err := s.safeSkillDir(root, name)
	if err != nil {
		return nil, err
	}
	if _, err := os.Stat(dir); err != nil {
		return nil, svcerr.ErrSkillMissing
	}
	tp := normalizeEvalCases(req.TP)
	tn := normalizeEvalCases(req.TN)
	if len(tp) > 50 || len(tn) > 50 {
		return nil, SkillParam("TP/TN 各自最多 50 条")
	}
	es := &SkillEvalSet{TP: tp, TN: tn}
	if err := s.writeEval(dir, es); err != nil {
		return nil, err
	}
	return buildEvalView(name, es), nil
}

func (s *SkillService) SeedEval(name string) (*SkillEvalView, error) {
	if err := s.validateName(name); err != nil {
		return nil, err
	}
	root, err := s.projectRoot()
	if err != nil {
		return nil, err
	}
	dir, err := s.safeSkillDir(root, name)
	if err != nil {
		return nil, err
	}
	es := s.readEval(dir)
	if len(es.TP) >= 10 && len(es.TN) >= 10 {
		return buildEvalView(name, es), nil
	}
	label := strings.ReplaceAll(name, "-", " ")
	for len(es.TP) < 10 {
		n := len(es.TP) + 1
		es.TP = append(es.TP, SkillEvalCase{Query: fmt.Sprintf("帮我用 %s 做第 %d 类典型任务", label, n)})
	}
	for len(es.TN) < 10 {
		n := len(es.TN) + 1
		es.TN = append(es.TN, SkillEvalCase{Query: fmt.Sprintf("无关请求样例 %d：随便聊聊天气", n)})
	}
	if err := s.writeEval(dir, es); err != nil {
		return nil, err
	}
	return buildEvalView(name, es), nil
}
