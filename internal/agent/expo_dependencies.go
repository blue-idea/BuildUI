package agent

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"os"
	"path"
	"path/filepath"

	"buildui/internal/config"
	"buildui/internal/errs"
	"buildui/internal/sysutil"
	"buildui/internal/verification/tsc"
	"buildui/internal/workspace"
)

//go:embed expo-check/imports.cjs
var expoImportScanner string

type expoDependencyCheck struct {
	problems []tsc.DiagnosticItem
	missing  []string
	outdated bool
}

func (c *expoDependencyCheck) add(message string, details ...string) {
	c.problems = append(c.problems, tsc.DiagnosticItem{
		File: "package.json", Line: 1, Column: 1, Severity: "error",
		Tool: config.NativeDependencyTool, Message: message, Details: details,
	})
}

func checkNativeDependencies(ctx context.Context, root string) (expoDependencyCheck, error) {
	var result expoDependencyCheck
	if err := workspace.EnsureProjectDependencies(ctx, root, "expo", "tsc"); err != nil {
		return result, err
	}
	versions, err := workspace.ExpoSDKVersions(root)
	if os.IsNotExist(err) {
		return result, nil
	}
	if err != nil {
		return result, err
	}
	checkCtx, cancel := context.WithTimeout(ctx, config.NativeBundleTimeout)
	defer cancel()
	data, err := os.ReadFile(filepath.Join(root, "package.json"))
	if err != nil {
		return result, err
	}
	var pkg packageJSON
	if err := json.Unmarshal(data, &pkg); err != nil {
		return result, err
	}
	imports, err := scanExpoImports(checkCtx, root)
	if err != nil {
		return result, err
	}
	for _, imported := range imports {
		if expected := versions[imported.Name]; expected != "" && !pkg.declares(imported.Name) && ValidatePackageName(imported.Name) {
			result.missing = append(result.missing, imported.Name)
			result.add(fmt.Sprintf("%s is imported but missing from package.json. Expo SDK expects %s.", imported.Name, expected),
				fmt.Sprintf("Imported from %s:%d.", imported.File, imported.Line))
		}
	}

	// CLI 按实际安装版本和 SDK 兼容范围校验已声明依赖，并保留 Expo 的排除配置。
	var checked struct {
		UpToDate     *bool `json:"upToDate"`
		Dependencies []struct {
			Package  string `json:"packageName"`
			Actual   string `json:"actualVersion"`
			Expected string `json:"expectedVersionOrRange"`
		} `json:"dependencies"`
	}
	cmd := workspace.ExpoCommand(checkCtx, root, "install", "--check", "--json")
	output, runErr := cmd.Output()
	if checkCtx.Err() != nil {
		return result, checkCtx.Err()
	}
	if err := json.Unmarshal(output, &checked); err != nil || checked.UpToDate == nil || (runErr != nil && *checked.UpToDate) {
		return result, errs.NewExternalError("Expo could not validate the installed dependency versions.", runErr)
	}
	result.outdated = !*checked.UpToDate
	for _, dep := range checked.Dependencies {
		result.add(fmt.Sprintf("%s is installed at %s. Expo SDK expects %s.", dep.Package, dep.Actual, dep.Expected))
	}
	if result.outdated && len(checked.Dependencies) == 0 {
		result.add("Expo reported incompatible dependencies. Run expo install --fix to align them with the SDK.")
	}
	return result, nil
}

type expoImport struct {
	Name string `json:"name"`
	File string `json:"file"`
	Line int    `json:"line"`
}

func scanExpoImports(ctx context.Context, root string) ([]expoImport, error) {
	paths, err := workspace.ListSources(root)
	if err != nil {
		return nil, err
	}
	type sourceFile struct {
		File   string `json:"file"`
		Source string `json:"source"`
	}
	files := make([]sourceFile, 0, len(paths))
	for _, name := range paths {
		switch path.Ext(name) {
		case ".ts", ".tsx", ".js", ".jsx", ".cjs", ".mjs":
			if source, err := workspace.ReadSource(root, name); err == nil {
				files = append(files, sourceFile{File: name, Source: source})
			}
		}
	}
	input, err := json.Marshal(files)
	if err != nil {
		return nil, err
	}
	cmd := sysutil.CommandContext(ctx, "node", "-e", expoImportScanner)
	cmd.Dir = root
	cmd.Stdin = bytes.NewReader(input)
	output, err := cmd.Output()
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	if err != nil {
		return nil, errs.NewExternalError("Failed to check Expo imports against package.json.", err)
	}
	var imports []expoImport
	if err := json.Unmarshal(output, &imports); err != nil {
		return nil, err
	}
	return imports, nil
}

func (c expoDependencyCheck) repair(ctx context.Context, root string) error {
	installCtx, cancel := context.WithTimeout(ctx, config.NativeBundleTimeout)
	defer cancel()
	var commands [][]string
	if len(c.missing) > 0 {
		commands = append(commands, append([]string{"install", "--pnpm"}, c.missing...))
	}
	if c.outdated {
		commands = append(commands, []string{"install", "--fix", "--pnpm"})
	}
	for _, args := range commands {
		if err := workspace.ExpoCommand(installCtx, root, args...).Run(); err != nil {
			if installCtx.Err() != nil {
				return installCtx.Err()
			}
			return errs.NewExternalError("Failed to install Expo SDK compatible dependencies.", err)
		}
	}
	return nil
}
