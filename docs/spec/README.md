# docs/spec — 版本索引

> 创建日期：2026-11-29
> 当前项目使用 `hns-sdd` 的版本化规格结构。

## 当前活跃版本

```yaml
current_version: v1
```

## Version 清单

| Version | 状态 | 路径 | 说明 |
|---------|:----:|------|------|
| v1 | active | `docs/spec/versions/v1/` | 首个版本；以当前 LiorUI 实现建立规格基线 |

## v1 契约基线

- `constitution.md`：项目工程与安全宪法。
- `requirements.md`：基于当前用户旅程和已实现能力整理的 EARS 需求与 AC。
- `design.md`：Wails、前端、服务层、进程和外部服务架构。
- `data.md`：本地 SQLite、项目文件、Git 和凭据存储模型。
- `api.md`：Wails RPC、事件通道和外部 LLM/MCP 协议边界。
- `core-features.md`：沙箱、版本回退、自动修复、MCP 插件、风格提取和局部编辑的实现入口、执行边界与测试映射。
- `analysis-report-2026-11-29.md`：需求、设计、数据和接口契约审查记录。
- `analysis-report-2026-11-29-core-features.md`：核心功能实现与 v1 契约的增量审查记录。
- `tasks.md`：后续实现、质量补强和验收任务。
- `traceability.md`：TASK 到 REQ/AC 的追溯矩阵。

## 版本切换规则

任务完成、测试通过或发布都不会自动结束 `v1`。用户明确要求结束版本后，必须先核对实现、测试证据以及 `data.md` / `api.md` 契约，再将版本归档并创建下一版本；存在未解决冲突时保持 `active`。
