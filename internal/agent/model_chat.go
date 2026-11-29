package agent

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"path/filepath"
	"slices"
	"strings"

	"buildui/internal/blueprint"
	"buildui/internal/config"
	"buildui/internal/db"
	"buildui/internal/errs"
	"buildui/internal/llm"
	"buildui/internal/scaffold"
	"buildui/internal/workspace"
)

// BlueprintPrompt 规定 Web 和原生应用共用的精简蓝图格式。
const BlueprintPrompt = `Propose the blueprint for the user's requested app. Reply with only one JSON object, without Markdown fences, using these fields:
{
  "appName": "...",
  "designDirection": "...",
  "pages": ["Page name: purpose and main user action"],
  "primaryColor": "#123456",
  "themeId": "default",
  "visuals": []
}
Describe shared design choices once in designDirection. In pages, write one short entry for each selected page or screen, keeping all selected pages. If the user left the page list open, list only the pages needed for the core flow. Keep navigation and visual decisions concise.
List at most three essential visual assets. Each asset has id, type (logo, illustration, photo, icon, or background), a short description, and a short prompt. Use an empty visuals array if none are needed.
Do not generate translations, production copy, implementation details, or code. Approval is required before implementation.`

const nativeBlueprintPrompt = BlueprintPrompt + "\nFor native apps, summarize navigation and return paths in the relevant screen entries."

var (
	errInvalidBlueprint   = errs.NewExternalError("The model did not return a valid blueprint. Try again.", nil)
	errEmptyModelResponse = errs.NewExternalError("The model returned an empty response.", nil)
)

// StreamChat 使用当前保存的模型发起一轮真实对话。
func (s *ChatService) StreamChat(ctx context.Context, req StreamChatRequest) error {
	if req.ChatID <= 0 || (!req.Resume && strings.TrimSpace(req.Prompt) == "" && len(req.Attachments) == 0) {
		return errs.NewValidationError("A chat and a prompt or attachment are required.", nil)
	}
	if req.Resume && req.Mode != "build" {
		return errs.NewValidationError("Select Build mode to resume this build.", nil)
	}
	if s.settingsRepo == nil || s.messageRepo == nil {
		return errs.NewPreconditionError("Model settings are unavailable.", nil)
	}
	return s.runSession(ctx, req.ChatID, func(runCtx context.Context) error {
		return s.streamModel(runCtx, req)
	})
}

func (s *ChatService) loadModel(ctx context.Context, provider, explicitModel string) (*llm.OpenAIClient, string, error) {
	if s.settingsRepo == nil {
		return nil, "", errs.NewPreconditionError("Model settings are unavailable.", nil)
	}
	settings, err := s.settingsRepo.GetAll(ctx)
	if err != nil {
		return nil, "", err
	}

	targetProvider := strings.TrimSpace(provider)
	if targetProvider == "" || targetProvider == "auto" {
		targetProvider = strings.TrimSpace(settings["llm.active_provider"])
		if targetProvider == "" {
			targetProvider = strings.TrimSpace(settings["llm.provider"])
		}
		if targetProvider == "" {
			targetProvider = "openai"
		}
	}

	prefix := fmt.Sprintf("llm.providers.%s.", targetProvider)
	endpoint := strings.TrimSpace(settings[prefix+"base_url"])
	apiKey := strings.TrimSpace(settings[prefix+"api_key"])
	model := strings.TrimSpace(settings[prefix+"model"])

	// 向后兼容：若独立 Provider 无配置，则回退读取旧全局配置
	if endpoint == "" && model == "" {
		legacyProvider := strings.TrimSpace(settings["llm.provider"])
		if legacyProvider == targetProvider || targetProvider == "openai" || legacyProvider == "" {
			endpoint = strings.TrimSpace(settings["llm.base_url"])
			apiKey = strings.TrimSpace(settings["llm.api_key"])
			model = strings.TrimSpace(settings["llm.model"])
		}
	}

	// 若请求显式指定了具体 Model，优先使用
	if explicitModel := strings.TrimSpace(explicitModel); explicitModel != "" {
		model = explicitModel
	}

	if model == "" || endpoint == "" {
		return nil, "", errs.NewPreconditionError("Configure the model and API URL in Settings.", nil)
	}
	return llm.NewOpenAIClient(endpoint, apiKey, model), model, nil
}

