package agent

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"buildui/internal/blueprint"
	"buildui/internal/config"
	"buildui/internal/db"
	"buildui/internal/llm"
	"buildui/internal/sysutil"
	"buildui/internal/verification/tsc"
)

// v1.REQ-004-AC-001：Metro 成功导出后，浏览器运行时异常仍应进入预览诊断。
func TestExpoBuildReportsDelayedBrowserException(t *testing.T) {
	if _, err := sysutil.FindHeadlessBrowserBinary(); err != nil {
		t.Skip(err)
	}
	root := t.TempDir()
	writeExpoTestProject(t, root, map[string]string{
		"package.json": `{"dependencies":{"expo":"~54.0.38"}}`,
		"App.tsx":      `export default function App() { return null }`,
		"fixture.html": `<html><head></head><body><div>Loading</div><script>setTimeout(() => { throw new TypeError('createSnapshotFriendlyRef is not a function'); }, 650);</script></body></html>`,
	})
	installExpoTestCLI(t, root)
	problems, err := checkNativeBundle(t.Context(), root, config.NativeBuildPreviewPlatform)
	if err != nil {
		t.Fatal(err)
	}
	if len(problems) != 1 || !strings.Contains(problems[0].Message, "createSnapshotFriendlyRef is not a function") || problems[0].File != "App.tsx" {
		t.Fatalf("期望延迟触发的浏览器异常进入项目诊断，实际为 %+v", problems)
	}
}

// v1.REQ-003-AC-005：首屏运行时异常触发修复，修复后再次启动浏览器验证。
func TestExpoPreviewRepairsRuntimeAndRechecks(t *testing.T) {
	if _, err := sysutil.FindHeadlessBrowserBinary(); err != nil {
		t.Skip(err)
	}
	root := t.TempDir()
	writeExpoTestProject(t, root, map[string]string{
		".buildui-runtime": config.NativeAppTemplate,
		"tsconfig.json":    `{}`,
		"package.json":     `{"dependencies":{"expo":"~54.0.38"}}`,
		"App.tsx":          `export default function App() { return null }`,
		"fixture.html":     `<html><head></head><body><script>Promise.reject(new Error('Fatal startup exception'));</script></body></html>`,
		"healthy.html":     `<html><head></head><body>Ready</body></html>`,
	})
	installExpoTestCLI(t, root)
	service, database, project, chatID := newExpoPreviewFixture(t, root)
	model := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var request llm.ChatRequest
		if json.NewDecoder(r.Body).Decode(&request) != nil || len(request.Messages) < 2 {
			http.Error(w, "Invalid repair request", http.StatusBadRequest)
			return
		}
		prompt := request.Messages[len(request.Messages)-1].Content
		if !strings.Contains(prompt, config.NativeWebRuntimeTool) || !strings.Contains(prompt, "Fatal startup exception") || !strings.Contains(prompt, "Current source: App.tsx") {
			http.Error(w, "Missing Expo runtime diagnostic or source", http.StatusBadRequest)
			return
		}
		writeBuildReply(w, `<liorui-write path="App.tsx">export default function App() { return null } // Repaired</liorui-write>`)
	}))
	defer model.Close()
	if err := db.NewSettingsRepository(database).SetMany(t.Context(), map[string]string{"llm.base_url": model.URL, "llm.model": "runtime-repair"}); err != nil {
		t.Fatal(err)
	}
	if err := service.bpService.ApproveBlueprint(t.Context(), chatID); err != nil {
		t.Fatal(err)
	}
	result, err := service.PreparePreview(t.Context(), project, "en")
	if err != nil || result == nil || !result.Success || result.Attempts != 1 {
		t.Fatalf("应在一次模型修复后通过浏览器复验，实际为 %+v，错误 %v", result, err)
	}
}

// v1.REQ-003-AC-005：依赖诊断在类型检查前修复，预览无需调用模型。
func TestExpoPreviewRepairsSDKDependenciesWithoutModel(t *testing.T) {
	root := t.TempDir()
	writeExpoTestProject(t, root, map[string]string{
		".buildui-runtime":      config.NativeAppTemplate,
		"tsconfig.json":         `{}`,
		"App.tsx":               `import { Image } from 'expo-image'; export default Image;`,
		"package.json":          `{"dependencies":{"expo":"~54.0.38","expo-linear-gradient":"^58.0.4"}}`,
		"package.repaired.json": `{"dependencies":{"expo":"~54.0.38","expo-image":"~3.0.11","expo-linear-gradient":"~15.0.8"}}`,
		"fixture.html":          `<html><head></head><body><div>Ready</div><script>console.error('Recoverable log');</script></body></html>`,
		"check.json":            `{"dependencies":[{"packageName":"expo-linear-gradient","actualVersion":"58.0.4","expectedVersionOrRange":"~15.0.8"}],"upToDate":false}`,
		"node_modules/expo/bundledNativeModules.json": `{"expo-image":"~3.0.11","expo-linear-gradient":"~15.0.8"}`,
	})
	installExpoTestCLI(t, root)
	linkExpoTestTypeScript(t, root)
	service, _, project, chatID := newExpoPreviewFixture(t, root)
	if _, err := service.PreparePreview(t.Context(), project, "en"); err == nil || !strings.Contains(err.Error(), "Approve the project blueprint") {
		t.Fatalf("未审批时应拦截依赖修复，实际错误为 %v", err)
	}
	if err := service.bpService.ApproveBlueprint(t.Context(), chatID); err != nil {
		t.Fatal(err)
	}
	result, err := service.PreparePreview(t.Context(), project, "en")
	if err != nil || result == nil || !result.Success || result.Attempts != 1 {
		t.Fatalf("应在一轮内修复 Expo 依赖并重新验证，实际为 %+v，错误 %v", result, err)
	}
}

