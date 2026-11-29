package codelayer

import (
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

func scanGo(root string) (*ScanResp, error) {
	g := newGraph([]string{layerEntry, layerActions, layerApp, layerHandler, layerSide, layerService, layerRepo, layerCross})
	base := filepath.Join(root, "back_end")
	info, err := os.Stat(base)
	if err != nil || !info.IsDir() {
		g.fail("back_end", "找不到 back_end 目录")
		return g.finish(), nil
	}
	err = filepath.WalkDir(base, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			rel := relFrom(root, path)
			g.fail(rel, walkErr.Error())
			return nil
		}
		if d.IsDir() {
			switch d.Name() {
			case "vendor", "node_modules", ".git":
				return filepath.SkipDir
			}
			return nil
		}
		name := d.Name()
		if !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			return nil
		}
		relBase, err := filepath.Rel(base, path)
		if err != nil {
			g.fail(relFrom(root, path), err.Error())
			return nil
		}
		relBase = filepath.ToSlash(relBase)
		dir := filepath.ToSlash(filepath.Dir(relBase))
		id := dir
		if dir == "." {
			id = "main"
		}
		layer, rank, ranked := classifyGo(id)
		g.ensure(id, layer, rank, ranked)
		repoRel := filepath.ToSlash(filepath.Join("back_end", relBase))
		src, err := os.ReadFile(path)
		if err != nil {
			g.fail(repoRel, err.Error())
			return nil
		}
		fset := token.NewFileSet()
		file, err := parser.ParseFile(fset, path, src, parser.ImportsOnly)
		if err != nil {
			g.fail(repoRel, err.Error())
			return nil
		}
		for _, imp := range file.Imports {
			p, err := strconv.Unquote(imp.Path.Value)
			if err != nil {
				g.fail(repoRel, err.Error())
				continue
			}
			addGoImport(g, id, p, repoRel)
		}
		return nil
	})
	if err != nil {
		g.fail("back_end", err.Error())
	}
	return g.finish(), nil
}

func addGoImport(g *graph, fromID, importPath, file string) {
	if importPath == goModule || strings.HasPrefix(importPath, goModule+"/") {
		id := "main"
		if importPath != goModule {
			id = strings.TrimPrefix(importPath, goModule+"/")
		}
		layer, rank, ranked := classifyGo(id)
		g.ensure(id, layer, rank, ranked)
		g.addEdge(fromID, id, file)
		return
	}
	kind := "std"
	if firstElemHasDot(importPath) {
		kind = "third"
	}
	isGin := importPath == ginImport || strings.HasPrefix(importPath, ginImport+"/")
	from := g.nodes[fromID]
	viol := isGin && (from == nil || !ginAllowed(from.layer))
	g.addExternal(fromID, External{Import: importPath, Kind: kind, Violation: viol})
}

func firstElemHasDot(p string) bool {
	elem := p
	if i := strings.IndexByte(p, '/'); i >= 0 {
		elem = p[:i]
	}
	return strings.Contains(elem, ".")
}

func relFrom(root, path string) string {
	rel, err := filepath.Rel(root, path)
	if err != nil {
		return filepath.ToSlash(path)
	}
	return filepath.ToSlash(rel)
}
