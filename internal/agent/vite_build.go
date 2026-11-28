package agent

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"

	"buildui/internal/config"
	"buildui/internal/errs"
	"buildui/internal/verification/tsc"
	"buildui/internal/workspace"
)

var (
	viteBuildLocation = regexp.MustCompile(`^(.+?\.(?:tsx?|jsx?|[mc][jt]s|css|json|html))(?::(\d+):(\d+)|:undefined:NaN)?$`)
	viteImportOrigin  = regexp.MustCompile(`(?:^|\s)from ["']([^"']+)["']`)
)

func checkViteBuild(ctx context.Context, root string) ([]tsc.DiagnosticItem, error) {
	if err := workspace.EnsureProjectDependencies(ctx, root, "vite"); err != nil {
		return nil, err
	}
	// 独立的临时目录避免覆盖已有 dist，也避免把验证产物纳入提交。
	outputDir, err := os.MkdirTemp("", "buildui-vite-build-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(outputDir)

	buildCtx, cancel := context.WithTimeout(ctx, config.ViteBuildTimeout)
	defer cancel()
	out, err := workspace.PnpmCommand(buildCtx, root, "exec", "vite", "build", "--outDir", outputDir).CombinedOutput()
	if err == nil {
		return nil, nil
	}
	if buildCtx.Err() != nil {
		return nil, buildCtx.Err()
	}
	var exit *exec.ExitError
	if !errors.As(err, &exit) || strings.TrimSpace(string(out)) == "" {
		return nil, errs.NewExternalError("Vite build could not run.", err)
	}
	return []tsc.DiagnosticItem{viteBuildDiagnostic(root, string(out))}, nil
}

func viteBuildDiagnostic(root, output string) tsc.DiagnosticItem {
	output = ansiEscape.ReplaceAllString(output, "")
	if _, errors, found := strings.Cut(output, "error during build:"); found {
		output = errors
	}
	item := tsc.DiagnosticItem{Tool: "Vite", Severity: "error", Line: 1, Column: 1}
	var causeFile string
	for _, rawLine := range strings.Split(output, "\n") {
		line := strings.TrimSpace(rawLine)
		// PostCSS 常先报告入口 CSS，再把真正失败的配置列在 Require stack 中。
		switch {
		case strings.HasPrefix(line, "- "):
			line = strings.TrimPrefix(line, "- ")
			if causeFile == "" {
				causeFile = normalizeBuildSourceFile(root, line, "")
				if causeFile != "" {
					item.File, item.Line, item.Column = causeFile, 1, 1
				}
			}
			continue
		case strings.HasPrefix(line, "[plugin "):
			_, line, _ = strings.Cut(line, "] ")
		case strings.Contains(line, "─[ "):
			_, line, _ = strings.Cut(line, "─[ ")
			line = strings.TrimSpace(strings.TrimSuffix(line, "]"))
		case viteImportOrigin.MatchString(line):
			line = viteImportOrigin.FindStringSubmatch(line)[1]
		default:
			line = strings.TrimPrefix(strings.TrimPrefix(line, "at "), "file: ")
		}
		match := viteBuildLocation.FindStringSubmatch(line)
		if match == nil {
			continue
		}
		file := normalizeBuildSourceFile(root, match[1], "")
		if file == "" || (item.File != "" && item.File != file) {
			continue
		}
		item.File = file
		if match[2] != "" {
			item.Line, _ = strconv.Atoi(match[2])
			item.Column, _ = strconv.Atoi(match[3])
		}
	}
	if item.File == "" {
		item.File = "package.json"
	}
	item.Message = strings.TrimSpace(output)
	if item.Message == "" {
		item.Message = "Vite build failed."
	}
	if len(item.Message) > config.ViteBuildDiagnosticLimit {
		item.Message = strings.ToValidUTF8(item.Message[:config.ViteBuildDiagnosticLimit], "")
	}
	return item
}
