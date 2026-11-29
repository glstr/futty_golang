package formula

import (
	"fmt"
	"regexp"
	"strings"
	"unicode"
)

const (
	RelSame     = "same"
	RelOpposite = "opposite"
	RelComplex  = "complex"

	maxExprLen  = 16000
	maxASTNodes = 128
	maxDepth    = 32
	maxFormulas = 64
)

type RelationNode struct {
	ID    string `json:"id"`
	Label string `json:"label"`
}

type RelationEdge struct {
	From     string `json:"from"`
	To       string `json:"to"`
	Relation string `json:"relation"`
}

type RelationGraph struct {
	Nodes     []RelationNode `json:"nodes"`
	Edges     []RelationEdge `json:"edges"`
	Output    string         `json:"output"`
	Outputs   []string       `json:"outputs,omitempty"`
	Formulas  []string       `json:"formulas,omitempty"`
	Footnote  string         `json:"footnote"`
}

var callIdentRe = regexp.MustCompile(`([A-Za-z_][A-Za-z0-9_]*)\(([A-Za-z_][A-Za-z0-9_]*)\)`)

type ParseResult struct {
	Normalized string
	OutputVar  string
	Graph      RelationGraph
}

type sense int

const (
	senseZero sense = iota
	sensePos
	senseNeg
	senseComplex
)

type nodeKind int

const (
	nkNum nodeKind = iota
	nkIdent
	nkUnary
	nkBinary
)

type astNode struct {
	Kind  nodeKind
	Value float64
	Name  string
	Op    byte
	Left  *astNode
	Right *astNode
}

type parser struct {
	s     string
	i     int
	nodes int
}

func normalizeLine(raw string) (string, error) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return "", fmt.Errorf("公式不能为空")
	}
	if i := strings.IndexByte(s, '#'); i >= 0 {
		s = strings.TrimSpace(s[:i])
	}
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		switch r {
		case '×', '·', '⋅':
			b.WriteByte('*')
		case '÷':
			b.WriteByte('/')
		case '＾', 'ˆ':
			b.WriteByte('^')
		case '（':
			b.WriteByte('(')
		case '）':
			b.WriteByte(')')
		case '＝':
			b.WriteByte('=')
		case '－', '—', '–':
			b.WriteByte('-')
		case '＋':
			b.WriteByte('+')
		case '$':
			continue
		default:
			if unicode.IsSpace(r) {
				continue
			}
			b.WriteRune(r)
		}
	}
	out := callIdentRe.ReplaceAllString(b.String(), "${1}_${2}")
	if out == "" {
		return "", fmt.Errorf("公式不能为空")
	}
	return out, nil
}

func NormalizeExpression(raw string) (string, error) {
	out, err := normalizeLine(raw)
	if err != nil {
		return "", err
	}
	if len(out) > maxExprLen {
		return "", fmt.Errorf("公式最长 %d 字符", maxExprLen)
	}
	return out, nil
}

func expandChainEquals(line string) []string {
	parts := strings.Split(line, "=")
	if len(parts) <= 2 {
		return []string{line}
	}
	rhs := parts[len(parts)-1]
	out := make([]string, 0, len(parts)-1)
	for _, lhs := range parts[:len(parts)-1] {
		if lhs == "" {
			continue
		}
		out = append(out, lhs+"="+rhs)
	}
	return out
}

