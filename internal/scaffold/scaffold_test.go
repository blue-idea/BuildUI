package scaffold_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"buildui/internal/scaffold"
)

// v35.REQ-001-AC-001：各模板均能解压出国际化运行时和基础英文资源。
func TestExtractTemplateIncludesEnglishLocalization(t *testing.T) {
	for _, template := range []string{"react", "react-native", "next"} {
		t.Run(template, func(t *testing.T) {
			root := t.TempDir()
			if err := scaffold.ExtractForTemplate(root, "Localized App", template); err != nil {
				t.Fatal(err)
			}
			path := filepath.Join(root, "src", "i18n")
			if _, err := os.Stat(filepath.Join(path, "runtime.tsx")); err != nil {
				t.Fatal(err)
			}
			data, err := os.ReadFile(filepath.Join(path, "messages.json"))
			if err != nil {
				t.Fatal(err)
			}
			var messages map[string]map[string]string
			if err := json.Unmarshal(data, &messages); err != nil || len(messages["en"]) == 0 {
				t.Fatalf("expected English messages, got %s, err=%v", data, err)
			}
		})
	}
}

func TestScaffold_Extract(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "scaffold-test-*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	targetDir := filepath.Join(tempDir, "my-extracted-app")
	if err := scaffold.Extract(targetDir, "My Special App"); err != nil {
		t.Fatalf("failed to extract scaffold: %v", err)
	}

	pkgPath := filepath.Join(targetDir, "package.json")
	data, err := os.ReadFile(pkgPath)
	if err != nil {
		t.Fatalf("failed to read extracted package.json: %v", err)
	}

	content := string(data)
	if !filepath.IsAbs(pkgPath) {
		t.Fatalf("expected absolute path")
	}
	if len(content) == 0 {
		t.Fatalf("expected non-empty package.json")
	}
	for _, required := range []string{"src/index.css", "postcss.config.cjs", "tailwind.config.ts"} {
		if _, err := os.Stat(filepath.Join(targetDir, required)); err != nil {
			t.Errorf("脚手架缺少构建所需文件 %s：%v", required, err)
		}
	}
}

func TestScaffoldTemplateDateFnsAlignedWithDayPicker(t *testing.T) {
	root := t.TempDir()
	if err := scaffold.Extract(root, "Travel App"); err != nil {
		t.Fatalf("failed to extract scaffold: %v", err)
	}
	data, err := os.ReadFile(filepath.Join(root, "package.json"))
	if err != nil {
		t.Fatalf("failed to read package.json: %v", err)
	}
	var pkg struct {
		Dependencies map[string]string `json:"dependencies"`
	}
	if err := json.Unmarshal(data, &pkg); err != nil {
		t.Fatalf("failed to parse package.json: %v", err)
	}
	if !strings.HasPrefix(pkg.Dependencies["date-fns"], "^4.") {
		t.Fatalf("expected date-fns ^4.x to match react-day-picker v9, got %q", pkg.Dependencies["date-fns"])
	}
}

func TestScaffoldLocalizationRuntimeSupportsInterpolationAndFallback(t *testing.T) {
	root := t.TempDir()
	if err := scaffold.Extract(root, "Multilingual App"); err != nil {
		t.Fatalf("failed to extract scaffold: %v", err)
	}
	data, err := os.ReadFile(filepath.Join(root, "src", "i18n", "runtime.tsx"))
	if err != nil {
		t.Fatalf("failed to read runtime.tsx: %v", err)
	}
	content := string(data)
	for _, want := range []string{"TranslateValues", "values?: TranslateValues", ".trim()"} {
		if !strings.Contains(content, want) {
			t.Fatalf("expected runtime.tsx to contain %q for interpolation and non-empty fallback", want)
		}
	}
}