func configureBuildModel(request *llm.ChatRequest) {
	request.MaxTokens = config.ModelBuildMaxTokens
	// Hy4 Flash 的推理可能耗尽整个输出额度，构建请求直接生成计划或代码。
	request.DisableThinking = config.SupportsHy4FlashThinking(request.Model)
	if config.SupportsDeepSeekThinking(request.Model) {
		// V4 构建优先把补全预算留给完整代码，兼顾可能保留推理的中转服务。
		request.DisableThinking = true
		request.MaxTokens = config.ModelDeepSeekBuildMaxTokens
	}
}

func (s *ChatService) streamModel(ctx context.Context, req StreamChatRequest) error {
	chat, err := s.chatRepo.GetByID(ctx, req.ChatID)
	if err != nil {
		return err
	}
	app, err := s.appRepo.GetByID(ctx, chat.AppID)
	if err != nil {
		return err
	}
	automation, err := s.resolvePluginAutomation(ctx, app.ID, req.PluginAutomation)
	if err != nil {
		return err
	}
	client, model, err := s.loadModel(ctx, req.Provider, req.Model)
	if err != nil {
		return err
	}
	bp, err := s.bpService.GetBlueprint(ctx, req.ChatID)
	var missing *errs.LiorUIError
	if err != nil && !(errors.As(err, &missing) && missing.Kind == errs.KindNotFound) {
		return err
	}
	if req.Resume && (bp == nil || !bp.Approved) {
		return errs.NewPreconditionError("Approve the blueprint before resuming a build.", nil)
	}

	assembler := NewPromptAssembler()
	history, err := s.messageRepo.ListByChatID(ctx, req.ChatID)
	if err != nil {
		return err
	}
	chatHistory := make([]llm.ChatMessage, 0, len(history))
	for _, msg := range history {
		chatHistory = append(chatHistory, llm.ChatMessage{Role: msg.Role, Content: msg.Content})
	}

	isClarify := req.Stage == config.ChatStageClarify && (bp == nil || !bp.Approved)
	langDirective := llmLanguageDirective(req.Locale)
	stackContext := projectStackContext(app.Path)
	localizedScaffold := hasLocalizationScaffold(app.Path)

	system := BlueprintPrompt
	switch {
	case isClarify:
		system = buildClarificationPrompt(req.Locale, hasDesignSystemPrompt(req.Prompt, chatHistory), stackContext, localizedScaffold)
	case bp == nil || !bp.Approved:
		if stackContext != "" {
			if workspace.UsesExpo(app.Path) {
				system = nativeBlueprintPrompt
			}
			system += stackContext
		}
		system += "\nSynthesize the user's original requirements (including any [Design System Style Prompt] palette/style specification) together with their clarification answers into a cohesive blueprint."
		if localizedScaffold {
			system += "\n" + blueprintLocaleDirective
		}
		if langDirective != "" {
			system += "\n" + langDirective
		} else {
			system += "\nUse the language of the user's request for human-readable blueprint values."
		}
	case req.Mode == "plan":
		system = "Discuss the user's project and describe a plan. Do not emit file-writing markup or change any files." + stackContext
		if langDirective != "" {
			system += "\n" + langDirective
		}
	default:
		system = assembler.assembleProjectSystemPrompt(app.Path) + "\nDo not use Markdown fences around tool output. For an app implementation, emit complete files with liorui-write."
		if len(bp.AppLocales) == 0 {
			system += "\nFollow the existing project's language conventions and the user's requirements for application copy."
		}
		if langDirective != "" {
			system += "\n" + langDirective
		}
	}
	tree, err := ScanWorkspaceTree(app.Path)
	if err != nil {
		return err
	}
	project := PromptContext{
		AppName:            app.Name,
		WorkspaceTree:      tree,
		DesignSystemPrompt: extractDesignSystemPrompt(req.Prompt, chatHistory),
	}
	if bp != nil {
		project.DesignDirection = bp.DesignDirection
		project.PrimaryColor = bp.PrimaryColor
		for _, visual := range bp.Visuals {
			project.Visuals = append(project.Visuals, visual.Description)
		}
	}
	contextPrompt := assembler.AssembleContextPrompt(project)
	if bp != nil && bp.Approved {
		contextPrompt += productLocalizationPrompt(bp.AppLocales)
	}
	system += "\n" + contextPrompt
	if bp != nil && bp.Approved && req.Mode != "build" {
		system += sourceContext(app.Path, req.Prompt)
	}

	messages := []llm.ChatMessage{{Role: "system", Content: system}}
	messages = append(messages, chatHistory...)
	messages = append(messages, llm.ChatMessage{Role: "user", Content: req.Prompt, Images: req.Attachments})
	request := llm.ChatRequest{Model: model, Messages: messages, Temperature: 0.2, MaxTokens: config.ModelBlueprintMaxTokens}
	closePluginTools := s.attachPluginTools(ctx, app.ID, req.ChatID, app.Path, req.Locale, automation, &request)
	defer closePluginTools()
	if isClarify {
		return s.streamClarification(ctx, req, model, client, request, localizedScaffold)
	}
	if bp != nil && bp.Approved && req.Mode != "plan" {
		unlock, err := s.lockProjectBuild(app.ID)
		if err != nil {
			return err
		}
		defer unlock()
		configureBuildModel(&request)
		if req.Mode == "build" {
			return s.streamPlannedBuild(ctx, req, app.ID, app.Path, contextPrompt, client, request)
		}
		return s.streamBuild(ctx, req, app.ID, app.Path, client, request)
	}

	var display string
	if bp == nil || !bp.Approved {
		s.emitProgress(req.ChatID, localizedProgress(req.Locale, "blueprint_wait"))
		draft, err := s.requestBlueprint(ctx, req, client, request)
		if err != nil {
			return err
		}
		draft.ChatID = req.ChatID
		draft.Approved = false
		draft.AppLocales = nil
		if localizedScaffold {
			draft.AppLocales = productLocales(req.AppLocales, draft.RequestedLocales)
		}
		if err := s.bpService.SaveBlueprint(ctx, draft.BlueprintDTO); err != nil {
			return err
		}
		_ = s.messageRepo.DeleteClarification(ctx, req.ChatID)
		display = draft.DesignDirection
	} else {
		s.emitProgress(req.ChatID, localizedProgress(req.Locale, "model_wait"))
		request.MaxTokens = config.ModelPlanChatMaxTokens
		var reply strings.Builder
		if err := streamModelResponse(ctx, client, request, func(chunk string) error {
			reply.WriteString(chunk)
			if s.emitter != nil {
				s.emitter.Emit("chat:chunk", map[string]any{"chatId": req.ChatID, "chunk": chunk})
			}
			return nil
		}); err != nil {
			return err
		}
		display = strings.TrimSpace(reply.String())
	}
	if err := s.saveTurn(ctx, req, model, display); err != nil {
		return err
	}
	s.emitEnd(req.ChatID, "")
	return nil
}

