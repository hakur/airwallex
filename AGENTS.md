# Airwallex Go SDK

**Generated:** 2026-04-27 | **Last verified:** 2026-11-29 | **Commit:** 7302fcd | **Branch:** main

## OVERVIEW

Airwallex Go SDK — 覆盖 Airwallex REST API 全量端点的支付平台客户端库。单模块 `github.com/hakur/airwallex`，Go 1.26.1+。端点清单与实测状态见 [`docs/api-endpoints.md`](docs/api-endpoints.md)。

## STRUCTURE

```
./
├── client.go           # 主入口: New(), NewFromEnv(), Client
├── auth.go             # Bearer Token 自动刷新（内部）
├── sdk/                # → sdk/AGENTS.md
├── pa/                 # → pa/AGENTS.md
├── billing/            # → billing/AGENTS.md
├── checkout/           # 收银台: 结算会话（Checkout Session）
├── core/               # 核心资源: 余额、交易、全球账户
├── payouts/            # 付款: 收款人、转账
├── fx/                 # 外汇: 兑换、报价、汇率
├── issuing/            # 发卡: 持卡人、卡管理
├── finance/            # 财务: 交易记录、结算
├── accounting/         # 会计: 会计字段、总账科目、税码
├── scale/              # 平台: 账户管理
├── risk/               # 风控: 卖家管理
├── simulation/         # 沙箱模拟端点
├── spend/              # 支出: 账单、费用、采购
├── webhook/            # Webhook 签名验证与端点管理
├── supporting/         # 支持服务 (部分端点已弃用)
├── capability/         # 账户能力查询
├── confirmation/       # 确认函
├── _examples/          # → _examples/AGENTS.md
└── openspec/           # 规范驱动开发: specs/, changes/
```

## WHERE TO LOOK

| Task | Location | Notes |
|------|----------|-------|
| 创建客户端 | `client.go:New()` / `NewFromEnv()` | 需 client_id + api_key |
| HTTP 抽象 | `sdk/sdk.go` `Doer` interface | 所有服务依赖此接口 |
| API 错误处理 | `sdk/errors.go` | `APIError` + 错误码常量 + 断言函数 |
| 服务访问器 | `client.go:PA()` / `.Payouts()` / ... | 17 个领域服务方法 |
| 选项配置 | `sdk/options.go` | `WithBaseURL`, `WithDebug`, `WithOnBehalfOf` |
| 枚举常量 | `sdk/currency.go`, `sdk/country.go` | `Currency` (29), `CountryCode` (38) |
| 环境加载 | `sdk/sdk.go:LoadEnv()` | 从 .env 读取凭证 |
| Webhook 验证 | `webhook/verify.go:VerifySignature()` | 无需 Client 实例 |
| 示例程序 | `_examples/*/main.go` | 25 个独立可运行示例 |
| OpenSpec 规范 | `openspec/specs/` | 已发布规范；工作区当前仅 1 份（`api-version-contract`），其余领域尚未发布 |
| Lint 配置 | `.golangci.yml` | v2 格式，启用 6 个 linter |
| 环境模板 | `.env.example` | `AIRWALLEX_CLIENT_ID` + `AIRWALLEX_API_KEY` |

## CODE MAP

| Symbol | Type | Location | Refs | Role |
|--------|------|----------|------|------|
| `New` | Func | `client.go:New()` | ~18 | SDK 入口构造函数 |
| `NewFromEnv` | Func | `client.go:NewFromEnv()` | ~18 | 从 .env 构造客户端 |
| `Client` | Struct | `client.go:Client` | 全局 | 主客户端，组合 Doer + Authenticator |
| `(*Client).Do` | Method | `client.go:(*Client).Do` | 所有 | 统一 HTTP 请求方法 |
| `Doer` | Interface | `sdk/sdk.go:Doer` | 全项目 | HTTP 执行器抽象 |
| `APIError` | Struct | `sdk/errors.go:APIError` | 全局 | API 业务错误类型 |
| `SandboxURL` | Const | `sdk/sdk.go:SandboxURL` | 全局 | `https://api-demo.airwallex.com` |
| `Service` | Struct | `{domain}/service.go` | 18 | 各业务域服务入口 |
| `VerifySignature` | Func | `webhook/verify.go` | 独立 | Webhook 签名验证 |

## CONVENTIONS

### 代码结构
- **每个业务域一个包**：直接在根目录 (`pa/`, `core/`, ...)，无 `pkg/` 或 `internal/` 隔离
- **每个包一个 `service.go`**：暴露 `Service` 结构体 + `New(doer sdk.Doer) *Service`
- **API 方法分散在多个文件**：每个资源一个文件（如 `payment_intent.go`, `customer.go`）
- **时间戳字段使用 `string` 类型**：保留 API 原始格式，避免时区问题

### 测试
- **禁止 `t.Skip`**（当前 0 处违规）
- **使用 `assert`/`require`**，禁止 `if` 裸判断
- **真实 Sandbox 环境**：无 mock，直接调用 API
- **统一使用 `sdk.SandboxURL`** + `sdk.WithDebug(true)`
- **每包独立 `TestMain`**：初始化共享 `testClient`

