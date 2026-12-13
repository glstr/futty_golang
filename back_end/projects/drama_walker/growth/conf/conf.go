package conf

import "path/filepath"

func RecommendStorePath(dataDir string) string {
	return filepath.Join(dataDir, "recommend", "store.json")
}