type blueprintDraft struct {
	blueprint.BlueprintDTO
	Pages            []string `json:"pages"`
	RequestedLocales []string `json:"requestedLocales"`
}

func (s *ChatService) requestBlueprint(ctx context.Context, req StreamChatRequest, client *llm.OpenAIClient, request llm.ChatRequest) (blueprintDraft, error) {
	readDraft := func() (blueprintDraft, error) {
		var reply strings.Builder
		err := streamModelResponse(ctx, client, request, func(chunk string) error {
			reply.WriteString(chunk)
			return nil
		})
		if errors.Is(err, errEmptyModelResponse) {
			return blueprintDraft{}, errInvalidBlueprint
		}
		if err != nil {
			return blueprintDraft{}, err
		}
		return decodeBlueprintDraft(reply.String())
	}
	draft, err := readDraft()
	if errors.Is(err, llm.ErrOutputLimit) || errors.Is(err, errInvalidBlueprint) {
		progress := "blueprint_retry_invalid"
		if errors.Is(err, llm.ErrOutputLimit) {
			progress = "blueprint_retry"
		}
		s.emitProgress(req.ChatID, localizedProgress(req.Locale, progress))
		configureStructuredRetry(&request, err)
		last := &request.Messages[len(request.Messages)-1]
		last.Content += "\nRegenerate the complete blueprint as concise, valid JSON using the system schema. Preserve every selected page and omit optional visual assets if necessary."
		draft, err = readDraft()
	}
	if errors.Is(err, llm.ErrOutputLimit) {
		return blueprintDraft{}, errs.NewExternalError("The blueprint exceeded the model's output limit after retrying.", err)
	}
	return draft, err
}

