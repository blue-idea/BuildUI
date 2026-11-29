# v1 实施计划（Tasks）

> 版本：`v1` · 日期：2026-11-29
> 任务按 1–4 小时粒度拆分；当前代码已提供部分实现，任务状态表示本轮规格验收是否完成，不把已有代码误记为已验收。

## 任务清单

### TASK-001 · 项目生命周期与模板契约验收

> 依赖：无

- [ ] 补齐项目创建、模板实例化、非空目录、切换、活跃项目删除和安全目录删除的 Go 测试。
- [ ] 对齐项目管理和模板中心的 Playwright 旅程，记录成功和拒绝路径截图。
- [ ] 检查内置模板、社区授权和初始 Git/SQLite 记录的一致性。

**验证方式：**

```text
go test ./internal/app ./internal/db ./internal/template -cover
pnpm --dir frontend exec playwright test e2e/project-management.spec.ts e2e/home-custom-template.spec.ts
```

**验收证据：** Go 测试实际输出、项目创建/切换/删除截图、模板授权拒绝截图和临时目录清理记录。

_需求: `requirements.md` 中 `v1.REQ-001`、`v1.REQ-007`
验收标准：`v1.REQ-001-AC-001` 至 `v1.REQ-001-AC-004`、`v1.REQ-007-AC-001`
_测试类型: Unit / E2E_

### TASK-002 · 澄清问卷与蓝图审批门禁验收

> 依赖：TASK-001

- [ ] 验证五到七题问卷、持久化、答案提交和问卷清理。
- [ ] 验证蓝图更新、未审批写入拒绝、审批事件和蓝图继承。
- [ ] 执行核心 workflow 与本地化澄清旅程并保留截图。

**验证方式：**

```text
go test ./internal/agent ./internal/blueprint ./internal/db -cover
pnpm --dir frontend exec playwright test e2e/workflow.spec.ts e2e/v2-workflow.spec.ts e2e/v31-clarification-and-polish.spec.ts
```

**验收证据：** 问卷和蓝图状态的 Go 断言、Pending Approval/Blueprint Approved 截图、未审批写入错误输出。

_需求: `requirements.md` 中 `v1.REQ-002`
验收标准：`v1.REQ-002-AC-001` 至 `v1.REQ-002-AC-004`
_测试类型: Unit / E2E_

### TASK-003 · AI 流式构建、检查点恢复与自修复验收

> 依赖：TASK-002

- [ ] 使用本地 SSE fixture 验证正文、工具调用、错误、取消和结束事件。
- [ ] 验证计划步数、文件数量、路径校验、检查点保存和 Resume 行为。
- [ ] 验证 TypeScript/框架诊断、自修复次数上限、按文件批处理、蓝图/检查点前置条件和 Git 提交记录。
- [x] 验证 Expo SDK 依赖在编译前自动对齐，以及首屏运行时异常触发修复并复验。证据见 [Expo 自动修复回归验收](ac/TASK-003-AC.md)。
- [ ] 对照 `core-features.md`，确认计划构建和预览准备共用自愈循环，但错误提示和事件 payload 保持各自契约。

**验证方式：**

```text
go test ./internal/agent ./internal/llm ./internal/db -cover
pnpm --dir frontend exec playwright test e2e/v12-blueprint-generation-pipeline.spec.ts e2e/home-and-builder-generation.spec.ts
```

**验收证据：** SSE fixture 输出、检查点 JSON 断言、chat 事件序列、恢复前后文件列表和版本记录。

_需求: `requirements.md` 中 `v1.REQ-003`
验收标准：`v1.REQ-003-AC-001` 至 `v1.REQ-003-AC-005`
_测试类型: Unit / E2E_

### TASK-004 · 预览、诊断、检查器与局部编辑验收

> 依赖：TASK-003

- [ ] 验证 Vite、Next.js 和 Expo 预览 runner 的启动、停止、重复启动和失败保留旧服务行为。
- [ ] 验证 TypeScript diagnostics、依赖安装事件、源码路径边界和组件解析。
- [ ] 验证 Worktree 隔离构建的创建、overlay 排除项、成功/失败清理和主工作区零污染；确认当前主验证链是否已经接入该 manager。
- [ ] 验证检查器生成的局部编辑上下文在聊天请求中保持目标文件、行范围和原始代码片段，并继续经过蓝图写盘门禁。

