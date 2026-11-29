package codelayer

import (
	"errors"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"
)

var (
	reFrom = regexp.MustCompile(`(?:import|export)\s+(?:type\s+)?[A-Za-z0-9_$*\s{},]*?\sfrom\s*['"]([^'"]+)['"]`)
	reSide = regexp.MustCompile(`(?:import|export)\s*['"]([^'"]+)['"]`)
	reDyn  = regexp.MustCompile("import\\s*\\(\\s*['\"]([^'\"]+)['\"]\\s*\\)")
)

func scanTS(root, project string) (*ScanResp, error) {
	g := newGraph([]string{layerEntry, layerPage, layerComp, layerConfig, layerUtil, layerType})
	srcRoot := filepath.Join(root, "front_end", project, "src")
	info, err := os.Stat(srcRoot)
	if err != nil || !info.IsDir() {
		return g.finish(), nil
	}
	err = filepath.WalkDir(srcRoot, func(fp string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			g.fail(relFrom(root, fp), walkErr.Error())
			return nil
		}
		if d.IsDir() {
			switch d.Name() {
			case "node_modules", ".git":
				return filepath.SkipDir
			}
			return nil
		}
		name := d.Name()
		if !strings.HasSuffix(name, ".ts") && !strings.HasSuffix(name, ".tsx") {
			return nil
		}
		relSrc, err := filepath.Rel(srcRoot, fp)
		if err != nil {
			g.fail(relFrom(root, fp), err.Error())
			return nil
		}
		relSrc = filepath.ToSlash(relSrc)
		id, layer, rank, ranked := nodeForTS(relSrc)
		g.ensure(id, layer, rank, ranked)
		repoRel := filepath.ToSlash(filepath.Join("front_end", project, "src", relSrc))
		body, err := os.ReadFile(fp)
		if err != nil {
			g.fail(repoRel, err.Error())
			return nil
		}
		specs, err := extractTSImports(string(body))
		if err != nil {
			g.fail(repoRel, err.Error())
			return nil
		}
		for _, spec := range specs {
			addTSImport(g, root, srcRoot, project, relSrc, id, spec, repoRel)
		}
		return nil
	})
	if err != nil {
		g.fail(filepath.ToSlash(filepath.Join("front_end", project, "src")), err.Error())
	}
	return g.finish(), nil
}

func nodeForTS(rel string) (id, layer string, rank int, ranked bool) {
	rel = path.Clean(rel)
	if rel == "main.tsx" || rel == "App.tsx" {
		return "入口", layerEntry, 0, true
	}
	if rest, ok := strings.CutPrefix(rel, "pages/"); ok {
		return "pages/" + firstSeg(rest), layerPage, 1, true
	}
	if rest, ok := strings.CutPrefix(rel, "components/"); ok {
		return "components/" + firstSeg(rest), layerComp, 2, true
	}
	if rel == "config" || strings.HasPrefix(rel, "config/") {
		return "config", layerConfig, 3, true
	}
	if rest, ok := strings.CutPrefix(rel, "utils/"); ok {
		if !strings.Contains(rest, "/") {
			return "utils", layerUtil, 3, true
		}
		seg := rest[:strings.IndexByte(rest, '/')]
		return "utils/" + seg, layerUtil, 3, true
	}
	if rel == "types" || strings.HasPrefix(rel, "types/") {
		return "types", layerType, 4, true
	}
	base := rel
	if i := strings.IndexByte(rel, '/'); i >= 0 {
		base = rel[:i]
	}
	return "未归层/" + base, layerUnknown, 0, false
}

func firstSeg(rest string) string {
	seg := rest
	if i := strings.IndexByte(rest, '/'); i >= 0 {
		seg = rest[:i]
	}
	return trimTSExt(seg)
}

func trimTSExt(name string) string {
	for _, ext := range []string{".d.ts", ".tsx", ".ts"} {
		if strings.HasSuffix(name, ext) {
			return strings.TrimSuffix(name, ext)
		}
	}
	return name
}