func decodeBlueprintDraft(text string) (blueprintDraft, error) {
	// 接受旧版没有 pages 字段的蓝图和服务商附加的 Markdown 围栏。
	start, end := strings.IndexByte(text, '{'), strings.LastIndexByte(text, '}')
	var draft blueprintDraft
	if start < 0 || end < start || json.Unmarshal([]byte(text[start:end+1]), &draft) != nil ||
		strings.TrimSpace(draft.AppName) == "" || strings.TrimSpace(draft.DesignDirection) == "" {
		return blueprintDraft{}, errInvalidBlueprint
	}
	// 用现有设计说明保存共享设计与页面要点，供审批界面和构建继续使用。
	var pages []string
	for _, page := range draft.Pages {
		if page = strings.TrimSpace(page); page != "" {
			pages = append(pages, "- "+page)
		}
	}
	draft.DesignDirection = strings.TrimSpace(draft.DesignDirection)
	if len(pages) > 0 {
		draft.DesignDirection += "\n\n" + strings.Join(pages, "\n")
	}
	return draft, nil
}

func configureStructuredRetry(request *llm.ChatRequest, err error) {
	request.DisableThinking = config.SupportsDeepSeekThinking(request.Model) || config.SupportsHy4FlashThinking(request.Model)
	// 服务商可能把推理计入输出预算，即使没有正文，也需要提高截断重试的额度。
	if errors.Is(err, llm.ErrOutputLimit) {
		request.MaxTokens = max(request.MaxTokens, config.ModelStructuredRetryTokens)
	}
}

func streamModelResponse(ctx context.Context, client *llm.OpenAIClient, request llm.ChatRequest, receive func(string) error) error {
	if request.ToolInstructions != "" {
		// 规划和构建会在此之前重组系统消息。克隆后再注入，避免重试时重复添加。
		request.Messages = slices.Clone(request.Messages)
		request.Messages[0].Content += "\n" + request.ToolInstructions
	}
	hasContent := false
	err := client.StreamChat(ctx, request, func(chunk string) error {
		hasContent = hasContent || strings.TrimSpace(chunk) != ""
		return receive(chunk)
	})
	if err == nil && !hasContent {
		return errEmptyModelResponse
	}
	return err
}

func (s *ChatService) streamBuild(ctx context.Context, req StreamChatRequest, appID int64, root string, client *llm.OpenAIClient, request llm.ChatRequest) error {
	s.emitProgress(req.ChatID, localizedProgress(req.Locale, "code_wait"))
	var display strings.Builder
	changed, err := s.streamBuildStepLocalized(ctx, req.ChatID, req.Locale, root, client, request, nil, func(text string) { display.WriteString(text) }, nil)
	if err != nil {
		return err
	}
	if changed && (workspace.UsesExpo(root) || workspace.UsesNext(root) || workspace.UsesVite(root) || hasLocalizationScaffold(root)) {
		if err := s.verifyPlannedBuild(ctx, req.ChatID, appID, root, req.Locale, client, request); err != nil {
			return err
		}
	}
	return s.finalizeModelBuild(ctx, req, root, request.Model, display.String(), changed, false)
}

func (s *ChatService) streamBuildStep(ctx context.Context, chatID int64, root string, client *llm.OpenAIClient, request llm.ChatRequest, expectedFiles []string, onText func(string), onChange func(string) error) (bool, error) {
	return s.streamBuildStepLocalized(ctx, chatID, "", root, client, request, expectedFiles, onText, onChange)
}

