# v1 需求与验收标准

> 版本：`v1` · 日期：2026-11-29
> 状态：基于当前实现整理的开发基线，后续产品变更必须通过需求评审更新
> 需求编号使用 `v1.REQ-XXX`，验收标准使用 `v1.REQ-XXX-AC-YYY`。

## 1. 范围与角色

LiorUI 面向本地开发者，提供从项目创建、需求澄清、蓝图审批、AI 代码生成到预览、版本回滚和导出的完整桌面工作流。系统是本地单用户桌面应用，Wails RPC 是内部前后端边界，不提供独立的远程用户管理或业务 HTTP API。

### 术语

- **项目**：本地工作区目录及其 SQLite `apps` 记录。
- **会话**：项目下的 AI 对话，包含消息、蓝图和构建检查点。
- **蓝图**：模型根据用户需求生成的应用名称、设计方向、主题色、视觉元素和应用语言等结构化设计结果。
- **检查点**：可恢复构建所需的原始请求、步骤、已写文件和进度。
- **预览**：由桌面端托管的 Vite、Next.js 或 Expo 开发服务器及其 URL。
- **插件**：通过 MCP HTTP 或 stdio transport 接入的外部工具服务。

### 非目标

- v1 不定义云端账号、远程多租户权限或独立后端 HTTP API。
- v1 不保证模型生成内容本身的业务正确性，只保证文件写入、编译检查、预览诊断和恢复机制可验证。
- v1 不把生产环境部署、域名绑定和托管服务纳入桌面端职责。

## 2. 需求列表

### 需求 v1.REQ-001 · 项目生命周期与模板工作区

**用户故事：** 作为本地开发者，我希望通过内置或社区模板创建、切换和删除项目，以便在本地维护多个可运行的应用工程。

#### 验收标准

```yaml
- id: v1.REQ-001-AC-001
  ears: >
    当用户提交非空项目名称和有效模板时，系统应创建模板工作区、初始化本地 Git、写入项目记录和首个会话，并返回项目 ID、路径和首个提交哈希。
  test_type: Unit
  expected:
    return_value: "CreateAppResponse；appId 为正数，path 指向已创建目录，initialCommitHash 非空"
    side_effects:
      - "apps、chats 和 versions 各生成对应记录"
      - "目标目录包含模板文件和 .git 仓库"

- id: v1.REQ-001-AC-002
  ears: >
    当用户提交空名称、非法项目名或非空目标目录时，系统应拒绝创建并保留用户已有目录内容。
  test_type: Unit
  expected:
    throws: "Validation 或 Precondition 错误；错误消息为英文且不暴露堆栈"
    side_effects: []

- id: v1.REQ-001-AC-003
  ears: >
    当用户切换到另一个已登记项目时，系统应持久化新的活跃项目、停止旧项目预览并返回新项目的预览、蓝图和最新提交状态。
  test_type: E2E
  expected:
    ui_state: "项目抽屉关闭，工作区显示新项目路径和对应会话；旧项目预览不再继续运行"
    side_effects:
      - "settings.app.active_id 更新为目标项目 ID"

- id: v1.REQ-001-AC-004
  ears: >
    当用户删除非活跃项目时，系统应停止关联预览、级联删除本地数据库记录并仅在路径通过安全校验后删除项目目录；当用户删除活跃项目时，系统应拒绝操作。
  test_type: Unit
  expected:
    throws: "删除活跃项目时返回 Precondition 错误；删除不存在项目时返回 NotFound 错误"
    side_effects:
      - "非活跃项目的 chats、messages、blueprints、versions 和插件关联记录级联删除"
      - "不删除根目录、当前目录或未通过安全路径检查的目录"
```

### 需求 v1.REQ-002 · 需求澄清与应用蓝图审批

**用户故事：** 作为本地开发者，我希望先回答需求澄清问题并审批结构化蓝图，以便在 AI 写入项目文件前确认页面、语言和视觉方向。

#### 验收标准

