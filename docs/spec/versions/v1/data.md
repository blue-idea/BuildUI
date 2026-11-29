# v1 数据设计

> 版本：`v1` · 日期：2026-11-29
> 数据来源：`internal/db/schema.go`、`internal/db/models.go` 和各 repository
> 本版为首个数据契约，无旧版本继承。

## 1. 存储边界

应用数据目录默认为操作系统用户配置目录下的 `buildui`；测试可通过 `LIORUI_DEV_USER_DATA_DIR` 指定隔离目录。

```text
<app-data-dir>/buildui/
├── buildui.db                 # SQLite 主数据库
├── mcp-credentials.key        # MCP 凭据 AES-GCM 密钥
├── thumbnails/                # 项目缩略图
└── workspace/                 # 默认新项目根目录

<project-root>/
├── .git/                      # 项目版本快照
├── .liorui-build-XXXXXX/        # Worktree 隔离构建期间的临时目录，完成后必须删除
├── 源码与资源文件
└── package.json / pnpm-lock.yaml 等项目文件
```

运行时临时数据不属于持久化契约：`internal/scaffold` 的预览适配器使用项目下的 `.next` / `.expo` 缓存临时目录，`internal/verification/worktree` 使用 `.liorui-build-XXXXXX`；成功、失败和取消路径都必须执行清理。浏览器演示模式的 `generateSandboxDoc` 只保存在前端内存，不读取或写入项目 SQLite。

## 2. SQLite 表结构

### 2.1 核心业务表

| 表 | 主键 | 关键字段与约束 | 关系 |
|----|------|----------------|------|
| `apps` | `id` | `name`、`path` 非空；`path` 唯一；`theme_id` 默认 `default`；`needs_app_blueprint`、`testing_enabled` 为布尔整数；安装/启动命令可空 | 被 chats、versions、mcp_project_automation 和 mcp_plugins 引用 |
| `chats` | `id` | `app_id`、`title` 非空；`chat_mode` 默认 `agent` | `apps` 删除时级联 |
| `messages` | `id` | `chat_id`、`role`、`content` 非空；`model`、源/目标 commit 可空 | `chats` 删除时级联 |
| `blueprints` | `id` | `chat_id` 唯一；应用名称、设计方向、主色非空；视觉元素和语言为 JSON 文本；`approved` 为布尔整数 | `chats` 删除时级联 |
| `versions` | `id` | `app_id`、`commit_hash`、`message` 非空；`chat_id` 可空 | `apps` 删除时级联，chat 删除时置空 |
| `settings` | `key` | `key` 为主键，`value` 非空；保存使用 upsert | 存放活跃项目、provider、窗口和模板选择等全局配置 |

### 2.2 恢复与扩展表

| 表 | 主键 | 内容 | 生命周期 |
|----|------|------|----------|
| `build_checkpoints` | `chat_id` | `BuildCheckpoint` JSON：原始 prompt、attachments、objective、steps、next、已写文件和 reply | 随 chat 级联删除；完成构建后清理 |
| `chat_clarifications` | `chat_id` | 当前澄清问卷 JSON | 随 chat 级联删除；完成蓝图转换后清理 |
| `mcp_plugins` | `id` | 插件连接配置、transport、endpoint、参数、enabled、catalog/app 关联和加密 credentials | 随关联 app 级联；catalog_id 可唯一 |
| `mcp_tool_permissions` | `(plugin_id, tool_name)` | 某插件工具是否被允许的存在关系 | 随插件级联；未出现的工具默认不允许 |
| `mcp_plugin_oauth` | `plugin_id` | OAuth attempt 和加密授权凭据 | 随插件级联 |
| `mcp_project_automation` | `app_id` | 项目自动化开关和选中的 plugin IDs JSON | 随项目级联 |

### 2.3 非 SQLite 的核心状态

