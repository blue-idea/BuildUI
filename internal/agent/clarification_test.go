package agent

import (
	"context"
	"encoding/json"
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
	"buildui/internal/plugins"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// v31.REQ-001 / v31.REQ-003：澄清阶段聚焦功能/UI/配色，严禁技术架构，并遵守当前语言设置与容错重试。
func TestStreamClarification_ScopeLocaleRetryAndPersistence(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	writeLocaleScaffoldMarker(t, root)
	database, err := db.Open(ctx, filepath.Join(t.TempDir(), "clarify-agent.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()

	apps := db.NewAppRepository(database)
	chats := db.NewChatRepository(database)
	messages := db.NewMessageRepository(database)
	bps := blueprint.NewBlueprintService(db.NewBlueprintRepository(database), apps, database)

	appID, err := apps.Create(ctx, &db.AppEntity{Name: "Habit Tracker", Path: root, NeedsAppBlueprint: true})
	if err != nil {
		t.Fatal(err)
	}
	chatID, err := chats.Create(ctx, &db.ChatEntity{AppID: appID, Title: "Habit Tracker"})
	if err != nil {
		t.Fatal(err)
	}

	var calls atomic.Int32
	var seenSystem string
	model := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req llm.ChatRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil || len(req.Messages) < 2 {
			http.Error(w, "invalid request", http.StatusBadRequest)
			return
		}
		attempt := calls.Add(1)
		seenSystem = req.Messages[0].Content
		if attempt == 1 {
			// 结构正确但题数不足时也应自动重试。
			writeBuildReply(w, `{"questions":[{"id":"project_pages","category":"ui","question":"需要哪些页面？","type":"multi_choice","options":["首页","统计"]}]}`)
			return
		}
		writeBuildReply(w, "```json\n"+`{
			"summary": "为了更准确地设计界面，请先确认以下功能与视觉偏好：",
			"questions": [
				{"id": "q1", "category": "features", "question": "核心页面需要包含哪些功能模块？", "type": "multi_choice", "options": ["今日打卡看板", "习惯连击日历", "数据统计图表"], "allowCustom": true},
				{"id": "q2", "category": "ui", "question": "偏好哪种界面布局风格？", "type": "single_choice", "options": ["极简卡片流", "侧栏工作台"], "allowCustom": true},
				{"id": "q3", "category": "palette", "question": "希望采用什么主色调氛围？", "type": "single_choice", "options": ["柔和森林绿", "暖阳琥珀橙"], "allowCustom": true},
				{"id": "project_pages", "category": "ui", "question": "需要哪些页面？", "type": "multi_choice", "options": ["打卡首页", "习惯统计"]}
			]
		}`+"\n```")
	}))
	defer model.Close()

	settings := db.NewSettingsRepository(database)
	if err := settings.SetMany(ctx, map[string]string{
		"llm.base_url": model.URL,
		"llm.model":    "clarify-test",
	}); err != nil {
		t.Fatal(err)
	}

	emitter := &mockEventEmitter{}
	service := NewChatService(chats, apps, bps, emitter)
	service.SetModelRepositories(settings, messages)

	err = service.StreamChat(ctx, StreamChatRequest{
		ChatID: chatID,
		Mode:   "build",
		Stage:  config.ChatStageClarify,
		Locale: "zh",
		Prompt: "帮我做一个习惯打卡应用",
	})
	if err != nil {
		t.Fatalf("StreamChat clarify failed: %v", err)
	}
	if calls.Load() != 2 {
		t.Fatalf("expected 2 attempts (1 retry), got %d", calls.Load())
	}

	// 验证模型收到中文语言、动态页面选项和题数要求。
	if !strings.Contains(seenSystem, "Simplified Chinese") ||
		!strings.Contains(seenSystem, "features") ||
		!strings.Contains(seenSystem, "palette") ||
		!strings.Contains(seenSystem, "project_pages") ||
		!strings.Contains(seenSystem, "4 to 6") ||
		!strings.Contains(seenSystem, "Do NOT ask about technical architecture") {
		t.Fatalf("clarification system prompt missing expected guardrails:\n%s", seenSystem)
	}

	// 验证事件广播包含页面选择题和语言题。
	var gotClarification *blueprint.Questionnaire
	var progressMsgs []string
	for _, ev := range emitter.events {
		switch ev.Name {
		case "chat:clarification":
			if q, ok := ev.Data.(blueprint.Questionnaire); ok {
				gotClarification = &q
			} else if qPtr, ok := ev.Data.(*blueprint.Questionnaire); ok {
				gotClarification = qPtr
			}
		case "chat:progress":
			if m, ok := ev.Data.(map[string]any); ok {
				if msg, ok := m["message"].(string); ok {
					progressMsgs = append(progressMsgs, msg)
				}
			}
		}
	}
	if gotClarification == nil || len(gotClarification.Questions) != 5 || gotClarification.ChatID != chatID {
		t.Fatalf("expected page structure and product language questions, got %+v", gotClarification)
	}
	pages := gotClarification.Questions[3]
	if pages.ID != "project_pages" || pages.Type != "multi_choice" || !pages.AllowCustom || pages.Question != "需要生成哪些页面？" ||
		strings.Join(pages.Options, ",") != "打卡首页,习惯统计" {
		t.Fatalf("expected localized project-specific page choices, got %+v", pages)
	}
	// v35.REQ-001-AC-002：系统补齐本地化的可选语言多选题。
	languages := gotClarification.Questions[4]
	if languages.ID != "product_languages" || languages.Type != "multi_choice" || !languages.AllowCustom || !strings.Contains(languages.Question, "英文") {
		t.Fatalf("missing localized product languages question: %+v", languages)
	}
	if len(progressMsgs) == 0 || !strings.Contains(strings.Join(progressMsgs, "\n"), "澄清") {
		t.Fatalf("expected localized Chinese progress message, got %v", progressMsgs)
	}

	// 验证未创建蓝图且写盘门禁仍拦截
	if _, err := bps.GetBlueprint(ctx, chatID); err == nil {
		t.Fatal("blueprint must not exist before clarification submission")
	}
	if err := bps.EnsureWriteAllowed(ctx, chatID); err == nil {
		t.Fatal("write gate must still block before blueprint approval")
	}

	// 验证持久化到数据库
	rawClarify, err := messages.GetClarification(ctx, chatID)
	if err != nil || !strings.Contains(rawClarify, "习惯连击日历") {
		t.Fatalf("expected persisted clarification json, got %q, err=%v", rawClarify, err)
	}
}

