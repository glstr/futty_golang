package delivery

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"unicode/utf8"

	"github.com/glstr/futty_golang/back_end/infra/utils"
	"github.com/glstr/futty_golang/back_end/projects/common/service/svcerr"
)

var (
	fIDRe   = regexp.MustCompile(`F[0-9]{2,}`)
	rdDirRe = regexp.MustCompile(`^RD(\d{3})-(.+)$`)
	titleRe = regexp.MustCompile(`(?m)^#\s+(.+)$`)
)

type Stage struct {
	Name   string `json:"name"`
	State  string `json:"state"`
	Reason string `json:"reason,omitempty"`
}

type Documents struct {
	Requirement bool `json:"requirement"`
	TechDesign  bool `json:"tech_design"`
	Progress    bool `json:"progress"`
	WorkflowEnv bool `json:"workflow_env"`
	Index       bool `json:"index"`
	CrJSON      bool `json:"cr_json"`
}

type RDSummary struct {
	ID            string `json:"id"`
	RDNo          string `json:"rd_no"`
	Title         string `json:"title"`
	CurrentStage  string `json:"current_stage"`
	CurrentState  string `json:"current_state"`
	NextAction    string `json:"next_action"`
	ProgressDone  int    `json:"progress_done"`
	ProgressTotal int    `json:"progress_total"`
	AllPassed     bool   `json:"all_passed"`
	Summary       string `json:"summary"`
	SourceDir     string `json:"source_dir"`
	CrStatus      string `json:"cr_status,omitempty"`
}

type RDDetail struct {
	*RDSummary
	Stages               []*Stage  `json:"stages"`
	Documents            Documents `json:"documents"`
	FeatureIDs           []string  `json:"feature_ids"`
	ProgressSummary      string    `json:"progress_summary"`
	ProgressMarkdown     string    `json:"progress_markdown"`
	RequirementMarkdown  string    `json:"requirement_markdown"`
	GateRaw              string    `json:"gate_raw,omitempty"`
	DeployNote           string    `json:"deploy_note,omitempty"`
}

type ListResp struct {
	Workflow []string     `json:"workflow"`
	List     []*RDSummary `json:"list"`
}

type DetailResp struct {
	Workflow []string `json:"workflow"`
	*RDDetail
}

type StatsResp struct {
	Workflow     []string       `json:"workflow"`
	Total        int            `json:"total"`
	AllPassed    int            `json:"all_passed"`
	StuckByStage map[string]int `json:"stuck_by_stage"`
}

type GateRunResp struct {
	Workflow []string `json:"workflow"`
	*RDDetail
}

type Service struct{}

var (
	svc  *Service
	once sync.Once
)

func GetService() *Service {
	once.Do(func() { svc = &Service{} })
	return svc
}

func (s *Service) projectRoot() (string, error) {
	return utils.FindDocsRoot()
}

func (s *Service) rdRoot(root string) string {
	return filepath.Join(root, "doc", "rd")
}

var codeDirPrefixes = []string{"front_end/", "ios_app/", "back_end/", "scripts/", "sql/", "minigame/"}

func resolveRepoPath(docsRoot, p string) string {
	if filepath.IsAbs(p) {
		return p
	}
	direct := filepath.Join(docsRoot, p)
	if pathExists(direct) {
		return direct
	}
	codeRoot, err := utils.FindProjectRoot()
	if err != nil || codeRoot == "" {
		codeRoot = docsRoot
	}
	if strings.HasPrefix(p, "futty_golang/") {
		stripped := filepath.Join(codeRoot, strings.TrimPrefix(p, "futty_golang/"))
		if pathExists(stripped) {
			return stripped
		}
	} else {
		for _, pre := range codeDirPrefixes {
			if p == strings.TrimSuffix(pre, "/") || strings.HasPrefix(p, pre) {
				nested := filepath.Join(codeRoot, p)
				if pathExists(nested) {
					return nested
				}
				break
			}
		}
	}
	return direct
}

// rdLoc is one RD directory under doc/rd/<category>/RD… (legacy flat doc/rd/RD… still accepted).
type rdLoc struct {
	ID  string // directory basename, e.g. RD002-ai-coding-workbench
	Rel string // path relative to doc/rd, e.g. ai-workbench/RD002-ai-coding-workbench
}

