# AGENTS.md — 项目级 Agent 入口

> 创建日期：2026-11-29
> 当前 SDD 版本：`v1`

## 入口职责

本项目使用 `hns-sdd` 管理需求、设计、任务和验收。Agent 进入项目后，必须先读取本文档，再按顺序读取：

1. `docs/spec/README.md`，确认 `current_version`。
2. `docs/spec/steering/project-rules.md`，确认协作、Git 和测试门槛。
3. `docs/spec/steering/tech-stack.md`，确认锁定技术栈。
4. `docs/spec/steering/style-guide.md`，确认命名、错误和日志规则。
5. `docs/spec/versions/v1/constitution.md`，确认项目宪法。
6. `docs/spec/versions/v1/requirements.md`，确认当前版本需求。

执行具体任务时，再读取 `design.md`、`data.md`、`api.md`、`core-features.md`、`tasks.md` 和对应测试策略。

## 当前版本状态

- 当前活跃版本：`v1`
- 规格状态：基于现有实现建立的开发基线，待后续业务变更以需求评审方式更新。
- 版本目录：`docs/spec/versions/v1/`
- 数据契约：`docs/spec/versions/v1/data.md`
- 接口契约：`docs/spec/versions/v1/api.md`
- 核心功能索引：`docs/spec/versions/v1/core-features.md`

## 执行约束

- 所有沟通、文档、代码注释和测试描述使用中文；用户界面文案、用户可见错误和日志消息使用英文或既有本地化文案。
- 任何生产代码变更都必须遵循 TDD：先写失败测试，再写最小实现，最后重构并保持测试通过。
- 不得凭空输出测试结论；未执行的测试标记为 `BLOCKED`，并说明阻塞原因。
- 任务执行前创建 `feat/TASK-XXX-简短描述` 分支，验收后再合并到主分支。
- 测试、搜索和构建命令必须忽略 `node_modules/`、`vendor/`、`build/` 与测试产物目录。
- 不得在文档、日志、测试代码或提交内容中写入 API key、OAuth token 或其他真实凭据。

## 版本生命周期

完成任务、测试或发布不会自动结束版本。只有用户明确要求结束 `v1`，并且实现、数据契约、接口契约、验收证据全部对齐后，才允许归档版本并创建下一版本。
