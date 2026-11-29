# v1 规格审查报告

> 审查日期：2026-11-29
> 审查人：Codex
> 审查性质：基于当前实现建立首版规格后的静态一致性审查

## 1. 审查范围

| 文件 | 审查结果 |
|------|---------|
| `requirements.md` | 已检查 REQ/AC 编号、EARS 触发条件、异常路径和测试类型 |
| `design.md` | 已检查 Wails、Go service、React、SQLite、预览和外部服务边界 |
| `data.md` | 已对照 `internal/db/schema.go`、实体、repository 和迁移逻辑 |
| `api.md` | 已对照 `app.go`、`plugins.go`、生成 bindings 和 runtime events |
| `test_strategy.md` | 已对照 Go、Vitest、Playwright 配置和 Release workflow |

## 2. 结论摘要

- **发现问题数**：P0 0 条 · P1 1 条 · P2 4 条
- **已更新文件**：`requirements.md`、`design.md`、`data.md`、`api.md`、`test_strategy.md`、`tasks.md`、`traceability.md`、steering 文档
- **需用户决策**：0 条；`v1` 已由用户明确开启，产品范围按当前本地桌面实现解释
- **结论**：⚠️ 规格内部一致，可进入 STEP 5；P1 安全项和 P2 工程化项已转为任务，v1 发布前不得忽略

## 3. 问题列表

| # | 优先级 | 关联需求 | 维度 | 问题描述 | 处理方式 | 状态 |
|---|:------:|---------|------|---------|---------|:----:|
| 1 | P1 | `v1.REQ-008-AC-005` | 安全性 / 数据一致性 | LLM provider API key 当前写入 SQLite `settings`，不是静态加密存储 | 将加固目标写入需求、数据风险和 `TASK-009`；在完成前不得宣称安全验收通过 | 待处理 |
| 2 | P2 | `v1.REQ-008-AC-004` | 质量基线 | `.github/workflows/` 当前只有 release workflow，没有独立 PR 测试门禁 | 记录在 steering 和 `TASK-010`，不将 release workflow 误写成完整 CI | 待处理 |
| 3 | P2 | `v1.REQ-008-AC-004` | 视觉回归 | 现有 E2E 有显式截图，但未统一使用 `toHaveScreenshot` 生成 baseline/diff | 记录在测试策略和 `TASK-010`，补齐关键页面 snapshot | 待处理 |
| 4 | P2 | 工程规则 | `.husky/pre-commit` 的 lint-staged recipe 使用 `npm --prefix frontend`，项目 Release workflow 使用 pnpm | 保留当前行为并登记统一包管理命令的任务，避免文档声称已完成统一 | 待处理 |
| 5 | P2 | `v1.REQ-003` / `v1.REQ-004` | 外部依赖 | 真实 LLM、MCP、系统浏览器和平台预览进程可能不可用，部分验收不能只依赖远程服务 | 使用 httptest、fixture 和隔离项目；无法执行的验收必须标记 `BLOCKED` | 已纳入策略 |

## 4. 术语与角色检查

- “项目”“会话”“蓝图”“检查点”“预览”和“插件”已在 `requirements.md` 定义。
- v1 角色限定为本地开发者和本地应用进程，没有隐含的远程管理员或普通用户角色。
- `api.md` 明确说明内部边界是 Wails RPC，不使用虚构的 HTTP status 作为 RPC 结果。

## 5. 跨文档一致性检查

| 检查项 | 结果 |
|--------|------|
| REQ/AC 与设计模块映射 | 通过；项目、agent、preview、version、settings、plugins 和 updater 均有对应模块 |
| 数据字段与 DTO | 通过；`apps`、`chats`、`messages`、`blueprints`、`versions`、`settings`、检查点和 MCP 表均有 API 映射 |
| 外键与生命周期 | 通过；文档记录级联、置空、检查点清理和安全物理删除边界 |
| Wails RPC 与事件 | 通过；方法来源于 `app.go`/`plugins.go`，事件来源于后端 Emit 和前端订阅 |
| LLM 外部协议 | 通过；记录 `/models`、Ollama `/api/tags`、SSE `/chat/completions` 和错误映射 |
| 多版本继承 | 通过；v1 无历史版本，data/API 均为本版首个契约 |
| 非功能需求 | 部分通过；安全静态加密、PR CI 和统一视觉 snapshot 以任务形式登记 |

