package utils

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFindProjectRootAndConf(t *testing.T) {
	root, err := FindProjectRoot()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, "back_end", "go.mod")); err != nil {
		t.Fatalf("expected back_end/go.mod under root %s: %v", root, err)
	}
	conf := ResolveConfPath()
	if _, err := os.Stat(conf); err != nil {
		t.Fatalf("conf not found: %s (%v)", conf, err)
	}
	data := ResolveDataDir()
	if _, err := os.Stat(data); err != nil {
		t.Fatalf("data dir not found: %s (%v)", data, err)
	}
}
