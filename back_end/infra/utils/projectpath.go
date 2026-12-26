package utils

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
)

// FindProjectRoot walks up from cwd to locate the code repo root.
// futty_golang is recognized by front_end/snow_world or back_end/go.mod.
// A workspace root (doc/rd + futty_golang/back_end/go.mod) resolves to futty_golang.
func FindProjectRoot() (string, error) {
	cwd, err := os.Getwd()
	if err != nil {
		return "", err
	}
	dir := cwd
	for {
		if isProjectRoot(dir) {
			return dir, nil
		}
		if isWorkspaceRoot(dir) {
			return filepath.Join(dir, "futty_golang"), nil
		}
		// go.mod lives under back_end/ after the layout split
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil && filepath.Base(dir) == "back_end" {
			return filepath.Dir(dir), nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return cwd, nil
		}
		dir = parent
	}
}

// FindDocsRoot returns the directory that holds doc/rd.
// Code lives in futty_golang; requirements stay in the parent workspace.
func FindDocsRoot() (string, error) {
	root, err := FindProjectRoot()
	if err != nil {
		return "", err
	}
	if isDir(filepath.Join(root, "doc", "rd")) {
		return root, nil
	}
	parent := filepath.Dir(root)
	if isDir(filepath.Join(parent, "doc", "rd")) {
		return parent, nil
	}
	return root, nil
}

func isProjectRoot(dir string) bool {
	if st, err := os.Stat(filepath.Join(dir, "doc", ".agent", "skills")); err == nil && st.IsDir() {
		return true
	}
	if st, err := os.Stat(filepath.Join(dir, "front_end", "snow_world")); err == nil && st.IsDir() {
		return true
	}
	if st, err := os.Stat(filepath.Join(dir, "back_end", "go.mod")); err == nil && !st.IsDir() {
		return true
	}
	return false
}

func isWorkspaceRoot(dir string) bool {
	if !isDir(filepath.Join(dir, "doc", "rd")) {
		return false
	}
	st, err := os.Stat(filepath.Join(dir, "futty_golang", "back_end", "go.mod"))
	return err == nil && !st.IsDir()
}

func isDir(p string) bool {
	st, err := os.Stat(p)
	return err == nil && st.IsDir()
}

// ResolveConfPath returns the first existing snow.conf among known locations.
func ResolveConfPath() string {
	root, err := FindProjectRoot()
	candidates := []string{}
	if err == nil && root != "" {
		candidates = append(candidates,
			filepath.Join(root, "back_end", "conf", "snow.conf"),
			filepath.Join(root, "conf", "snow.conf"),
		)
	}
	cwd, _ := os.Getwd()
	if cwd != "" {
		candidates = append(candidates,
			filepath.Join(cwd, "back_end", "conf", "snow.conf"),
			filepath.Join(cwd, "conf", "snow.conf"),
			filepath.Join(cwd, "..", "back_end", "conf", "snow.conf"),
		)
	}
	candidates = append(candidates,
		"back_end/conf/snow.conf",
		"conf/snow.conf",
	)
	for _, p := range candidates {
		if info, err := os.Stat(p); err == nil && !info.IsDir() {
			return p
		}
	}
	if err == nil && root != "" {
		return filepath.Join(root, "back_end", "conf", "snow.conf")
	}
	return "back_end/conf/snow.conf"
}

const dataConfName = "data.conf"

type dataConf struct {
	DataDir string `json:"data_dir"`
}

// ResolveDataDir returns the data directory.
// A data.conf found by walking up from the working directory wins over the
// default <project root>/data. data_dir may be absolute, or relative to the
// config file.
func ResolveDataDir() string {
	if p := dataDirFromConf(); p != "" {
		return p
	}
	root, err := FindProjectRoot()
	if err == nil && root != "" {
		p := filepath.Join(root, "data")
		if st, err := os.Stat(p); err == nil && st.IsDir() {
			return p
		}
	}
	for _, p := range []string{"./data", "../data", "data"} {
		if st, err := os.Stat(p); err == nil && st.IsDir() {
			abs, aerr := filepath.Abs(p)
			if aerr == nil {
				return abs
			}
			return p
		}
	}
	if err == nil && root != "" {
		return filepath.Join(root, "data")
	}
	return "data"
}

func dataDirFromConf() string {
	cwd, err := os.Getwd()
	if err != nil || cwd == "" {
		return ""
	}
	dir := cwd
	for {
		confPath := filepath.Join(dir, dataConfName)
		if st, statErr := os.Stat(confPath); statErr == nil && !st.IsDir() {
			if p := readDataDir(confPath); p != "" {
				return p
			}
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return ""
		}
		dir = parent
	}
}

func readDataDir(confPath string) string {
	b, err := os.ReadFile(confPath)
	if err != nil {
		return ""
	}
	var c dataConf
	if err := json.Unmarshal(b, &c); err != nil {
		return ""
	}
	dir := strings.TrimSpace(c.DataDir)
	if dir == "" {
		return ""
	}
	if filepath.IsAbs(dir) {
		return filepath.Clean(dir)
	}
	return filepath.Clean(filepath.Join(filepath.Dir(confPath), dir))
}
