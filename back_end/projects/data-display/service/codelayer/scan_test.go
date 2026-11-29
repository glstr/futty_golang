package codelayer

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRelation(t *testing.T) {
	h := &bnode{layer: layerHandler, rank: 3, ranked: true}
	svc := &bnode{layer: layerService, rank: 4, ranked: true}
	repo := &bnode{layer: layerRepo, rank: 5, ranked: true}
	cross := &bnode{layer: layerCross, ranked: false}
	page := &bnode{layer: layerPage, rank: 1, ranked: true}
	comp := &bnode{layer: layerComp, rank: 2, ranked: true}
	cfg := &bnode{layer: layerConfig, rank: 3, ranked: true}
	util := &bnode{layer: layerUtil, rank: 3, ranked: true}
	side := &bnode{layer: layerSide, rank: 3, ranked: true}
	unk := &bnode{layer: layerUnknown, ranked: false}

	if relation(h, svc) != relAllow {
		t.Fatal("handler → service 应为允许")
	}
	if relation(svc, svc) != relSame {
		t.Fatal("service → service 应为同层")
	}
	if relation(h, repo) != relViolation {
		t.Fatal("handler → repo 应为违规")
	}
	if relation(svc, cross) != relAllow {
		t.Fatal("service → 横切 应为允许")
	}
	if relation(cross, svc) != relViolation {
		t.Fatal("横切 → service 应为违规")
	}
	if relation(side, h) != relViolation {
		t.Fatal("旁路 → handler 应为违规")
	}
	if relation(page, comp) != relAllow {
		t.Fatal("页面 → 共享组件 应为允许")
	}
	if relation(comp, page) != relViolation {
		t.Fatal("共享组件 → 页面 应为违规")
	}
	if relation(cfg, util) != relViolation || relation(util, cfg) != relViolation {
		t.Fatal("配置与工具互相依赖应为违规")
	}
	if relation(unk, svc) != relViolation {
		t.Fatal("未归层相关边应为违规")
	}
}

func TestExtractTSImports(t *testing.T) {
	src := `
// import { fake } from './no'
import { a } from './local'
import {
  b,
} from '../config/api'
import type { T } from './types'
import './side.css'
export { c } from './out'
/* import { x } from './cmt' */
`
	got, err := extractTSImports(src)
	if err != nil {
		t.Fatal(err)
	}
	joined := strings.Join(got, ",")
	for _, want := range []string{"./local", "../config/api", "./types", "./side.css", "./out"} {
		if !strings.Contains(joined, want) {
			t.Fatalf("缺少 %s，实际 %v", want, got)
		}
	}
	if strings.Contains(joined, "./no") || strings.Contains(joined, "./cmt") {
		t.Fatalf("注释里的 import 被计入: %v", got)
	}
	if _, err := extractTSImports("import { a } from '"); err == nil {
		t.Fatal("未闭合字符串应失败")
	}
}

