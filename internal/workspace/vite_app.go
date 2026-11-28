package workspace

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// UsesVite 兼容显式配置与使用默认配置的项目。
func UsesVite(root string) bool {
	for _, name := range []string{"vite.config.ts", "vite.config.js", "vite.config.mjs", "vite.config.cjs", "vite.config.mts", "vite.config.cts"} {
		if info, err := os.Stat(filepath.Join(root, name)); err == nil && info.Mode().IsRegular() {
			return true
		}
	}
	var manifest struct {
		Dependencies    map[string]string `json:"dependencies"`
		DevDependencies map[string]string `json:"devDependencies"`
	}
	data, err := os.ReadFile(filepath.Join(root, "package.json"))
	return err == nil && json.Unmarshal(data, &manifest) == nil &&
		(manifest.Dependencies["vite"] != "" || manifest.DevDependencies["vite"] != "")
}