```yaml
- id: v1.REQ-002-AC-001
  ears: >
    当新项目首次进入构建会话且需求需要澄清时，系统应生成五到七个澄清问题，将问卷缓存到当前会话并通过 chat:clarification 事件发送给前端。
  test_type: Unit
  expected:
    return_value: "Questionnaire 包含 5 至 7 个问题，每个问题具有稳定 ID、题干和选项"
    side_effects:
      - "chat_clarifications.payload_json 保存当前问卷"

- id: v1.REQ-002-AC-002
  ears: >
    当用户提交澄清答案时，系统应把答案加入后续模型上下文，清理已完成的问卷缓存，并根据选择更新项目语言和页面范围。
  test_type: E2E
  expected:
    ui_state: "问卷卡片显示已提交状态，随后显示蓝图卡片或生成进度"
    side_effects:
      - "英文始终保留为项目默认语言，支持的其他语言写入蓝图应用语言字段"

- id: v1.REQ-002-AC-003
  ears: >
    当模型返回有效蓝图时，系统应保存蓝图并显示待审批状态；在用户审批前，任何会修改项目文件的生成请求都应被拒绝。
  test_type: Unit
  expected:
    return_value: "BlueprintDTO 包含 appName、designDirection、primaryColor、themeId、visuals 和 approved"
    throws: "未审批写操作返回 Precondition 错误"

- id: v1.REQ-002-AC-004
  ears: >
    当用户审批当前蓝图后，系统应将 approved 持久化为 true，发出 app-blueprint:approved 事件，并允许后续构建写入项目。
  test_type: E2E
  expected:
    ui_state: "蓝图卡片从 Pending Approval 变为 Blueprint Approved，构建输入可继续使用"
    side_effects:
      - "blueprints.approved 更新为 1"
```

### 需求 v1.REQ-003 · AI 流式生成、计划执行与恢复

**用户故事：** 作为本地开发者，我希望通过流式 AI 对话生成或修改代码，并在中断后从检查点恢复，以便长任务不会丢失已完成的工作。

#### 验收标准

```yaml
- id: v1.REQ-003-AC-001
  ears: >
    当用户提交已配置的模型请求时，系统应通过 OpenAI-compatible SSE 流式读取正文和工具调用，并分别发送 chat:chunk、chat:progress、chat:tool-start、chat:tool-end 与 chat:end 事件。
  test_type: Unit
  expected:
    return_value: "流式请求完成时返回 nil，最终 assistant 消息包含模型输出和提交哈希（若有文件变更）"
    side_effects:
      - "用户消息和 assistant 消息在同一轮事务中写入 messages"

- id: v1.REQ-003-AC-002
  ears: >
    当用户使用计划构建模式时，系统应生成一至八个有序步骤，每个步骤最多写入六个文件，并拒绝绝对路径、父目录跳转和非法文件路径。
  test_type: Unit
  expected:
    return_value: "BuildCheckpoint 的 steps 数量在 1 至 8 之间，files 和 read 均为项目内相对路径"
    throws: "无效计划返回 External 错误 The model did not return a valid build plan."

- id: v1.REQ-003-AC-003
  ears: >
    当流式构建写入部分文件后被取消、断开或触发空闲超时，系统应保存当前检查点和已写文件，并允许用户用 Resume 请求继续未完成步骤。
  test_type: Unit
  expected:
    return_value: "GetBuildProgress 返回已完成步骤数和总步骤数；Resume 仅请求尚未保存的文件"
    side_effects:
      - "取消当前 chat 后发出 chat:cancelled，已保存文件不被回滚"

- id: v1.REQ-003-AC-004
  ears: >
    当构建产生文件变更时，系统应执行 TypeScript 和目标框架检查，最多进行两轮模型修复，并在验证成功后创建 Git 提交和版本审计记录。
  test_type: Unit
  expected:
    return_value: "验证成功返回完成状态；失败时返回包含第一条诊断信息和重试建议的英文错误"
    side_effects:
      - "versions 记录 appId、chatId、commitHash、message 和时间"

- id: v1.REQ-003-AC-005
  ears: >
    当 TypeScript 或目标框架检查产生错误时，系统应先重新执行 TypeScript 检查，再按受影响文件分批调用修复模型；默认最多修复两轮、每批最多三个文件，并在预览修复时拒绝未审批蓝图或未完成检查点。
  test_type: Unit
  expected:
    return_value: "RemediationResult 包含 Success、Attempts 和 FinalProblems；修复后重新执行完整检查链"
    throws: "修复前置条件不满足返回英文 Precondition 错误，达到上限后返回首条诊断和重试建议"
    side_effects:
      - "preview:progress 和 preview:diagnostics 反映诊断与修复过程"
```

### 需求 v1.REQ-004 · 预览、诊断与源码检视

**用户故事：** 作为本地开发者，我希望在桌面端启动真实项目预览、查看诊断并定位源码，以便验证生成结果并进行局部修改。

#### 验收标准

