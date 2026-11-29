package utils

import (
	"os"
	"path/filepath"
)

// FindProjectRoot walks up from cwd to locate the repo root.
// Markers: doc/.agent/skills, front_end/snow_world, or parent of back_end/go.mod.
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

// ResolveDataDir returns the project data directory (repo-root/data).
func ResolveDataDir() string {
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