## 6. 澄清问题记录

本次没有新增必须阻塞文档的产品澄清问题。用户已明确开启 `v1`；其余范围采用“按当前项目实现建立基线”的解释。若后续需要云端账号、多用户权限、生产部署或不同数据保留策略，应回退 STEP 2，重新确认需求后再修改设计与任务。

## 7. 文档变更清单

| 文件 | 变更内容 | 类型 |
|------|----------|------|
| `docs/AGENTS.md` | 新增项目级 SDD 入口和执行约束 | 新增 |
| `docs/spec/README.md` | 新增 v1 索引和生命周期规则 | 新增 |
| `docs/spec/steering/*.md` | 新增协作、技术栈和风格基线 | 新增 |
| `docs/spec/versions/v1/constitution.md` | 新增项目宪法 | 新增 |
| `docs/spec/versions/v1/requirements.md` | 新增 8 组需求和 AC | 新增 |
| `docs/spec/versions/v1/design.md` | 新增架构、数据流、模块和安全设计 | 新增 |
| `docs/spec/versions/v1/data.md` | 新增 SQLite、文件、Git 和敏感数据契约 | 新增 |
| `docs/spec/versions/v1/api.md` | 新增 Wails RPC、事件、LLM 和 MCP 契约 | 新增 |
| `docs/spec/test_strategy.md` | 新增项目级测试策略和质量门槛 | 新增 |
| `docs/spec/info.md` | 新增本地测试环境约定，保持 gitignored | 新增 |
| `docs/spec/versions/v1/tasks.md` | 新增后续实现、质量补强和验收任务 | 新增 |
| `docs/spec/versions/v1/traceability.md` | 新增 TASK 到 REQ/AC 追溯矩阵 | 新增 |
| `.gitignore` | 允许提交 SDD 文档，仅忽略 `docs/spec/info.md` | 修改 |

## 8. 结论与后续门槛

规格之间没有发现阻止任务拆分的 P0 冲突，可以进入 STEP 5。当前文档不代表所有 AC 已通过；下一步应按 `tasks.md` 逐项建立测试证据。`TASK-009` 的 LLM 凭据静态加密、`TASK-010` 的 PR CI 和视觉 baseline/diff 属于 v1 发布前门槛。

## 9. 本轮真实验证记录

以下结果来自 2026-11-29 在当前工作区的真实执行，属于基线信息，不是 v1 TASK 的验收结论：

| 命令 | 结果 | 记录 |
|------|------|------|
| `go test ./... -cover` | FAIL | 根包 `TestApp_GetAppTemplatesAndCreate` 期望至少 4 个模板，实际返回 3 个；这是现有代码基线问题，转入 TASK-001 |
| `go test ./internal/... -cover` | PASS | 所有 internal 包通过；各包覆盖率按命令输出，`internal/config` 当前无测试文件 |
| `go vet ./...` | PASS | 无输出错误 |
| `pnpm test` | PASS | 45 个测试文件、378 个测试通过 |
| `pnpm typecheck` | PASS | TypeScript 无 error |
| `pnpm lint` | PASS（warning） | `frontend/src/components/WorkspacePanel.tsx:156` 有既有 Hook dependency warning，无 lint error |
| `pnpm build` | PASS（warning） | Vite 构建成功；JS bundle 超过 500 kB 预算提示 |
| `pnpm test:readme` | PASS | 2 个测试通过 |
| `pnpm test:scripts` | PASS | 8 个测试通过 |
| Playwright E2E | 未执行 | 本轮只补齐规格文档，未把未执行的 E2E 记为通过 |
