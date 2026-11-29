# v1 核心功能实现索引与执行手册

> 版本：`v1` · 日期：2026-11-29
> 文档性质：把当前代码中的核心能力整理成可执行的实现导航；不替代 `requirements.md` 的验收标准，也不代表相关 TASK 已经通过验收。
> 适用范围：沙箱与预览隔离、版本回退、自动修复、MCP 插件、风格提取、局部编辑。

## 1. 使用规则

执行具体功能时按以下顺序查阅：

1. 先看本文件的“实现入口”和“接入状态”。
2. 再看对应的 `REQ/AC`、`TASK` 和 `traceability.md`。
3. 按测试映射执行真实命令；未执行的 E2E、平台构建或外部服务测试必须标记为 `BLOCKED`，不能根据静态代码推断为通过。
4. 如果实现行为与本文件或接口契约不一致，先更新规格，再进入代码 TDD，不得仅修改前端 fallback 掩盖差异。

## 2. 功能总览

| 能力 | 后端实现入口 | 前端实现入口 | 数据 / 事件 | 当前状态 |
|------|--------------|--------------|-------------|----------|
| 真实构建隔离 | `internal/verification/worktree/` | 无直接 UI 入口 | 临时 `.liorui-build-XXXXXX`，构建后清理 | 模块和测试已实现，尚未接入主验证链 |
| 桌面预览与适配器 | `internal/app/runner/`、`internal/scaffold/` | `WorkspacePanel.tsx` | `preview:progress`、`preview:console`、`preview:diagnostics` | 已接入 |
| 浏览器演示沙箱 | 无 Go 构建过程 | `utils/sandboxTemplate.ts` | React 本地状态 | 仅非桌面演示回退，不是安全隔离 |
| 版本时间线 / Diff / 回退 | `internal/version/`、`app.go` | `VersionTimelineModal.tsx`、`App.tsx` | `versions`、`version:rollback` | 已接入，回退前置条件需验收 |
| 自动修复 | `internal/verification/tsc/`、`internal/agent/build_verify.go` | `App.tsx` 订阅诊断和进度 | `preview:diagnostics`、`preview:progress` | 已接入预览和计划构建 |
| MCP 插件 | `internal/plugins/`、`plugins.go` | `ComponentCenterView.tsx`、`PluginDetails.tsx` | `mcp_*` 表；工具调用事件 | 已接入 |
| 风格提取 | `internal/theme/style.go`、`app.go` | `StyleExtractor.tsx`、`styleExtractor.ts` | `ExtractedStyleDTO`、`localStorage` 风格模板 | 已接入，支持后端 Vision 和浏览器 fallback |
| 局部编辑 | `internal/inspector/`、`internal/workspace/`、`internal/agent/` | `preview-inspector.ts`、`sourceLocator.ts`、`targetedPrompt.ts` | `buildui:*` postMessage、`StreamChat` | 已接入，写盘仍受蓝图审批门禁 |

## 3. 沙箱、预览与隔离构建

### 3.1 三种“沙箱”必须区分

项目中存在三个不同层次的沙箱概念，后续实现和验收不得混用：

1. **Worktree 隔离构建**：Go 后端能力，用于在临时 Git worktree 中执行生产构建，目标是避免构建产物污染主工作区。
2. **桌面预览适配器**：把 Vite、Next.js、Expo 所需的检查器和运行时适配器写入临时缓存，再由真实预览进程加载；它解决预览注入和清理问题，不等同于进程级安全沙箱。
3. **浏览器演示沙箱**：`generateSandboxDoc` 生成静态 HTML，仅在非 Wails 桌面运行时作为界面演示 fallback；它不执行项目真实源码，也不提供文件系统或进程隔离。

### 3.2 Worktree 隔离构建流程

入口：`internal/verification/worktree/manager.go` 的 `WorktreeManager.ExecuteIsolatedBuild`。

```text
项目工作区
  -> git worktree add --detach <project>/.liorui-build-XXXXXX HEAD
  -> CopyOverlay 复制当前工作区文件
       排除 node_modules、.git、dist、.next、.vite、coverage、out、.turbo 和 .liorui-build-*
  -> 在临时 worktree 执行 pnpm run build
  -> 返回 BuildResult{success, exitCode, output, worktreeName, worktreePath}
  -> 无论成功或失败：git worktree remove --force、git worktree prune、RemoveAll
```

