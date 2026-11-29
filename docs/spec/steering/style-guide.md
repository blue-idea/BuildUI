# 命名、错误格式与日志规范

> 项目级规则，不随 version 变化。

## 命名

| 范围 | 规范 |
|------|------|
| React 组件文件 | PascalCase，例如 `WorkspacePanel.tsx` |
| 工具、配置和 service 文件 | camelCase 或 Go 小写包名 |
| React 变量与函数 | camelCase；事件处理函数以 `handle` 开头 |
| Go 导出类型与方法 | PascalCase；包内实现遵循 Go 命名习惯 |
| 常量 | Go 使用 PascalCase，前端常量按既有模块风格维护 |
| 测试文件 | 被测文件名加 `.test` 或 `.spec` |
| Wails 事件 | 使用稳定的小写命名空间，例如 `chat:progress`、`preview:diagnostics` |
| 数据库表与字段 | snake_case；表名使用复数 |

## 错误

- Go 业务层优先返回 `internal/errs.LiorUIError`，错误类别使用 `Validation`、`NotFound`、`Precondition`、`External` 或 `Internal`。
- 用户可见错误使用英文，说明失败动作和可执行的下一步；不得展示堆栈、SQL、API key 或 OAuth token。
- Wails RPC 通过 Promise rejection 传递错误，不伪造 HTTP 状态码。
- 外部 LLM 的认证失败、限流、网络失败和输出截断必须保留可区分的错误类别或稳定消息。

## 日志与事件

- 当前后端使用 Go 标准 `log` 和预览事件输出；新增日志必须包含动作和必要上下文，不输出敏感值。
- 流式生成、预览、依赖安装和更新检查使用事件报告状态；事件 payload 必须保持可序列化且字段稳定。
- 事件订阅必须返回清理函数，组件卸载时注销监听器。

## 路径与外部输入

- 项目内路径使用相对路径或经过清理的绝对路径；写入、读取和删除前必须做项目根目录校验。
- 外部 URL 不允许携带内嵌凭据或 fragment；MCP HTTP header 和 stdio 环境变量必须通过服务层校验。
- 新增字符串常量、窗口尺寸、超时和限制统一放在 `internal/config/` 或前端 `src/config/`。
