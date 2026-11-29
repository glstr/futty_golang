package codelayer

import "sort"

func (g *graph) finish() *ScanResp {
	edges := make([]Edge, 0, len(g.edges))
	for key, files := range g.edges {
		from := g.nodes[key[0]]
		to := g.nodes[key[1]]
		if from == nil || to == nil {
			continue
		}
		list := make([]string, 0, len(files))
		for f := range files {
			list = append(list, f)
		}
		sort.Strings(list)
		edges = append(edges, Edge{
			From:      key[0],
			To:        key[1],
			Relation:  relation(from, to),
			FileCount: len(list),
			Files:     list,
		})
	}
	markCycles(edges)
	sort.Slice(edges, func(i, j int) bool {
		if edges[i].From != edges[j].From {
			return edges[i].From < edges[j].From
		}
		return edges[i].To < edges[j].To
	})

	out := map[string]int{}
	in := map[string]int{}
	violOut := map[string]int{}
	for _, e := range edges {
		out[e.From]++
		in[e.To]++
		if e.Relation == relViolation {
			violOut[e.From]++
		}
	}

	byLayer := map[string][]Node{}
	for _, n := range g.nodes {
		ext := make([]External, 0, len(n.external))
		ev := 0
		for _, e := range n.external {
			ext = append(ext, e)
			if e.Violation {
				ev++
			}
		}
		sort.Slice(ext, func(i, j int) bool { return ext[i].Import < ext[j].Import })
		byLayer[n.layer] = append(byLayer[n.layer], Node{
			ID:             n.id,
			Name:           n.id,
			Layer:          n.layer,
			OutCount:       out[n.id],
			InCount:        in[n.id],
			ViolationCount: violOut[n.id] + ev,
			Externals:      ext,
		})
	}

	order := append([]string{}, g.order...)
	if len(byLayer[layerUnknown]) > 0 {
		order = append(order, layerUnknown)
	}
	layers := make([]Layer, 0, len(order))
	for _, id := range order {
		nodes := byLayer[id]
		if nodes == nil {
			nodes = []Node{}
		}
		sort.Slice(nodes, func(i, j int) bool { return nodes[i].ID < nodes[j].ID })
		layers = append(layers, Layer{ID: id, Title: id, Nodes: nodes})
	}

	sumCount := map[[2]string]int{}
	for _, e := range edges {
		from := g.nodes[e.From]
		to := g.nodes[e.To]
		if from == nil || to == nil {
			continue
		}
		sumCount[[2]string{from.layer, to.layer}]++
	}
	summaries := make([]Summary, 0, len(sumCount))
	for k, c := range sumCount {
		summaries = append(summaries, Summary{FromLayer: k[0], ToLayer: k[1], Count: c})
	}
	sort.Slice(summaries, func(i, j int) bool {
		if summaries[i].FromLayer != summaries[j].FromLayer {
			return summaries[i].FromLayer < summaries[j].FromLayer
		}
		return summaries[i].ToLayer < summaries[j].ToLayer
	})

	failures := g.failures
	if failures == nil {
		failures = []Failure{}
	}
	sort.Slice(failures, func(i, j int) bool {
		if failures[i].Path != failures[j].Path {
			return failures[i].Path < failures[j].Path
		}
		return failures[i].Reason < failures[j].Reason
	})
	if edges == nil {
		edges = []Edge{}
	}
	return &ScanResp{
		Layers:    layers,
		Edges:     edges,
		Summaries: summaries,
		Failures:  failures,
	}
}

func markCycles(edges []Edge) {
	index := 0
	stack := []string{}
	on := map[string]bool{}
	idx := map[string]int{}
	low := map[string]int{}
	comp := map[string]int{}
	compN := 0
	next := map[string][]string{}
	nodes := map[string]struct{}{}
	for i := range edges {
		next[edges[i].From] = append(next[edges[i].From], edges[i].To)
		nodes[edges[i].From] = struct{}{}
		nodes[edges[i].To] = struct{}{}
	}
	var visit func(string)
	visit = func(v string) {
		idx[v] = index
		low[v] = index
		index++
		stack = append(stack, v)
		on[v] = true
		for _, w := range next[v] {
			if _, seen := idx[w]; !seen {
				visit(w)
				if low[w] < low[v] {
					low[v] = low[w]
				}
			} else if on[w] && idx[w] < low[v] {
				low[v] = idx[w]
			}
		}
		if low[v] == idx[v] {
			compN++
			for {
				n := len(stack) - 1
				w := stack[n]
				stack = stack[:n]
				on[w] = false
				comp[w] = compN
				if w == v {
					break
				}
			}
		}
	}
	names := make([]string, 0, len(nodes))
	for n := range nodes {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		if _, seen := idx[n]; !seen {
			visit(n)
		}
	}
	size := map[int]int{}
	for _, c := range comp {
		size[c]++
	}
	for i := range edges {
		c := comp[edges[i].From]
		if c != 0 && c == comp[edges[i].To] && size[c] > 1 {
			edges[i].Cycle = true
		}
	}
}
