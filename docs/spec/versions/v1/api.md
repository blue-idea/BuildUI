# v1 接口与事件设计

> 版本：`v1` · 日期：2026-11-29
> 本项目没有面向远程客户端的业务 HTTP API；本文件定义 Wails RPC、Wails runtime events 以及外部 LLM/MCP 协议边界。
> 本版为首个接口契约，无旧版本继承。

## 1. Wails RPC 通用约定

- Go 绑定入口为 `app.go` 和 `plugins.go` 的 `App` 方法；前端类型化入口为 `frontend/wailsjs/go/main/App.d.ts`。
- 前端调用表现为 Promise；Go 返回值序列化为 JSON，Go error 映射为 rejected Promise。
- 不使用 HTTP status 作为内部 RPC 结果；错误通过 `errs.LiorUIError` 的 `Kind` 和英文 `Message` 区分。
- 所有 `appId`、`chatId` 和 `pluginId` 必须为正数；路径参数必须经过工作区边界校验。
- 生成的 bindings 不手工编辑；Go 方法签名变化后必须重新生成并执行 TypeScript 检查。

## 2. 项目与工作区 RPC

| 方法 | 输入 | 输出 | 主要错误 |
|------|------|------|----------|
| `CreateApp` | `CreateAppRequest{name, templateId?, customPath?}` | `CreateAppResponse{appId,name,path,initialCommitHash}` | Validation、Precondition、Internal |
| `CreateAppFromTemplate` | `CreateFromTemplateRequest` | `CreateAppResponse` | 模板查找、授权和路径错误 |
| `GetAppTemplates` | 无 | `AppTemplate[]` | 无；服务不可用时返回内置模板 |
| `SelectProjectTemplate` | `id, acceptCommunity` | `void` | 社区授权前置条件、模板查找 |
| `ListApps` | 无 | `AppDTO[]` | Internal |
| `GetActiveApp` | 无 | `ActiveAppResponse` | NotFound、Internal |
| `SwitchApp` | `appId` | `ActiveAppResponse` | Validation、NotFound、Internal |
| `DeleteApp` | `appId` | `void` | 活跃项目 Precondition、NotFound |
| `SelectDirectory` | `title` | 目录路径字符串 | 用户取消时空字符串 |
| `ListProjectFiles` | `appId` | 项目内源码相对路径数组 | NotFound、路径错误 |
| `ReadProjectFile` | `appId, path` | 文件文本 | NotFound、路径越界 |
| `CaptureAppScreenshot` | `appId, targetURL` | 截图路径或 URL | 预览和浏览器错误 |
| `SaveAppThumbnail` | `appId, dataURL` | 缩略图路径 | 数据格式、大小和文件错误 |

### 2.1 关键 DTO

```text
CreateAppRequest
  name: string
  templateId: string
  customPath: string

ActiveAppResponse
  appId: number
  name: string
  path: string
  previewUrl: string
  latestCommitHash: string
  blueprintApproved: boolean
  nativeApp: boolean

ProjectChat
  chatId: number
  blueprint: BlueprintDTO | null
  clarification: Questionnaire | null
  messages: MessageEntity[]
  buildProgress: BuildProgress | null
```

## 3. 对话、蓝图与构建 RPC

| 方法 | 输入 | 输出 | 约束 |
|------|------|------|------|
| `CreateProjectChat` | `appId` | `ProjectChat` | 新会话可继承已审批蓝图 |
| `GetProjectChat` | `appId` | `ProjectChat` | 无会话时创建首个会话 |
| `GetBlueprint` | `chatId` | `BlueprintDTO` | 未生成时返回 NotFound |
| `ApproveBlueprint` | `chatId` | `void` | 无蓝图时 NotFound；审批后允许写入 |
| `StreamChat` | `StreamChatRequest` | `void` | 结果通过 runtime events 流式返回 |
| `CancelChat` | `chatId` | `void` | 没有活动会话时幂等成功 |
| `CheckTypeScript` | `CheckTypeScriptRequest{appId,paths}` | `ProblemsResponse` | 只检查项目内路径 |
| `InstallDependencies` | `appId, packages[]` | `void` | 通过事件报告开始、成功或失败 |

