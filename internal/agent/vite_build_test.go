package agent

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync/atomic"
	"testing"

	"buildui/internal/blueprint"
	"buildui/internal/db"
	"buildui/internal/llm"
	"buildui/internal/verification/tsc"
)

const (
	brokenTailwindImport = `import typography from "@tailailwindcss/typography";`
	validTailwindImport  = `import typography from "@tailwindcss/typography";`
)

func TestViteBuildDiagnosticLocatesSource(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "index.html"), nil, 0644); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, output, wantFile string
		line, column           int
	}{
		{"常见文件定位", "error during build:\nfile: " + filepath.ToSlash(filepath.Join(root, "index.html")) + ":8:2\nInvalid HTML", "index.html", 8, 2},
		{"模块解析", `Could not resolve "./missing" from "index.html"`, "index.html", 1, 1},
		{"工作区外文件", "file: ../index.html:8:2", "package.json", 1, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := viteBuildDiagnostic(root, tc.output)
			if got.File != tc.wantFile || got.Line != tc.line || got.Column != tc.column || got.Tool != "Vite" || got.Severity != "error" {
				t.Fatalf("unexpected Vite diagnostic: %+v", got)
			}
		})
	}
}

func TestViteBuildRepairsTailwindConfigDuringGenerationAndPreview(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	writeViteBuildFixture(t, root)
	database, err := db.OpenMemory(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()
	apps := db.NewAppRepository(database)
	project := &db.AppEntity{Name: "生成一个旅行网站", Path: root, NeedsAppBlueprint: true}
	appID, err := apps.Create(ctx, project)
	if err != nil {
		t.Fatal(err)
	}
	project.ID = appID
	chatID, err := db.NewChatRepository(database).Create(ctx, &db.ChatEntity{AppID: appID, Title: project.Name})
	if err != nil {
		t.Fatal(err)
	}
	bps := blueprint.NewBlueprintService(db.NewBlueprintRepository(database), apps, database)
	if err := bps.SaveBlueprint(ctx, blueprint.BlueprintDTO{ChatID: chatID, AppName: project.Name, DesignDirection: "Travel website"}); err != nil {
		t.Fatal(err)
	}
	if err := bps.ApproveBlueprint(ctx, chatID); err != nil {
		t.Fatal(err)
	}

	var repairs atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var request llm.ChatRequest
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil || len(request.Messages) < 2 {
			http.Error(w, "Invalid request", http.StatusBadRequest)
			return
		}
		last := request.Messages[len(request.Messages)-1].Content
		switch {
		case strings.Contains(request.Messages[0].Content, "Build planning protocol"):
			writeBuildReply(w, `{"objective":"Build the travel site","steps":[{"title":"Theme","goal":"Configure the typography plugin","files":["tailwind.config.ts"]}]}`)
		case strings.Contains(last, "Current build step"):
			writeBuildReply(w, `<liorui-write path="tailwind.config.ts">`+brokenTailwindImport+`</liorui-write>`)
		case strings.Contains(last, "Vite compilation failed"):
			if !strings.Contains(last, "tailwind.config.ts:3:19") || !strings.Contains(last, "@tailailwindcss/typography") {
				t.Errorf("Vite repair prompt lost the source location or import error: %s", last)
			}
			repairs.Add(1)
			writeBuildReply(w, `<liorui-write path="tailwind.config.ts">`+validTailwindImport+`</liorui-write>`)
		default:
			http.Error(w, "Missing Vite repair request", http.StatusBadRequest)
		}
	}))
	defer server.Close()
	if err := db.NewSettingsRepository(database).SetMany(ctx, map[string]string{"llm.base_url": server.URL, "llm.model": "vite-test"}); err != nil {
		t.Fatal(err)
	}
	service := testBuildService(database)
	service.SetBuildProblems(tsc.NewProblemsService(apps, nil))
	if err := service.StreamChat(ctx, StreamChatRequest{ChatID: chatID, Mode: "build", Prompt: project.Name}); err != nil {
		t.Fatal(err)
	}
	if got := repairs.Load(); got != 1 {
		t.Fatalf("expected one Vite repair during generation, got %d", got)
	}

	if err := os.WriteFile(filepath.Join(root, "tailwind.config.ts"), []byte(brokenTailwindImport), 0644); err != nil {
		t.Fatal(err)
	}
	result, err := service.PreparePreview(ctx, project, "en")
	if err != nil || result == nil || !result.Success || result.Attempts != 1 || repairs.Load() != 2 {
		t.Fatalf("expected Vite repair before preview, got %+v (%v), repair calls: %d", result, err, repairs.Load())
	}
	if _, err := os.Stat(filepath.Join(root, "dist")); !os.IsNotExist(err) {
		t.Fatalf("Vite build should not create a dist directory in the project, got %v", err)
	}
}

func writeViteBuildFixture(t *testing.T, root string) {
	t.Helper()
	for name, value := range map[string]string{
		"package.json":       `{"devDependencies":{"vite":"8.3.8","typescript":"5.9.0"}}`,
		"vite.config.ts":     "export default {};",
		"tsconfig.json":      "{}",
		"tailwind.config.ts": validTailwindImport,
	} {
		if err := os.WriteFile(filepath.Join(root, name), []byte(value), 0644); err != nil {
			t.Fatal(err)
		}
	}
	bin := t.TempDir()
	projectBin := filepath.Join(root, "node_modules", ".bin")
	if err := os.MkdirAll(projectBin, 0755); err != nil {
		t.Fatal(err)
	}
	suffix := ""
	script := `#!/bin/sh
[ "$1 $2" = "exec tsc" ] && exit 0
[ "$1 $2 $3 $4" = "exec vite build --outDir" ] || exit 2
[ -d "$5" ] && [ "$5" != "$PWD/dist" ] || exit 2
if grep -q tailailwindcss tailwind.config.ts; then
  printf 'error during build:\n[plugin vite:css] %s/src/index.css:undefined:NaN\nError: [postcss] Cannot find module "@tailailwindcss/typography"\nRequire stack:\n- %s/tailwind.config.ts\n    at %s/tailwind.config.ts:3:19\n' "$PWD" "$PWD" "$PWD"
  exit 1
fi
touch "$5/index.html"
`
	if runtime.GOOS == "windows" {
		suffix = ".cmd"
		script = `@echo off
if "%1 %2"=="exec tsc" exit /b 0
if not "%1 %2 %3 %4"=="exec vite build --outDir" exit /b 2
if not exist "%~5\." exit /b 2
if "%~5"=="%CD%\dist" exit /b 2
findstr /C:"tailailwindcss" tailwind.config.ts >nul
if errorlevel 1 (
  type nul > "%~5\index.html"
  exit /b 0
)
echo error during build:
echo [plugin vite:css] %CD%\src\index.css:undefined:NaN
echo Error: [postcss] Cannot find module "@tailailwindcss/typography"
echo Require stack:
echo - %CD%\tailwind.config.ts
echo     at %CD%\tailwind.config.ts:3:19
exit /b 1
`
	}
	for _, command := range []string{"tsc", "vite"} {
		if err := os.WriteFile(filepath.Join(projectBin, command+suffix), nil, 0755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(bin, "pnpm"+suffix), []byte(script), 0755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
}