| 状态 | 存储位置 | 约束 |
|------|----------|------|
| 隔离构建结果 | 临时 Worktree 和进程内 `BuildResult` | 不写入 `apps` 或 `versions`；只在调用方需要时消费构建输出 |
| 预览适配器 | 项目 `.next` / `.expo` 下的临时缓存 | 由 cleanup 函数删除；不能作为用户源码提交 |
| 风格模板 | 浏览器 `localStorage.liorui_style_templates` | 只保存 `style-*` / `custom-*` 结构化模板；不保存到 SQLite |
| 删除的风格 ID | 浏览器 `localStorage.liorui_deleted_preset_ids` | 仅影响当前前端模板列表 |

## 3. 关系图

```mermaid
erDiagram
    apps ||--o{ chats : owns
    apps ||--o{ versions : records
    apps ||--o{ mcp_plugins : scopes
    apps ||--o| mcp_project_automation : configures
    chats ||--o{ messages : contains
    chats ||--o| blueprints : describes
    chats ||--o| build_checkpoints : resumes
    chats ||--o| chat_clarifications : caches
    mcp_plugins ||--o{ mcp_tool_permissions : authorizes
    mcp_plugins ||--o| mcp_plugin_oauth : authenticates
```

## 4. 事务与一致性规则

1. `db.Open` 设置 `PRAGMA foreign_keys = ON`；非内存数据库使用 WAL、`busy_timeout=5000` 和单写连接。
2. `SettingsRepository.SetMany` 在一个事务内 upsert 全部配置，失败时整体回滚。
3. `MessageRepository.SaveTurn` 在同一事务中保存用户消息、assistant 消息，并在完整构建时清理检查点。
4. `AppService.CreateApp` 的工作区展开、Git 初始提交、`apps`、`versions` 和首个 chat 必须按成功顺序执行；新建目录未完成注册时允许回收本次创建的空目录，不删除原有目录。
5. 项目删除依赖 SQLite 级联和 `IsSafeProjectDirectory`；物理目录删除失败不能伪造数据库删除成功以外的错误信息。
6. 蓝图以 `chat_id` 唯一 upsert；只有 `approved=1` 才允许会修改项目文件的 agent 写入。

## 5. JSON 字段契约

| 字段 | JSON 结构 | 生产者 / 消费者 |
|------|-----------|----------------|
| `blueprints.visuals_json` | `VisualItem[]` | blueprint service、BlueprintCard、生成提示词 |
| `blueprints.app_locales_json` | `string[]`，英文为默认语言 | clarification、agent 本地化提示词、项目脚手架 |
| `build_checkpoints.state_json` | `BuildCheckpoint` | plan builder、resume、GetBuildProgress |
| `chat_clarifications.payload_json` | `Questionnaire` | clarification service、前端 QuestionnaireCard |
| `mcp_plugins.args` | `string[]` | stdio MCP 启动器 |
| `mcp_project_automation.selection_json` | `{enabled:boolean, pluginIds:number[]}` | plugin service、agent 工具调用 |
| `settings.value` | 字符串；provider 和窗口配置由 key 约定结构 | settings service、前端 SettingsModal |

## 6. 敏感数据

- `settings` 中的 `llm.providers.*.api_key` 当前为本地配置字符串，v1 不把它发送到前端日志或错误详情；后续安全 TASK 负责改进静态加密。
- `mcp_plugins.credentials` 和 `mcp_plugin_oauth.credentials` 保存 AES-GCM 编码文本，密钥位于 `mcp-credentials.key`，并使用 plugin ID 作为附加认证数据。
- `.liorui-build-*`、`.next` 和 `.expo` 的预览/构建临时内容不是凭据存储，也不应进入导出 ZIP 或版本审计；清理失败必须作为可诊断错误记录。
- 数据库、工作区和缩略图均属于用户本地数据，测试必须使用临时目录或内存库。

## 7. 迁移与兼容

- 当前使用幂等 `CREATE TABLE IF NOT EXISTS` 和索引创建，不依赖版本号迁移表。
- `blueprints.app_locales_json` 缺失时，`Migrate` 通过 `ALTER TABLE` 补齐；保留 NULL 以区分旧项目和明确选择英文的新项目。
- 新字段必须提供兼容默认值或显式迁移；不得直接改变已有 JSON 字段含义。
- 若下一版本修改字段、约束或 JSON schema，必须在新版本 `data.md` 中写明继承路径、迁移方式、回滚策略和契约测试。
