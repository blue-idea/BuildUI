# 项目宪法（Constitution）

> 版本：`v1` · 建立日期：2026-11-29
> 状态：基于当前实现建立的项目工程基线

## 项目说明

LiorUI 是一个 Wails 桌面端 AI 应用构建器。用户在本地创建项目，通过对话、需求澄清和应用蓝图驱动代码生成，在隔离的本地工作区运行预览、查看源码、进行局部修改、回滚版本并导出工程。

## 工程原则

1. 规格先行：代码变更必须能追溯到 `REQ`、`AC` 和 `TASK`。
2. TDD 优先：任何生产代码变更都执行红—绿—重构，未观察到失败测试不得宣称测试有效。
3. 最小权限：MCP 工具默认不授权；文件访问限制在项目工作区；删除工程前执行安全路径校验。
4. 本地优先：用户项目、对话、蓝图、版本和配置默认保存在本地；外部 LLM/MCP 仅在用户配置并触发相关能力时访问。
5. 契约稳定：Wails RPC、事件 payload、SQLite 字段和前端类型必须同步更新，不得只修改单侧。
6. 可恢复：构建过程保存检查点，版本操作使用 Git 快照，预览失败时保留可诊断信息。

## 技术栈

- 主语言：Go `1.26.0`、TypeScript `5.5.3`。
- 桌面框架：Wails `v2.13.0`。
- 前端：React `19.0.0`、Vite `6.4.6`、Tailwind CSS `3.4.11`。
- 存储：纯 Go SQLite `modernc.org/sqlite v1.62.0`。
- 包管理：pnpm `10.33.0`（以 Release workflow 为准），Go 使用 `go.mod` / `go.sum`。

## TypeScript 与代码质量

- `strict`、未使用检查和无 fallthrough 检查保持开启。
- 新代码避免 `any` 和不必要的类型断言；Wails runtime 与动态事件边界必须先确认真实 payload。
- 所有常量和限制集中在 `config/` 模块；重复逻辑抽取到职责明确的 service、hook 或工具函数。
- 不手工维护生成的 Wails bindings。

## 安全与隐私

- 当前应用为本地单用户桌面程序，没有独立 HTTP 用户认证、RLS 或服务端 rate limiting；安全边界由操作系统用户、项目路径校验和 Wails RPC 入口组成。
- LLM provider 配置当前写入本地 SQLite `settings` 表；这属于 v1 本地范围的已知风险，禁止将其输出到日志、错误或测试产物，后续企业化范围必须增加安全存储方案。
- MCP 凭据使用应用数据目录中的密钥文件配合 AES-GCM 加密后保存，公开 DTO 只返回 header/env 名称，不返回值。
- API key、OAuth token、真实测试账号和用户项目数据不得提交到 Git。
- 外部输入、URL、MCP 命令、项目相对路径和依赖列表必须在服务层校验。

## 质量基线

- Go：`go test ./... -cover` 与 `go vet ./...`。
- 前端：`pnpm test`、`pnpm typecheck`、`pnpm lint`、`pnpm build`。
- 脚本：`pnpm test:readme`、`pnpm test:scripts`。
- 桌面流程：使用 Playwright E2E；涉及 UI 改动时必须保留截图，并生成 baseline 与 diff。
- Git Hooks：`.husky/pre-commit` 使用 lint-staged 执行提交前检查。

## 文档结构

项目规则、技术栈和风格位于 `docs/spec/steering/`；版本需求、设计、数据、接口、任务、追溯和验收证据位于 `docs/spec/versions/v1/`。`docs/spec/info.md` 为本地测试信息文件，必须保持 gitignored。
