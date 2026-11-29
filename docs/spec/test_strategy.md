# v1 测试策略简报

> 日期：2026-11-29
> 本文件为项目级策略，后续 version 继承；实际测试结果写入对应 version 的 reports。

## 项目信息

```yaml
project:
  name: "LiorUI"
  type: desktop-app
  languages: [go, typescript]
  frameworks: [wails, react, vite]
```

## 风险概况

```yaml
risk_profile:
  data_sensitivity: medium
  user_impact: b2c
  deployment_frequency: monthly
  regulatory: [none]
```

风险主要来自用户项目源码、LLM API key、MCP 凭据、外部模型网络和跨平台进程管理。应用是本地单用户桌面端，不承担云端多租户数据和生命安全业务。

## 测试范围

### In scope

- 项目创建、模板实例化、工作区路径校验、切换和安全删除。
- 澄清问卷、蓝图生成、审批门禁、消息持久化和构建检查点恢复。
- LLM SSE 解析、工具调用、计划构建、TypeScript/框架诊断和有限自修复。
- Vite、Next.js、Expo 预览生命周期、控制台输出、源码检视和组件定位。
- Git 版本时间线、diff、回滚、ZIP 导出和文件管理器定位。
- 设置、模型发现、窗口尺寸、主题、风格提取和十种产品界面语言。
- MCP HTTP/stdio、凭据加密、OAuth、工具权限和项目自动化。
- 数据库幂等迁移、结构化错误、更新检查和多平台发布产物。

### Out of scope

- 外部 LLM/MCP 提供商自身的可用性、内容质量和服务端限流实现。
- 用户生成应用的完整业务正确性；只验证文件写入、编译/预览诊断和工作流状态。
- 生产环境托管、域名、云端账号、远程多租户权限和独立 HTTP API。
- 未在当前仓库配置的 staging/prod 数据库和真实测试账号。

## 测试类型决策

| 测试类型 | 是否执行 | 目标 | 工具 |
|---------|:-------:|------|------|
| Go 单元测试 | ✅ | repository、service、解析器、路径和错误分支；关键业务路径全覆盖 | `go test` |
| Go 集成测试 | ✅ | SQLite 事务、级联、Git/进程边界和外部协议 fixture | `go test`、临时目录、httptest |
| React 单元/组件 | ✅ | hooks、utils、状态、组件交互和可访问角色 | Vitest、React Testing Library |
| 桌面前端 E2E | ✅ | 创建项目、蓝图审批、生成、预览、版本、设置和导出关键旅程 | Playwright |
| 视觉回归 | ✅ | 关键页面和主题/语言切换的 baseline 与 diff | Playwright Screenshot |
| 性能测试 | ⚠️ 按需 | 流式解析、源码遍历和大型项目导出出现性能风险时执行 | `go test -bench` |
| 安全测试 | ✅ 基础 | 路径越界、凭据泄露、MCP URL/命令校验、LLM key 静态存储加固 | Go 测试、人工检查 |
| 无障碍测试 | ⚠️ 基础 | 关键控件角色、键盘交互、语言和方向属性 | Playwright、人工检查 |

## 测试金字塔目标比例

```text
单元测试：65%
集成测试：25%
E2E 与视觉回归：10%
```

E2E 只覆盖关键用户旅程；可由纯函数、repository 或 service 验证的行为不得只用 E2E 覆盖。

## 覆盖率目标

| 范围 | 行覆盖率 | 分支覆盖率 | 关键路径 |
|------|:-------:|:---------:|:-------:|
| Go 核心 service、repository、解析器 | ≥80% | ≥70% | 项目创建、写入门禁、检查点恢复和安全删除 100% |
| React utils、hooks、状态管理 | ≥80% | ≥70% | 输入校验、事件清理、语言/主题切换 100% |
| React 组件 | ≥75% | ≥65% | 主旅程中的可见交互和错误状态 |
| E2E | 关键旅程 100% | — | 每条旅程保留截图证据 |

## 环境配置

```yaml
environments:
  dev:
    url: "http://localhost:5188"
    db: "本地 SQLite；测试可使用 LIORUI_DEV_USER_DATA_DIR 隔离"
  staging:
    url: "未配置"
    db: "未配置"
  prod:
    url: "桌面 release，无共享服务 URL"
    smoke_only: true
```

Playwright 当前使用 Chrome channel、1440x900 viewport、单 worker，并由 `frontend/playwright.config.ts` 启动 Vite dev server。Wails 真桌面运行需要本机 Go、Wails 和平台依赖；浏览器 E2E 使用前端 fallback/fixture 时必须在报告中明确说明。

## 测试数据策略

| 层级 | 数据来源 | 清理策略 |
|------|----------|---------|
| Go 单元 | `db.OpenMemory`、临时目录、httptest fixture | 测试结束关闭数据库并删除临时目录 |
| React 单元 | 测试内构造的最小对象和组件 fixture | 每个用例独立创建，不依赖顺序 |
| E2E | `frontend/e2e` 中的确定性 demo 状态或隔离工作区 | 使用独立浏览器上下文和 `test-results` 产物 |
| 外部 LLM/MCP | 协议 fixture 或本地 stub | 禁止使用真实 API key；不得把外部状态写入用户目录 |

## TDD 与验收证据

每个实现 TASK 先新增一个失败测试并保存 Red 结果，再实现 Green，最后执行相关全量测试。Unit 证据包含测试命令和实际输出；E2E/视觉证据包含截图文件名；Security 证据包含不泄露原始凭据、拒绝越界路径或拒绝非法 URL 的实际断言。

## 最低质量门槛

| 指标 | 目标 |
|------|------|
| Go 和前端关键测试 | 100% 通过 |
| TypeScript / lint / build | 无 error |
| 关键 E2E | 100% 通过并有截图 |
| 视觉回归 | baseline 与 diff 均可追溯；非预期 diff 不得合并 |
| E2E 不稳定率 | <2%；超过后隔离并登记原因 |
| 安全阻塞问题 | 0 个未处理 P0/P1 |
| 发布产物 | macOS、Linux amd64、Windows amd64 的存在性与基本启动检查通过 |

当前仓库有 Release workflow，但没有独立 PR 测试 workflow；该差距由 v1 任务补齐，不在本策略中伪造为已存在能力。