func parseOneEquation(norm, outputHint string) (*ParseResult, error) {
	eq := strings.IndexByte(norm, '=')
	if eq < 0 {
		return nil, fmt.Errorf("公式必须包含等号，例如 F=m*a")
	}
	if strings.IndexByte(norm[eq+1:], '=') >= 0 {
		parts := expandChainEquals(norm)
		return parseOneEquation(parts[0], outputHint)
	}
	lhs := norm[:eq]
	rhs := norm[eq+1:]
	if lhs == "" || rhs == "" {
		return nil, fmt.Errorf("等号左右都不能为空")
	}

	p := &parser{s: lhs}
	lhsNode, err := p.parseExpr(0)
	if err != nil {
		return nil, fmt.Errorf("左侧解析失败: %w", err)
	}
	if p.i != len(p.s) {
		return nil, fmt.Errorf("左侧有无法识别的内容")
	}

	output := strings.TrimSpace(outputHint)
	if output == "" {
		if lhsNode.Kind != nkIdent {
			return nil, fmt.Errorf("请指定输出变量，或让等号左侧为单个变量名")
		}
		output = lhsNode.Name
	} else if !isIdent(output) {
		return nil, fmt.Errorf("输出变量名不合法")
	}

	p2 := &parser{s: rhs}
	rhsNode, err := p2.parseExpr(0)
	if err != nil {
		return nil, fmt.Errorf("右侧解析失败: %w", err)
	}
	if p2.i != len(p2.s) {
		return nil, fmt.Errorf("右侧有无法识别的内容")
	}
	if p.nodes+p2.nodes > maxASTNodes {
		return nil, fmt.Errorf("公式过于复杂")
	}

	vars := map[string]struct{}{}
	collectIdents(rhsNode, vars)

	graph := RelationGraph{
		Nodes:    make([]RelationNode, 0, len(vars)+1),
		Edges:    make([]RelationEdge, 0, len(vars)),
		Output:   output,
		Outputs:  []string{output},
		Formulas: []string{lhs + "=" + rhs},
		Footnote: "乘法/幂次的同向判定默认假设变量取正实数。多公式时共享变量会连成关系网。",
	}
	seenNode := map[string]struct{}{}
	addNode := func(name string) {
		if _, ok := seenNode[name]; ok {
			return
		}
		seenNode[name] = struct{}{}
		graph.Nodes = append(graph.Nodes, RelationNode{ID: name, Label: name})
	}
	addNode(output)
	for v := range vars {
		if v == output {
			continue
		}
		addNode(v)
		rel := senseToRel(senseOf(rhsNode, v))
		if rel == "" {
			continue
		}
		graph.Edges = append(graph.Edges, RelationEdge{From: v, To: output, Relation: rel})
	}

	return &ParseResult{
		Normalized: lhs + "=" + rhs,
		OutputVar:  output,
		Graph:      graph,
	}, nil
}

// ParseFormula 支持多行公式组（换行或分号分隔）。
func ParseFormula(raw, outputHint string) (*ParseResult, error) {
	if strings.TrimSpace(raw) == "" {
		return nil, fmt.Errorf("公式不能为空")
	}
	if len(raw) > maxExprLen {
		return nil, fmt.Errorf("公式最长 %d 字符", maxExprLen)
	}

	raw = strings.ReplaceAll(raw, ";", "\n")
	lines := strings.Split(raw, "\n")
	var units []*ParseResult
	seenOut := map[string]int{}

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		norm, err := normalizeLine(line)
		if err != nil {
			return nil, err
		}
		for _, eq := range expandChainEquals(norm) {
			one, err := parseOneEquation(eq, "")
			if err != nil {
				return nil, fmt.Errorf("%s: %w", line, err)
			}
			if idx, ok := seenOut[one.OutputVar]; ok {
				units[idx] = one
			} else {
				seenOut[one.OutputVar] = len(units)
				units = append(units, one)
			}
			if len(units) > maxFormulas {
				return nil, fmt.Errorf("公式条数最多 %d", maxFormulas)
			}
		}
	}
	if len(units) == 0 {
		return nil, fmt.Errorf("至少需要一条公式")
	}
	if len(units) == 1 {
		if outputHint != "" {
			one, err := parseOneEquation(units[0].Normalized, outputHint)
			if err != nil {
				return nil, err
			}
			return one, nil
		}
		return units[0], nil
	}

	merged := RelationGraph{
		Nodes:    nil,
		Edges:    nil,
		Output:   units[0].OutputVar,
		Outputs:  make([]string, 0, len(units)),
		Formulas: make([]string, 0, len(units)),
		Footnote: "多公式组：箭头表示自变量→产出；共享变量形成跨公式关系网。",
	}
	seenNode := map[string]struct{}{}
	addNode := func(name string) {
		if _, ok := seenNode[name]; ok {
			return
		}
		seenNode[name] = struct{}{}
		merged.Nodes = append(merged.Nodes, RelationNode{ID: name, Label: name})
	}
	norms := make([]string, 0, len(units))
	for _, u := range units {
		merged.Outputs = append(merged.Outputs, u.OutputVar)
		merged.Formulas = append(merged.Formulas, u.Normalized)
		norms = append(norms, u.Normalized)
		for _, n := range u.Graph.Nodes {
			addNode(n.ID)
		}
		merged.Edges = append(merged.Edges, u.Graph.Edges...)
	}
	return &ParseResult{
		Normalized: strings.Join(norms, "\n"),
		OutputVar:  units[0].OutputVar,
		Graph:      merged,
	}, nil
}

