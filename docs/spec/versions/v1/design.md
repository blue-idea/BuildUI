# v1 技术设计

> 版本：`v1` · 日期：2026-11-29
> 设计性质：根据当前实现反向整理的架构基线

## 1. 设计目标

在一个本地桌面进程中组合 React 工作台、Go 领域服务、本地 SQLite、项目文件/Git、预览进程和外部 AI/MCP 服务。前端只通过生成的 Wails TypeScript bindings 调用 Go；数据、进程和文件安全规则集中在 Go service 层执行。

## 2. 项目结构

```text
.
├── main.go                         # Wails 启动、窗口和前端资源嵌入
├── app.go                          # App facade、启动生命周期和 Wails RPC
├── plugins.go                      # MCP 插件 RPC facade
├── config/                         # 根级发布与 Homebrew 配置
├── internal/
│   ├── agent/                      # 对话、工具调用、计划构建、检查点和自修复
│   ├── app/                        # 项目生命周期、预览 runner 和截图
│   ├── blueprint/                  # 澄清问卷、蓝图保存和审批门禁
│   ├── db/                         # SQLite 连接、DDL、repository 和实体
│   ├── errs/                       # 结构化业务错误
│   ├── export/                     # ZIP 导出和文件管理器定位
│   ├── inspector/                  # 预览组件到源码区域解析
│   ├── llm/                        # OpenAI-compatible SSE 客户端
│   ├── plugins/                    # MCP、凭据加密、OAuth 和工具权限
│   ├── scaffold/                   # Vite/Next/Expo 预览准备和修复
│   ├── settings/                   # 配置、模型列表和连接测试
│   ├── template/                   # 内置与社区模板目录及实例化
│   ├── theme/                      # 主题预设和风格提取
│   ├── verification/               # TypeScript 与框架构建诊断
│   ├── version/                    # Git 版本时间线、diff 和回滚
│   └── workspace/                  # 源码遍历、读取和项目类型识别
├── frontend/
│   ├── src/App.tsx                 # 工作台状态编排
│   ├── src/components/             # 页面、面板和模态框
│   ├── src/config/                 # 前端常量、预设和本地化配置
│   ├── src/services/wailsBridge.ts # Wails 与浏览器演示 fallback 适配
│   ├── src/i18n/                   # 界面语言目录和运行时切换
│   ├── e2e/                        # Playwright 用户旅程
│   └── wailsjs/                    # Wails 生成 bindings
├── build/                          # Wails 和平台打包资源
├── scripts/                        # README、Homebrew 等脚本和脚本测试
└── docs/spec/                      # SDD 规格、任务和验收证据
```

## 3. 架构概览

```mermaid
flowchart LR
    UI[React 工作台\nApp.tsx 与组件] -->|TypeScript bindings| RPC[Wails RPC\nApp / plugins facade]
    RPC --> APP[Go 领域服务]
    APP --> DB[(SQLite\n本地应用数据)]
    APP --> FS[项目工作区\n源码、缩略图、Git]
    APP --> RUN[Preview Runner\nVite / Next / Expo]
    APP --> LLM[OpenAI-compatible\nLLM / SSE]
    APP --> MCP[MCP HTTP / stdio\n工具服务]
    RUN -->|console / URL / diagnostics| APP
    APP -->|Wails runtime events| UI
```

### 3.1 启动与生命周期

1. `main.go` 创建 `App`，读取 `GetInitialWindowSize`，启动 Wails asset server 和窗口生命周期回调。
2. `startup` 解析 `os.UserConfigDir()/buildui`；若设置 `LIORUI_DEV_USER_DATA_DIR`，使用该目录作为开发/测试隔离目录。
3. `db.Open` 建立 SQLite 连接、设置外键、busy timeout、WAL 和幂等迁移。
4. `App` 注入 repository、agent、runner、settings、version、theme、plugin 和 updater service。
5. 关闭窗口时保存合法窗口尺寸并停止所有预览进程，随后关闭数据库。

### 3.2 核心数据流

```mermaid
sequenceDiagram
    participant U as 用户
    participant F as React 工作台
    participant A as Go App / Services
    participant D as SQLite 与项目 Git
    participant M as LLM / MCP
    participant P as 预览进程

    U->>F: 输入需求或澄清答案
    F->>A: StreamChat(request)
    A->>D: 读取会话、蓝图和检查点
    A->>M: SSE 对话 / 工具调用
    M-->>A: 澄清问卷或蓝图事件
    A-->>F: chat:clarification / app-blueprint:update
    U->>F: 审批蓝图
    F->>A: ApproveBlueprint(chatId)
    U->>F: 提交构建请求
    A->>M: 计划与分步文件写入
    A->>D: 保存检查点和消息
    A->>A: TypeScript / 框架检查与有限修复
    A->>D: Git commit 和 versions 记录
    A->>P: 启动或重启项目预览
    P-->>A: URL、console 和 diagnostics
    A-->>F: preview:progress / preview:console / preview:diagnostics
```

