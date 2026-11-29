package codelayer

import "strings"

// Failure 是单个文件读失败或解析失败。
type Failure struct {
	Path   string `json:"path"`
	Reason string `json:"reason"`
}

// External 是不进入分层节点的 import。
type External struct {
	Import    string `json:"import"`
	Kind      string `json:"kind"`
	Violation bool   `json:"violation"`
}

// Node 是一个包或一个 TypeScript 目录节点。
type Node struct {
	ID              string     `json:"id"`
	Name            string     `json:"name"`
	Layer           string     `json:"layer"`
	OutCount        int        `json:"out_count"`
	InCount         int        `json:"in_count"`
	ViolationCount  int        `json:"violation_count"`
	Externals       []External `json:"externals"`
}

// Edge 是一对包之间合成后的内部依赖。
type Edge struct {
	From      string   `json:"from"`
	To        string   `json:"to"`
	Relation  string   `json:"relation"`
	Cycle     bool     `json:"cycle"`
	FileCount int      `json:"file_count"`
	Files     []string `json:"files"`
}

// Layer 是一层里的包。
type Layer struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Nodes []Node `json:"nodes"`
}

// Summary 是层到层的内部边条数。
type Summary struct {
	FromLayer string `json:"from_layer"`
	ToLayer   string `json:"to_layer"`
	Count     int    `json:"count"`
}

// ScanResp 是一次扫描的全部结果。
type ScanResp struct {
	Lang      string    `json:"lang"`
	Project   string    `json:"project"`
	Layers    []Layer   `json:"layers"`
	Edges     []Edge    `json:"edges"`
	Summaries []Summary `json:"summaries"`
	Failures  []Failure `json:"failures"`
}

type bnode struct {
	id       string
	layer    string
	rank     int
	ranked   bool
	external map[string]External
}

type graph struct {
	nodes    map[string]*bnode
	edges    map[[2]string]map[string]struct{}
	failures []Failure
	order    []string
}

func newGraph(order []string) *graph {
	return &graph{
		nodes: map[string]*bnode{},
		edges: map[[2]string]map[string]struct{}{},
		order: order,
	}
}

func (g *graph) ensure(id, layer string, rank int, ranked bool) *bnode {
	if n, ok := g.nodes[id]; ok {
		return n
	}
	n := &bnode{
		id:       id,
		layer:    layer,
		rank:     rank,
		ranked:   ranked,
		external: map[string]External{},
	}
	g.nodes[id] = n
	return n
}

func (g *graph) addEdge(from, to, file string) {
	if from == "" || to == "" || from == to {
		return
	}
	key := [2]string{from, to}
	set, ok := g.edges[key]
	if !ok {
		set = map[string]struct{}{}
		g.edges[key] = set
	}
	set[file] = struct{}{}
}

func (g *graph) addExternal(id string, ext External) {
	n := g.nodes[id]
	if n == nil {
		return
	}
	if prev, ok := n.external[ext.Import]; ok {
		if ext.Violation {
			prev.Violation = true
		}
		n.external[ext.Import] = prev
		return
	}
	n.external[ext.Import] = ext
}

func (g *graph) fail(path, reason string) {
	reason = strings.TrimSpace(reason)
	if i := strings.IndexByte(reason, '\n'); i >= 0 {
		reason = reason[:i]
	}
	if len(reason) > 200 {
		reason = reason[:200]
	}
	g.failures = append(g.failures, Failure{Path: path, Reason: reason})
}

func classifyGo(id string) (layer string, rank int, ranked bool) {
	p := id
	switch {
	case p == "utils" || strings.HasPrefix(p, "utils/") ||
		p == "logger" || strings.HasPrefix(p, "logger/") ||
		p == "context" || strings.HasPrefix(p, "context/") ||
		p == "global" || strings.HasPrefix(p, "global/") ||
		p == "infra/utils" || strings.HasPrefix(p, "infra/utils/") ||
		p == "infra/logger" || strings.HasPrefix(p, "infra/logger/") ||
		p == "infra/context" || strings.HasPrefix(p, "infra/context/") ||
		p == "infra/global" || strings.HasPrefix(p, "infra/global/"):
		return layerCross, 0, false
	case p == "infra/db" || strings.HasPrefix(p, "infra/db/") ||
		p == "infra/cache" || strings.HasPrefix(p, "infra/cache/") ||
		p == "infra/rpc" || strings.HasPrefix(p, "infra/rpc/") ||
		p == "infra/sqlkit" || strings.HasPrefix(p, "infra/sqlkit/") ||
		p == "infra/models" || strings.HasPrefix(p, "infra/models/") ||
		p == "repo" || strings.HasPrefix(p, "repo/") || strings.Contains(p, "/repo/"):
		return layerRepo, 5, true
	case p == "service" || strings.HasPrefix(p, "service/") || strings.Contains(p, "/service/"):
		return layerService, 4, true
	case strings.Contains(p, "/handler/") || strings.Contains(p, "/controller/handler"):
		return layerHandler, 3, true
	case strings.Contains(p, "/controller/middleware") || strings.Contains(p, "/controller/views"):
		return layerSide, 3, true
	case p == "actions" || strings.HasPrefix(p, "actions/"):
		return layerActions, 1, true
	case p == "application" || strings.HasPrefix(p, "application/"):
		return layerApp, 2, true
	case p == "main":
		return layerEntry, 0, true
	default:
		return layerUnknown, 0, false
	}
}

func relation(from, to *bnode) string {
	if from.layer == layerUnknown || to.layer == layerUnknown {
		return relViolation
	}
	if to.layer == layerCross {
		if from.layer == layerCross {
			return relSame
		}
		return relAllow
	}
	if from.layer == layerCross {
		return relViolation
	}
	if banned(from.layer, to.layer) {
		return relViolation
	}
	if (from.layer == layerConfig && to.layer == layerUtil) || (from.layer == layerUtil && to.layer == layerConfig) {
		return relViolation
	}
	if !from.ranked || !to.ranked {
		return relViolation
	}
	if from.rank < to.rank {
		return relAllow
	}
	if from.rank == to.rank {
		return relSame
	}
	return relViolation
}

func banned(from, to string) bool {
	switch from {
	case layerHandler:
		return to == layerRepo
	case layerService:
		switch to {
		case layerEntry, layerActions, layerApp, layerHandler, layerSide:
			return true
		}
	case layerRepo:
		switch to {
		case layerEntry, layerActions, layerApp, layerHandler, layerSide, layerService:
			return true
		}
	case layerSide:
		switch to {
		case layerEntry, layerActions, layerApp, layerHandler:
			return true
		}
	}
	return false
}

func ginAllowed(layer string) bool {
	switch layer {
	case layerEntry, layerApp, layerHandler, layerSide:
		return true
	default:
		return false
	}
}