func TestBrokenGoFileDoesNotHideOtherPackage(t *testing.T) {
	root := t.TempDir()
	okDir := filepath.Join(root, "back_end", "service", "ok")
	badDir := filepath.Join(root, "back_end", "service", "bad")
	if err := os.MkdirAll(okDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(badDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(okDir, "ok.go"), []byte("package ok\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(badDir, "bad.go"), []byte("package bad\nimport (\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	resp, err := ScanRoot(root, "go", "")
	if err != nil {
		t.Fatal(err)
	}
	if !hasNode(resp, "service/ok") {
		t.Fatal("解析失败后 service/ok 应仍在")
	}
	found := false
	for _, f := range resp.Failures {
		if strings.HasSuffix(f.Path, "service/bad/bad.go") && f.Reason != "" {
			found = true
		}
	}
	if !found {
		t.Fatalf("失败列表应包含坏文件: %+v", resp.Failures)
	}
}

func TestCycleFlag(t *testing.T) {
	root := t.TempDir()
	a := filepath.Join(root, "back_end", "service", "a")
	b := filepath.Join(root, "back_end", "service", "b")
	os.MkdirAll(a, 0o755)
	os.MkdirAll(b, 0o755)
	write := func(p, body string) {
		t.Helper()
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write(filepath.Join(a, "a.go"), "package a\nimport _ \"github.com/glstr/futty_golang/back_end/service/b\"\n")
	write(filepath.Join(b, "b.go"), "package b\nimport _ \"github.com/glstr/futty_golang/back_end/service/a\"\n")
	resp, err := ScanRoot(root, "go", "")
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, e := range resp.Edges {
		if e.Cycle {
			n++
			if e.Relation != relSame {
				t.Fatalf("同层环的 relation=%s", e.Relation)
			}
		}
	}
	if n != 2 {
		t.Fatalf("环上应有 2 条边，实际 %d", n)
	}
}

func TestScanWorkspace(t *testing.T) {
	root, err := findRepo(t)
	if err != nil {
		t.Fatal(err)
	}
	goResp, err := ScanRoot(root, "go", "")
	if err != nil {
		t.Fatal(err)
	}
	assertLayer(t, goResp, "main", layerEntry)
	assertLayer(t, goResp, "actions", layerActions)
	assertLayer(t, goResp, "application/snow_world", layerApp)
	assertLayer(t, goResp, "projects/baby-journal/handler/identity", layerHandler)
	assertLayer(t, goResp, "application/snow_world/controller/middleware", layerSide)
	assertLayer(t, goResp, "projects/baby-journal/service/identity", layerService)
	assertLayer(t, goResp, "projects/baby-journal/repo/identity", layerRepo)
	assertLayer(t, goResp, "infra/utils", layerCross)

	e := findEdge(goResp, "projects/baby-journal/handler/identity", "projects/baby-journal/service/identity")
	if e == nil || e.Relation != relAllow {
		t.Fatalf("handler/identity → projects/baby-journal/service/identity: %+v", e)
	}
	if !hasFileSuffix(e.Files, "baby.go") {
		t.Fatalf("应看到 baby.go: %v", e.Files)
	}
	same := findEdge(goResp, "projects/baby-journal/service/identity", "projects/common/service/svcerr")
	if same == nil || same.Relation != relSame {
		t.Fatalf("同层边: %+v", same)
	}
	// AC-15：projects/baby-journal/service/identity 被 handler 依赖，并依赖 svcerr
	if e == nil || same == nil {
		t.Fatal("projects/baby-journal/service/identity 详情所需的入边/出边缺失")
	}
	utils := findNode(goResp, "infra/utils")
	if utils == nil || !hasViolatingExternal(utils, "github.com/gin-gonic/gin") {
		t.Fatalf("infra/utils 应把 gin 标为违规: %+v", utils)
	}
	if !summaryAtLeast(goResp, layerHandler, layerService, 1) {
		t.Fatal("handler → service 汇总至少为 1")
	}
	for _, n := range allNodes(goResp) {
		if n.ID == "gin" || n.ID == "react" {
			t.Fatalf("外部包不应成为节点 %s", n.ID)
		}
	}

	snow, err := ScanRoot(root, "ts", "snow_world")
	if err != nil {
		t.Fatal(err)
	}
	assertLayer(t, snow, "入口", layerEntry)
	assertLayer(t, snow, "pages/Timeline", layerPage)
	assertLayer(t, snow, "components/Navbar", layerComp)
	assertLayer(t, snow, "config", layerConfig)
	assertLayer(t, snow, "utils", layerUtil)
	assertLayer(t, snow, "utils/baby-growth", layerUtil)
	if findNode(snow, "components/RecordComposer") != nil {
		t.Fatal("页面私有组件不应出现在共享组件层")
	}
	if findEdge(snow, "pages/Timeline", "pages/Timeline") != nil {
		t.Fatal("页面内部引用不应成为边")
	}
	toCfg := findEdge(snow, "pages/Timeline", "config")
	toUtil := findEdge(snow, "pages/Timeline", "utils/baby-growth")
	if toCfg == nil || toCfg.Relation != relAllow || toUtil == nil || toUtil.Relation != relAllow {
		t.Fatalf("Timeline 向外的允许边 cfg=%+v util=%+v", toCfg, toUtil)
	}
	nav := findNode(snow, "components/Navbar")
	if nav == nil || hasViolatingExternal(nav, "react") || !hasExternal(nav, "react") || !hasExternal(nav, "react-router-dom") {
		t.Fatalf("Navbar 外部依赖: %+v", nav)
	}

	hub, err := ScanRoot(root, "ts", "drama_walker")
	if err != nil {
		t.Fatal(err)
	}
	if findNode(hub, "pages/Timeline") != nil {
		t.Fatal("drama_walker 不应含 pages/Timeline")
	}
	if findNode(hub, "pages/Home") == nil {
		t.Fatal("drama_walker 应含 pages/Home")
	}
	if _, err := ScanRoot(root, "ts", "nope"); err == nil {
		t.Fatal("非法工程应拒绝")
	}
}

func findRepo(t *testing.T) (string, error) {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		if st, err := os.Stat(filepath.Join(dir, "back_end", "go.mod")); err == nil && !st.IsDir() {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("找不到仓库根")
		}
		dir = parent
	}
}

func assertLayer(t *testing.T, resp *ScanResp, id, layer string) {
	t.Helper()
	n := findNode(resp, id)
	if n == nil || n.Layer != layer {
		t.Fatalf("%s 层=%s，节点=%+v", id, layer, n)
	}
}

func findNode(resp *ScanResp, id string) *Node {
	for i := range resp.Layers {
		for j := range resp.Layers[i].Nodes {
			if resp.Layers[i].Nodes[j].ID == id {
				return &resp.Layers[i].Nodes[j]
			}
		}
	}
	return nil
}

func hasNode(resp *ScanResp, id string) bool { return findNode(resp, id) != nil }

func allNodes(resp *ScanResp) []Node {
	var out []Node
	for _, l := range resp.Layers {
		out = append(out, l.Nodes...)
	}
	return out
}

func findEdge(resp *ScanResp, from, to string) *Edge {
	for i := range resp.Edges {
		if resp.Edges[i].From == from && resp.Edges[i].To == to {
			return &resp.Edges[i]
		}
	}
	return nil
}

func hasFileSuffix(files []string, suf string) bool {
	for _, f := range files {
		if strings.HasSuffix(f, suf) {
			return true
		}
	}
	return false
}

func hasExternal(n *Node, imp string) bool {
	for _, e := range n.Externals {
		if e.Import == imp {
			return true
		}
	}
	return false
}

func hasViolatingExternal(n *Node, imp string) bool {
	for _, e := range n.Externals {
		if e.Import == imp && e.Violation {
			return true
		}
	}
	return false
}

func summaryAtLeast(resp *ScanResp, from, to string, n int) bool {
	for _, s := range resp.Summaries {
		if s.FromLayer == from && s.ToLayer == to && s.Count >= n {
			return true
		}
	}
	return false
}