实现约束：

- worktree 名称固定匹配 `^.liorui-build-[A-Za-z0-9]{6}$`。
- `CopyOverlay` 会复制未提交的源码和资源，但不复制依赖、Git 元数据和已知构建产物。
- 构建命令的输出和退出码进入 `BuildResult`；构建失败本身不让清理流程短路。
- 当前 `internal/verification/worktree` 没有被 `ChatService.verifyProjectBuild` 的主调用链引用。后续若要求所有生产构建都强制隔离，应新增接入任务，并先用失败测试证明主链路确实调用该 manager。

### 3.3 预览适配器与清理

- `PrepareNextPreview` 将 Next.js preload/tagger 适配器写入 `.next` 临时目录。
- `PrepareExpoPreview` 将 Metro/transformer 适配器写入 `.expo` 临时目录，并在必要时修复 Expo Router 初始占位入口。
- `RefreshVitePreviewInspector` 只替换匹配已知旧 hash 的脚本，避免覆盖用户已经修改的预览检查器。
- `preparePreviewAssets` 为每次运行建立临时目录并返回 cleanup 函数；调用方必须在预览停止或启动失败时执行 cleanup。

### 3.4 执行验证

```text
go test ./internal/verification/worktree ./internal/scaffold -cover
go test ./internal/app/runner ./internal/verification/... -cover
pnpm test -- preview-inspector
```

重点证据：临时 worktree 的创建、overlay 排除项、成功和失败后的清理、主工作区与 `node_modules` 未被修改；浏览器 fallback 只能作为 UI 演示证据，不能替代真实桌面预览测试。

## 4. 版本时间线、Diff 与回退

### 4.1 实现链路

```text
App.GetVersions(appId)
  -> VersionService.ListVersions
  -> versions 表倒序返回 VersionDTO

App.GetVersionDiff(appId, commitHash)
  -> 校验 7~64 位小写 Git hash
  -> git log -1 --format=%s
  -> git show --patch --format= -- <hash>
  -> ParseGitDiff -> VersionDiffResult

App.RollbackVersion(appId, commitHash)
  -> 校验 hash 和项目存在性
  -> git status --porcelain --untracked-files=no
  -> 有 tracked 修改时拒绝
  -> git restore --source=<hash> --staged --worktree -- .
  -> git commit -m "Rollback to version <shortHash>"
  -> 写入新的 versions 记录并发送 version:rollback
```

### 4.2 回退边界

- 回退不是移动 `HEAD`，而是把目标提交内容恢复到当前索引和工作树，再创建一个新的回退提交，因此时间线保持可追溯。
- 已跟踪文件存在未提交修改时返回英文前置条件错误：`Commit or discard tracked local changes before restoring a version.`。
- 当前状态检查显式忽略未跟踪文件，且 `git restore ... -- .` 不会自动删除未跟踪文件；验收必须覆盖这一行为，不能把回退描述成“清空整个目录”。
- 目标 commit hash 只允许 `[0-9a-f]{7,64}`；Git 命令失败必须映射为结构化内部错误。
- 前端回退前禁止与生成、启动或切换项目并发；成功后刷新项目和版本时间线，并递增预览 key。

### 4.3 执行验证

```text
go test ./internal/version ./internal/db -cover
pnpm --dir frontend exec vitest run src/components/VersionTimelineModal.test.tsx
pnpm --dir frontend exec playwright test e2e/v2-workflow.spec.ts e2e/v3-workflow.spec.ts
```

必须保留：倒序版本列表、Diff 文件/hunks、脏 tracked 工作区拒绝、回退后新提交、`version:rollback` payload 和预览刷新证据。

## 5. 自动修复与自愈闭环

### 5.1 核心实现

入口：`internal/verification/tsc/service.go` 和 `internal/agent/build_verify.go`。

`ProblemsService` 的自愈循环每轮按以下顺序执行：