func addTSImport(g *graph, root, srcRoot, project, importerRel, fromID, spec, file string) {
	spec = stripQuery(spec)
	if spec == "" || isAsset(spec) {
		return
	}
	if strings.HasPrefix(spec, "@/") {
		spec = "./" + strings.TrimPrefix(spec, "@/")
		importerRel = "."
	}
	if !strings.HasPrefix(spec, ".") {
		g.addExternal(fromID, External{Import: spec, Kind: "third", Violation: false})
		return
	}
	baseDir := path.Dir(importerRel)
	joined := path.Clean(path.Join(baseDir, spec))
	if joined == ".." || strings.HasPrefix(joined, "../") {
		target := path.Clean(path.Join(filepath.ToSlash(srcRoot), joined))
		id := "其他工程/" + strings.TrimPrefix(target, filepath.ToSlash(root)+"/")
		g.ensure(id, layerUnknown, 0, false)
		g.addEdge(fromID, id, file)
		return
	}
	id, ok := resolveTSNode(srcRoot, joined)
	if !ok {
		g.fail(file, "无法解析 import "+spec)
		return
	}
	layer, rank, ranked := "", 0, false
	id, layer, rank, ranked = nodeForTS(id)
	g.ensure(id, layer, rank, ranked)
	g.addEdge(fromID, id, file)
}

func resolveTSNode(srcRoot, joined string) (rel string, ok bool) {
	cands := []string{joined}
	if filepath.Ext(joined) == "" {
		cands = append(cands,
			joined+".ts",
			joined+".tsx",
			joined+".d.ts",
			path.Join(joined, "index.ts"),
			path.Join(joined, "index.tsx"),
		)
	}
	for _, c := range cands {
		fp := filepath.Join(srcRoot, filepath.FromSlash(c))
		st, err := os.Stat(fp)
		if err != nil || st.IsDir() {
			continue
		}
		return c, true
	}
	return "", false
}

func isAsset(spec string) bool {
	ext := strings.ToLower(path.Ext(stripQuery(spec)))
	switch ext {
	case ".css", ".scss", ".sass", ".less", ".png", ".jpg", ".jpeg", ".gif", ".webp", ".svg", ".mp4", ".mp3", ".woff", ".woff2", ".json", ".ico":
		return true
	default:
		return false
	}
}

func stripQuery(spec string) string {
	if i := strings.IndexByte(spec, '?'); i >= 0 {
		return spec[:i]
	}
	return spec
}

func extractTSImports(src string) ([]string, error) {
	stripped, err := stripComments(src)
	if err != nil {
		return nil, err
	}
	var specs []string
	for _, re := range []*regexp.Regexp{reFrom, reSide, reDyn} {
		for _, m := range re.FindAllStringSubmatch(stripped, -1) {
			if len(m) > 1 && m[1] != "" {
				specs = append(specs, m[1])
			}
		}
	}
	return specs, nil
}

func stripComments(src string) (string, error) {
	var b strings.Builder
	b.Grow(len(src))
	inLine, inBlock := false, false
	var inStr byte
	escape := false
	for i := 0; i < len(src); i++ {
		c := src[i]
		if inLine {
			if c == '\n' {
				inLine = false
				b.WriteByte('\n')
			} else {
				b.WriteByte(' ')
			}
			continue
		}
		if inBlock {
			if c == '*' && i+1 < len(src) && src[i+1] == '/' {
				inBlock = false
				i++
				b.WriteString("  ")
				continue
			}
			if c == '\n' {
				b.WriteByte('\n')
			} else {
				b.WriteByte(' ')
			}
			continue
		}
		if inStr != 0 {
			b.WriteByte(c)
			if escape {
				escape = false
				continue
			}
			if c == '\\' && inStr != '`' {
				escape = true
				continue
			}
			if c == inStr {
				inStr = 0
			}
			continue
		}
		if c == '/' && i+1 < len(src) {
			if src[i+1] == '/' {
				inLine = true
				b.WriteByte(' ')
				i++
				continue
			}
			if src[i+1] == '*' {
				inBlock = true
				b.WriteByte(' ')
				i++
				continue
			}
		}
		if c == '\'' || c == '"' || c == '`' {
			inStr = c
		}
		b.WriteByte(c)
	}
	if inBlock {
		return "", errors.New("块注释没有结束")
	}
	if inStr != 0 {
		return "", errors.New("字符串没有结束")
	}
	return b.String(), nil
}