`StreamChatRequest` 主要字段为 `chatId`、`prompt`、`attachments`、`mode`、`stage`、`locale`、`appLocales`、`provider`、`model`、`resume` 和可选 `pluginAutomation`。`mode` 支持普通 build 和 plan 语义；`resume=true` 时必须存在有效检查点。

## 4. 预览、版本和导出 RPC

| 方法 | 输入 | 输出 | 约束 |
|------|------|------|------|
| `RunApp` | `RunAppRequest{appId,restart?,locale?}` | `RunAppResponse{url,pid,platform,typeScriptChecked,repairAttempts}` | 预览验证通过后启动；同项目并发启动被拒绝 |
| `StopApp` | `StopAppRequest{appId}` | `void` | 幂等停止关联进程 |
| `ResolveComponent` | `ResolveComponentRequest{appId,tagName,className,elementText,dataPath}` | `ResolvedComponentResponse{componentPath,componentName,suggestedPrompt}` | 后端只做组件路径启发式解析；代码区域和盒模型由预览检查器与前端源码定位补齐 |
| `GetVersions` | `appId` | `VersionDTO[]` | 按最新优先 |
| `GetVersionDiff` | `appId, commitHash` | `VersionDiffResult` | 返回文件状态和 hunks |
| `RollbackVersion` | `appId, commitHash` | `void` | 拒绝 tracked 未提交修改；恢复后创建新的 rollback commit 并发出事件 |
| `ExportAppZip` | `appId, destPath` | 导出 ZIP 路径 | 只导出项目工作区 |
| `OpenInFileManager` | `targetPath` | `void` | 通过平台文件管理器打开 |

## 5. 设置、主题和更新 RPC

| 方法 | 输入 | 输出 | 约束 |
|------|------|------|------|
| `GetInitialWindowSize` | 无 | `[width,height]` | 无配置或非法配置返回 1280x800 |
| `SaveWindowSize` | `width,height` | `void` | 记忆开启且不低于 640x480 时保存 |
| `GetSettings` | 无 | `Record<string,string>` | 不返回解密后的 MCP 凭据值 |
| `SaveSettings` | `Record<string,string>` | `void` | 批量事务保存；workspace.dir 会更新项目根目录 |
| `TestLLMConnection` | `baseURL,apiKey,model` | `void` | 测试 `/models`，必要时回退最小请求 |
| `ListProviderModels` | `provider,baseURL,apiKey` | `string[]` | Ollama 使用 `/api/tags`，失败回退预设 |
| `GetThemePresets` | 无 | `ThemePreset[]` | 服务不可用时返回内置预设 |
| `SetAppTheme` | `appId,themeId` | `void` | 更新 apps.theme_id |
| `ExtractStyle` | `ExtractStyleRequest{reference?,imageBase64?,provider?,model?,appType?}` | `ExtractedStyleDTO{id,name,appType,referenceSource,palette,borderRadius,typography,tags,stylePrompt,designPrompt,createdAt}` | reference 或图片至少提供一个；后端使用 Vision-capable provider，浏览器无 RPC 时由前端 fallback |
| `CheckForUpdates` | 无 | `UpdateCheckResult` | 选择 GitHub release 平台资产 |

## 6. MCP 插件 RPC

| 方法 | 输入 | 输出 | 约束 |
|------|------|------|------|
| `ListPlugins` | 无 | `Plugin[]` | credentials 只暴露 key 名称 |
| `SavePlugin` | `Input` | `Plugin` | transport 为 `http` 或 `stdio` |
| `DeletePlugin` | `pluginId` | `void` | 级联清理权限和 OAuth |
| `SavePluginCredential` | `CredentialEdit` | `Plugin` | HTTP header / stdio env 分开校验 |
| `ListPluginTools` | `pluginId` | `Tool[]` | 返回 allowed 状态 |
| `SetPluginToolPermission` | `pluginId,name,allow` | `void` | 显式保存工具权限 |
| `SignInPlugin` | `pluginId,OAuthOptions` | `Plugin` | 本地 OAuth 回调 |
| `PluginOAuthRedirectURL` | 无 | URL 字符串 | 返回本地回调地址 |
| `DisconnectPlugin` | `pluginId` | `Plugin` | 清理授权状态 |

插件实际调用不是前端直接 RPC：agent 只把 enabled、项目范围匹配且显式允许的 MCP tool 暴露为 capability；调用前再次联合校验 plugin、app 和 tool permission，并执行超时、JSON 参数和 32 KiB 结果限制。