1. Expo 项目先按已安装 SDK 检查依赖版本和源码中的未声明 SDK 导入。通过蓝图审批门禁后，由 Expo CLI 安装兼容依赖。
2. 执行 `pnpm exec tsc --noEmit` 并解析 `DiagnosticItem`。
3. TypeScript 通过后执行 Expo Metro、Next.js 或 Vite 检查。Expo 导出含 Web 首页且本机有 Chromium 时，用浏览器运行临时导出并把首屏未处理的 JavaScript 异常纳入诊断。
4. 仍有问题时调用修复处理器，修复后从头复验。成功返回 `RemediationResult{Success, Attempts, FinalProblems}`，达到上限时由上层显示首条诊断和重试建议。

`ChatService.verifyProjectBuild` 负责依赖准备、`tsconfig.json` 前置检查、框架识别、进度事件和 repair handler。`repairBuildProblems` 只收集 error 级诊断，按最多 3 个受影响文件分批，附带相关源码上下文，通过 `streamBuildStepLocalized` 请求模型修改。

### 5.2 保护条件与上限

- `ModelBuildRepairAttempts = 2`：默认最多两轮模型修复。
- `ModelBuildRepairBatchSize = 3`：每批最多三个受影响文件。
- 预览自动修复先检查项目是否存在未完成构建检查点；有检查点时要求先 Resume。
- 预览自动修复要求存在已批准蓝图；未审批时返回 `Approve the project blueprint before automatic repair.`。
- 修复请求清空 `Tools` 和 `ToolInstructions`，避免诊断修复阶段再次触发无关工具搜索。
- 写盘仍通过蓝图 `EnsureWriteAllowed` 门禁；自动修复不能绕过审批状态。

### 5.3 两条触发路径

| 路径 | 入口 | 检查范围 | 失败提示 |
|------|------|----------|----------|
| 计划构建 | `verifyPlannedBuild` | TypeScript、目标框架、产品语言资源 | `Resume the build to retry.` |
| 预览准备 | `PreparePreview` | TypeScript、目标框架；需要时创建 repair chat | `Start the preview again to retry.` |

两条路径共用 `verifyProjectBuild` 和 `ProblemsService`，但预览路径额外发送 `preview:diagnostics`，并用 `preview:progress` 更新 UI。

### 5.4 执行验证

```text
go test ./internal/verification/tsc ./internal/agent -cover
go test ./internal/agent -run 'Test.*(Preview|Build|Repair|SelfHealing)' -cover
pnpm --dir frontend test -- src/services/wailsBridge.test.ts src/App.test.tsx
```

必须覆盖：第一次诊断、修复后重新检查、两轮上限、按文件批处理、框架构建诊断、未审批蓝图阻断、未完成 checkpoint 阻断和最终英文错误。

## 6. MCP 插件与工具权限

### 6.1 配置与连接

入口：`internal/plugins/service.go`、`client.go`、`credentials.go`、`oauth.go`、`project_automation.go`，Wails facade 为 `plugins.go`。

- `http` transport 只接受无用户信息、无 fragment 的 HTTP/HTTPS URL；HTTP 凭据作为 header 管理。
- `stdio` transport 将 endpoint 作为命令、args 作为参数，并把凭据作为子进程环境变量。
- 修改 transport、endpoint 或 args 时会清理旧凭据、OAuth 状态和工具权限，避免授权迁移到另一个服务。
- public `Plugin` DTO 只返回 `headers`/`env` 的 key 名称，不返回 value；解密失败用 `credentialsUnreadable` 表示。

### 6.2 凭据、OAuth 和项目自动化

- `mcp-credentials.key` 生成 32 字节密钥，凭据使用 AES-GCM 加密并以 plugin ID 作为 AAD。
- OAuth 状态存储在 `mcp_plugin_oauth`，使用 `-pluginID` 作为加密 AAD，并用 attempt 防止配置变更后复用旧 token。
- OAuth 只允许启用的 HTTP 插件，通过 `127.0.0.1` 本地回调完成授权；断开连接删除授权记录。
- `mcp_project_automation.selection_json` 保存项目自动化开关及选中的 plugin IDs；关闭自动化时清空选择。

### 6.3 工具发现和调用门禁

工具发现和调用均在 Go 侧执行权限检查：