```yaml
- id: v1.REQ-004-AC-001
  ears: >
    当用户启动项目预览时，系统应按项目类型准备依赖，执行 TypeScript 和 Vite、Next.js 或 Expo 检查，在通过后启动对应开发服务器并返回预览 URL。
  test_type: E2E
  expected:
    ui_state: "实时预览 iframe 可见，工作区显示正在运行的项目内容"
    side_effects:
      - "preview:progress、preview:console 和 preview:diagnostics 事件更新界面状态"

- id: v1.REQ-004-AC-002
  ears: >
    当重启预览前的验证失败时，系统应保留仍在运行的旧预览，不得先停止可用服务，并应展示可定位到文件和行号的诊断信息。
  test_type: Unit
  expected:
    return_value: "ProblemsResponse 包含 hasErrors、file、line、column、message 和 severity"
    side_effects: []

- id: v1.REQ-004-AC-003
  ears: >
    当用户打开代码检视时，系统应只列出项目工作区内的源码文件，并在读取文件或解析组件时拒绝越界路径。
  test_type: Unit
  expected:
    return_value: "ListProjectFiles 返回规范化相对路径；ReadProjectFile 只返回允许的源码内容"
    throws: "越界或不存在文件返回 Validation 或 NotFound 错误"

- id: v1.REQ-004-AC-004
  ears: >
    当用户在预览中开启检查器并选择可定位组件时，系统应返回组件路径、代码行范围、选择器和盒模型信息，并可将局部修改上下文填入聊天请求。
  test_type: E2E
  expected:
    ui_state: "检查器显示目标组件和代码区域，聊天输入包含目标文件与行范围上下文"
    side_effects: []

- id: v1.REQ-004-AC-005
  ears: >
    当系统执行需要隔离的生产构建时，系统应在临时 detached Git worktree 中覆盖当前工作区源码，排除依赖、Git 元数据和构建产物，执行构建并在成功或失败后清理临时 worktree，同时保持主工作区不变。
  test_type: Unit
  expected:
    return_value: "BuildResult 包含 success、exitCode、output、worktreeName 和 worktreePath；worktree 名称匹配 .liorui-build-[A-Za-z0-9]{6}"
    side_effects:
      - "node_modules、.git、dist 等排除项不复制；构建完成后临时目录和 Git worktree 记录被清理"

- id: v1.REQ-004-AC-006
  ears: >
    当用户提交局部编辑时，系统应保留目标组件、源码行范围、原始代码片段和编辑指令，只允许项目内源码路径进入聊天请求，并继续经过蓝图审批和工作区写盘门禁。
  test_type: E2E
  expected:
    ui_state: "局部编辑草稿只展示精简指令，实际提交仍包含目标文件和范围上下文"
    throws: "目标路径不在项目源码列表或蓝图未审批时拒绝写入"
```

### 需求 v1.REQ-005 · 版本时间线、差异、回滚与导出

**用户故事：** 作为本地开发者，我希望查看每次构建的版本差异、回滚到历史提交并导出工程，以便安全试错并交付独立项目压缩包。

#### 验收标准

```yaml
- id: v1.REQ-005-AC-001
  ears: >
    当项目产生自动提交后，系统应按项目返回倒序版本时间线，并提供提交哈希、提交消息、关联会话和创建时间。
  test_type: Unit
  expected:
    return_value: "VersionDTO 列表按最新提交优先，字段与 versions 表一致"
    side_effects: []

- id: v1.REQ-005-AC-002
  ears: >
    当用户选择历史版本时，系统应返回文件状态、增删行数和 diff hunks；当用户确认回滚时，系统应恢复该提交并发出 version:rollback 事件。
  test_type: E2E
  expected:
    ui_state: "版本时间机器显示选中提交的 Diff，回滚完成后时间线和工作区状态刷新"
    side_effects: []

- id: v1.REQ-005-AC-003
  ears: >
    当用户为有效项目选择导出目标时，系统应生成包含项目文件的独立 ZIP，并允许在系统文件管理器中打开导出目录或目标路径。
  test_type: E2E
  expected:
    ui_state: "导出对话框显示 Exported successfully to: 及可用的 Reveal 操作"
    side_effects:
      - "导出包不包含桌面端数据库、用户配置或超出项目根目录的文件"

- id: v1.REQ-005-AC-004
  ears: >
    当用户确认回退且项目存在 tracked 未提交修改时，系统应拒绝回退并提示先提交或丢弃修改；当工作区满足前置条件时，系统应恢复目标提交内容、创建新的回退提交、写入版本审计记录并报告新 HEAD。
  test_type: Unit
  expected:
    throws: "tracked 修改存在时返回 Commit or discard tracked local changes before restoring a version."
    side_effects:
      - "回退不移动 HEAD，不自动删除未跟踪文件；成功时 versions 新增记录并发送 version:rollback{targetHash,newHead}"
```

