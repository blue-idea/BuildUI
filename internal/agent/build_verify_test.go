package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"buildui/internal/blueprint"
	"buildui/internal/config"
	"buildui/internal/db"
	"buildui/internal/llm"
	"buildui/internal/verification/tsc"
)

type stubTscRunner struct {
	run func(ctx context.Context, root string) (string, error)
}

func (s stubTscRunner) RunTsc(ctx context.Context, root string) (string, error) {
	return s.run(ctx, root)
}

func setupVerifyTestProject(t *testing.T, files map[string]string) (context.Context, *db.DB, int64, int64, string) {
	t.Helper()
	ctx := context.Background()
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "tsconfig.json"), []byte("{}"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(root, "node_modules"), 0755); err != nil {
		t.Fatal(err)
	}
	for name, content := range files {
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}

	database, err := db.OpenMemory(ctx)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = database.Close() })

	apps := db.NewAppRepository(database)
	appID, err := apps.Create(ctx, &db.AppEntity{Name: "Travel Site", Path: root, NeedsAppBlueprint: true})
	if err != nil {
		t.Fatal(err)
	}
	chatID, err := db.NewChatRepository(database).Create(ctx, &db.ChatEntity{AppID: appID, Title: "Travel Site"})
	if err != nil {
		t.Fatal(err)
	}
	bps := blueprint.NewBlueprintService(db.NewBlueprintRepository(database), apps, database)
	if err := bps.SaveBlueprint(ctx, blueprint.BlueprintDTO{
		ChatID:          chatID,
		AppName:         "Travel Site",
		DesignDirection: "Coastal travel guide",
		PrimaryColor:    "#2F7F8F",
	}); err != nil {
		t.Fatal(err)
	}
	if err := bps.ApproveBlueprint(ctx, chatID); err != nil {
		t.Fatal(err)
	}
	return ctx, database, appID, chatID, root
}

func TestRepairBuildContextIncludesPackageJSONLineNumbersAndDetails(t *testing.T) {
	bookingFile := "src/components/detail/BookingCard.tsx"
	ctx, database, _, chatID, root := setupVerifyTestProject(t, map[string]string{
		"package.json": `{"dependencies":{"react-day-picker":"^9.13.0","date-fns":"^4.1.0"}}`,
		bookingFile: strings.Join([]string{
			`import type { Locale } from "react-day-picker";`,
			`export function brokenDate(options: unknown) {`,
			`  return new Date(options);`,
			`}`,
		}, "\n"),
	})

	// 写入一个已完成全部计划步骤、停留在验证阶段的检查点以模拟 Resume build
	if err := db.NewMessageRepository(database).SaveBuildCheckpoint(ctx, chatID, &db.BuildCheckpoint{
		Prompt:    "Build travel booking card",
		Objective: "Build booking card",
		Steps:     []db.BuildStep{{Title: "Booking", Goal: "Add booking card", Files: []string{bookingFile}}},
		Next:      1,
		Changed:   true,
	}); err != nil {
		t.Fatal(err)
	}

	var capturedPrompt string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req llm.ChatRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil || len(req.Messages) < 2 {
			http.Error(w, "invalid request", http.StatusBadRequest)
			return
		}
		capturedPrompt = req.Messages[len(req.Messages)-1].Content
		writeBuildReply(w, fmt.Sprintf("<liorui-write path=%q>export function brokenDate() { return new Date(); }</liorui-write>", bookingFile))
	}))
	defer server.Close()

	if err := db.NewSettingsRepository(database).SetMany(ctx, map[string]string{
		"llm.base_url": server.URL,
		"llm.model":    "repair-test",
	}); err != nil {
		t.Fatal(err)
	}

	service := testBuildService(database)
	service.SetBuildProblems(tsc.NewProblemsService(db.NewAppRepository(database), stubTscRunner{
		run: func(_ context.Context, dir string) (string, error) {
			data, err := os.ReadFile(filepath.Join(dir, bookingFile))
			if err != nil {
				return "", err
			}
			if strings.Contains(string(data), "new Date(options)") {
				return strings.Join([]string{
					bookingFile + "(3,19): error TS2769: No overload matches this call.",
					"  Overload 1 of 4, '(value: string | number | Date): Date', gave the following error.",
					"    Argument of type 'unknown' is not assignable to parameter of type 'string | number | Date'.",
				}, "\n"), fmt.Errorf("exit code 2")
			}
			return "", nil
		},
	}))

	if err := service.StreamChat(ctx, StreamChatRequest{ChatID: chatID, Mode: "build", Resume: true}); err != nil {
		t.Fatalf("expected resume build repair to succeed, got: %v", err)
	}

	for _, want := range []string{
		"Argument of type 'unknown' is not assignable to parameter of type 'string | number | Date'.",
		"Current source: package.json",
		`"react-day-picker":"^9.13.0"`,
		"Current source: " + bookingFile,
		"1: import type { Locale }",
		"3:   return new Date(options);",
	} {
		if !strings.Contains(capturedPrompt, want) {
			t.Fatalf("repair prompt missing %q\nprompt:\n%s", want, capturedPrompt)
		}
	}
	if _, err := os.Stat(filepath.Join(root, bookingFile)); err != nil {
		t.Fatal(err)
	}
}