func (s *ChatService) streamBuildStepLocalized(ctx context.Context, chatID int64, locale, root string, client *llm.OpenAIClient, request llm.ChatRequest, expectedFiles []string, onText func(string), onChange func(string) error) (bool, error) {
	lastMessage := &request.Messages[len(request.Messages)-1]
	prompt := lastMessage.Content
	completed, pendingFiles := make(map[string]bool), make(map[string]bool)
	pendingPackages := make(map[string]string)
	pendingKinds := make(map[string]bool)
	for _, name := range expectedFiles {
		pendingFiles[name] = true
	}
	changed := false
	focusOnFile := false
	lowestPending := len(pendingFiles)

	for continuation := 0; ; continuation++ {
		result, err := s.processChunks(ctx, chatID, root, func(feed func(string) error) error {
			return streamModelResponse(ctx, client, request, feed)
		}, onText, onChange)
		for _, name := range result.files {
			name = filepath.ToSlash(filepath.Clean(name))
			completed[name] = true
			delete(pendingFiles, name)
			delete(pendingKinds, writeFileTool)
		}
		for _, pkg := range result.packages {
			delete(pendingPackages, extractBarePackageName(pkg))
			delete(pendingKinds, addDependencyTool)
		}
		changed = changed || result.changed
		if err == nil && len(pendingFiles) == 0 && len(pendingPackages) == 0 && len(pendingKinds) == 0 {
			break
		}
		hitOutputLimit := errors.Is(err, llm.ErrOutputLimit)
		if err != nil && !hitOutputLimit && !errors.Is(err, errIncompleteTool) {
			return changed, err
		}
		if err := ctx.Err(); err != nil {
			return changed, err
		}
		interrupted := result.interrupted
		switch {
		case interrupted.path != "":
			name := filepath.ToSlash(filepath.Clean(interrupted.path))
			pendingFiles[name] = true
			delete(completed, name)
		case len(interrupted.packages) > 0:
			for _, pkg := range interrupted.packages {
				pendingPackages[extractBarePackageName(pkg)] = pkg
			}
		case interrupted.kind != "":
			pendingKinds[interrupted.kind] = true
		}
		if len(expectedFiles) > 0 && len(pendingFiles) > 0 {
			focusOnFile = true
			request.Tools = nil
			request.ToolInstructions = ""
		}
		if focusOnFile && len(pendingFiles) < lowestPending {
			// 待写文件减少时才重算重试次数，避免重复写同一个文件时无限续写。
			lowestPending = len(pendingFiles)
			continuation = 0
		}
		if continuation >= config.ModelBuildContinuations {
			return changed, errs.NewExternalError("The build could not finish after automatic continuation. Completed files were retained. Ask the model to finish the remaining work in smaller changes.", err)
		}
		progressKey := "continue_unfinished"
		reason := "Previous response ended with unfinished tool calls."
		if hitOutputLimit {
			progressKey = "continue_output_limit"
			reason = "Previous response reached the output limit."
		}
		s.emitProgress(chatID, localizedProgress(locale, progressKey, continuation+1, config.ModelBuildContinuations))
		// 每次续写从完整工具标签开始，避免把被截断的正文拼接进文件或会话。
		written := slices.Sorted(maps.Keys(completed))
		pending := slices.Sorted(maps.Keys(pendingFiles))
		lastMessage.Content = fmt.Sprintf("%s\n\n%s Continue the original request. Files already written in this turn: %q. Files to rewrite in full first: %q. Dependencies to finish: %q. Tools to re-emit in full if the target was lost: %q. Skip completed files unless needed for consistency. Use complete tool tags, including their closing tags. Keep each file small and prose brief.",
			prompt, reason, written, pending, slices.Sorted(maps.Values(pendingPackages)), slices.Sorted(maps.Keys(pendingKinds))) + sourceFilesContext(root, written)
		if focusOnFile && len(pending) > 0 {
			name := filepath.ToSlash(filepath.Clean(interrupted.path))
			if !pendingFiles[name] {
				name = pending[0]
			}
			lastMessage.Content += fmt.Sprintf("\nWrite only %q in this response using one complete liorui-write block. Output no other files, tool calls, or prose. Keep the implementation and sample data compact. The other files will be requested separately.", name)
		}
	}
	return changed, nil
}

func (s *ChatService) finalizeModelBuild(ctx context.Context, req StreamChatRequest, root, model, display string, changed, completeBuild bool) error {
	if workspace.UsesExpo(root) {
		if err := scaffold.AutoHealNativeRouterEntry(root); err == nil {
			changed = true
		}
	}
	s.emitProgress(req.ChatID, localizedProgress(req.Locale, "saving_changes"))
	commitHash := s.commitBuild(ctx, req.ChatID, root, changed)
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := s.storeModelTurn(ctx, req, model, strings.TrimSpace(display), commitHash, completeBuild); err != nil {
		return err
	}
	s.emitEnd(req.ChatID, commitHash)
	return nil
}

func (s *ChatService) saveTurn(ctx context.Context, req StreamChatRequest, model, reply string) error {
	return s.storeModelTurn(ctx, req, model, reply, "", false)
}

func (s *ChatService) storeModelTurn(ctx context.Context, req StreamChatRequest, model, reply, commitHash string, completeBuild bool) error {
	user := &db.MessageEntity{
		ChatID: req.ChatID, Role: "user", Content: req.Prompt,
	}
	assistant := &db.MessageEntity{
		ChatID: req.ChatID, Role: "assistant", Content: reply, Model: model, CommitHash: commitHash,
	}
	return s.messageRepo.SaveTurn(ctx, user, assistant, completeBuild)
}
