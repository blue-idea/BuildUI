# 锁定技术栈

> 项目级技术基线，不随 version 变化；重大技术栈变化必须经过版本决策。

## 主语言与运行时

- 后端：Go `1.26.0`，模块名 `buildui`。
- 桌面框架：Wails `v2.13.0`。
- 前端运行时：Node.js 24（Release workflow），React `19.0.0`，React DOM `19.0.0`。
- 构建工具：Vite `6.4.6`，TypeScript `5.5.3`，Tailwind CSS `3.4.11`。

## 包管理与依赖

- 前端包管理器：pnpm；Release workflow 锁定 pnpm `10.33.0`。
- 锁文件：`frontend/pnpm-lock.yaml` 必须提交。
- Go 依赖通过 `go.mod` / `go.sum` 管理。
- 禁止无理由引入 beta、rc 或 alpha 版本；升级依赖需说明兼容性影响。

## TypeScript 约束

- `frontend/tsconfig.json` 已开启 `strict`、`noUnusedLocals`、`noUnusedParameters` 和 `noFallthroughCasesInSwitch`。
- 新增业务代码应优先使用明确类型，避免新增 `any`；Wails runtime 事件边界中的现有 `any` 只能在理解完整 payload 后逐步收敛。
- 不手工修改 `frontend/wailsjs/go/` 生成绑定；需要通过 Wails 生成流程更新。

## 后端存储与集成

- 数据库：`modernc.org/sqlite v1.62.0`，纯 Go SQLite，无 ORM、无独立迁移工具；`internal/db/schema.go` 负责幂等 DDL 初始化。
- MCP：`github.com/modelcontextprotocol/go-sdk v1.8.0`。
- 外部模型：OpenAI-compatible Chat Completions SSE；支持 OpenAI、DeepSeek、Ollama 和自定义端点。
- 项目运行：根据工程类型管理 Vite、Next.js 或 Expo 预览进程。

## 测试工具

| 测试类型 | 框架 / 工具 |
|---------|-------------|
| Go 单元与集成 | Go `testing`、`go test` |
| React 单元与组件 | Vitest `5.1.1`、React Testing Library `16.3.3`、jsdom |
| 桌面前端 E2E | Playwright `1.65.1` |
| 覆盖率 | `@vitest/coverage-v8`、Go `-cover` |
| 静态检查 | `go vet`、ESLint `10.15.0`、TypeScript compiler |

## 构建与发布

- 前端构建：`pnpm --dir frontend build`。
- Wails 开发与打包：`wails dev` 或 `go run github.com/wailsapp/wails/v2/cmd/wails@v2.13.0 ...`。
- 发布平台：macOS universal、Linux amd64、Windows amd64。
- 发布流程：`.github/workflows/release.yml`，由版本 tag 或手动 workflow 触发；当前没有独立的 Pull Request 测试 workflow。