1. 只选择 enabled 且全局或当前项目范围匹配的插件。
2. 只有 `mcp_tool_permissions` 中显式允许的工具进入 capability。
3. 实际调用前再次以 plugin、app 和 tool name 联合查询，防止权限被撤销后复用旧连接。
4. 参数必须是合法 JSON；调用有超时和结果大小限制，超限时先移除图片/音频预览，仍超限则拒绝。
5. 连接、认证和调用错误返回稳定英文消息，不把远端凭据或原始堆栈传给 UI/模型。

当前配置上限：发现请求 15 秒（stdio 60 秒）、OAuth 3 分钟、工具调用 35 秒、发现 128 个工具、工具轮次 4、结果 32 KiB。

### 6.4 执行验证

```text
go test ./internal/plugins ./internal/agent -cover
pnpm --dir frontend test -- src/components/PluginDetails.test.tsx src/components/ComponentCenterView.test.tsx
pnpm --dir frontend exec playwright test e2e/v29-plugin-icons.spec.ts e2e/template-center.spec.ts
```

安全证据必须包含：凭据 value 不出现在 public DTO、无权限工具调用被拒绝、插件配置变更会清理旧授权、HTTP/stdio 两种 transport 均能按项目范围工作。

## 7. 风格提取与主题模板

### 7.1 后端 Vision 提取

入口：`internal/theme/style.go` 的 `ThemeService.ExtractStyle`，RPC 为 `App.ExtractStyle`。

输入 `ExtractStyleRequest` 支持 `reference`、`imageBase64`、`provider`、`model` 和 `appType`（`web`、`app`、`desktop`）。服务流程为：

1. 至少要求文字 reference 或图片其一。
2. 从 settings 解析 provider、base URL、API key 和 model；显式请求字段优先。
3. 根据 appType 生成平台约束的设计系统 system prompt，并以低温度流式请求模型。
4. 清理 markdown fence 和 JSON 外部文字，只解析指定 JSON 结构。
5. 对名称、palette、圆角、字体、tags 和 stylePrompt 填充默认值，返回 `ExtractedStyleDTO`。

### 7.2 前端 fallback 与持久化

- `styleExtractor.ts` 内置 `BENCHMARK_PRESETS`，按最长 alias 匹配 Linear、Stripe、Supabase、Vercel、Apple 等参考风格；无匹配时按 dark/warm/fintech 等关键词生成本地结果。
- `StyleExtractor.tsx` 在 Wails `ExtractStyle` 可用时调用后端；浏览器演示环境没有 RPC 时调用本地 `extractStyleFromReference`。
- `StyleCenterView` 把结果转换为 `ThemePreset`，立即选择新主题并回调 `App`。
- `App` 只把 `style-*`/`custom-*` 模板写入 `localStorage` 的 `liorui_style_templates`，删除项写入 `liorui_deleted_preset_ids`；它们不是 SQLite 项目数据。
- 项目主题选择仍通过 `SetAppTheme(appId, themeId)` 写入 `apps.theme_id`；自定义风格的完整 palette、typography 和 prompt 由前端结构化模板恢复。

### 7.3 执行验证

```text
go test ./internal/theme ./internal/settings -cover
pnpm --dir frontend test -- src/utils/styleExtractor.test.ts src/components/StyleExtractor.test.tsx src/components/StyleCenterView.test.tsx
```

必须覆盖：空输入、模型配置缺失、纯文字、图片输入、三种 appType、模型 JSON fence 清理、默认字段补齐、保存/删除后 localStorage 恢复和主题 token 同步。

## 8. 局部编辑与源码定位

### 8.1 预览检查器

入口：`frontend/src/preview-inspector.ts`，脚手架副本为 `internal/scaffold/template/src/preview-inspector.js`。

- 预览 iframe 通过 `buildui:inspect-mode` 开关检查模式，并校验父窗口 origin。
- 鼠标悬停显示 DevTools 风格的 margin、border、padding、content 四层盒模型；点击会阻止默认跳转、表单提交和冒泡。
- 元素通过 `data-liorui-id="path:line:column"` 传递源码路径与位置，同时发送 `buildui:element-selected` 和兼容的 `buildui:source-selected`。
- 检查器还监听 history、popstate 和 hashchange，向宿主发送 `buildui:route-changed`。
- teardown 必须移除事件监听、恢复 history 方法、删除 overlay 和恢复 cursor。

