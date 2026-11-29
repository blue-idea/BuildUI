# v1 核心功能增量规格审查报告

> 审查日期：2026-11-29
> 审查人：Codex
> 审查性质：对沙箱、版本回退、自动修复、MCP 插件、风格提取和局部编辑的实现入口进行代码对照，并同步 v1 契约

## 1. 审查范围

| 文件 / 模块 | 审查内容 |
|-------------|----------|
| `docs/spec/versions/v1/requirements.md` | 为六类核心能力补充可测试 AC，并检查 EARS 前置条件 |
| `docs/spec/versions/v1/design.md` | 补充核心模块边界和实现导航，不重复 data/API 字段 |
| `docs/spec/versions/v1/data.md` | 补充临时 Worktree、预览缓存和前端风格模板存储边界 |
| `docs/spec/versions/v1/api.md` | 对齐回退 payload、检查器 RPC 实际 DTO、postMessage 和插件调用门禁 |
| `docs/spec/versions/v1/core-features.md` | 新增核心功能调用链、上限、接入状态和测试入口 |
| `docs/spec/versions/v1/tasks.md`、`traceability.md` | 将新增 AC 绑定到现有 TASK-003 至 TASK-007 |
| `internal/verification/worktree/`、`internal/version/`、`internal/agent/`、`internal/plugins/`、`internal/theme/`、`internal/inspector/`、`frontend/src/` | 对照真实实现和测试文件 |

## 2. 结论摘要

- **发现问题数**：P0 0 条 · P1 1 条 · P2 2 条。
- **新增文档**：`core-features.md` 和本增量审查报告。
- **同步文档**：`README.md`、`requirements.md`、`design.md`、`data.md`、`api.md`、`tasks.md`、`traceability.md`。
- **需用户决策**：0 条；按用户已开启的 `v1` 和“依据当前项目实现补齐文档”解释范围。
- **结论**：规格可继续进入 TASK 执行，但不能把所有功能都标记为已验收；Worktree 主链路接入和 LLM provider 凭据静态加密仍是发布前风险。

## 3. 问题列表

| # | 优先级 | 关联需求 | 问题描述 | 处理方式 | 状态 |
|---|:------:|---------|----------|----------|:----:|
| 1 | P1 | `v1.REQ-004-AC-005` | `internal/verification/worktree` 已有隔离构建、真实 Git 集成测试和清理逻辑，但当前没有被 `ChatService.verifyProjectBuild` 主调用链引用 | 在 `core-features.md` 明确“模块已实现、主链未接入”，并把接入验证加入 `TASK-004`；接入前不得宣称所有生产构建均隔离 | 待处理 |
| 2 | P2 | `v1.REQ-004-AC-004`、`v1.REQ-004-AC-006` | `ResolveComponent` RPC 本身只返回组件路径、组件名和建议 Prompt，行范围、代码片段和盒模型由前端检查器组合 | 修正 `api.md`，明确多层数据来源，避免把后端 DTO 写成不存在的字段 | 已处理 |
| 3 | P2 | `v1.REQ-006-AC-006` | 风格提取完整模板保存于前端 `localStorage`，不是 SQLite；项目主题 ID 才写入 `apps.theme_id` | 在 `data.md`、`core-features.md` 和需求 AC 中明确两个持久化边界 | 已处理 |

## 4. 实现对照结论

| 能力 | 代码证据 | 文档结论 |
|------|----------|----------|
| 沙箱 | `WorktreeManager.ExecuteIsolatedBuild`、`CopyOverlay`、worktree 成功/失败/真实 Git 测试 | 有可用隔离模块，但当前是独立能力；桌面预览和浏览器 fallback 不是同一件事 |
| 版本回退 | `VersionService.RollbackVersion`、Git restore + 新 commit、`version:rollback` | 已明确 tracked 脏状态阻断、未跟踪文件边界和新 HEAD payload |
| 自动修复 | `ProblemsService.RunSelfHealingLoop`、`verifyProjectBuild`、`repairBuildProblems` | 已明确两轮上限、三文件批次、蓝图/检查点门禁和两条触发路径 |
| 插件 | MCP HTTP/stdio、AES-GCM、OAuth、工具权限二次查询和结果限制 | 已明确 public DTO 脱敏和实际调用门禁 |
| 风格提取 | Vision RPC、JSON 清理/默认值、本地 benchmark、localStorage | 已明确后端和浏览器 fallback 以及 SQLite 边界 |
| 局部编辑 | iframe postMessage、box model、source locator、targeted prompt、StreamChat 写盘门禁 | 已明确 UI 组合字段不是单一 RPC 返回值，路径和蓝图门禁仍有效 |

## 5. 跨文档一致性检查

| 检查项 | 结果 |
|--------|------|
| 新增 AC 编号唯一 | 通过：REQ-003-AC-005、REQ-004-AC-005/006、REQ-005-AC-004、REQ-006-AC-006、REQ-007-AC-005 |
| AC 到 TASK 映射 | 通过：分别绑定 TASK-003、TASK-004、TASK-005、TASK-006、TASK-007 |
| API DTO 与真实代码 | 通过：修正 `ResolveComponent` 和 `version:rollback` payload；`ExtractStyleDTO` 与后端结构一致 |
| 数据与实现存储边界 | 通过：versions/MCP 仍在 SQLite；Worktree/preview 为临时目录；风格模板在 localStorage |
| 安全边界 | 部分通过：MCP credential 已 AES-GCM；LLM provider key 静态加密仍由 `TASK-009` 负责 |
| 测试可执行性 | 已建立命令映射；桌面 Playwright、真实 LLM/MCP、跨平台构建仍需执行时按实际结果记录 |

## 6. 文档变更清单

| 文件 | 变更内容 |
|------|----------|
| `docs/spec/README.md` | 增加核心功能手册和本增量审查报告索引 |
| `docs/spec/versions/v1/core-features.md` | 新增六类核心能力的实现调用链、限制、状态和测试入口 |
| `docs/spec/versions/v1/requirements.md` | 新增 7 条核心能力 AC |
| `docs/spec/versions/v1/design.md` | 增加核心模块导航和 Worktree 接入状态 |
| `docs/spec/versions/v1/data.md` | 增加临时目录、localStorage 和非 SQLite 状态边界 |
| `docs/spec/versions/v1/api.md` | 修正组件解析 DTO、回退事件并补充 postMessage/插件调用契约 |
| `docs/spec/versions/v1/tasks.md` | 扩充 TASK-003 至 TASK-007 的执行项和 AC 范围 |
| `docs/spec/versions/v1/traceability.md` | 补充实现文件、测试文件和新增 AC 的映射 |

## 7. 结论与下一步门槛

本次增量审查没有发现阻止继续执行的 P0 冲突。下一步应优先执行 `TASK-003` 至 `TASK-007` 的真实单元测试，再执行桌面 Playwright 旅程；如果产品要求“所有构建默认进入沙箱”，应先完成 Worktree 接入设计和 TDD 测试，再修改主验证链。`TASK-009` 的 LLM provider 凭据静态加密仍然是 v1 发布门槛。
