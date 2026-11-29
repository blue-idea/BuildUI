# 项目协作与测试门槛

> 项目级规则，不随 version 变化。

## 沟通与语言

1. 沟通、规格文档、代码注释和测试描述使用中文。
2. 用户界面默认文案、用户可见错误和日志消息使用英文；已有语言目录中的译文按本地化约定维护。
3. 发现需求、数据、环境或权限边界不明确时，必须先提出问题，不得自行补造业务规则。

## Git 与任务分支

- 主分支为 `main`。
- 每个 TASK 使用独立分支：`feat/TASK-XXX-简短描述`。
- 一个提交只完成一个原子任务，提交信息建议使用 `TASK-XXX: 简要说明`。
- 不得使用强制推送或破坏性回滚覆盖用户已有修改。

## TDD 门槛

生产代码必须遵循红—绿—重构循环：

1. 编写一个最小的失败测试并真实观察失败原因。
2. 编写使该测试通过的最小实现。
3. 在全量相关测试通过后重构，保持行为不变。

没有先失败的测试，不得宣称新功能或修复已完成；配置文件和纯文档变更可不写生产测试，但仍需做格式和引用校验。

## 提交前检查

```text
go test ./... -cover
go vet ./...
pnpm test
pnpm typecheck
pnpm lint
pnpm build
pnpm test:readme
pnpm test:scripts
```

涉及桌面流程时追加：

```text
pnpm --dir frontend test:e2e
```

涉及 UI 变更时，必须使用 Playwright 保留截图，并且视觉回归需要同时保留 baseline 与 diff；截图、报告和 coverage 只写入被忽略的测试产物目录。

当前 `.husky/pre-commit` 通过 `lint-staged` 执行 Go 格式化、`go vet`、前端 lint 和 build；该 hook 内部仍使用 `npm --prefix frontend`，与项目统一使用 pnpm 的目标存在差异，已在 v1 任务中登记。

## 依赖与敏感信息

- 包管理器统一使用 pnpm，提交 `frontend/pnpm-lock.yaml`。
- 搜索、测试和构建命令忽略 `node_modules/`、`vendor/`、`build/`、`dist/` 和测试产物。
- 不提交 `.env`、凭据、密钥、用户数据库或真实测试账号。
- `docs/spec/info.md` 只保存本地测试环境约定，已加入 `.gitignore`，不得写入真实凭据。