func (s *Service) listRDLocs(root string) ([]rdLoc, error) {
	rdRoot := s.rdRoot(root)
	entries, err := os.ReadDir(rdRoot)
	if err != nil {
		return nil, err
	}
	out := make([]rdLoc, 0)
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		name := e.Name()
		if rdDirRe.MatchString(name) {
			out = append(out, rdLoc{ID: name, Rel: name})
			continue
		}
		sub, err := os.ReadDir(filepath.Join(rdRoot, name))
		if err != nil {
			continue
		}
		for _, se := range sub {
			if !se.IsDir() || !rdDirRe.MatchString(se.Name()) {
				continue
			}
			out = append(out, rdLoc{
				ID:  se.Name(),
				Rel: filepath.ToSlash(filepath.Join(name, se.Name())),
			})
		}
	}
	return out, nil
}

func (s *Service) resolveRDRel(root, id string) (string, error) {
	locs, err := s.listRDLocs(root)
	if err != nil {
		return "", err
	}
	for _, loc := range locs {
		if loc.ID == id {
			return loc.Rel, nil
		}
	}
	return "", &paramError{Msg: "需求目录不存在"}
}

func workflowNames() []string {
	return []string{"需求文档", "技术文档", "执行方案", "代码", "代码评审", "自动化测试", "部署"}
}

func (s *Service) List() (*ListResp, error) {
	root, err := s.projectRoot()
	if err != nil {
		return nil, err
	}
	locs, err := s.listRDLocs(root)
	if err != nil {
		return nil, err
	}
	out := make([]*RDSummary, 0)
	for _, loc := range locs {
		sum, err := s.summarize(root, loc.Rel, false)
		if err != nil {
			continue
		}
		out = append(out, sum.RDSummary)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID > out[j].ID })
	return &ListResp{Workflow: workflowNames(), List: out}, nil
}

func (s *Service) Detail(id string, run bool) (*DetailResp, error) {
	id, err := sanitizeID(id)
	if err != nil {
		return nil, err
	}
	root, err := s.projectRoot()
	if err != nil {
		return nil, err
	}
	rel, err := s.resolveRDRel(root, id)
	if err != nil {
		return nil, err
	}
	detail, err := s.summarize(root, rel, run)
	if err != nil {
		return nil, err
	}
	return &DetailResp{Workflow: workflowNames(), RDDetail: detail}, nil
}

func (s *Service) Stats() (*StatsResp, error) {
	list, err := s.List()
	if err != nil {
		return nil, err
	}
	stuck := map[string]int{}
	for _, n := range workflowNames() {
		stuck[n] = 0
	}
	passed := 0
	for _, item := range list.List {
		if item.AllPassed {
			passed++
			continue
		}
		if item.CurrentStage != "" && item.CurrentStage != "已完成" {
			stuck[item.CurrentStage]++
		}
	}
	return &StatsResp{
		Workflow:     workflowNames(),
		Total:        len(list.List),
		AllPassed:    passed,
		StuckByStage: stuck,
	}, nil
}

func (s *Service) GateRun(id string) (*GateRunResp, error) {
	id, err := sanitizeID(id)
	if err != nil {
		return nil, err
	}
	root, err := s.projectRoot()
	if err != nil {
		return nil, err
	}
	rel, err := s.resolveRDRel(root, id)
	if err != nil {
		return nil, err
	}
	detail, err := s.summarize(root, rel, true)
	if err != nil {
		return nil, err
	}
	return &GateRunResp{Workflow: workflowNames(), RDDetail: detail}, nil
}