### 需求 v1.REQ-006 · 设置、模型、窗口、主题与本地化

**用户故事：** 作为本地开发者，我希望配置模型服务、窗口、语言和主题，以便按自己的开发环境使用工作台。

#### 验收标准

```yaml
- id: v1.REQ-006-AC-001
  ears: >
    当用户批量保存设置时，系统应在一个 SQLite 事务中写入全部 key/value，并在下次启动时读取相同配置；部分写入失败时不得提交该批次。
  test_type: Unit
  expected:
    return_value: "SaveSettings 返回 nil，GetSettings 返回完整 key/value 映射"
    side_effects: []

- id: v1.REQ-006-AC-002
  ears: >
    当用户启用窗口尺寸记忆时，系统应保存合法尺寸并在启动时恢复；小于 640x480、格式非法或关闭记忆时应回退到 1280x800。
  test_type: Unit
  expected:
    return_value: "ResolveStartupWindowSize 返回合法 WindowSize；非法输入返回默认尺寸"
    side_effects: []

- id: v1.REQ-006-AC-003
  ears: >
    当用户测试或刷新模型服务时，系统应调用对应的 /models 或 Ollama /api/tags 端点；外部端点不可用时应返回离线预设模型，而不是阻断设置页面。
  test_type: Unit
  expected:
    return_value: "模型列表为远端 ID/name 去空白后的非空数组；失败时返回对应 provider 预设"
    throws: "TestLLMConnection 对认证失败返回 Precondition 错误，对网络失败返回 External 错误"

- id: v1.REQ-006-AC-004
  ears: >
    当用户切换应用语言时，系统应更新 html lang 和 dir 属性，并在英文、中文、西班牙文、葡萄牙文、法文、日文、德文、韩文、阿拉伯文和印尼文之间保持可见导航文案一致。
  test_type: E2E
  expected:
    ui_state: "阿拉伯文界面使用 rtl，其余当前支持语言使用 ltr；设置页选择值与界面语言同步"
    side_effects: []

- id: v1.REQ-006-AC-005
  ears: >
    当用户选择内置主题或保存从参考图提取的风格时，系统应更新当前项目主题，并保持主题切换、预览和设置页面的颜色 token 一致。
  test_type: E2E
  expected:
    ui_state: "主题选择器显示当前主题，页面和预览同步切换亮色或暗色样式"
    side_effects:
      - "项目 theme_id 更新；自定义风格保存在前端可恢复的结构化数据中"

- id: v1.REQ-006-AC-006
  ears: >
    当用户提供文字参考或图片并选择 web、app 或 desktop 类型时，系统应调用配置的模型提取结构化调色板、圆角、字体、标签和设计系统 Prompt；模型输出不是合法 JSON 时应返回英文错误，缺失字段应使用稳定默认值。
  test_type: Unit
  expected:
    return_value: "ExtractedStyleDTO 的 palette、borderRadius、typography、tags 和 stylePrompt 非空，appType 为 web、app 或 desktop"
    throws: "reference 与 image 均为空或模型配置缺失时返回 Validation 或 Precondition 错误"
    side_effects:
      - "前端将 style-* 模板写入 localStorage，项目主题通过 SetAppTheme 写入 apps.theme_id"
```

### 需求 v1.REQ-007 · 模板、MCP 插件与工具权限

**用户故事：** 作为本地开发者，我希望从模板中心选择工程并安全接入 MCP 工具，以便扩展 AI 构建能力而不失去权限控制。

#### 验收标准