func isIdent(s string) bool {
	if s == "" {
		return false
	}
	for i, r := range s {
		if i == 0 {
			if !(unicode.IsLetter(r) || r == '_') {
				return false
			}
			continue
		}
		if !(unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_') {
			return false
		}
	}
	return true
}

func collectIdents(n *astNode, out map[string]struct{}) {
	if n == nil {
		return
	}
	switch n.Kind {
	case nkIdent:
		out[n.Name] = struct{}{}
	case nkUnary:
		collectIdents(n.Left, out)
	case nkBinary:
		collectIdents(n.Left, out)
		collectIdents(n.Right, out)
	}
}

func senseToRel(s sense) string {
	switch s {
	case sensePos:
		return RelSame
	case senseNeg:
		return RelOpposite
	case senseComplex:
		return RelComplex
	default:
		return ""
	}
}

func negateSense(s sense) sense {
	switch s {
	case sensePos:
		return senseNeg
	case senseNeg:
		return sensePos
	default:
		return s
	}
}

func addSense(a, b sense) sense {
	if a == senseComplex || b == senseComplex {
		return senseComplex
	}
	if a == senseZero {
		return b
	}
	if b == senseZero {
		return a
	}
	if a == b {
		return a
	}
	return senseComplex
}

func mulSense(a, b sense) sense {
	// Assume other factor is positive when one side is independent of x.
	if a == senseZero {
		return b
	}
	if b == senseZero {
		return a
	}
	if a == senseComplex || b == senseComplex {
		return senseComplex
	}
	// both depend on x under positive assumption → complex
	return senseComplex
}

func senseOf(n *astNode, x string) sense {
	if n == nil {
		return senseZero
	}
	switch n.Kind {
	case nkNum:
		return senseZero
	case nkIdent:
		if n.Name == x {
			return sensePos
		}
		return senseZero
	case nkUnary:
		return negateSense(senseOf(n.Left, x))
	case nkBinary:
		sl := senseOf(n.Left, x)
		sr := senseOf(n.Right, x)
		switch n.Op {
		case '+':
			return addSense(sl, sr)
		case '-':
			return addSense(sl, negateSense(sr))
		case '*':
			return mulSense(sl, sr)
		case '/':
			if sl != senseZero && sr != senseZero {
				return senseComplex
			}
			if sl != senseZero {
				return sl
			}
			if sr != senseZero {
				return negateSense(sr)
			}
			return senseZero
		case '^':
			if sr != senseZero {
				return senseComplex
			}
			return sl
		}
	}
	return senseComplex
}

func (p *parser) peek() byte {
	if p.i >= len(p.s) {
		return 0
	}
	return p.s[p.i]
}

func (p *parser) bump() byte {
	if p.i >= len(p.s) {
		return 0
	}
	ch := p.s[p.i]
	p.i++
	return ch
}

