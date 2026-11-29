# v1 可追溯性矩阵

> 版本：`v1` · 日期：2026-11-29
> 状态表示本轮 TASK 是否已经按真实命令和验收证据关闭；当前实现文件和测试文件是代码基线映射，不代表本轮验收已通过。

## 矩阵说明

| 状态 | 含义 |
|------|------|
| `待开始` | 已拆分但尚未执行本轮验收 |
| `进行中` | 已执行部分测试或存在未关闭证据 |
| `done` | 实现、测试和 AC 报告均已完成 |
| `BLOCKED` | 因外部环境或用户决策无法执行，并记录具体原因 |
| `WONTFIX` | 有明确决策不在当前 version 处理 |

## 追溯矩阵

| TASK ID | 任务名称 | REQ / AC | 状态 | 实现文件 | 测试文件 | AC 报告 | 完成日期 |
|---------|---------|---------|:----:|---------|---------|---------|---------|
| TASK-001 | 项目生命周期与模板契约验收 | v1.REQ-001 全部；v1.REQ-007-AC-001 | 待开始 | `internal/app/service.go`、`internal/db/repository.go`、`internal/template/` | `internal/app/service_test.go`、`internal/db/*_test.go`、`frontend/e2e/project-management.spec.ts` | — | — |
| TASK-002 | 澄清问卷与蓝图审批门禁验收 | v1.REQ-002 全部 | 待开始 | `internal/agent/clarification.go`、`internal/blueprint/service.go`、`app.go` | `internal/agent/clarification_test.go`、`internal/blueprint/service_test.go`、`frontend/e2e/workflow.spec.ts` | — | — |
| TASK-003 | AI 流式构建、检查点恢复与自修复验收 | v1.REQ-003 全部（含 AC-005） | 待开始 | `internal/agent/`、`internal/llm/`、`internal/db/build_checkpoint.go`、`internal/verification/tsc/` | `internal/agent/*_test.go`、`internal/verification/tsc/tsc_test.go`、`internal/llm/*_test.go`、`frontend/e2e/v12-blueprint-generation-pipeline.spec.ts` | — | — |
| TASK-004 | 预览、诊断、检查器与局部编辑验收 | v1.REQ-004 全部（含 AC-005/006） | 待开始 | `internal/app/runner/`、`internal/scaffold/`、`internal/verification/`、`internal/verification/worktree/`、`internal/inspector/`、`frontend/src/preview-inspector.ts`、`frontend/src/utils/sourceLocator.ts`、`frontend/src/utils/targetedPrompt.ts` | `internal/app/runner/*_test.go`、`internal/scaffold/*_test.go`、`internal/verification/worktree/worktree_test.go`、`internal/verification/*_test.go`、`internal/inspector/resolver_test.go`、`frontend/src/preview-inspector.test.ts`、`frontend/src/utils/sourceLocator.test.ts`、`frontend/e2e/code-editor-diagnostics.spec.ts` | — | — |
| TASK-005 | 版本时间线、回滚与 ZIP 导出验收 | v1.REQ-005 全部（含 AC-004） | 待开始 | `internal/version/`、`internal/export/`、`app.go`、`frontend/src/components/VersionTimelineModal.tsx` | `internal/version/*_test.go`、`internal/export/*_test.go`、`frontend/e2e/v2-workflow.spec.ts`、`frontend/e2e/v3-workflow.spec.ts` | — | — |
| TASK-006 | 设置、模型、窗口、主题与本地化验收 | v1.REQ-006 全部（含 AC-006） | 待开始 | `internal/settings/`、`internal/theme/`、`app.go`、`frontend/src/utils/styleExtractor.ts`、`frontend/src/components/StyleExtractor.tsx`、`frontend/src/i18n/`、`frontend/src/config/` | `internal/settings/*_test.go`、`internal/theme/style_test.go`、`frontend/src/utils/styleExtractor.test.ts`、`frontend/src/components/StyleExtractor.test.tsx`、`frontend/src/components/StyleCenterView.test.tsx`、`frontend/src/i18n/i18n.test.tsx`、`frontend/e2e/v35-project-localization.spec.ts` | — | — |
| TASK-007 | MCP 插件、凭据和工具权限验收 | v1.REQ-007-AC-001 至 AC-005 | 待开始 | `internal/plugins/`、`plugins.go`、`frontend/src/components/ComponentCenterView.tsx`、`frontend/src/components/PluginDetails.tsx` | `internal/plugins/*_test.go`、`internal/agent/plugin_automation_test.go`、`internal/agent/clarification_test.go`、`frontend/e2e/v29-plugin-icons.spec.ts` | — | — |
| TASK-008 | SQLite、错误、更新器和发布流程验收 | v1.REQ-008-AC-001 至 AC-004 | 待开始 | `internal/db/`、`internal/errs/`、`internal/updater/`、`.github/workflows/release.yml` | `internal/db/*_test.go`、`internal/errs/*_test.go`、`internal/updater/*_test.go`、`scripts/*test.mjs` | — | — |
| TASK-009 | LLM provider 凭据静态加密加固 | v1.REQ-008-AC-005 | 待开始 | — | — | — | — |
| TASK-010 | PR CI、pnpm 统一与视觉回归门禁 | v1.REQ-008-AC-004 | 待开始 | `.github/workflows/`、`.lintstagedrc.mjs`、`frontend/playwright.config.ts` | `frontend/e2e/` | — | — |

## REQ 覆盖检查

| 需求 | 覆盖 TASK | 当前状态 |
|------|-----------|----------|
| v1.REQ-001 | TASK-001 | 已建立映射，待真实验收 |
| v1.REQ-002 | TASK-002 | 已建立映射，待真实验收 |
| v1.REQ-003 | TASK-003 | 已建立映射，待真实验收 |
| v1.REQ-004 | TASK-004 | 已建立映射，待真实验收 |
| v1.REQ-005 | TASK-005 | 已建立映射，待真实验收 |
| v1.REQ-006 | TASK-006 | 已建立映射，待真实验收 |
| v1.REQ-007 | TASK-001、TASK-007 | 已建立映射，待真实验收 |
| v1.REQ-008 | TASK-008、TASK-009、TASK-010 | 含一个 P1 安全加固项，未完成前不得发布 |

## 变更记录

| 日期 | 变更内容 | 原因 |
|------|---------|------|
| 2026-11-29 | 初始化 v1 矩阵，共 10 项任务 | 完成 STEP 5 任务拆分 |
| 2026-11-29 | 为 TASK-003 至 TASK-007 补充核心功能 AC、实现文件和测试映射 | 新增核心功能实现手册并对齐当前代码入口 |
| 2026-11-29 | 验证 TASK-003 的 Expo 依赖和浏览器运行时修复 | `internal/agent/expo_dependencies.go`、`internal/agent/expo_runtime.go`、`internal/agent/expo_verification_test.go`，证据见 [Expo 自动修复回归验收](ac/TASK-003-AC.md) |