### 8.2 源码区域与 Prompt

`WorkspacePanel` 收到选择消息后：

1. 用 `onReadFile` 或浏览器演示文件读取目标源码。
2. `locateCodeRegion` 根据行号、tag、文本和 class 向上回溯容器起始行，计算完整 JSX 代码区域；无法定位时返回前 10 行 fallback 并标记 `found=false`。
3. `formatTargetedPrompt` 优先生成带目标文件、行范围、原始代码片段和约束的结构化 Prompt；缺少代码区域时降级为 `@[path] Local Edit` 格式。
4. `extractLocalEditDraft` 和 `parseUserMessageForDisplay` 只向聊天 UI 展示精简指令，但保留 `rawPrompt`，提交时由 `buildLocalEditSubmission` 只替换 instruction，避免丢失源码上下文。
5. 桌面模式校验目标 path 必须存在于 `ListProjectFiles` 返回的源码路径集合；随后仍走 `StreamChat`，由 Go 侧 workspace 边界和蓝图写盘门禁决定是否可以修改文件。

### 8.3 后端组件解析边界

`internal/inspector/InspectorService.ResolveComponent` 是轻量启发式 fallback：优先使用 `dataPath`，否则按 nav/header/footer/button/sidebar/card/table 等标签或 class 推导路径，最后回退到 `src/App.tsx`。它只返回 `componentPath`、`componentName` 和 `suggestedPrompt`；代码行范围、盒模型和原始片段来自前端检查器与 `sourceLocator`，不是该 RPC 单独返回。

### 8.4 执行验证

```text
go test ./internal/inspector ./internal/workspace ./internal/blueprint -cover
pnpm --dir frontend test -- src/preview-inspector.test.ts src/utils/sourceLocator.test.ts src/utils/targetedPrompt.test.ts src/utils/chatMessageParser.test.ts
pnpm --dir frontend exec playwright test e2e/code-editor-diagnostics.spec.ts e2e/v13-local-edit.spec.ts
```

必须保留：路径和行列元数据、盒模型四层 overlay、链接/表单默认行为被阻止、无法定位时的降级 Prompt、跨界路径拒绝、未审批蓝图写盘拒绝和局部编辑提交后的版本记录。

## 9. 联合执行顺序

实现或验收这些能力时，推荐按以下依赖顺序执行：

```text
项目 / Git 初始化
  -> 蓝图审批和写盘门禁
  -> StreamChat 计划、检查点和文件写入
  -> TypeScript / 框架检查与自动修复
  -> 版本提交、Diff 和回退
  -> 预览 runner 与检查器
  -> 局部编辑二次提交
  -> MCP 工具与风格模板作为可选扩展
```

其中，Worktree 隔离构建是当前独立模块，尚未成为上述主验证链的默认步骤；在将其接入前必须单独增加集成测试、失败清理测试和跨平台命令测试。

## 10. 规格与测试映射

| 功能 | 需求 AC | 任务 | 主要测试 |
|------|---------|------|----------|
| 沙箱与预览隔离 | `v1.REQ-004-AC-005` | `TASK-004` | `internal/verification/worktree/worktree_test.go`、`internal/scaffold/*_test.go` |
| 自动修复 | `v1.REQ-003-AC-005` | `TASK-003` | `internal/verification/tsc/tsc_test.go`、`internal/agent/*build_test.go` |
| 版本回退 | `v1.REQ-005-AC-002`、`v1.REQ-005-AC-004` | `TASK-005` | `internal/version/service_test.go`、版本时间线组件测试 |
| 局部编辑 | `v1.REQ-004-AC-004`、`v1.REQ-004-AC-006` | `TASK-004` | `preview-inspector.test.ts`、`sourceLocator.test.ts`、`targetedPrompt.test.ts` |
| 风格提取 | `v1.REQ-006-AC-005`、`v1.REQ-006-AC-006` | `TASK-006` | `internal/theme/style_test.go`、`StyleExtractor.test.tsx` |
| MCP 插件 | `v1.REQ-007-AC-002` 至 `v1.REQ-007-AC-005` | `TASK-007` | `internal/plugins/*_test.go`、插件组件测试 |

本表只说明代码和规格的映射；最终状态以 `traceability.md` 的真实测试证据为准。