func sanitizeID(id string) (string, error) {
	id = strings.TrimSpace(id)
	if id == "" || strings.Contains(id, "..") || strings.ContainsAny(id, `/\`) {
		return "", &paramError{Msg: "id 非法"}
	}
	if !rdDirRe.MatchString(id) {
		return "", &paramError{Msg: "id 须为 RDxxx-name 目录名"}
	}
	return id, nil
}

type paramError struct{ Msg string }

func (e *paramError) Error() string { return e.Msg }
func (e *paramError) Unwrap() error { return svcerr.ErrParamInvalid }

func (s *Service) summarize(root, rel string, run bool) (*RDDetail, error) {
	rel = filepath.ToSlash(rel)
	id := filepath.Base(rel)
	dir := filepath.Join(s.rdRoot(root), filepath.FromSlash(rel))
	reqPath := filepath.Join(dir, "requirement.md")
	techPath := filepath.Join(dir, "tech-design.md")
	progPath := filepath.Join(dir, "progress.md")
	envPath := filepath.Join(dir, "workflow.env")
	crPath := filepath.Join(dir, "cr.json")

	docs := Documents{
		Requirement: fileExists(reqPath),
		TechDesign:  fileExists(techPath),
		Progress:    fileExists(progPath),
		WorkflowEnv: fileExists(envPath),
		Index:       hasIndex(dir),
		CrJSON:      fileExists(crPath),
	}

	m := rdDirRe.FindStringSubmatch(id)
	rdNo := ""
	if len(m) >= 2 {
		rdNo = "RD" + m[1]
	}
	title := id
	var reqBody string
	if docs.Requirement {
		reqBody = readFile(reqPath)
		if t := firstTitle(reqBody); t != "" {
			title = t
		}
	}

	stages, next, featureIDs := evaluateStatic(root, dir, reqBody, docs)
	gateRaw := ""
	if run {
		raw, err := s.runGate(root, rel)
		gateRaw = raw
		if err == nil && raw != "" {
			if parsed, ok := parseGateJSON(raw); ok {
				stages = parsed.Stages
				next = parsed.NextAction
				if len(parsed.Workflow) > 0 {
					// keep stages from CLI
				}
			} else {
				stages, next = parseGateText(raw, stages)
			}
		}
		if err != nil {
			gateRaw = strings.TrimSpace(gateRaw + "\n" + err.Error())
		}
	}
	detail := s.buildDetail(id, rel, rdNo, title, reqBody, docs, stages, next, featureIDs, progPath, crPath)
	detail.GateRaw = gateRaw
	detail.DeployNote = "部署段仅为就绪检查，不等于已生产发布"
	return detail, nil
}

type gateJSON struct {
	Workflow   []string `json:"workflow"`
	Stages     []*Stage `json:"stages"`
	NextAction string   `json:"next_action"`
	AllPassed  bool     `json:"all_passed"`
}

func parseGateJSON(raw string) (*gateJSON, bool) {
	raw = strings.TrimSpace(raw)
	// CLI may mix stderr into CombinedOutput; find first '{'
	idx := strings.Index(raw, "{")
	if idx < 0 {
		return nil, false
	}
	raw = raw[idx:]
	// trim trailing human lines after JSON object
	end := strings.LastIndex(raw, "}")
	if end < 0 {
		return nil, false
	}
	raw = raw[:end+1]
	var g gateJSON
	if err := json.Unmarshal([]byte(raw), &g); err != nil {
		return nil, false
	}
	if len(g.Stages) == 0 {
		return nil, false
	}
	return &g, true
}

func (s *Service) buildDetail(id, rel, rdNo, title, reqBody string, docs Documents, stages []*Stage, next string, featureIDs []string, progPath, crPath string) *RDDetail {
	curStage, curState, allPass := currentFromStages(stages)
	done, total := 0, 0
	progressSummary, md := "", ""
	if docs.Progress {
		md = readFile(progPath)
		done, total = countChecks(md)
		progressSummary = progressOverview(md)
		md = clipRunes(md, 6000)
	}
	crStatus := ""
	if docs.CrJSON {
		crStatus = readCrStatus(crPath)
	}
	return &RDDetail{
		RDSummary: &RDSummary{
			ID:            id,
			RDNo:          rdNo,
			Title:         title,
			CurrentStage:  curStage,
			CurrentState:  curState,
			NextAction:    next,
			ProgressDone:  done,
			ProgressTotal: total,
			AllPassed:     allPass,
			Summary:       oneLiner(reqBody),
			SourceDir:     filepath.ToSlash(filepath.Join("doc", "rd", filepath.FromSlash(rel))),
			CrStatus:      crStatus,
		},
		Stages:              stages,
		Documents:           docs,
		FeatureIDs:          featureIDs,
		ProgressSummary:     progressSummary,
		ProgressMarkdown:    md,
		RequirementMarkdown: clipRunes(reqBody, 8000),
	}
}

func readCrStatus(path string) string {
	body := strings.TrimSpace(readFile(path))
	if body == "" {
		return ""
	}
	var j struct {
		Status string `json:"status"`
	}
	if err := json.Unmarshal([]byte(body), &j); err != nil {
		return "invalid"
	}
	return j.Status
}

func evaluateStatic(root, dir, reqBody string, docs Documents) ([]*Stage, string, []string) {
	names := workflowNames()
	stages := make([]*Stage, len(names))
	for i, n := range names {
		stages[i] = &Stage{Name: n}
	}
	next := ""
	featureIDs := uniqueF(reqBody)

	blocked := false
	if !docs.Requirement {
		stages[0].State, stages[0].Reason = "未通过", "没有 requirement.md"
		next = "先写 requirement.md，写上功能编号和验收"
		blocked = true
	} else if !strings.Contains(reqBody, "验收") {
		stages[0].State, stages[0].Reason = "未通过", "需求文档没有「验收」"
		next = "在 requirement.md 为功能补上验收"
		blocked = true
	} else if len(featureIDs) == 0 {
		stages[0].State, stages[0].Reason = "未通过", "需求文档没有功能编号"
		next = "在 requirement.md 写上 F01 这类功能编号"
		blocked = true
	} else {
		stages[0].State = "通过"
	}
	if blocked {
		markNotStarted(stages, 1)
		return stages, next, featureIDs
	}

	techBody := ""
	if docs.TechDesign {
		techBody = readFile(filepath.Join(dir, "tech-design.md"))
	}
	if !docs.TechDesign {
		stages[1].State, stages[1].Reason = "未通过", "没有 tech-design.md"
		next = "先写 tech-design.md，并点名需求里的每个功能编号"
		blocked = true
	} else {
		missing := missingF(featureIDs, techBody)
		if len(missing) > 0 {
			stages[1].State = "未通过"
			stages[1].Reason = "技术文档未覆盖 " + strings.Join(missing, " ")
			next = "在 tech-design.md 写上: " + strings.Join(missing, " ")
			blocked = true
		} else {
			stages[1].State = "通过"
		}
	}
	if blocked {
		markNotStarted(stages, 2)
		return stages, next, featureIDs
	}

	progBody := ""
	if docs.Progress {
		progBody = readFile(filepath.Join(dir, "progress.md"))
	}
	if !docs.Progress {
		stages[2].State, stages[2].Reason = "未通过", "没有 progress.md"
		next = "写 progress.md：按每个 F 分组并加任务勾选行"
		blocked = true
	} else {
		gaps := progressGaps(featureIDs, progBody)
		if len(gaps) > 0 {
			stages[2].State = "未通过"
			stages[2].Reason = "progress 缺少按 F 分组的任务勾选: " + strings.Join(gaps, " ")
			next = "在 progress.md 为这些 F 建分组并加 - [ ] 任务"
			blocked = true
		} else {
			stages[2].State = "通过"
		}
	}
	if blocked {
		markNotStarted(stages, 3)
		return stages, next, featureIDs
	}

	envPath := filepath.Join(dir, "workflow.env")
	codePaths, testCmd, releaseCmd, crCmd, crSkip := parseEnv(envPath)
	if !docs.WorkflowEnv {
		stages[3].State, stages[3].Reason = "未通过", "没有 workflow.env"
		next = "在需求目录写 workflow.env，用 code=、test=、release= 声明路径和命令"
		blocked = true
	} else if len(codePaths) == 0 {
		stages[3].State, stages[3].Reason = "未通过", "未配置 code="
		next = "在 workflow.env 增加 code=相对仓库根的路径"
		blocked = true
	} else {
		var missing []string
		for _, p := range codePaths {
			ap := p
			if !filepath.IsAbs(p) {
				ap = resolveRepoPath(root, p)
			}
			if !pathExists(ap) {
				missing = append(missing, p)
			}
		}
		if len(missing) > 0 {
			stages[3].State = "未通过"
			stages[3].Reason = "代码路径不存在: " + strings.Join(missing, " ")
			next = "补上这些文件，或改掉 workflow.env 里的 code="
			blocked = true
		} else {
			stages[3].State = "通过"
		}
	}
	if blocked {
		markNotStarted(stages, 4)
		return stages, next, featureIDs
	}

	crPath := filepath.Join(dir, "cr.json")
	if crSkip {
		stages[4].State = "通过"
		stages[4].Reason = "已配置 cr_skip（静态）"
	} else if fileExists(crPath) {
		st := readCrStatus(crPath)
		if st == "approved" {
			stages[4].State = "通过"
			stages[4].Reason = "cr.json approved（静态）"
		} else {
			stages[4].State = "未通过"
			stages[4].Reason = "cr.json status=" + st + "（需要 approved）"
			next = "将 cr.json status 改为 approved，或配置 cr="
			markNotStarted(stages, 5)
			return stages, next, featureIDs
		}
	} else if strings.TrimSpace(crCmd) != "" {
		stages[4].State = "通过"
		stages[4].Reason = "已配置 cr=（列表未执行）"
	} else {
		stages[4].State = "未通过"
		stages[4].Reason = "无 cr.json 且未配置 cr="
		next = "增加 cr.json 或 cr=；存量可 cr_skip=1"
		markNotStarted(stages, 5)
		return stages, next, featureIDs
	}

	if strings.TrimSpace(testCmd) == "" {
		stages[5].State, stages[5].Reason = "未通过", "未配置 test="
		next = "在 workflow.env 写一条 test=自测命令"
		markNotStarted(stages, 6)
		return stages, next, featureIDs
	}
	stages[5].State = "通过"
	stages[5].Reason = "已配置（列表未执行）"

	if strings.TrimSpace(releaseCmd) == "" {
		stages[6].State, stages[6].Reason = "未通过", "未配置 release="
		next = "在 workflow.env 写一条 release=就绪检查命令（非生产发布）"
		return stages, next, featureIDs
	}
	stages[6].State = "通过"
	stages[6].Reason = "已配置就绪检查（列表未执行）"
	next = "七段文档门禁已就绪（可用「跑门禁」执行测试/部署就绪检查）"
	return stages, next, featureIDs
}

func progressGaps(featureIDs []string, progressBody string) []string {
	if strings.TrimSpace(progressBody) == "" {
		return append([]string{}, featureIDs...)
	}
	parts := strings.Split(progressBody, "## ")
	var sections []string
	if len(parts) > 1 {
		sections = parts[1:]
	}
	var gaps []string
	for _, id := range featureIDs {
		ok := false
		re := regexp.MustCompile(`(^|[^0-9])` + regexp.QuoteMeta(id) + `([^0-9]|$)`)
		for _, sec := range sections {
			nl := strings.Index(sec, "\n")
			title := sec
			body := ""
			if nl >= 0 {
				title = sec[:nl]
				body = sec[nl+1:]
			}
			if !re.MatchString(title) {
				continue
			}
			if hasCheckbox(body) {
				ok = true
				break
			}
		}
		if !ok {
			gaps = append(gaps, id)
		}
	}
	return gaps
}

func hasCheckbox(body string) bool {
	for _, line := range strings.Split(body, "\n") {
		trim := strings.TrimSpace(line)
		if strings.HasPrefix(trim, "- [ ]") || strings.HasPrefix(trim, "- [x]") || strings.HasPrefix(trim, "- [X]") {
			return true
		}
	}
	return false
}

func (s *Service) runGate(root, rel string) (string, error) {
	cli := filepath.Join(root, "futty_golang", "scripts", "delivery_workflow", "src", "cli.ts")
	if !fileExists(cli) {
		cli = filepath.Join(root, "scripts", "delivery_workflow", "src", "cli.ts")
	}
	if !fileExists(cli) {
		return "", fmt.Errorf("找不到 futty_golang/scripts/delivery_workflow/src/cli.ts")
	}
	rdPath := filepath.ToSlash(filepath.Join("doc", "rd", filepath.FromSlash(rel)))
	cmd := exec.Command("npx", "--yes", "tsx", cli, "status", rdPath)
	cmd.Dir = root
	out, err := cmd.CombinedOutput()
	return string(out), err
}

func parseGateText(raw string, fallback []*Stage) ([]*Stage, string) {
	names := workflowNames()
	stages := make([]*Stage, len(names))
	for i, n := range names {
		stages[i] = &Stage{Name: n, State: "未开始"}
	}
	next := ""
	for _, line := range strings.Split(raw, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "下一动作:") {
			next = strings.TrimSpace(strings.TrimPrefix(line, "下一动作:"))
			continue
		}
		for i, n := range names {
			if strings.HasPrefix(line, n) {
				rest := strings.TrimSpace(strings.TrimPrefix(line, n))
				fields := strings.Fields(rest)
				if len(fields) == 0 {
					continue
				}
				stages[i].State = fields[0]
				if len(fields) > 1 {
					stages[i].Reason = strings.Join(fields[1:], " ")
				}
			}
		}
	}
	if next == "" {
		next = "见门禁输出"
		_ = fallback
	}
	return stages, next
}

func currentFromStages(stages []*Stage) (stage, state string, allPass bool) {
	allPass = true
	for _, st := range stages {
		ok := strings.HasPrefix(st.State, "通过")
		if !ok {
			allPass = false
			return st.Name, st.State, false
		}
	}
	return "已完成", "通过", true
}

func markNotStarted(stages []*Stage, from int) {
	for i := from; i < len(stages); i++ {
		stages[i].State = "未开始"
		stages[i].Reason = "上一阶段未通过"
	}
}

func parseEnv(path string) (code []string, test, release, cr string, crSkip bool) {
	body := readFile(path)
	for _, line := range strings.Split(body, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		switch {
		case strings.HasPrefix(line, "code="):
			code = append(code, strings.TrimPrefix(line, "code="))
		case strings.HasPrefix(line, "test="):
			test = strings.TrimPrefix(line, "test=")
		case strings.HasPrefix(line, "release="):
			release = strings.TrimPrefix(line, "release=")
		case strings.HasPrefix(line, "cr="):
			cr = strings.TrimPrefix(line, "cr=")
		case line == "cr_skip=1" || line == "cr_skip=true":
			crSkip = true
		}
	}
	return
}

func uniqueF(body string) []string {
	seen := map[string]struct{}{}
	var out []string
	for _, id := range fIDRe.FindAllString(body, -1) {
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		out = append(out, id)
	}
	sort.Strings(out)
	return out
}

func missingF(ids []string, tech string) []string {
	var missing []string
	for _, id := range ids {
		re := regexp.MustCompile(`(^|[^0-9])` + regexp.QuoteMeta(id) + `([^0-9]|$)`)
		if !re.MatchString(tech) {
			missing = append(missing, id)
		}
	}
	return missing
}

func oneLiner(body string) string {
	for _, line := range strings.Split(body, "\n") {
		if !strings.Contains(line, "|") || !strings.Contains(line, "一句话") {
			continue
		}
		parts := strings.Split(line, "|")
		if len(parts) >= 3 {
			return strings.TrimSpace(parts[2])
		}
	}
	return ""
}

func clipRunes(s string, n int) string {
	if utf8.RuneCountInString(s) <= n {
		return s
	}
	return string([]rune(s)[:n]) + "\n…（已截断）"
}

func firstTitle(body string) string {
	m := titleRe.FindStringSubmatch(body)
	if len(m) < 2 {
		return ""
	}
	t := strings.TrimSpace(m[1])
	t = strings.TrimSuffix(t, "— 产品需求文档（PRD）")
	t = strings.TrimSuffix(t, "— 需求")
	t = strings.TrimSuffix(t, "- 需求")
	t = strings.TrimSpace(t)
	return t
}

func countChecks(md string) (done, total int) {
	for _, line := range strings.Split(md, "\n") {
		trim := strings.TrimSpace(line)
		switch {
		case strings.HasPrefix(trim, "- [x]") || strings.HasPrefix(trim, "- [X]"):
			done++
			total++
		case strings.HasPrefix(trim, "- [ ]"):
			total++
		}
	}
	return
}

func progressOverview(md string) string {
	var parts []string
	for _, line := range strings.Split(md, "\n") {
		if strings.Contains(line, "小需求合计") || strings.Contains(line, "已完成") ||
			strings.Contains(line, "未完成") || strings.Contains(line, "完成率") {
			parts = append(parts, strings.TrimSpace(line))
		}
		if len(parts) >= 4 {
			break
		}
	}
	if len(parts) == 0 {
		done, total := countChecks(md)
		if total > 0 {
			return fmt.Sprintf("勾选进度 %d/%d", done, total)
		}
		return "暂无总览统计"
	}
	return strings.Join(parts, " · ")
}

func hasIndex(dir string) bool {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return false
	}
	for _, e := range entries {
		if !e.IsDir() && strings.HasPrefix(e.Name(), "rd-") && strings.HasSuffix(e.Name(), "-index.md") {
			return true
		}
	}
	return false
}

func fileExists(p string) bool {
	st, err := os.Stat(p)
	return err == nil && !st.IsDir()
}

func pathExists(p string) bool {
	_, err := os.Stat(p)
	return err == nil
}

func readFile(p string) string {
	b, err := os.ReadFile(p)
	if err != nil {
		return ""
	}
	return string(b)
}