**验证方式：**

```text
go test ./internal/app/... ./internal/inspector ./internal/verification/... -cover
pnpm --dir frontend exec playwright test e2e/code-editor-diagnostics.spec.ts e2e/native-phone-preview.spec.ts e2e/v13-local-edit.spec.ts
```

**验收证据：** 预览 URL/进程生命周期输出、诊断面板截图、源码越界拒绝测试、检查器定位截图。

_需求: `requirements.md` 中 `v1.REQ-004`
验收标准：`v1.REQ-004-AC-001` 至 `v1.REQ-004-AC-006`
_测试类型: Unit / E2E_

### TASK-005 · 版本时间线、回滚与 ZIP 导出验收

> 依赖：TASK-003

- [ ] 验证版本记录倒序、diff 文件/hunks、回滚事件和工作区恢复。
- [ ] 验证 tracked 未提交修改会阻断回退，未跟踪文件不会被隐式删除，成功回退会创建新的 rollback commit 和 versions 记录。
- [ ] 验证 ZIP 仅包含项目工作区，并验证跨平台文件管理器定位失败时的错误边界。
- [ ] 执行版本时间机器和导出旅程，保留前后状态截图。

**验证方式：**

```text
go test ./internal/version ./internal/export ./internal/db -cover
pnpm --dir frontend exec playwright test e2e/v2-workflow.spec.ts e2e/v3-workflow.spec.ts
```

**验收证据：** diff 和 rollback 测试输出、导出 ZIP 文件清单、版本时间机器截图和 Reveal 结果。

_需求: `requirements.md` 中 `v1.REQ-005`
验收标准：`v1.REQ-005-AC-001` 至 `v1.REQ-005-AC-004`
_测试类型: Unit / E2E_

### TASK-006 · 设置、模型、窗口、主题与本地化验收

> 依赖：TASK-001

- [ ] 验证 settings 批量事务、窗口尺寸边界、provider 模型探测和离线回退。
- [ ] 验证十种界面语言、阿拉伯文 RTL、项目语言选择和主题切换。
- [ ] 验证风格提取失败时的英文错误和主题状态恢复。
- [ ] 验证后端 Vision JSON 清理、图片输入、web/app/desktop 三种类型、默认字段补齐和前端 localStorage 模板持久化。

**验证方式：**

```text
go test ./internal/settings ./internal/theme ./internal/llm -cover
pnpm --dir frontend test
pnpm --dir frontend exec playwright test e2e/v4-workflow.spec.ts e2e/v35-project-localization.spec.ts e2e/v36-language-settings.spec.ts e2e/v37-ui-localization.spec.ts
```

**验收证据：** provider httptest 输出、窗口尺寸边界断言、语言/RTL/主题截图、设置保存后的重载结果。

_需求: `requirements.md` 中 `v1.REQ-006`
验收标准：`v1.REQ-006-AC-001` 至 `v1.REQ-006-AC-006`
_测试类型: Unit / E2E_

### TASK-007 · MCP 插件、凭据和工具权限验收

> 依赖：TASK-001

- [ ] 验证 HTTP/stdio transport、URL/命令校验、凭据键值校验和 public DTO 脱敏。
- [ ] 验证 AES-GCM 读写、工具权限、项目自动化和 OAuth 连接状态。
- [ ] 验证 capability 和实际调用前的二次权限校验、项目范围、超时、JSON 参数、32 KiB 结果限制及配置变更后的旧授权清理。
- [ ] 执行组件中心插件旅程，记录无授权工具不可调用的证据。

**验证方式：**

```text
go test ./internal/plugins ./internal/db -cover
pnpm --dir frontend exec playwright test e2e/v29-plugin-icons.spec.ts e2e/template-center.spec.ts
```

**验收证据：** 凭据不泄露断言、工具 allowed 状态、OAuth 手工记录和组件中心截图。

_需求: `requirements.md` 中 `v1.REQ-007`
验收标准：`v1.REQ-007-AC-001` 至 `v1.REQ-007-AC-005`
_测试类型: Unit / E2E / Security_

### TASK-008 · SQLite、错误、更新器和发布流程验收

> 依赖：TASK-001

- [ ] 验证幂等迁移、外键级联、检查点事务、结构化错误和窗口关闭清理。
- [ ] 验证 updater 版本比较、平台资产选择和事件序列。
- [ ] 对 Release workflow 做配置审查并执行脚本测试，不伪造未运行的平台构建结果。

