package agent

import (
	"fmt"
	"path"
	"regexp"
	"slices"
	"strings"

	"buildui/internal/config"
	"buildui/internal/workspace"
)

var sourceMention = regexp.MustCompile(`@([\w./()\[\]-]+)[:\s]`)
var localSourceImport = regexp.MustCompile(`(?:\bfrom\s+|\bimport\s+)["']((?:@/|\.\.?/)[^"']+)["']`)

func sourceContext(root, prompt string) string {
	return sourceFilesContext(root, requestedSourcePaths(root, prompt))
}

func requestedSourcePaths(root, prompt string) []string {
	// 先加载首页依赖，避免其他路由的源码占满上下文后遗漏首页组件。
	paths := []string{"src/pages/Index.tsx", "src/App.tsx", "package.json"}
	if workspace.UsesExpo(root) {
		entry := workspace.NativeEntry(root)
		paths = []string{entry, "app.config.js", "package.json"}
		if entry == config.NativeRouterLayout {
			paths = append(paths, config.NativeRouterHome, "src/app/(tabs)/index.tsx")
		} else {
			paths = append(paths, "index.ts")
		}
	} else if workspace.UsesNext(root) {
		paths = []string{config.NextTemplatePage, config.NextTemplateLayout, "package.json"}
	}
	for _, match := range sourceMention.FindAllStringSubmatch(prompt+" ", 5) {
		paths = append([]string{match[1]}, paths...)
	}
	return paths
}

func sourceFilesContext(root string, paths []string) string {
	return formatSourceFilesContext(root, paths, false)
}

// numberedSourceFilesContext 在修复阶段附加 1-based 行号，方便模型精确对照编译器报错行。
func numberedSourceFilesContext(root string, paths []string) string {
	return formatSourceFilesContext(root, paths, true)
}

func formatSourceFilesContext(root string, paths []string, withLineNumbers bool) string {
	var out strings.Builder
	seen := make(map[string]bool)
	for _, name := range paths {
		if seen[name] {
			continue
		}
		seen[name] = true
		source, err := workspace.ReadSource(root, name)
		if err != nil {
			continue
		}
		formatted := source
		if withLineNumbers {
			formatted = addSourceLineNumbers(source)
		}
		if len(formatted)+out.Len() < 64*1024 {
			out.WriteString("\nCurrent source: " + name + "\n" + formatted + "\n")
		}
	}
	return out.String()
}

func addSourceLineNumbers(source string) string {
	lines := strings.Split(source, "\n")
	var sb strings.Builder
	sb.Grow(len(source) + len(lines)*6)
	for i, line := range lines {
		if i > 0 {
			sb.WriteByte('\n')
		}
		fmt.Fprintf(&sb, "%d: %s", i+1, line)
	}
	return sb.String()
}

func sourcePathsWithLocalImports(root string, files, all []string) []string {
	available := make(map[string]string, len(all))
	for _, name := range all {
		available[name] = name
		available[strings.TrimSuffix(name, path.Ext(name))] = name
	}
	result := slices.Clone(files)
	// 提供直接依赖的真实定义，避免模型猜测组件位置或接口。
	for _, name := range files {
		source, err := workspace.ReadSource(root, name)
		if err != nil {
			continue
		}
		for _, match := range localSourceImport.FindAllStringSubmatch(source, -1) {
			target := match[1]
			if rest, alias := strings.CutPrefix(target, "@/"); alias {
				target = path.Join("src", rest)
			} else {
				target = path.Join(path.Dir(name), target)
			}
			resolved := available[target]
			if resolved == "" {
				resolved = available[path.Join(target, "index")]
			}
			if resolved != "" {
				result = append(result, resolved)
			}
		}
	}
	return result
}