func TestRepairBuildIncludesPreviousAttemptHistoryAndRetriesEmptyWrite(t *testing.T) {
	bookingFile := "src/components/detail/BookingCard.tsx"
	ctx, database, _, chatID, _ := setupVerifyTestProject(t, map[string]string{
		"package.json": `{"dependencies":{"react-day-picker":"^9.13.0"}}`,
		bookingFile:    "export const phase = 'initial';\n",
	})

	if err := db.NewMessageRepository(database).SaveBuildCheckpoint(ctx, chatID, &db.BuildCheckpoint{
		Prompt:    "Build booking card",
		Objective: "Build booking card",
		Steps:     []db.BuildStep{{Title: "Booking", Goal: "Add booking card", Files: []string{bookingFile}}},
		Next:      1,
		Changed:   true,
	}); err != nil {
		t.Fatal(err)
	}

	var calls atomic.Int32
	var prompts []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req llm.ChatRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil || len(req.Messages) < 2 {
			http.Error(w, "invalid request", http.StatusBadRequest)
			return
		}
		prompts = append(prompts, req.Messages[len(req.Messages)-1].Content)
		switch calls.Add(1) {
		case 1:
			// 第一次仅输出说明文字而不写盘，应触发即时纠错而不是浪费一次自愈机会
			writeBuildReply(w, "I will update BookingCard.tsx to fix the type issue.")
		case 2:
			writeBuildReply(w, fmt.Sprintf("<liorui-write path=%q>export const phase = 'second';</liorui-write>", bookingFile))
		default:
			writeBuildReply(w, fmt.Sprintf("<liorui-write path=%q>export const phase = 'fixed';</liorui-write>", bookingFile))
		}
	}))
	defer server.Close()

	if err := db.NewSettingsRepository(database).SetMany(ctx, map[string]string{
		"llm.base_url": server.URL,
		"llm.model":    "repair-test",
	}); err != nil {
		t.Fatal(err)
	}

	service := testBuildService(database)
	service.SetBuildProblems(tsc.NewProblemsService(db.NewAppRepository(database), stubTscRunner{
		run: func(_ context.Context, dir string) (string, error) {
			data, err := os.ReadFile(filepath.Join(dir, bookingFile))
			if err != nil {
				return "", err
			}
			content := string(data)
			switch {
			case strings.Contains(content, "'initial'"):
				return bookingFile + "(1,14): error TS2339: Property 'year' does not exist on type 'FormatLongFnOptions'.", fmt.Errorf("exit code 2")
			case strings.Contains(content, "'second'"):
				return bookingFile + "(1,14): error TS2769: No overload matches this call.\n  Overload 1 of 4 failed.", fmt.Errorf("exit code 2")
			default:
				return "", nil
			}
		},
	}))

	if err := service.StreamChat(ctx, StreamChatRequest{ChatID: chatID, Mode: "build", Resume: true}); err != nil {
		t.Fatalf("expected repair with empty-write recovery and history feedback to succeed, got: %v", err)
	}
	if calls.Load() != 3 {
		t.Fatalf("expected 3 model calls (1 empty write + 1 retry + 1 second attempt), got %d", calls.Load())
	}
	if !strings.Contains(prompts[1], "did not write any files") {
		t.Fatalf("expected empty-write retry instruction in second prompt, got:\n%s", prompts[1])
	}
	if !strings.Contains(prompts[2], "Previous repair attempt") || !strings.Contains(prompts[2], "Property 'year' does not exist") {
		t.Fatalf("expected previous attempt failure summary in third prompt, got:\n%s", prompts[2])
	}
}

func TestFirstBuildIssueRemainsSingleLine(t *testing.T) {
	issue := firstBuildIssue([]tsc.DiagnosticItem{
		{
			File:     "src/components/detail/BookingCard.tsx",
			Line:     141,
			Column:   31,
			Severity: "error",
			Message:  "TS2769: No overload matches this call.",
			Details:  []string{"  Overload 1 of 4 failed."},
		},
	})
	if strings.Contains(issue, "\n") {
		t.Fatalf("firstBuildIssue should stay single-line, got %q", issue)
	}
	if issue != "src/components/detail/BookingCard.tsx:141 TS2769: No overload matches this call." {
		t.Fatalf("unexpected firstBuildIssue: %q", issue)
	}
}