**验证方式：**

```text
go test ./internal/db ./internal/errs ./internal/updater ./internal/app/runner -cover
pnpm test:readme
pnpm test:scripts
```

**验收证据：** Go 覆盖率输出、更新器 fixture 结果、workflow 配置审查记录；未执行的平台构建标记 `BLOCKED`。

_需求: `requirements.md` 中 `v1.REQ-008`
验收标准：`v1.REQ-008-AC-001` 至 `v1.REQ-008-AC-004`
_测试类型: Unit / Manual_

### TASK-009 · LLM provider 凭据静态加密加固

> 依赖：TASK-008

- [ ] 设计与 MCP 凭据不冲突的 provider credential 存储和密钥轮换策略。
- [ ] 编写先失败的迁移、读写和磁盘明文扫描测试，再实现兼容迁移。
- [ ] 验证旧配置可升级、GetSettings/事件/日志不含原始 key，迁移失败可诊断且不丢值。

**验证方式：**

```text
go test ./internal/settings ./internal/db ./internal/plugins -cover
rg -n --glob '!node_modules/**' --glob '!vendor/**' 'api_key|Authorization' test-results internal frontend/src
```

**验收证据：** Red/Green 测试输出、迁移前后数据库结构、磁盘明文扫描结果和脱敏 RPC 输出。

_需求: `requirements.md` 中 `v1.REQ-008`
验收标准：`v1.REQ-008-AC-005`
_测试类型: Security_

### TASK-010 · PR CI、pnpm 统一与视觉回归门禁

> 依赖：TASK-001 至 TASK-008

- [ ] 新增 Pull Request 检查 workflow，执行 Go test/vet、前端 typecheck/lint/test/build 和脚本测试。
- [ ] 将 lint-staged recipe 与项目 pnpm 约定对齐，并在本机 pre-commit 真实执行。
- [ ] 为关键页面和主题/语言状态引入 `toHaveScreenshot` baseline，执行正常 diff 和故意变化的失败验证。

**验证方式：**

```text
go test ./... -cover
go vet ./...
pnpm test
pnpm typecheck
pnpm lint
pnpm build
pnpm test:readme
pnpm test:scripts
pnpm --dir frontend exec playwright test --update-snapshots
pnpm --dir frontend exec playwright test
```

**验收证据：** GitHub Actions 检查结果、pre-commit 输出、baseline 文件、diff 文件和非预期 diff 的失败日志。

_需求: `requirements.md` 中 `v1.REQ-008`
验收标准：`v1.REQ-008-AC-004`；质量门槛见 `docs/spec/test_strategy.md`
_测试类型: E2E / Manual_

## 进度汇总

| TASK ID | 名称 | 测试类型 | 状态 | 关联需求 |
|---------|------|:-------:|:----:|---------|
| TASK-001 | 项目生命周期与模板契约验收 | Unit / E2E | ⬜ 待开始 | v1.REQ-001、v1.REQ-007 |
| TASK-002 | 澄清问卷与蓝图审批门禁验收 | Unit / E2E | ⬜ 待开始 | v1.REQ-002 |
| TASK-003 | AI 流式构建、检查点恢复与自修复验收 | Unit / E2E | ⬜ 待开始 | v1.REQ-003 |
| TASK-004 | 预览、诊断、检查器与局部编辑验收 | Unit / E2E | ⬜ 待开始 | v1.REQ-004 |
| TASK-005 | 版本时间线、回滚与 ZIP 导出验收 | Unit / E2E | ⬜ 待开始 | v1.REQ-005 |
| TASK-006 | 设置、模型、窗口、主题与本地化验收 | Unit / E2E | ⬜ 待开始 | v1.REQ-006 |
| TASK-007 | MCP 插件、凭据和工具权限验收 | Unit / E2E / Security | ⬜ 待开始 | v1.REQ-007 |
| TASK-008 | SQLite、错误、更新器和发布流程验收 | Unit / Manual | ⬜ 待开始 | v1.REQ-008 |
| TASK-009 | LLM provider 凭据静态加密加固 | Security | ⬜ 待开始 | v1.REQ-008-AC-005 |
| TASK-010 | PR CI、pnpm 统一与视觉回归门禁 | E2E / Manual | ⬜ 待开始 | v1.REQ-008-AC-004 |