// v31.REQ-004：验证澄清 -> 蓝图 -> 规划/构建全链路不丢失 Plugin 与设计系统预设提示词注入，且遵守语言设置。
func TestClarifyToBlueprintToBuild_PreservesPluginsAndDesignSystem(t *testing.T) {
	for _, finish := range []string{"length", "stop", "empty"} {
		t.Run(finish, func(t *testing.T) { testClarifyToBlueprintToBuild(t, finish) })
	}
}

func testClarifyToBlueprintToBuild(t *testing.T, finish string) {
	ctx := context.Background()
	root := t.TempDir()
	writeLocaleScaffoldMarker(t, root)
	database, err := db.Open(ctx, filepath.Join(t.TempDir(), "full-flow.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()

	apps := db.NewAppRepository(database)
	chats := db.NewChatRepository(database)
	messages := db.NewMessageRepository(database)
	bps := blueprint.NewBlueprintService(db.NewBlueprintRepository(database), apps, database)

	appID, err := apps.Create(ctx, &db.AppEntity{Name: "SaaS Studio", Path: root, NeedsAppBlueprint: true})
	if err != nil {
		t.Fatal(err)
	}
	chatID, err := chats.Create(ctx, &db.ChatEntity{AppID: appID, Title: "SaaS Studio"})
	if err != nil {
		t.Fatal(err)
	}

	pluginStore, err := plugins.NewService(database, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	remote := mcp.NewServer(&mcp.Implementation{Name: "Design MCP", Version: "1"}, nil)
	remote.AddTool(&mcp.Tool{Name: "fetch_tokens", InputSchema: map[string]string{"type": "object"}}, func(context.Context, *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		return &mcp.CallToolResult{}, nil
	})
	handler := mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server { return remote }, &mcp.StreamableHTTPOptions{Stateless: true, JSONResponse: true})
	mcpHTTP := httptest.NewServer(handler)
	defer mcpHTTP.Close()

	savedPlugin, err := pluginStore.Save(ctx, plugins.Input{
		Name:      "Mobbin Design",
		Transport: "http",
		Endpoint:  mcpHTTP.URL,
		Enabled:   true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := pluginStore.SetToolPermission(ctx, savedPlugin.ID, "fetch_tokens", true); err != nil {
		t.Fatal(err)
	}

	const styleInjection = "Design System & Visual Language Specification: Cyberpunk Neon (#00ffcc on #0a0a12)."
	initialPrompt := "Create a SaaS analytics studio with Japanese interface support\n\n[Design System Style Prompt]\n" + styleInjection

	var seenClarify, seenBlueprint, seenPlan, seenBuild atomic.Bool
	var blueprintAttempts, buildAttempts atomic.Int32
	model := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Messages  []llm.ChatMessage                       `json:"messages"`
			Tools     []struct{ Function llm.ToolDefinition } `json:"tools"`
			MaxTokens int                                     `json:"max_tokens"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil || len(req.Messages) < 2 {
			http.Error(w, "invalid request", http.StatusBadRequest)
			return
		}
		system := req.Messages[0].Content
		if buildAttempts.Load() == 0 && (len(req.Tools) != 1 || !strings.Contains(system, "Use the selected plugins") || !strings.Contains(system, "Mobbin Design")) {
			t.Errorf("missing selected plugin tools or instructions at stage; tools=%d", len(req.Tools))
		}
		if !seenBlueprint.Load() && !strings.Contains(system, "Simplified Chinese") {
			t.Errorf("missing Simplified Chinese directive in clarification or blueprint prompt")
		}

		allMessagesText := system
		for _, m := range req.Messages {
			allMessagesText += "\n" + m.Content
		}
		if !strings.Contains(allMessagesText, styleInjection) {
			t.Errorf("lost [Design System Style Prompt] injection across stages")
		}

		switch {
		case strings.Contains(system, "Clarification Protocol"):
			seenClarify.Store(true)
			if !strings.Contains(system, "already selected a Design System") {
				t.Errorf("clarify prompt should recognize existing Design System preset")
			}
			writeBuildReply(w, `{"summary":"请确认需要展示的核心模块：","questions":[
				{"id":"q1","category":"features","question":"需要哪些核心功能？","type":"multi_choice","options":["实时看板","团队权限"],"allowCustom":true},
				{"id":"project_pages","category":"ui","question":"需要生成哪些页面？","type":"multi_choice","options":["实时看板","团队管理"]},
				{"id":"q2","category":"ui","question":"看板的信息密度如何？","type":"text"},
				{"id":"q3","category":"features","question":"需要展示哪些指标？","type":"text"},
				{"id":"q4","category":"features","question":"用户需要哪些筛选条件？","type":"text"}]}`)
		case strings.Contains(system, "Build planning protocol"):
			seenPlan.Store(true)
			assertProductLocalePrompt(t, system)
			writeBuildReply(w, `{"objective":"构建SaaS工作室","steps":[{"title":"Create App","goal":"Create App page","files":["src/App.tsx","src/Dashboard.tsx","src/Settings.tsx"]}]}`)
		case strings.Contains(system, "Propose the blueprint"):
			seenBlueprint.Store(true)
			if !strings.Contains(allMessagesText, "实时看板") {
				t.Errorf("blueprint prompt missing user clarification answers")
			}
			if !strings.Contains(system, "requestedLocales") || !strings.Contains(allMessagesText, "Japanese interface support") {
				t.Errorf("blueprint prompt does not preserve explicit product language requirements")
			}
			attempt := blueprintAttempts.Add(1)
			wantBudget := 6144
			if attempt > 1 && finish == "length" {
				wantBudget = 8192
			}
			if req.MaxTokens != wantBudget {
				t.Errorf("blueprint attempt %d after %s used %d output tokens, want %d", attempt, finish, req.MaxTokens, wantBudget)
			}
			if attempt == 1 {
				if finish == "empty" {
					writeBuildReply(w, "")
					return
				}
				writeBuildReplyWithFinish(w, `{"appName":"SaaS Studio","designDirection":"cut off`, finish)
				return
			}
			writeBuildReply(w, `{"appName":"SaaS Studio","designDirection":"赛博霓虹暗黑设计","pages":["实时看板：查看核心指标","团队管理：编辑权限"],"primaryColor":"#00ffcc","themeId":"cyberpunk-neon","visuals":[],"requestedLocales":["ja","EN","invalid!","ja"]}`)
		case strings.Contains(system, "Discuss the user's project"):
			if req.MaxTokens != 4096 {
				t.Errorf("regular plan conversation used %d output tokens, want 4096", req.MaxTokens)
			}
			writeBuildReply(w, "Review the dashboard plan.")
		default:
			seenBuild.Store(true)
			assertProductLocalePrompt(t, system)
			switch buildAttempts.Add(1) {
			case 1:
				writeBuildReplyWithFinish(w, `<liorui-write path="src/App.tsx">export default function App() { return <div>SaaS</div>; }</liorui-write><liorui-write path="src/Dashboard.tsx">truncated`, "length")
			case 2:
				if !strings.Contains(allMessagesText, `Files already written in this turn: ["src/App.tsx"]`) ||
					!strings.Contains(allMessagesText, `Write only "src/Dashboard.tsx"`) || len(req.Tools) != 0 {
					t.Error("continuation should preserve the completed file and focus on the interrupted file without a new lookup")
				}
				writeBuildReply(w, `<liorui-write path="src/Dashboard.tsx">export default function Dashboard() { return <main>Dashboard</main>; }</liorui-write>`)
			default:
				if !strings.Contains(allMessagesText, `Write only "src/Settings.tsx"`) {
					t.Error("continuation should move to the next required file")
				}
				writeBuildReply(w, `<liorui-write path="src/Settings.tsx">export default function Settings() { return <main>Settings</main>; }</liorui-write>`)
			}
		}
	}))
	defer model.Close()

	if err := db.NewSettingsRepository(database).SetMany(ctx, map[string]string{
		"llm.base_url": model.URL,
		"llm.model":    "blueprint-compatible-" + finish,
	}); err != nil {
		t.Fatal(err)
	}

	service := testBuildService(database)
	service.SetPlugins(pluginStore)

	// 1. 首页发起澄清（携带 PluginAutomation 和 [Design System Style Prompt]）
	err = service.StreamChat(ctx, StreamChatRequest{
		ChatID:           chatID,
		Mode:             "build",
		Stage:            config.ChatStageClarify,
		Locale:           "zh",
		Prompt:           initialPrompt,
		PluginAutomation: &plugins.ProjectAutomation{Enabled: true, PluginIDs: []int64{savedPlugin.ID}},
	})
	if err != nil {
		t.Fatalf("clarify stage failed: %v", err)
	}

	// 2. 提交澄清选项进入蓝图阶段（不重复传入 PluginAutomation，验证数据库自动恢复）
	err = service.StreamChat(ctx, StreamChatRequest{
		ChatID:     chatID,
		Mode:       "build",
		Stage:      config.ChatStageBlueprint,
		Locale:     "zh",
		AppLocales: []string{"fr"},
		Prompt:     "[Clarification Answers]\n1. 需要哪些核心功能？: 实时看板",
	})
	if err != nil {
		t.Fatalf("blueprint stage failed: %v", err)
	}
	draft, err := bps.GetBlueprint(ctx, chatID)
	if err != nil {
		t.Fatal(err)
	}
	encoded, err := json.Marshal(draft)
	if err != nil || !strings.Contains(string(encoded), `"appLocales":["en","fr","ja"]`) {
		t.Fatalf("expected normalized and persisted product languages, got %s, err=%v", encoded, err)
	}
	if draft.DesignDirection != "赛博霓虹暗黑设计\n\n- 实时看板：查看核心指标\n- 团队管理：编辑权限" {
		t.Fatalf("expected shared design and both page outlines in the saved blueprint, got %q", draft.DesignDirection)
	}

	// 验证生成蓝图后自动清理澄清缓存
	if remaining, err := messages.GetClarification(ctx, chatID); err != nil || remaining != "" {
		t.Fatalf("expected clarification cache cleared after blueprint, got %q, err=%v", remaining, err)
	}

	// 3. 批准蓝图并执行代码生成
	if err := bps.ApproveBlueprint(ctx, chatID); err != nil {
		t.Fatal(err)
	}
	err = service.StreamChat(ctx, StreamChatRequest{
		ChatID: chatID,
		Mode:   "build",
		Locale: "en",
		Prompt: "Implement the approved blueprint and the original user request.",
	})
	if err != nil {
		t.Fatalf("build stage failed: %v", err)
	}

	if !seenClarify.Load() || !seenBlueprint.Load() || !seenPlan.Load() || !seenBuild.Load() {
		t.Fatalf("not all stages executed: clarify=%v blueprint=%v plan=%v build=%v",
			seenClarify.Load(), seenBlueprint.Load(), seenPlan.Load(), seenBuild.Load())
	}
	if blueprintAttempts.Load() != 2 || buildAttempts.Load() != 3 {
		t.Fatalf("expected one blueprint retry and two file continuations, got %d/%d calls", blueprintAttempts.Load(), buildAttempts.Load())
	}
	if err := service.StreamChat(ctx, StreamChatRequest{ChatID: chatID, Mode: "plan", Prompt: "Review the approved dashboard."}); err != nil {
		t.Fatalf("regular plan conversation failed: %v", err)
	}
}