func newExpoPreviewFixture(t *testing.T, root string) (*ChatService, *db.DB, *db.AppEntity, int64) {
	t.Helper()
	database, err := db.OpenMemory(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = database.Close() })
	service := testBuildService(database)
	apps := db.NewAppRepository(database)
	service.SetBuildProblems(tsc.NewProblemsService(apps, nil))
	project := &db.AppEntity{Name: "Expo verification", Path: root, NeedsAppBlueprint: true}
	project.ID, err = apps.Create(t.Context(), project)
	if err != nil {
		t.Fatal(err)
	}
	chatID, err := db.NewChatRepository(database).Create(t.Context(), &db.ChatEntity{AppID: project.ID, Title: project.Name})
	if err != nil {
		t.Fatal(err)
	}
	if err := service.bpService.SaveBlueprint(t.Context(), blueprint.BlueprintDTO{ChatID: chatID, AppName: project.Name, DesignDirection: "Mobile preview"}); err != nil {
		t.Fatal(err)
	}
	return service, database, project, chatID
}

// v1.REQ-003-AC-005：已存在于 node_modules 的 Expo 模块仍必须在依赖清单声明。
func TestExpoBuildReportsUndeclaredSDKImportBeforeExport(t *testing.T) {
	root := t.TempDir()
	writeExpoTestProject(t, root, map[string]string{
		"package.json": `{"dependencies":{"expo":"~54.0.38"}}`,
		"App.tsx": `// import 'expo-contacts';
const sample = "import 'expo-contacts'";
import {
 Image as Poster
} from 'expo-image';
export default Poster;`,
		"fixture.html": `<html><head></head><body><div>Ready</div></body></html>`,
		"node_modules/expo/bundledNativeModules.json": `{"expo-image":"~3.0.11","expo-contacts":"~15.0.11"}`,
		"node_modules/expo-image/package.json":        `{"version":"58.0.19"}`,
	})
	installExpoTestCLI(t, root)
	linkExpoTestTypeScript(t, root)
	result, err := checkNativeDependencies(t.Context(), root)
	if err != nil {
		t.Fatal(err)
	}
	problems := result.problems
	if len(problems) != 1 || !strings.Contains(problems[0].Message, "expo-image") || !strings.Contains(problems[0].Message, "~3.0.11") || problems[0].File != "package.json" {
		t.Fatalf("期望清单诊断包含 Expo SDK 兼容版本，实际为 %+v", problems)
	}
}

func writeExpoTestProject(t *testing.T, root string, files map[string]string) {
	t.Helper()
	for name, contents := range files {
		filename := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(filename), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filename, []byte(contents), 0644); err != nil {
			t.Fatal(err)
		}
	}
}

func installExpoTestCLI(t *testing.T, root string) {
	t.Helper()
	bin := t.TempDir()
	suffix := ""
	script := `#!/bin/sh
case "$*" in
  "exec expo install --check --json")
    if [ -f check.json ]; then cat check.json; exit 1; fi
    printf '{"dependencies":[],"upToDate":true}'; exit 0 ;;
  "exec expo install --pnpm expo-image") cp package.repaired.json package.json ;;
  "exec expo install --fix --pnpm") rm check.json ;;
  "exec tsc --noEmit") [ ! -f check.json ] ;;
  "exec expo export --platform "*)
    if [ -f healthy.html ] && grep -q Repaired App.tsx; then cp healthy.html "$7/index.html"; else cp fixture.html "$7/index.html"; fi ;;
  *) exit 2 ;;
esac
`
	if runtime.GOOS == "windows" {
		suffix = ".cmd"
		script = `@echo off
if "%1 %2 %3 %4 %5"=="exec expo install --check --json" (
  if exist check.json (
    type check.json
    exit /b 1
  )
  echo {"dependencies":[],"upToDate":true}
  exit /b 0
)
if "%1 %2 %3 %4 %5"=="exec expo install --pnpm expo-image" (
  copy /y package.repaired.json package.json >nul
  exit /b
)
if "%1 %2 %3 %4 %5"=="exec expo install --fix --pnpm" (
  del check.json
  exit /b
)
if "%1 %2 %3"=="exec tsc --noEmit" (
  if exist check.json exit /b 1
  exit /b 0
)
if not "%1 %2 %3 %4"=="exec expo export --platform" exit /b 2
if exist healthy.html (
  findstr /C:"Repaired" App.tsx >nul
  if not errorlevel 1 (
    copy /y healthy.html "%~7\index.html" >nul
    exit /b
  )
)
copy /y fixture.html "%~7\index.html" >nul
`
	}
	for _, command := range []string{"expo", "tsc"} {
		name := "node_modules/.bin/" + command + suffix
		writeExpoTestProject(t, root, map[string]string{name: ""})
		if err := os.Chmod(filepath.Join(root, name), 0755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(bin, "pnpm"+suffix), []byte(script), 0755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
}

func linkExpoTestTypeScript(t *testing.T, root string) {
	t.Helper()
	// 使用前端安装的真实 TypeScript 解析器，避免在 Go 测试期间访问包仓库。
	source, err := os.Open(filepath.Join("..", "..", "frontend", "node_modules", "typescript", "lib", "typescript.js"))
	if os.IsNotExist(err) {
		t.Skip("Install frontend dependencies to run the TypeScript import audit.")
	}
	if err != nil {
		t.Fatal(err)
	}
	defer source.Close()
	name := "node_modules/typescript/index.js"
	writeExpoTestProject(t, root, map[string]string{name: ""})
	target, err := os.Create(filepath.Join(root, name))
	if err != nil {
		t.Fatal(err)
	}
	defer target.Close()
	if _, err := io.Copy(target, source); err != nil {
		t.Fatal(err)
	}
}