func TestBuildRunsFinalLocalizationCheckAndMergesMissingKeys(t *testing.T) {
	bookingFile := "src/components/detail/BookingCard.tsx"
	ctx, database, _, chatID, root := setupVerifyTestProject(t, map[string]string{
		"package.json": `{"dependencies":{"react":"^19.0.0"}}`,
		bookingFile: `
import { useI18n } from "@/i18n/runtime";
export function BookingCard() {
  const { t } = useI18n();
  return <button>{t("detail.booking.cta")} {t("detail.booking.save", { amount: 100 })}</button>;
}
`,
		config.LocalizationMessagesPath: `{
  "en": {
    "nav.home": "Home",
    "home.title": "Coastline",
    "home.subtitle": "Slow travel"
  },
  "zh": {
    "nav.home": "首页",
    "home.title": "   ",
    "home.subtitle": "慢旅行"
  },
  "ja": {
    "nav.home": "ホーム",
    "home.title": "海岸線"
  },
  "fr": {
    "nav.home": "Accueil"
  }
}`,
	})

	apps := db.NewAppRepository(database)
	bps := blueprint.NewBlueprintService(db.NewBlueprintRepository(database), apps, database)
	if err := bps.SaveBlueprint(ctx, blueprint.BlueprintDTO{
		ChatID:          chatID,
		AppName:         "Travel Site",
		DesignDirection: "Coastal travel guide",
		PrimaryColor:    "#2F7F8F",
		AppLocales:      []string{"en", "zh", "ja"},
	}); err != nil {
		t.Fatal(err)
	}
	if err := bps.ApproveBlueprint(ctx, chatID); err != nil {
		t.Fatal(err)
	}

	if err := db.NewMessageRepository(database).SaveBuildCheckpoint(ctx, chatID, &db.BuildCheckpoint{
		Prompt:    "Build travel booking card",
		Objective: "Build booking card",
		Steps:     []db.BuildStep{{Title: "Booking", Goal: "Add booking card", Files: []string{bookingFile}}},
		Next:      1,
		Changed:   true,
	}); err != nil {
		t.Fatal(err)
	}

	var repairPrompts []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req llm.ChatRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil || len(req.Messages) < 2 {
			http.Error(w, "invalid request", http.StatusBadRequest)
			return
		}
		repairPrompts = append(repairPrompts, req.Messages[len(req.Messages)-1].Content)
		// 模型只需返回缺失/异常词条的增量 JSON，原有 nav.home 必须完整保留且 fr 被移除
		writeBuildReply(w, `{
  "en": {
    "detail.booking.cta": "Reserve now",
    "detail.booking.save": "Save {amount}"
  },
  "zh": {
    "home.title": "海岸线",
    "detail.booking.cta": "立即预订",
    "detail.booking.save": "立省 {amount}"
  },
  "ja": {
    "home.subtitle": "スロートラベル",
    "detail.booking.cta": "今すぐ予約",
    "detail.booking.save": "{amount}お得"
  }
}`)
	}))
	defer server.Close()

	if err := db.NewSettingsRepository(database).SetMany(ctx, map[string]string{
		"llm.base_url": server.URL,
		"llm.model":    "l10n-test",
	}); err != nil {
		t.Fatal(err)
	}

	var events []string
	service := testBuildService(database)
	service.SetBuildProblems(tsc.NewProblemsService(apps, stubTscRunner{
		run: func(context.Context, string) (string, error) {
			events = append(events, "tsc")
			return "", nil
		},
	}))

	if err := service.StreamChat(ctx, StreamChatRequest{ChatID: chatID, Mode: "build", Resume: true}); err != nil {
		t.Fatalf("expected localization auto-repair to pass build verification, got: %v", err)
	}
	if len(repairPrompts) != 1 {
		t.Fatalf("expected 1 localization patch call, got %d", len(repairPrompts))
	}
	if !strings.Contains(repairPrompts[0], "detail.booking.save") || !strings.Contains(repairPrompts[0], "{amount}") {
		t.Fatalf("expected localization repair prompt to include key usage and placeholder, got:\n%s", repairPrompts[0])
	}
	if len(events) < 2 {
		t.Fatalf("expected initial check + post-repair verification check, got %v", events)
	}

	raw, err := os.ReadFile(filepath.Join(root, config.LocalizationMessagesPath))
	if err != nil {
		t.Fatal(err)
	}
	var saved map[string]map[string]string
	if err := json.Unmarshal(raw, &saved); err != nil {
		t.Fatal(err)
	}
	if _, hasExtra := saved["fr"]; hasExtra {
		t.Fatalf("expected unconfigured locale fr to be removed, got %+v", saved)
	}
	if saved["en"]["nav.home"] != "Home" || saved["zh"]["nav.home"] != "首页" || saved["ja"]["nav.home"] != "ホーム" {
		t.Fatalf("expected existing translations to be preserved, got %+v", saved)
	}
	if saved["zh"]["home.title"] != "海岸线" || saved["ja"]["home.subtitle"] != "スロートラベル" || saved["ja"]["detail.booking.cta"] != "今すぐ予約" {
		t.Fatalf("expected missing and empty entries to be merged, got %+v", saved)
	}
}