func (p *parser) alloc(n *astNode) (*astNode, error) {
	p.nodes++
	if p.nodes > maxASTNodes {
		return nil, fmt.Errorf("公式过于复杂")
	}
	return n, nil
}

func (p *parser) parseExpr(depth int) (*astNode, error) {
	if depth > maxDepth {
		return nil, fmt.Errorf("括号嵌套过深")
	}
	left, err := p.parseTerm(depth)
	if err != nil {
		return nil, err
	}
	for {
		op := p.peek()
		if op != '+' && op != '-' {
			break
		}
		p.bump()
		right, err := p.parseTerm(depth)
		if err != nil {
			return nil, err
		}
		left, err = p.alloc(&astNode{Kind: nkBinary, Op: op, Left: left, Right: right})
		if err != nil {
			return nil, err
		}
	}
	return left, nil
}

func (p *parser) parseTerm(depth int) (*astNode, error) {
	left, err := p.parsePower(depth)
	if err != nil {
		return nil, err
	}
	for {
		op := p.peek()
		if op != '*' && op != '/' {
			break
		}
		p.bump()
		right, err := p.parsePower(depth)
		if err != nil {
			return nil, err
		}
		left, err = p.alloc(&astNode{Kind: nkBinary, Op: op, Left: left, Right: right})
		if err != nil {
			return nil, err
		}
	}
	return left, nil
}

func (p *parser) parsePower(depth int) (*astNode, error) {
	left, err := p.parseUnary(depth)
	if err != nil {
		return nil, err
	}
	if p.peek() == '^' {
		p.bump()
		right, err := p.parseUnary(depth)
		if err != nil {
			return nil, err
		}
		return p.alloc(&astNode{Kind: nkBinary, Op: '^', Left: left, Right: right})
	}
	return left, nil
}

func (p *parser) parseUnary(depth int) (*astNode, error) {
	if p.peek() == '-' {
		p.bump()
		inner, err := p.parseUnary(depth)
		if err != nil {
			return nil, err
		}
		return p.alloc(&astNode{Kind: nkUnary, Op: '-', Left: inner})
	}
	return p.parsePrimary(depth)
}

func (p *parser) parsePrimary(depth int) (*astNode, error) {
	ch := p.peek()
	if ch == 0 {
		return nil, fmt.Errorf("表达式不完整")
	}
	if ch == '(' {
		p.bump()
		n, err := p.parseExpr(depth + 1)
		if err != nil {
			return nil, err
		}
		if p.bump() != ')' {
			return nil, fmt.Errorf("缺少右括号")
		}
		return n, nil
	}
	if unicode.IsDigit(rune(ch)) || ch == '.' {
		return p.parseNumber()
	}
	if unicode.IsLetter(rune(ch)) || ch == '_' {
		return p.parseIdent()
	}
	return nil, fmt.Errorf("无法识别的字符 '%c'", ch)
}

func (p *parser) parseNumber() (*astNode, error) {
	start := p.i
	for {
		ch := p.peek()
		if unicode.IsDigit(rune(ch)) || ch == '.' {
			p.bump()
			continue
		}
		break
	}
	lit := p.s[start:p.i]
	if lit == "." || strings.Count(lit, ".") > 1 {
		return nil, fmt.Errorf("数字格式错误")
	}
	return p.alloc(&astNode{Kind: nkNum})
}

func (p *parser) parseIdent() (*astNode, error) {
	start := p.i
	for {
		ch := p.peek()
		if ch == 0 {
			break
		}
		r := rune(ch)
		if unicode.IsLetter(r) || unicode.IsDigit(r) || ch == '_' {
			p.bump()
			continue
		}
		break
	}
	name := p.s[start:p.i]
	if !isIdent(name) {
		return nil, fmt.Errorf("变量名不合法")
	}
	return p.alloc(&astNode{Kind: nkIdent, Name: name})
}