## 7. Runtime Events

| 事件 | Payload 关键字段 | 用途 |
|------|------------------|------|
| `chat:progress` | `chatId,message` | 构建和模型进度 |
| `chat:chunk` | `chatId,chunk` | 流式正文片段 |
| `chat:clarification` | `Questionnaire` | 澄清问卷 |
| `chat:tool-start` | `chatId,tool,path?` | 工具开始 |
| `chat:tool-end` | `chatId,tool,path?` | 工具结束 |
| `chat:error` | `chatId,error` | 会话错误 |
| `chat:end` | `chatId,commitHash` | 会话完成 |
| `chat:cancelled` | `chatId` | 会话取消 |
| `app-blueprint:update` | `BlueprintDTO` | 蓝图更新 |
| `app-blueprint:approved` | `chatId,approved` | 蓝图审批完成 |
| `preview:progress` | `appId,message` | 预览准备和验证进度 |
| `preview:console` | `appId,message` | 预览进程输出 |
| `preview:diagnostics` | `appId,problems[]` | TypeScript/框架问题 |
| `dep_install_started` | `packages[]` | 依赖安装开始 |
| `dep_install_success` | `packages[]` | 依赖安装成功 |
| `dep_install_error` | 英文错误字符串 | 依赖安装失败 |
| `version:rollback` | `appId,targetHash,newHead` | 回滚完成；`targetHash` 是目标版本，`newHead` 是新建的回退提交 |
| `buildui:update-check-started` | 更新检查结果上下文 | 检查开始 |
| `buildui:update-available` | `UpdateCheckResult` | 发现新版本 |
| `buildui:update-check-finished` | `UpdateCheckResult` | 检查结束 |

事件监听必须在 React 组件卸载时调用 `subscribeChatEvents` 返回的清理函数，避免重复订阅和内存泄漏。

## 7.1 预览检查器 postMessage 契约

以下消息在预览 iframe 与 `WorkspacePanel` 之间传递，不属于 Wails runtime event：

| 消息 | 方向 | 关键字段 | 作用 |
|------|------|----------|------|
| `buildui:inspect-mode` | 宿主 -> iframe | `active`, `origin` | 开关检查模式并设置跨窗口回传目标 |
| `buildui:element-selected` | iframe -> 宿主 | `element{tagName,componentPath,line,column,className,textSnippet,boxModel}` | 返回选中元素和盒模型 |
| `buildui:source-selected` | iframe -> 宿主 | `path` | 兼容路径选择并触发局部编辑草稿 |
| `buildui:clear-selection` | 宿主 -> iframe | 无 | 清理锁定 overlay |
| `buildui:route-changed` | iframe -> 宿主 | `pathname,url` | 同步预览地址栏 |

检查器生成的 `componentPath` 仍必须与项目源码列表比对；局部编辑最终通过 `StreamChat` 提交，不允许通过 postMessage 直接写文件。

## 8. 外部 LLM 协议

- 基础地址通过 `NormalizeBaseURL` 规范化，去掉末尾 `/models` 或 `/chat/completions`。
- 流式生成调用 `POST {baseURL}/chat/completions`，发送 `model`、`messages`、`stream:true`、温度、可选 `max_tokens` 和工具定义。
- 请求使用 `Authorization: Bearer <apiKey>`（apiKey 为空时不发送 header）和 `Accept: text/event-stream`。
- 响应按 SSE `data:` 行读取，`[DONE]` 表示结束；正文从 `choices[0].delta.content` 读取，工具从 `delta.tool_calls` 读取。
- `/models` 或 `/api/tags` 发现失败时，设置页返回离线 provider 预设；流式请求失败仍返回可区分的 External 或 Precondition 错误。
- 401/403 映射为认证前置条件错误，429 映射为外部限流错误，输出达到模型长度限制时返回可恢复的输出截断错误。

## 9. 兼容与变更规则

Wails RPC、事件名称、DTO 字段、SQLite 字段和外部请求结构视为同一接口契约。任何不兼容变更必须同步更新 `requirements.md`、`design.md`、`data.md`、`tasks.md`、追溯矩阵和契约测试；不能只更新生成的 TypeScript 文件。