func TestBuildLocalizationRepairBatchesLargeMissingKeySet(t *testing.T) {
	pageFile := "src/pages/Index.tsx"
	var tCalls []string
	for i := 1; i <= config.LocalizationRepairBatchSize+5; i++ {
		tCalls = append(tCalls, fmt.Sprintf(`{t("item.title%02d")}`, i))
	}
	ctx, database, _, chatID, root := setupVerifyTestProject(t, map[string]string{
		"package.json": `{"dependencies":{"react":"^19.0.0"}}`,
		pageFile: fmt.Sprintf(`
import { useI18n } from "@/i18n/runtime";
export default function Index() {
  const { t } = useI18n();
  return <div>%s</div>;
}
`, strings.Join(tCalls, "")),
		config.LocalizationMessagesPath: `{"en":{"base.ok":"OK"},"zh":{"base.ok":"确定"}}`,
	})

	apps := db.NewAppRepository(database)
	bps := blueprint.NewBlueprintService(db.NewBlueprintRepository(database), apps, database)
	if err := bps.SaveBlueprint(ctx, blueprint.BlueprintDTO{
		ChatID:          chatID,
		AppName:         "Travel Site",
		DesignDirection: "Coastal travel guide",
		PrimaryColor:    "#2F7F8F",
		AppLocales:      []string{"en", "zh"},
	}); err != nil {
		t.Fatal(err)
	}
	if err := bps.ApproveBlueprint(ctx, chatID); err != nil {
		t.Fatal(err)
	}
	if err := db.NewMessageRepository(database).SaveBuildCheckpoint(ctx, chatID, &db.BuildCheckpoint{
		Prompt:    "Build travel site",
		Objective: "Build travel site",
		Steps:     []db.BuildStep{{Title: "Home", Goal: "Add home", Files: []string{pageFile}}},
		Next:      1,
		Changed:   true,
	}); err != nil {
		t.Fatal(err)
	}

	var batchCalls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req llm.ChatRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil || len(req.Messages) < 2 {
			http.Error(w, "invalid request", http.StatusBadRequest)
			return
		}
		batchCalls.Add(1)
		user := req.Messages[len(req.Messages)-1].Content
		patch := map[string]map[string]string{"en": {}, "zh": {}}
		for i := 1; i <= config.LocalizationRepairBatchSize+5; i++ {
			key := fmt.Sprintf("item.title%02d", i)
			if strings.Contains(user, key) {
				patch["en"][key] = fmt.Sprintf("Title %02d", i)
				patch["zh"][key] = fmt.Sprintf("标题 %02d", i)
			}
		}
		encoded, _ := json.Marshal(patch)
		writeBuildReply(w, string(encoded))
	}))
	defer server.Close()

	if err := db.NewSettingsRepository(database).SetMany(ctx, map[string]string{
		"llm.base_url": server.URL,
		"llm.model":    "l10n-batch-test",
	}); err != nil {
		t.Fatal(err)
	}

	service := testBuildService(database)
	service.SetBuildProblems(tsc.NewProblemsService(apps, stubTscRunner{
		run: func(context.Context, string) (string, error) { return "", nil },
	}))

	if err := service.StreamChat(ctx, StreamChatRequest{ChatID: chatID, Mode: "build", Resume: true}); err != nil {
		t.Fatalf("expected batched localization repair to succeed, got: %v", err)
	}
	if batchCalls.Load() != 2 {
		t.Fatalf("expected 2 repair batches for %d missing keys, got %d", config.LocalizationRepairBatchSize+5, batchCalls.Load())
	}
	issues, err := checkProductLanguageResources(root, []string{"en", "zh"})
	if err != nil || len(issues) != 0 {
		t.Fatalf("expected 0 localization issues after batched repair, got %+v, err=%v", issues, err)
	}
}