func writeLocaleScaffoldMarker(t *testing.T, root string) {
	t.Helper()
	dir := filepath.Join(root, "src", "i18n")
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "runtime.tsx"), nil, 0644); err != nil {
		t.Fatal(err)
	}
}

// v35.REQ-001-AC-004、v35.REQ-002-AC-001：重新组装提示词时仍独立保留两种语言。
func assertProductLocalePrompt(t *testing.T, system string) {
	t.Helper()
	if !strings.Contains(system, "LiorUI conversation language: English") || !strings.Contains(system, `["en","fr","ja"]`) {
		t.Errorf("missing separate conversation and product languages: %s", system)
	}
}

func TestDecodeClarificationNormalizesJapanesePages(t *testing.T) {
	raw := `{"questions":[
		{"id":"project_pages","question":"Which pages?", "type":"multi_choice","options":["ダッシュボード","習慣の統計"]},
		{"id":"page_structure","question":"Single-page or multi-page?","options":["Single page","Multi page"]},
		{"id":"q1","question":"優先する機能は？"},
		{"id":"q2","question":"通知の頻度は？"},
		{"id":"q3","question":"好みの配色は？"}
	]}`
	q, err := decodeClarification(raw, "ja", true)
	if err != nil || len(q.Questions) != 5 {
		t.Fatalf("expected five questions including the system language question, got %+v, %v", q, err)
	}
	if page := q.Questions[0]; page.Question != "どのページを生成しますか？" ||
		!page.AllowCustom || strings.Join(page.Options, ",") != "ダッシュボード,習慣の統計" {
		t.Fatalf("expected localized project-specific choices, got %+v", page)
	}
	if _, err := decodeClarification(raw, "ja", false); err == nil {
		t.Fatal("expected rejection when removing the legacy question leaves fewer than five questions")
	}
	if _, err := decodeClarification(strings.Replace(raw, "page_structure", "q5", 1), "ja", false); err == nil {
		t.Fatal("expected legacy page-mode question to be filtered even without the legacy ID")
	}
	if _, err := decodeClarification(strings.Replace(raw, "project_pages", "q6", 1), "ja", true); err == nil {
		t.Fatal("expected rejection when the page selection question is missing")
	}
}