## 4. 模块边界与关键决策

| 模块 | 责任 | 不负责的内容 |
|------|------|-------------|
| `main.go` / `app.go` | 桌面生命周期、依赖组装、RPC facade | 业务数据访问细节 |
| `internal/app` | 项目创建、切换、删除、运行和截图 | 模型提示词和 MCP 工具授权 |
| `internal/agent` | 会话、流式生成、工具编排、计划、检查点和自修复 | UI 布局和本地化组件 |
| `internal/db` | SQLite schema、repository、事务和级联 | 文件系统删除策略 |
| `internal/llm` | OpenAI-compatible 请求、SSE 解析、超时和错误映射 | 业务提示词组装 |
| `internal/plugins` | MCP 连接、凭据加密、OAuth、权限和自动化 | 通用项目生成逻辑 |
| `internal/verification` | TypeScript 与框架诊断 | 直接修改 UI 状态 |
| `frontend/src` | 状态编排、交互、展示、本地化和 fallback | 绕过 RPC 直接操作项目文件 |

### 4.1 核心功能实现导航

核心能力的实际调用链、配置上限、测试入口和当前接入状态统一维护在 [`core-features.md`](core-features.md)：

- 沙箱分为 Worktree 隔离构建、预览适配器和浏览器演示 fallback；其中 `internal/verification/worktree` 已有独立实现和测试，但当前尚未接入 `ChatService.verifyProjectBuild` 主链。
- 版本回退由 `internal/version` 通过 Git restore + 新回退提交实现，不移动 HEAD，也不自动删除未跟踪文件。
- 自动修复由 `internal/verification/tsc` 和 `internal/agent/build_verify.go` 共享自愈循环，默认最多两轮、每批最多三个文件。
- MCP、风格提取和局部编辑分别由 `internal/plugins`、`internal/theme`、`internal/inspector` 与前端检查器/Prompt 工具组成；前端不得绕过 Go 侧路径、权限和蓝图写盘门禁。

该文件只提供导航，不复制 `data.md` 和 `api.md` 的字段定义；发生接口或持久化变更时，必须同步更新核心功能手册和对应契约文件。

## 5. 技术选型

| 领域 | 选择 | 选择理由 |
|------|------|---------|
| 桌面容器 | Wails v2.13 | 使用 Go 作为本地能力层，前端使用标准 Web 技术并生成类型化 bindings |
| UI | React 19 + Tailwind CSS | 现有组件拆分清晰，便于工作台状态和主题切换 |
| 构建 | Vite 6 + TypeScript | 前端开发服务器、快速构建和严格类型检查 |
| 本地数据 | modernc SQLite | 纯 Go、无需 CGO，适合跨平台单机应用 |
| 版本控制 | 项目目录内 Git | 提供自动提交、diff、回滚和导出前的可追溯快照 |
| 外部模型 | OpenAI-compatible SSE | 兼容多个 provider，流式输出适合对话和文件生成 |
| 工具扩展 | MCP Go SDK | 支持 HTTP、stdio、OAuth 和显式工具权限 |
| 前端测试 | Vitest + React Testing Library | 与 Vite 配置一致，覆盖工具函数和组件行为 |
| E2E 测试 | Playwright | 验证桌面工作台用户旅程和截图证据 |

## 6. 测试工具选型

本节只记录框架名称，不定义覆盖率或比例；策略详见 `docs/spec/test_strategy.md`。

- Go 单元与集成：Go `testing`。
- React 单元与组件：Vitest、React Testing Library、jsdom。
- 桌面前端 E2E：Playwright。
- 静态检查：Go `go vet`、TypeScript compiler、ESLint。

## 7. 安全性

- 应用是本地单用户桌面程序，当前不存在服务端认证、RLS 或远程 rate limiting。
- 项目创建、读取、写入和删除都必须经过项目路径边界检查；删除还必须拒绝根目录、当前目录和非安全路径。
- MCP HTTP URL 禁止内嵌用户信息和 fragment；stdio 命令与参数进入插件服务层校验。
- MCP 凭据使用应用数据目录的 AES-GCM 密钥加密；模型 provider key 当前存在本地 SQLite settings 中，v1 明确登记为后续安全加固风险。
- 所有用户可见错误通过 `errs.LiorUIError` 或稳定英文错误消息返回；不得泄露堆栈、SQL 或凭据。
- 文件写入使用相对路径和原子性检查；AI 计划只能访问明确列出的工作区文件。

## 8. 数据与接口契约

- 本版数据库设计见 [`data.md`](data.md)，没有继承旧版本的 data 契约。
- 本版接口设计见 [`api.md`](api.md)，没有继承旧版本的 API 契约。
- `data.md` 的字段必须能映射到 `api.md` 的 DTO、Wails RPC 和事件 payload；字段变更必须同步更新 `requirements.md`、`tasks.md`、`traceability.md` 和契约测试。