```yaml
- id: v1.REQ-007-AC-001
  ears: >
    当用户浏览模板中心时，系统应返回内置模板和可用社区模板；选择社区模板前必须获得明确的社区代码授权。
  test_type: E2E
  expected:
    ui_state: "模板中心展示模板来源、描述和使用入口；未授权时显示英文前置条件错误"
    side_effects:
      - "选择项和社区授权通过 SettingsRepository 一次写入"

- id: v1.REQ-007-AC-002
  ears: >
    当用户保存 MCP HTTP 或 stdio 插件时，系统应校验 transport、URL、命令和参数，并在保存凭据后只向前端返回凭据名称而不返回凭据值。
  test_type: Unit
  expected:
    return_value: "Plugin DTO 的 headers/env 仅包含 key 名称，credentialsUnreadable 能反映解密状态"
    throws: "非法 URL、内嵌凭据、fragment、命令或凭据键值返回英文 Validation 错误"

- id: v1.REQ-007-AC-003
  ears: >
    当用户查看插件工具并设置允许状态时，系统应按 pluginId 和 toolName 持久化权限；项目自动化只调用用户选中的插件。
  test_type: Unit
  expected:
    return_value: "ListPluginTools 返回工具名称、描述和 allowed；ProjectAutomation 返回 enabled 与 pluginIds"
    side_effects: []

- id: v1.REQ-007-AC-004
  ears: >
    当用户为支持 OAuth 的插件发起登录或断开连接时，系统应使用本地回调地址完成授权状态变更，并在插件列表中更新 OAuth 连接状态。
  test_type: Manual
  expected:
    checklist:
      - "浏览器授权完成后插件显示 OAuthConnected=true"
      - "断开连接后已保存 token 和授权状态被清理"

- id: v1.REQ-007-AC-005
  ears: >
    当 agent 发现或调用 MCP 工具时，系统应只暴露启用、项目范围匹配且被显式允许的工具，并在实际调用前重新校验权限、JSON 参数、超时和结果大小限制。
  test_type: Security
  expected:
    return_value: "无权限、禁用、跨项目或参数非法的工具调用被拒绝；合法调用返回不超过 32 KiB 的序列化结果"
    throws: "权限撤销后返回 This plugin tool is no longer allowed.，超时或远端错误返回稳定英文消息"
    side_effects:
      - "工具调用不会向前端或模型暴露插件 credential value"
```

### 需求 v1.REQ-008 · 本地可靠性、错误边界与发布更新

**用户故事：** 作为本地开发者，我希望应用在异常、升级和跨平台发布时保持可诊断和可恢复，以便不会因为一次失败操作丢失项目。

#### 验收标准

```yaml
- id: v1.REQ-008-AC-001
  ears: >
    当应用首次启动或打开已有数据库时，系统应幂等创建 SQLite 表、索引和外键约束，并对缺少的蓝图语言字段执行兼容迁移。
  test_type: Unit
  expected:
    return_value: "同一数据库重复执行 Open/Migrate 不报错，TableExists 对核心表返回 true"
    side_effects:
      - "非内存库启用 WAL 和 busy_timeout，写连接数限制为 1"

- id: v1.REQ-008-AC-002
  ears: >
    当服务层遇到输入无效、资源不存在、前置条件不满足、外部依赖失败或内部故障时，系统应返回对应 LiorUIError 类型，并向用户显示英文可行动消息。
  test_type: Unit
  expected:
    return_value: "错误 Kind 属于 Validation、NotFound、Precondition、External 或 Internal，Cause 不进入 JSON payload"
    side_effects: []

- id: v1.REQ-008-AC-003
  ears: >
    当用户或应用检查更新时，系统应从配置的 GitHub release 源选择当前平台和架构匹配的资产，并只在远端版本高于当前版本时报告可用更新。
  test_type: Unit
  expected:
    return_value: "UpdateCheckResult 的 Available、Version 和 Asset 与版本比较及平台选择结果一致"
    side_effects:
      - "自动检查通过 buildui:update-check-started、buildui:update-available 和 buildui:update-check-finished 事件反馈状态"

- id: v1.REQ-008-AC-004
  ears: >
    当发布 tag 满足 vX.Y.Z 或 vX.Y.Z.W 格式时，GitHub Actions 应在 macOS、Linux amd64 和 Windows amd64 上构建并验证对应桌面产物，再上传 release assets。
  test_type: Manual
  expected:
    checklist:
      - "三个平台构建步骤均完成且产物文件存在"
      - "macOS DMG、Linux DEB/RPM 和 Windows EXE 均能通过工作流中的存在性检查"

- id: v1.REQ-008-AC-005
  ears: >
    当用户保存 LLM provider 凭据时，系统应以应用数据目录中的安全存储方式保存 API key，并在读取设置、事件、日志和错误中不返回原始凭据。
  test_type: Security
  expected:
    return_value: "GetSettings 和所有事件 payload 不包含原始 API key；磁盘上的 provider credential 不是明文"
    side_effects:
      - "已有本地配置可通过兼容迁移完成一次性升级，迁移失败不得丢失原配置"
```

## 3. 需求状态说明

本文件记录的是截至 2026-11-29 的实现基线，不等同于所有未来产品承诺。后续执行 TASK 时，必须用真实测试结果更新对应 AC 证据；任何与现有行为不兼容的修复，先按规格回退协议更新本文件及下游设计、任务和追溯矩阵。