### JSON 策略
- **生产**：宽松模式（Go 默认），API 新字段不 break SDK
- **测试**：应使用 `DisallowUnknownFields` 及时发现字段缺失（当前未实现）
- **嵌套不稳定对象**：先用 `map[string]any` 兜底，后续再细化为强类型
- **基于真实 API 响应修复**，不依赖可能过时的文档

## ANTI-PATTERNS (THIS PROJECT)

### FATAL — 禁止
- `sync.Mutex` → 必须用 `deadlock.Mutex` / `deadlock.RWMutex`
- `t.Skip` → 禁止跳过测试
- 日志库二次包装 → 必须用全局实例
- `x-request-id` 注入到 header → 应在请求体中
- 造轮子 → 优先用第三方库

### ERROR — 应避免
- 函数超过 200 行（不含空行/注释）
- `map[string]interface{}` → 用 `map[string]any`
- API 结构体用 `time.Time` → 用 `string`（当前 0 处违规；`auth.go` 的令牌过期时间属认证层内部字段，不在此列）
- 纯 mock 测试 → 必须基于真实环境
- 过度工程 → 只写需求范围内的代码

### WARN — 注意
- JSON tag 命名：API 字段用 snake_case，Go 内部用驼峰
- 嵌套对象先用 `map[string]any`，收集真实 JSON 后再强类型化
- applepay / googlepay 暂不实现（需前端 SDK 提供 token）
- 修改相邻代码 → 只改你引入变更的部分

## UNIQUE STYLES

- **Domain-as-package 架构**：18 个业务域包在根级，非标准 Go 布局但语义清晰
- **`_examples/` 前缀约定**：示例程序位于下划线前缀目录
- **`sdk.Doer` 接口注入**：所有服务通过构造函数接收 HTTP 执行器
- **Bearer Token 自动管理**：首次换取 + 过期前 5 分钟预刷新 + 401 兜底重试
- **OpenSpec 规范驱动**：变更流程为 Explore→Propose→Apply→Archive；已发布规范在 `openspec/specs/`，当前仅 `api-version-contract` 一份，其余领域尚未发布

## COMMANDS

```bash
# L1: 静态分析
go vet ./...
# 本机 Go 是 1.27、golangci-lint 2.10.1 由 go1.26 构建，裸跑会 panic
# （file requires newer Go version go1.27）。固定工具链后为 0 issues：
#   PowerShell: $env:GOTOOLCHAIN='go1.26.1'; golangci-lint run
GOTOOLCHAIN=go1.26.1 golangci-lint run

# L2: 代码重复 + AST 检查
# 由 golang-code-style 脚本自动执行

# L3: 编译 + 测试
go build ./...
go test ./...

# 格式化
go fmt ./...

# 核对本文件的事实（PowerShell；本文件里的计数应能被这组命令复核）
git rev-parse --short HEAD                                              # Commit 行
git branch --show-current                                               # Branch 行
(Get-ChildItem -Directory | Where-Object { $_.Name -notmatch '^(_|\.|temp|docs|openspec)' }).Count  # 业务域包数
(Select-String -Path client.go -Pattern '^func \(c \*Client\) [A-Z].*\(\) \*').Count               # 服务访问器数
(Select-String -Path sdk/currency.go -Pattern '^\s+\w+ Currency =').Count                           # Currency 常量数
(Get-ChildItem _examples -Directory).Count                              # 示例数
```

## NOTES

- **单模块**：无 monorepo，无 go.work，无 internal/
- **无 CI**：无 `.github/workflows/`，无 Makefile
- **测试依赖凭证**：必须设置 `AIRWALLEX_CLIENT_ID` + `AIRWALLEX_API_KEY` 环境变量
- **SDK 环境变量键名**：`EnvClientIDKey = "AIRWALLEX_CLIENT_ID"`, `EnvAPIKey = "AIRWALLEX_API_KEY"`
- **当前活跃变更**：用 `openspec list` 查看；进行中的是 `service-method-nil-on-error`
- **已知违规**：当前全部清零 —— `t.Skip` 0 处、`map[string]interface{}` 0 处、API 结构体中 `time.Time` 0 处（唯一 `time.Time` 在 `auth.go` 的令牌过期字段）
- **全量测试基线**：2026-11-29 复跑 `go test ./... -count=1 -v` —— 17 个含测试的包全 `ok`，115 个测试函数全 PASS、0 FAIL / 0 SKIP；`go build`、`go vet`、`gofmt -l` 干净，`GOTOOLCHAIN=go1.26.1 golangci-lint run` 报 `0 issues.`。改动代码后必须重跑并更新此日期，否则该行就是假话
- **`_examples/` 不在 `go build ./...` 覆盖内**：下划线前缀目录被 Go 工具链忽略，`go build ./_examples/xxx` 会报 `no main packages to build`；改动示例后必须 `cd` 进目录逐个 `go build -o NUL .` 验证（`-o NUL` 不落地 exe）
- **本文件的写法**：增长型计数（端点数、Service 方法数、业务包数、示例数、活跃变更数）不靠记忆维护 —— 要么指向事实源，要么写「当前 N」并由 COMMANDS 里「核对本文件的事实」那组命令复核；定位一律用「文件:符号」而非行号，避免随代码演进失效
