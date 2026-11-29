# Airwallex Go 客户端库与官方接口文档的差距清单（待办事项）

> 生成日期： 2026-11-21
> 官方接口文档最新版本： **2026-08-21**
> 本项目客户端库当前锁定的接口版本： **2026-02-27**（写在 `sdk/sdk.go` 第 27 行，每次请求都会在 HTTP 请求头 `x-api-version` 里带上这个日期，告诉官方服务器"请按这个版本的接口规则返回数据"）
> 官方依据： [版本说明页](https://www.airwallex.com/docs/api/versioning.md) ｜ [变更日志](https://www.airwallex.com/docs/api/changelog.md) ｜ 官方文档已完整下载到本地 `temp/docs/` 目录（两个版本共 1117 页），目录说明见 [temp/INDEX.md](../temp/INDEX.md)
>
> **这份文档只登记问题，没有修改任何代码。** 所有差距都是用程序自动比对出来、再人工抽查确认过的。

---

## 一、这份文档讲什么、怎么读

### 1.1 背景（发生了什么问题）

我们的 Go 客户端库在 2026 年 4 月生成，之后官方接口经历了 4 次不兼容升级（2026-05-29、2026-06-30、2026-07-17、2026-08-21）。官方升级时改了字段名、删了旧字段、搬了接口地址，但我们的代码还停留在旧规则上。这份文档把"代码和官方最新文档之间所有的差距"逐条列出来，供后续修改代码时照着做。

### 1.2 核对方法（怎么发现的这些问题）

1. 把官方接口文档（markdown 格式）按"最新版 2026-08-21"和"我们锁定的旧版 2026-02-27"各下载一套，存到 `temp/docs/`；
2. 写程序扫描本项目全部 Go 源码，提取出每个结构体的字段和每个接口调用；
3. 写程序把两边逐个接口、逐个字段对比（包括嵌套在对象里面的对象，一层一层比下去）；
4. 把自动对比的结果和官方变更日志互相印证，再人工抽查若干条确认没有误报。

### 1.3 名词解释（读后面的表格前先看这里）

| 名词 | 意思 |
|------|------|
| 接口（端点） | 一个可以调用的官方网址，例如 `GET /api/v1/pa/payment_intents` 表示"查询支付意向列表" |
| 请求体 | 调用接口时我们发给官方的数据（JSON 格式） |
| 查询参数 | 网址问号后面带的过滤条件，例如 `?page_size=20` |
| 响应 | 官方接口返回给我们的数据（JSON 格式） |
| 字段 | JSON 里的一个键名，例如 `"settlement_id": "bat_123"` 里的 `settlement_id`。**字段名保持英文原样，因为它们是接口的原始名字，改了就对不上了** |
| 结构体 | Go 代码里用来接收接口数据的类型定义，例如 `type Settlement struct { ... }` |
| 嵌套字段 | 字段里面再套对象的字段，例如 `payment_method.card.terminal_info.terminal_id` 有三层嵌套 |
| 顶层字段 | 响应里最外层直接可见的字段（不含嵌套在对象里面的） |
| `map[string]any` | Go 里"随便什么键值都能装"的万能类型。用它接收数据虽然不会报错，但调用方取字段时要自己写字符串键名、没有编译期检查，容易拼错。**凡是官方文档明确定义了字段结构的，都应该改成结构体** |
| Webhook 回调 | 官方主动推送事件通知到我们服务器（例如"支付成功了"） |
| 沙箱环境 | 官方提供的测试环境，用假数据验证代码，不影响真实账户 |
| 分页包裹 | 列表类接口返回的外层结构，包含 `items`（数据条目）和 `has_more`（还有没有下一页）等 |
| `x-api-version` 请求头 | 告诉官方服务器按哪个日期版本的接口规则处理请求 |
| 支付收款（代码目录 `pa`） | Payment Acceptance，收款相关接口的模块 |
| 付款（`payouts`） | 转账、收款人等付款模块 |
| 发卡（`issuing`） | 卡片、持卡人、卡交易模块 |
| 账单（`billing`） | 发票、订阅、价格模块 |
| 商户账户（`scale`） | 连接账户、子账户模块 |

### 1.4 表格阅读示例（拿一条真实记录演示怎么读）

第五节的大表格里有这样一行：

> `GET /api/v1/pa/financial/settlements`｜ListSettlements（settlement.go）｜响应缺： settlement_id｜响应多： id

它的意思是：

- **问题**： "查询结算列表"这个接口，官方返回的数据里字段叫 `settlement_id`（结算批次编号），但我们 Go 代码里的结构体用的是 `id`。也就是说官方在 2026-06-30 版本把这个字段改名了，我们的代码没跟上。
- **后果**： 现在调用这个方法，结构体里的 `id` 字段永远取不到值（官方已经不返回 `id` 了），调用方拿到的是空字符串。
- **要做的事**： 在 `finance/settlement.go` 的 `Settlement` 结构体里，把 `ID string \`json:"id"\`` 改成 `SettlementID string \`json:"settlement_id"\``。

### 1.5 表格里几种标记的含义

| 标记 | 意思 |
|------|------|
| 【版本升级引起】 | 这个差距是官方 2026-02-27 之后的 4 次升级直接造成的，修改方法已写在第三节 |
| 【地址已搬家】 | 这个接口的官方地址已经变了，详见第四节 |
| （整个返回值未定义结构） | 代码里没有为返回数据定义结构体，直接用 `map[string]any` 接收，详见第六节 |
| （整个请求未定义结构） | 发送请求时也是用 `map[string]any` 拼的，没有结构体 |

---

## 二、总体结论（一共发现多少问题）

| 检查项 | 数量 | 说明 |
|---|---|---|
| 代码里接口调用总数 | 335 个 | 分布在 15 个业务模块 |
| 顶层字段与官方最新文档完全一致 | 110 个 | 这些接口暂时不用动 |
| 顶层字段有差距 | 215 个 | 明细见第五节（其中 47 个是官方版本升级直接造成的，见第三节） |
| 嵌套字段逐层比对出的差距 | 2243 条 | 涉及 209 个函数，明细见第五节第 5.1 小节 |
| 该用结构体却用了 `map[string]any` | 52 个接口整体未定义结构 + 115 处嵌套字段 | 见第六节 |
| 接口地址已搬家但代码还在用旧地址 | 57 处调用、11 组地址 | 见第四节 |
| 官方有、我们代码里还没有的接口 | 125 个 | 见第七节 |
| 官方文档已删除、我们还在调用的接口 | 1 个 | `GET /api/v1/global_accounts/{id}/bank_details`，见第八节 |
| 用变量拼接地址、需人工配对的接口 | 9 个（已全部配对完成） | 见第八节第 8.3 小节 |

---

## 三、第一优先级：跟上官方接口版本（把锁定版本从 2026-02-27 升级到 2026-08-21）

> **✅ 本节 15 项已于 2026-11-21 全部完成**（OpenSpec 变更 `sync-api-version-2026-08-21`）：版本常量已升至 `2026-08-21`，沙箱全量测试通过。核实中修正 3 项为"无需改动"（`terminal_info` 与 `three_ds` 节点 SDK 从未建模、时区写法测试无硬编码）；实际改动 12 项；实施勘误见 8.4 节。

官方在 2026-05-29、2026-06-30、2026-07-17、2026-08-21 这四天各发布了一次包含不兼容变更的版本。以下 15 项变更每一项都同时用两份本地文档（新旧两个版本）对比验证过，和官方变更日志完全吻合。

**核对每一条时请读本地文件，不要重新联网抓取**： 新旧两版本文档分别在 `temp/docs/2026-08-21/` 和 `temp/docs/2026-02-27/`，每个接口对应哪个文件见第十一节的对照表；84 条版本变更和文档页的对应关系在 `temp/doc-version-drift.md`。

**全部改完后，要把 `sdk/sdk.go` 第 27 行的版本常量从 `2026-02-27` 改成 `2026-08-21`。**

### 3.1 官方 2026-08-21 版本的变更（6 项）

| 序号 | 官方改了什么 | 我们代码哪里受影响 | 要做的事 |
|------|--------------|--------------------|----------|
| 1 | 账户状态字段 `status` 新增两个取值： `DORMANT`（长期未活跃休眠）、`CLOSED`（已永久关闭）；查询账户列表时的过滤参数 `account_status` 也支持这两个新值；新增两个回调事件： `account.dormant`、`account.closed` | `scale/account.go`（状态常量、查询参数）、`webhook/events/account.go`（事件名） | 补 2 个状态常量、2 个事件名常量；查询参数注释补新值 |
| 2 | 费用模块的会计字段选择：创建账单和采购订单时，请求里删掉 `identifier_type`、`field_id`、`field_value_id` 三个旧字段，改成必填的 `type` 和 `source_id`；返回数据里的会计字段选择增加 `source_id`；`type` 的可选值删掉了 `SUBSIDIARY`、`CLASS`、`DEPARTMENT`、`LOCATION`、`PROJECT` | `spend/purchase_order.go`（创建请求结构体）、`spend/reimbursement.go`（返回结构体）、`webhook/events/spend.go` 第 87、100、178 行 | 创建请求换成新字段；返回结构和回调事件里的会计字段选择改成结构体（包含 `type`、`source_id` 等） |
| 3 | 费用接口新增"修改费用"接口 `POST /api/v1/spend/expenses/{id}/update`；查询费用列表新增 `card_type`（按公司卡/员工卡过滤）和 `card_transaction`（按卡交易状态过滤）两个过滤参数；费用返回数据新增 `card_type`（公司卡还是员工卡）和 `invoice_number`（发票号）字段 | `spend/expense.go` | 新增 Update 方法；列表查询结构体补 2 个参数；返回结构体补 `card_type`、`invoice_number`、`attendees` 三个字段 |
| 4 | 卡交易事件返回字段 `transaction_date_time` **改名**为 `transacted_at` | `issuing/card_transaction_events.go` 第 153 至 155 行 | 字段改名，Go 字段名和 JSON 标签同步改 |
| 5 | 卡交易争议改用"卡交易事件编号"标识：创建争议时 `card_transaction_event_id` 变成**必填**、删掉 `transaction_id`；查询争议列表不再支持按 `transaction_id` 过滤；返回数据删掉 `transaction_id` | `issuing/transaction_disputes.go`（创建请求和全部返回结构；返回同时缺 `additional_info` 字段） | 请求换成必填的新字段、删旧字段；返回结构体删 `transaction_id`、补 `card_transaction_event_id` 和 `additional_info` |
| 6 | 发卡模拟接口（仅沙箱环境用）全面改版标识符：创建和退款请求的 `transaction_id` 改成 `card_transaction_lifecycle_id`；捕获和反转接口的路径参数含义改变；返回数据的 `transaction_id`、`posted_date`、`status`、`transaction_date`、`transaction_type` 五个字段，换成 `card_transaction_event_id`、`card_transaction_id`、`card_transaction_lifecycle_id`、`updated_at`、`process_result`、`transacted_at`、`type`、`subtype` 八个新字段 | `simulation/issuing.go`（4 个方法及请求结构体） | 请求和返回结构体成批替换字段 |

### 3.2 官方 2026-07-17 版本的变更（2 项）

| 序号 | 官方改了什么 | 我们代码哪里受影响 | 要做的事 |
|------|--------------|--------------------|----------|
| 1 | 创建和更新账户时，三处地址（`business_address` 公司地址、`registration_address` 注册地址、`residential_address` 居住地址）里的 `country_code`（国家代码）变成条件必填 | `scale/account.go`（结构体里已有这个字段，只是必填性变了） | 更新字段注释里的必填性说明 |
| 2 | 发卡的授权和交易接口：返回数据**删掉 `lifecycle_id`**，新增 `card_transaction_data` 对象（内含 `card_transaction_lifecycle_id`、`card_transaction_id`、`card_transaction_event_id` 三个编号）；查询列表不再支持按 `lifecycle_id` 过滤；11 个发卡回调事件的数据里也增加 `card_transaction_data` 对象 | `issuing/authorization.go` 第 86 至 88 行、`issuing/transaction.go` 第 60 至 62 行、两个列表查询结构体、`webhook/events/issuing.go` 第 217 行 | 删 `LifecycleID` 字段；新建 `CardTransactionData` 结构体并挂到返回结构和回调事件上 |

### 3.3 官方 2026-06-30 版本的变更（6 项）

| 序号 | 官方改了什么 | 我们代码哪里受影响 | 要做的事 |
|------|--------------|--------------------|----------|
| 1 | 终端信息里的字段 `terminal_info.terminal_id` **改名**为 `terminal_identifier`（银行卡和刷卡付两种支付方式里各有一处） | `pa/payment_intent.go`（终端信息结构体）、`pa/payment_attempts.go` | 两处字段改名 |
| 2 | 请求里的 `payment_method.card.three_ds` 节点**整个删除**（原来放在里面的 `return_url` 改用顶层字段） | `pa/payment_intent.go`（创建和确认请求里如果还有这个节点就删掉；注意 `payment_method_options.card.three_ds_action` 是另一个保留字段，不要误删） | 删掉废弃节点 |
| 3 | 收款接口返回的时间戳，时区写法从 `+0000` 变成 `+00:00` | 我们的时间戳都是字符串类型，解析不受影响；但**测试代码**里如果硬编码了旧格式字符串，断言会失败 | 检查并更新测试断言 |
| 4 | 结算接口：返回字段 `id` **改名**为 `settlement_id`（列表、单查、报表三处）；报表返回新增 `report_status` 字段（值为 `READY` 已生成 / `IN_PROGRESS` 生成中）；查报表时不再支持 `version` 参数 | `finance/settlement.go` 第 40 行（改名）、第 78 行（删参数）、`SettlementReport` 结构体 | 字段改名、删 `Version` 请求字段、返回结构体补 `report_status` |
| 5 | 转账和批量转账：顶层的 `failure_reason`（失败原因）和 `failure_type`（失败类型）两个字符串字段，合并成一个 `failure` 对象（内含 code 错误码、message 错误信息、details 详情、reason_codes 原因代码）；资金对象里的 `failure_reason` 改名为 `failure_details` | `payouts/transfer.go` 第 85 至 86 行、第 212 至 213 行；`payouts/batch_transfer.go` 第 59 至 60 行 | 新建失败对象结构体，替换旧的字符串字段 |
| 6 | 错误码细化：支付尝试次数超限时返回 `operation_above_limit`（原来是 `risk_declined`）；设备编号不是合法的通用唯一识别码时返回 `validation_error`；查询支付争议的时间参数必须是带时区的国际标准时间 | `sdk/errors.go`（建议补错误码常量和判断函数）、`pa/payment_disputes.go`（查询参数注释） | 补 1 个错误码常量；更新注释 |

### 3.4 官方 2026-05-29 版本的变更（1 项）

| 序号 | 官方改了什么 | 我们代码哪里受影响 | 要做的事 |
|------|--------------|--------------------|----------|
| 1 | 账单结账页的"客户信息采集"配置 `customer_data_collection`: 删掉总开关 `enabled`；新增 `tax_id`（税号采集方式： `DISABLED` 不采集 / `OPTIONAL_IF_SUPPORTED` 支持则选填 / `REQUIRED_IF_SUPPORTED` 支持则必填）和 `billing_address`（账单地址方式： `AUTO` 自动 / `REQUIRED` 必填）两个字段，请求和返回同步 | `billing/checkouts.go`（`customer_data_collection` 结构体） | 删旧字段、补两个新枚举字段 |

---

## 四、第二优先级：接口地址已搬家（11 组地址，57 处调用）

**问题**： 官方文档（连我们锁定的旧版 2026-02-27 也是）已经把账单模块的接口统一搬到 `/api/v1/billing/` 前缀下，我们代码里还在用根级别的旧地址。目前官方服务器对旧地址仍然兼容（沙箱环境实测全部通过），但官方文档已经是新地址，迟早可能停用旧地址。

**要做的事**： 把下面 11 组地址统一换成新地址。完整 57 处调用的对照关系在 `temp/diff-report.json`（`path_migrated` 为真的条目）。

| 资源（业务对象） | 代码里的旧地址前缀 | 官方文档的新地址前缀 |
|------|------|------|
| 结账页 billing_checkouts | `/api/v1/billing_checkouts` | `/api/v1/billing/billing_checkouts` |
| 账单客户 billing_customers | `/api/v1/billing_customers` | `/api/v1/billing/billing_customers` |
| 账单交易 billing_transactions | `/api/v1/billing_transactions` | `/api/v1/billing/billing_transactions` |
| 优惠券 coupons | `/api/v1/coupons` | `/api/v1/billing/coupons` |
| 发票 invoices（含明细行） | `/api/v1/invoices` | `/api/v1/billing/invoices` |
| 计量器 meters（含汇总） | `/api/v1/meters` | `/api/v1/billing/meters` |
| 支付来源 payment_sources | `/api/v1/payment_sources` | `/api/v1/billing/payment_sources` |
| 价格 prices | `/api/v1/prices` | `/api/v1/billing/prices` |
| 商品 products | `/api/v1/products` | `/api/v1/billing/products` |
| 订阅 subscriptions（含明细项） | `/api/v1/subscriptions` | `/api/v1/billing/subscriptions` |
| 用量事件 usage_events | `/api/v1/usage_events` | `/api/v1/billing/usage_events` |

注： 贷记单 credit_notes 我们已经在用新地址 `/api/v1/billing/credit_notes`，不用改。

---

## 五、第二优先级：接口字段和代码不一致（215 个接口，按最外层字段比对）

### 5.0 怎么读下面的表

每一行代表一个接口。各列含义（每个接口的官方文档在本地哪个文件，见第十一节对照表，按 `temp/docs/2026-08-21/产品/资源/操作.md` 的规则直接拼路径即可）：

- **接口返回里缺的字段**（响应缺）： 官方返回数据里有这个字段、我们的结构体没有 → 调用方拿不到这个数据 → **要补字段**
- **代码里多出的字段**（响应多）： 我们结构体里有、官方文档没写 → 可能是我们当初按真实返回数据加的（官方文档滞后），也可能是该删的废弃字段 → **要先用沙箱环境实测，再决定保留还是删除**
- **请求里缺/多的字段**： 同理，分别对应"该传没传"和"多传了文档没有的"
- **网址查询参数缺**： 官方支持但我们没封装的过滤条件
- 字段名是接口原始英文名，保持原样（见名词解释）

先给一个示例（就是 1.4 节讲过的那条）： `GET /api/v1/pa/financial/settlements` 的"响应缺 settlement_id、响应多 id"，要做的事是把结构体字段改名。

### 5.1 账单模块 billing（61 个接口有差距）

| 接口地址 | Go 函数（所在文件） | 接口返回里缺的字段 | 代码里多出的字段 | 请求里缺的字段 | 请求里多的字段 | 查询参数缺 | 备注 |
|------|------|------|------|------|------|------|------|
| GET /api/v1/billing_checkouts【地址已搬家】 | ListCheckouts（checkouts.go） | （整个返回值未定义结构） | | | | subscription_id, from_created_at, to_created_at, status | |
| GET /api/v1/billing_checkouts/{id}【地址已搬家】 | GetCheckout（checkouts.go） | automatic_tax_status, enable_automatic_tax, ui_mode, billing_customer, client_secret, hosted_completion_page, return_url, ui_options | | | | | |
| POST /api/v1/billing_checkouts/{id}/cancel【地址已搬家】 | CancelCheckout（checkouts.go） | automatic_tax_status, enable_automatic_tax, ui_mode, billing_customer, client_secret, hosted_completion_page, return_url, ui_options | | | | | |
| POST /api/v1/billing_checkouts/{id}/update【地址已搬家】 | UpdateCheckout（checkouts.go） | automatic_tax_status, enable_automatic_tax, ui_mode, billing_customer, client_secret, hosted_completion_page, return_url, ui_options | | | | | |
| POST /api/v1/billing_checkouts/create【地址已搬家】 | CreateCheckout（checkouts.go） | automatic_tax_status, enable_automatic_tax, ui_mode, billing_customer, client_secret, hosted_completion_page, return_url, ui_options | | enable_automatic_tax, hosted_completion_page, locale, return_url, ui_mode, ui_options | payment_source_id | | 【版本升级引起】客户信息采集配置变更，见第三节 3.4 |
| GET /api/v1/billing_customers【地址已搬家】 | ListBillingCustomers（billing_customers.go） | （整个返回值未定义结构） | | | | | |
| GET /api/v1/billing_customers/{id}【地址已搬家】 | GetBillingCustomer（billing_customers.go） | automatic_tax_eligibility, updated_at | | | | | |
| POST /api/v1/billing_customers/{id}/update【地址已搬家】 | UpdateBillingCustomer（billing_customers.go） | automatic_tax_eligibility, updated_at | | | | | |
| POST /api/v1/billing_customers/create【地址已搬家】 | CreateBillingCustomer（billing_customers.go） | automatic_tax_eligibility, updated_at | | | | | |
| GET /api/v1/billing_transactions/{id}【地址已搬家】 | GetBillingTransaction（billing_transactions.go） | credit_note_id | | | | | |
| GET /api/v1/billing/credit_notes | ListCreditNotes（credit_notes.go） | （整个返回值未定义结构） | | | | | |
| GET /api/v1/billing/credit_notes/{贷记单编号}/line_items | ListCreditNoteLineItems（credit_notes.go） | （整个返回值未定义结构） | | | | | |
| GET /api/v1/billing/credit_notes/{贷记单编号}/line_items/{明细编号} | GetCreditNoteLineItem（credit_notes.go） | tax_breakdown, tax_percent, price_tier, tax_amount | | | | | |
| GET /api/v1/billing/credit_notes/{id} | GetCreditNote（credit_notes.go） | e_invoicing_document_id | | | | | |
| POST /api/v1/billing/credit_notes/{id}/add_line_items | AddCreditNoteLineItems（credit_notes.go） | e_invoicing_document_id | | | | | |
| POST /api/v1/billing/credit_notes/{id}/delete_line_items | DeleteCreditNoteLineItems（credit_notes.go） | e_invoicing_document_id | | | | | |
| POST /api/v1/billing/credit_notes/{id}/finalize | FinalizeCreditNote（credit_notes.go） | e_invoicing_document_id | | | request_id | | |
| POST /api/v1/billing/credit_notes/{id}/update | UpdateCreditNote（credit_notes.go） | e_invoicing_document_id | | | | | |
| POST /api/v1/billing/credit_notes/{id}/update_line_items | UpdateCreditNoteLineItems（credit_notes.go） | e_invoicing_document_id | | | request_id | | |
| POST /api/v1/billing/credit_notes/{id}/void | VoidCreditNote（credit_notes.go） | e_invoicing_document_id | | | | | |
| POST /api/v1/billing/credit_notes/create | CreateCreditNote（credit_notes.go） | e_invoicing_document_id | | | | | |
| POST /api/v1/billing/credit_notes/preview | PreviewCreditNote（credit_notes.go） | line_items | id, status, number, out_of_band_amount, refund_status, pdf_url, created_at, updated_at, finalized_at, voided_at | | | | |
| GET /api/v1/coupons【地址已搬家】 | ListCoupons（coupons.go） | （整个返回值未定义结构） | | | | | |
| GET /api/v1/invoices【地址已搬家】 | ListInvoices（invoice.go） | （整个返回值未定义结构） | | | | | |
| GET /api/v1/invoices/{id}【地址已搬家】 | GetInvoice（invoice.go） | amount_due, automatic_tax_status, enable_automatic_tax, bank_transfer_instructions, billing_customer, e_invoicing_document_id, footer, ui_options | | | | | |
| POST /api/v1/invoices/{id}/add_line_items【地址已搬家】 | AddInvoiceLineItems（invoice.go） | amount_due, automatic_tax_status, enable_automatic_tax, bank_transfer_instructions, billing_customer, e_invoicing_document_id, footer, ui_options | | | | | |
| POST /api/v1/invoices/{id}/delete_line_items【地址已搬家】 | DeleteInvoiceLineItems（invoice.go） | amount_due, automatic_tax_status, enable_automatic_tax, bank_transfer_instructions, billing_customer, e_invoicing_document_id, footer, ui_options | | | | | |
| POST /api/v1/invoices/{id}/finalize【地址已搬家】 | FinalizeInvoice（invoice.go） | amount_due, automatic_tax_status, enable_automatic_tax, bank_transfer_instructions, billing_customer, e_invoicing_document_id, footer, ui_options | | | | | |
| POST /api/v1/invoices/{id}/mark_as_paid【地址已搬家】 | MarkInvoiceAsPaid（invoice.go） | amount_due, automatic_tax_status, enable_automatic_tax, bank_transfer_instructions, billing_customer, e_invoicing_document_id, footer, ui_options | | | | | |
| POST /api/v1/invoices/{id}/update【地址已搬家】 | UpdateInvoice（invoice.go） | amount_due, automatic_tax_status, enable_automatic_tax, bank_transfer_instructions, billing_customer, e_invoicing_document_id, footer, ui_options | | enable_automatic_tax, footer, ui_options | | | |
| POST /api/v1/invoices/{id}/update_line_items【地址已搬家】 | UpdateInvoiceLineItems（invoice.go） | amount_due, automatic_tax_status, enable_automatic_tax, bank_transfer_instructions, billing_customer, e_invoicing_document_id, footer, ui_options | | | | | |
| POST /api/v1/invoices/{id}/void【地址已搬家】 | VoidInvoice（invoice.go） | amount_due, automatic_tax_status, enable_automatic_tax, bank_transfer_instructions, billing_customer, e_invoicing_document_id, footer, ui_options | | | | | |
| GET /api/v1/invoices/{发票编号}/line_items【地址已搬家】 | ListInvoiceLineItems（invoice.go） | （整个返回值未定义结构） | | | | | |
| GET /api/v1/invoices/{发票编号}/line_items/{明细编号}【地址已搬家】 | GetInvoiceLineItem（invoice.go） | description, line_item_group_id, price_tier, rate_card_item, rate_card_item_tier, remaining_creditable_amount, remaining_creditable_quantity, tax_amount, tax_breakdown, tax_percent | | | | | |
| POST /api/v1/invoices/create【地址已搬家】 | CreateInvoice（invoice.go） | amount_due, automatic_tax_status, enable_automatic_tax, bank_transfer_instructions, billing_customer, e_invoicing_document_id, footer, ui_options | | enable_automatic_tax, footer, number, ui_options | | | |
| POST /api/v1/invoices/preview【地址已搬家】 | PreviewInvoice（invoice.go） | automatic_tax_status, enable_automatic_tax, total_tax_amount | | billing_action, default_proration_mode, enable_automatic_tax, proration_date | | | |
| GET /api/v1/meters【地址已搬家】 | ListMeters（meters.go） | （整个返回值未定义结构） | | | | | |
| GET /api/v1/meters/{id}【地址已搬家】 | GetMeter（meters.go） | dimension_keys | | | | | |
| POST /api/v1/meters/{id}/archive【地址已搬家】 | ArchiveMeter（meters.go） | dimension_keys | | | | | |
| POST /api/v1/meters/{id}/restore【地址已搬家】 | RestoreMeter（meters.go） | dimension_keys | | | | | |
| GET /api/v1/meters/{id}/summaries【地址已搬家】 | GetMeterSummaries（meters.go） | （整个返回值未定义结构） | | | | grouped_by_dimensions, dimension_filters | |
| POST /api/v1/meters/{id}/update【地址已搬家】 | UpdateMeter（meters.go） | dimension_keys | | dimension_keys | | | |
| POST /api/v1/meters/create【地址已搬家】 | CreateMeter（meters.go） | dimension_keys | | dimension_keys | | | |
| GET /api/v1/payment_sources【地址已搬家】 | ListPaymentSources（payment_sources.go） | （整个返回值未定义结构） | | | | | |
| GET /api/v1/prices【地址已搬家】 | ListPrices（prices.go） | （整个返回值未定义结构） | | | | | |
| GET /api/v1/prices/{id}【地址已搬家】 | GetPrice（prices.go） | tax_included, lot, unit_description | | | | | |
| POST /api/v1/prices/{id}/update【地址已搬家】 | UpdatePrice（prices.go） | tax_included, lot, unit_description | | | request_id | | |
| POST /api/v1/prices/create【地址已搬家】 | CreatePrice（prices.go） | tax_included, lot, unit_description | | lot, tax_included, unit_description | | | |
| GET /api/v1/products【地址已搬家】 | ListProducts（product.go） | （整个返回值未定义结构） | | | | active | |
| GET /api/v1/products/{id}【地址已搬家】 | GetProduct（product.go） | tax_code | | | | | |
| POST /api/v1/products/{id}/update【地址已搬家】 | UpdateProduct（product.go） | tax_code | | | request_id, tax_code | | |
| POST /api/v1/products/create【地址已搬家】 | CreateProduct（product.go） | tax_code | | tax_code | | | |
| GET /api/v1/subscriptions【地址已搬家】 | ListSubscriptions（subscription.go） | （整个返回值未定义结构） | | | | | |
| GET /api/v1/subscriptions/{id}【地址已搬家】 | GetSubscription（subscription.go） | automatic_tax_status, enable_automatic_tax | | | | | |
| POST /api/v1/subscriptions/{id}/cancel【地址已搬家】 | CancelSubscription（subscription.go） | automatic_tax_status, enable_automatic_tax | | | | | |
| POST /api/v1/subscriptions/{id}/update【地址已搬家】 | UpdateSubscription（subscription.go） | automatic_tax_status, enable_automatic_tax | | enable_automatic_tax, proration_date, starts_at | | | |
| GET /api/v1/subscriptions/{订阅编号}/items【地址已搬家】 | ListSubscriptionItems（subscription.go） | （整个返回值未定义结构） | | | | | |
| GET /api/v1/subscriptions/{订阅编号}/items/{明细编号}【地址已搬家】 | GetSubscriptionItem（subscription.go） | rate_card_version, tax_percent | | | | | |
| POST /api/v1/subscriptions/create【地址已搬家】 | CreateSubscription（subscription.go） | automatic_tax_status, enable_automatic_tax | | enable_automatic_tax | | | |
| POST /api/v1/usage_events/batch_ingest【地址已搬家】 | BatchIngestUsageEvents（usage_event.go） | （整个返回值未定义结构） | | | | | |
| POST /api/v1/usage_events/void【地址已搬家】 | VoidUsageEvent（usage_event.go） | （整个返回值未定义结构） | | | | | |

### 5.2 账户能力模块 capability（1 个）

| 接口地址 | Go 函数（所在文件） | 接口返回里缺的字段 | 代码里多出的字段 | 请求里缺的字段 | 请求里多的字段 | 查询参数缺 | 备注 |
|------|------|------|------|------|------|------|------|
| POST /api/v1/account_capabilities/{id}/enable | EnableAccountCapability（account_capability.go） | | comment, details, entity_type, id, status, updated_at | | request_id | | |

### 5.3 确认函模块 confirmation（1 个）

| 接口地址 | Go 函数（所在文件） | 接口返回里缺的字段 | 代码里多出的字段 | 请求里缺的字段 | 请求里多的字段 | 查询参数缺 | 备注 |
|------|------|------|------|------|------|------|------|
| POST /api/v1/confirmation_letters/create | CreateConfirmationLetter（confirmation_letter.go） | （整个返回值未定义结构） | | | | | |

### 5.4 核心资源模块 core（12 个）

| 接口地址 | Go 函数（所在文件） | 接口返回里缺的字段 | 代码里多出的字段 | 请求里缺的字段 | 请求里多的字段 | 查询参数缺 | 备注 |
|------|------|------|------|------|------|------|------|
| GET /api/v1/balances/current | GetCurrentBalances（balance.go） | （整个返回值未定义结构） | | | | | |
| GET /api/v1/balances/history | GetBalanceHistory（balance.go） | | | | | request_id | |
| GET /api/v1/deposits | ListDeposits（deposit.go） | （整个返回值未定义结构） | | | | | |
| POST /api/v1/direct_debits/{交易编号}/cancel | CancelDirectDebit（direct_debits.go） | （整个返回值未定义结构） | | | | | |
| GET /api/v1/global_accounts | ListGlobalAccounts（global_account.go） | swift_code | currency, bank_name, bank_swift_code, created_at, updated_at | | | | |
| GET /api/v1/global_accounts/{id} | GetGlobalAccount（global_account.go） | swift_code | currency, bank_name, bank_swift_code, created_at, updated_at | | | | |
| POST /api/v1/global_accounts/{id}/close | DeleteGlobalAccount（global_account.go） | swift_code | currency, bank_name, bank_swift_code, created_at, updated_at | | | | |
| POST /api/v1/global_accounts/{id}/update | UpdateGlobalAccount（global_account.go） | swift_code | currency, bank_name, bank_swift_code, created_at, updated_at | alternate_account_identifiers, deposit_conversion_currency | | | |
| POST /api/v1/global_accounts/create | CreateGlobalAccount（global_account.go） | swift_code | currency, bank_name, bank_swift_code, close_reason, failure_reason, created_at, updated_at | required_features, alternate_account_identifiers | currency, account_type | | |
| GET /api/v1/linked_accounts | ListLinkedAccounts（linked_account.go） | supported_currencies | account_name, currency, mandate, plaid, truelayer, egiro | | | | |
| GET /api/v1/linked_accounts/{id} | GetLinkedAccount（linked_account.go） | supported_currencies | account_name, currency, mandate, plaid, truelayer, egiro | | | | |
| POST /api/v1/linked_accounts/create | CreateLinkedAccount（linked_account.go） | supported_currencies | account_name, currency, mandate, plaid, truelayer, egiro | | account_name, currency | | |

### 5.5 财务模块 finance（5 个）

| 接口地址 | Go 函数（所在文件） | 接口返回里缺的字段 | 代码里多出的字段 | 请求里缺的字段 | 请求里多的字段 | 查询参数缺 | 备注 |
|------|------|------|------|------|------|------|------|
| GET /api/v1/finance/financial_reports/{id}/content | GetFinancialReportContent（financial_reports.go） | （整个返回值未定义结构） | | | | | |
| POST /api/v1/finance/financial_reports/create | CreateFinancialReport（financial_reports.go） | | | additional_fields | | | |
| GET /api/v1/pa/financial/settlements | ListSettlements（settlement.go） | settlement_id | id | | | | 【版本升级引起】见第三节 3.3 第 4 项 |
| GET /api/v1/pa/financial/settlements/{id} | GetSettlement（settlement.go） | settlement_id | id | | | | 【版本升级引起】见第三节 3.3 第 4 项 |
| GET /api/v1/pa/financial/settlements/{id}/report | GetSettlementReport（settlement.go） | report_status, settlement_id | id | （查询参数 `version` 要删掉） | | | 【版本升级引起】见第三节 3.3 第 4 项 |

### 5.6 发卡模块 issuing（21 个）

| 接口地址 | Go 函数（所在文件） | 接口返回里缺的字段 | 代码里多出的字段 | 请求里缺的字段 | 请求里多的字段 | 查询参数缺 | 备注 |
|------|------|------|------|------|------|------|------|
| GET /api/v1/issuing/authorizations | ListAuthorizations（authorization.go） | card_transaction_data | lifecycle_id | | | （查询参数 `lifecycle_id` 要删掉） | 【版本升级引起】见第三节 3.2 第 2 项 |
| GET /api/v1/issuing/authorizations/{id} | GetAuthorization（authorization.go） | card_transaction_data | lifecycle_id | | | | 【版本升级引起】见第三节 3.2 第 2 项 |
| GET /api/v1/issuing/card_transaction_events | ListCardTransactionEvents（card_transaction_events.go） | card_id, remote_auth, transacted_at | transaction_date_time | | | | 【版本升级引起】字段改名见第三节 3.1 第 4 项；`card_id`、`remote_auth` 是本来就缺的 |
| GET /api/v1/issuing/card_transaction_events/{id} | GetCardTransactionEvent（card_transaction_events.go） | card_id, remote_auth, transacted_at | transaction_date_time | | | | 同上 |
| GET /api/v1/issuing/cardholders | ListCardholders（cardholder.go） | | employers | | | | |
| GET /api/v1/issuing/cardholders/{id} | GetCardholder（cardholder.go） | | employers | | | | |
| POST /api/v1/issuing/cardholders/{id}/update | UpdateCardholder（cardholder.go） | | employers | | email | | |
| POST /api/v1/issuing/cardholders/create | CreateCardholder（cardholder.go） | | employers | | request_id | | |
| GET /api/v1/issuing/cards | ListCards（card.go） | | name_on_card, authorization_controls, delivery_details, funding_source_id, metadata, program, is_personalized, form_factor, created_by, purpose, activate_on_issue, alert_settings, all_card_versions, card_version, client_data, issue_to, note, postal_address, primary_contact_details, request_id | | | | |
| GET /api/v1/issuing/cards/{id} | GetCard（card.go） | auto_close_date | issue_to | | | | |
| POST /api/v1/issuing/cards/{id}/activate | ActivateCard（card.go） | （整个返回值未定义结构） | | | | | |
| POST /api/v1/issuing/cards/{id}/update | UpdateCard（card.go） | auto_close_date | issue_to | | | | |
| POST /api/v1/issuing/cards/create | CreateCard（card.go） | auto_close_date | issue_to | auto_close_date | | | |
| GET /api/v1/issuing/transaction_disputes | ListTransactionDisputes（transaction_disputes.go） | additional_info, card_transaction_event_id | transaction_id | | | （查询参数 `transaction_id` 要删掉） | 【版本升级引起】见第三节 3.1 第 5 项 |
| GET /api/v1/issuing/transaction_disputes/{id} | GetTransactionDispute（transaction_disputes.go） | additional_info, card_transaction_event_id | transaction_id | | | | 【版本升级引起】同上 |
| POST /api/v1/issuing/transaction_disputes/{id}/cancel | CancelTransactionDispute（transaction_disputes.go） | additional_info, card_transaction_event_id | transaction_id | | | | 【版本升级引起】同上 |
| POST /api/v1/issuing/transaction_disputes/{id}/submit | SubmitTransactionDispute（transaction_disputes.go） | additional_info, card_transaction_event_id | transaction_id | | | | 【版本升级引起】同上 |
| POST /api/v1/issuing/transaction_disputes/{id}/update | UpdateTransactionDispute（transaction_disputes.go） | additional_info, card_transaction_event_id | transaction_id | additional_info | | | 【版本升级引起】同上 |
| POST /api/v1/issuing/transaction_disputes/create | CreateTransactionDispute（transaction_disputes.go） | additional_info, card_transaction_event_id | transaction_id | card_transaction_event_id（必填）, additional_info | request_id, transaction_id | | 【版本升级引起】同上 |
| GET /api/v1/issuing/transactions | ListTransactions（transaction.go） | card_transaction_data | lifecycle_id | | | （查询参数 `lifecycle_id` 要删掉） | 【版本升级引起】见第三节 3.2 第 2 项 |
| GET /api/v1/issuing/transactions/{id} | GetTransaction（transaction.go） | card_transaction_data | lifecycle_id | | | | 【版本升级引起】同上 |

### 5.7 支付收款模块 pa（37 个）

| 接口地址 | Go 函数（所在文件） | 接口返回里缺的字段 | 代码里多出的字段 | 请求里缺的字段 | 请求里多的字段 | 查询参数缺 | 备注 |
|------|------|------|------|------|------|------|------|
| GET /api/v1/pa/config/convertible_shopper_currencies | GetConvertibleShopperCurrencies（config.go） | （整个返回值未定义结构） | | | | | |
| GET /api/v1/pa/customers | ListCustomers（customer.go） | client_secret, request_id | | | | | |
| GET /api/v1/pa/customers/{id} | GetCustomer（customer.go） | client_secret, request_id | | | | | |
| POST /api/v1/pa/customers/{id}/update | UpdateCustomer（customer.go） | client_secret, request_id | | merchant_customer_id | | | |
| POST /api/v1/pa/customers/create | CreateCustomer（customer.go） | client_secret, request_id | | | | | |
| POST /api/v1/pa/customs_declarations/create | CreateCustomsDeclaration（customs_declarations.go） | | | | verification_department_code, verification_department_transaction_id | | |
| GET /api/v1/pa/funds_split_reversals/{id} | GetFundsSplitReversal（funds_split_reversals.go） | | updated_at | | | | |
| POST /api/v1/pa/funds_split_reversals/create | CreateFundsSplitReversal（funds_split_reversals.go） | | updated_at | | | | |
| GET /api/v1/pa/funds_splits/{id} | GetFundsSplit（funds_splits.go） | | updated_at | | | | |
| POST /api/v1/pa/funds_splits/create | CreateFundsSplit（funds_splits.go） | | updated_at | | | | |
| GET /api/v1/pa/payment_attempts | ListPaymentAttempts（payment_attempts.go） | acquirer_reference_number, agentic_payment_data, dcc_data, merchant_advice_code, payment_consent_id, provider_original_response_description, terminal_id | | | | | 【版本升级引起】`terminal_id` 涉及终端字段改名，见第三节 3.3 第 1 项 |
| GET /api/v1/pa/payment_attempts/{id} | GetPaymentAttempt（payment_attempts.go） | acquirer_reference_number, agentic_payment_data, dcc_data, merchant_advice_code, payment_consent_id, provider_original_response_description, terminal_id | | | | | 同上 |
| GET /api/v1/pa/payment_consents | ListPaymentConsents（payment_consents.go） | next_triggered_by, client_secret, connected_account_id, disable_reason, failure_reason, initial_payment_intent_id, mandate, merchant_trigger_reason, next_action, payment_method, terms_of_use | payment_method_id, next_trigger_date | | | | |
| GET /api/v1/pa/payment_consents/{id} | GetPaymentConsent（payment_consents.go） | （同上一行的 11 个字段） | payment_method_id, next_trigger_date | | | | |
| POST /api/v1/pa/payment_consents/create | CreatePaymentConsent（payment_consents.go） | （同上的 11 个字段） | payment_method_id, next_trigger_date | connected_account_id, merchant_trigger_reason, terms_of_use | payment_method_id | | |
| GET /api/v1/pa/payment_disputes | ListPaymentDisputes（payment_disputes.go） | ai_dispute_automation, connected_account_id, customer_id, issuer_documents | evidence | | | | |
| GET /api/v1/pa/payment_disputes/{id} | GetPaymentDispute（payment_disputes.go） | ai_dispute_automation, connected_account_id, customer_id, issuer_documents | evidence | | | | |
| GET /api/v1/pa/payment_intents | ListPaymentIntents（payment_intent.go） | cancellation_reason, cancelled_at, connected_account_id, conversion_quote_id, funds_split_data, invoice_id, merchant_category_code, merchant_website_url, metadata, order, payment_consent, payment_consent_id, payment_link_id, payment_method_options, return_url, risk_control_options, triggered_by（共 17 个） | original_amount, original_currency, payment_method | | | | |
| GET /api/v1/pa/payment_intents/{id} | GetPaymentIntent（payment_intent.go） | （同上一行的 17 个字段） | original_amount, original_currency, payment_method | | | | 【版本升级引起】终端字段改名涉及 |
| POST /api/v1/pa/payment_intents/{id}/cancel | CancelPaymentIntent（payment_intent.go） | （同上的 17 个字段） | original_amount, original_currency, payment_method | cancellation_reason | | | 【版本升级引起】同上 |
| POST /api/v1/pa/payment_intents/{id}/capture | CapturePaymentIntent（payment_intent.go） | （同上的 17 个字段） | original_amount, original_currency, payment_method | funds_split_data | metadata | | 【版本升级引起】同上 |
| POST /api/v1/pa/payment_intents/{id}/confirm | ConfirmPaymentIntent（payment_intent.go） | （同上的 17 个字段） | original_amount, original_currency, payment_method | agentic_payment_data, customer_id, device_data, external_recurring_data, funds_split_data, triggered_by | metadata, type, force_3ds, payment_link_id, surcharge, tip, customer_data, order, shipping, billing, additional_info | | 【版本升级引起】涉及删除 `three_ds` 节点和终端字段改名，见第三节 3.3 第 1、2 项 |
| POST /api/v1/pa/payment_intents/{id}/update | UpdatePaymentIntent（payment_intent.go） | （同上的 17 个字段） | original_amount, original_currency, payment_method | conversion_quote_id, customer, merchant_order_id, merchant_website_url | type, payment_method, payment_method_options, payment_consent_id, payment_link_id, surcharge, tip, payment_consent, customer_data, shipping, billing | | 【版本升级引起】同上 |
| POST /api/v1/pa/payment_intents/create | CreatePaymentIntent（payment_intent.go） | （同上的 17 个字段） | original_amount, original_currency, payment_method | connected_account_id, customer, device_data, external_recurring_data, funds_split_data, merchant_category_code, merchant_website_url, risk_control_options | type, payment_consent_id, payment_link_id, surcharge, tip, customer_data, shipping, billing | | 【版本升级引起】同上 |
| GET /api/v1/pa/payment_links | ListPaymentLinks（payment_link.go） | active, collectable_shopper_info, customer_id, default_currency, expires_at, latest_successful_payment_intent_id, reference, successful_payment_intent_count, supported_currencies, ui_options（共 10 个） | | | | | |
| GET /api/v1/pa/payment_links/{id} | GetPaymentLink（payment_link.go） | （同上一行的 10 个字段） | | | | | |
| POST /api/v1/pa/payment_links/create | CreatePaymentLink（payment_link.go） | （同上的 10 个字段） | | collectable_shopper_info, connected_account_id, customer_id, default_currency, expires_at, reference, supported_currencies, ui_options | request_id | | |
| GET /api/v1/pa/payment_methods | ListPaymentMethods（payment_method.go） | ach_direct_debit, applepay, bacs_direct_debit, becs_direct_debit, eft_direct_debit, googlepay, metadata, request_id, sepa_direct_debit（共 9 个） | | | | | |
| GET /api/v1/pa/payment_methods/{id} | GetPaymentMethod（payment_method.go） | （同上一行的 9 个字段） | | | | | |
| POST /api/v1/pa/payment_methods/{id}/disable | DisablePaymentMethod（payment_method.go） | （同上的 9 个字段） | | | | | |
| POST /api/v1/pa/payment_methods/{id}/update | UpdatePaymentMethod（payment_method.go） | （同上的 9 个字段） | | card | metadata, billing | | |
| POST /api/v1/pa/payment_methods/create | CreatePaymentMethod（payment_method.go） | （同上的 9 个字段） | | applepay, googlepay | | | |
| POST /api/v1/pa/pos/terminals/{id}/process_payment_intent | ProcessPaymentIntentInTerminal（terminals.go） | | | payment_method | | | |
| GET /api/v1/pa/reference/bin/lookup | LookupBin（pa_reference_data.go） | （整个返回值未定义结构） | | | | | |
| GET /api/v1/pa/refunds | ListRefunds（refund.go） | acquirer_reference_number, connected_account_id, failure_details | | | | | |
| GET /api/v1/pa/refunds/{id} | GetRefund（refund.go） | acquirer_reference_number, connected_account_id, failure_details | | | | | |
| POST /api/v1/pa/refunds/create | CreateRefund（refund.go） | acquirer_reference_number, connected_account_id, failure_details | | metadata, payment_attempt_id, reason | | | |

### 5.8 付款模块 payouts（16 个）

| 接口地址 | Go 函数（所在文件） | 接口返回里缺的字段 | 代码里多出的字段 | 请求里缺的字段 | 请求里多的字段 | 查询参数缺 | 备注 |
|------|------|------|------|------|------|------|------|
| POST /api/v1/batch_transfers/{id}/delete | DeleteBatchTransfer（batch_transfer.go） | （整个返回值未定义结构） | | | | | 【版本升级引起】资金对象的 `failure_details` 变更归入第三节 3.3 第 5 项 |
| GET /api/v1/beneficiaries | ListBeneficiaries（beneficiary.go） | | type, status | | | | |
| GET /api/v1/beneficiaries/{id} | GetBeneficiary（beneficiary.go） | | type, status | | | | |
| POST /api/v1/beneficiaries/{id}/delete | DeleteBeneficiary（beneficiary.go） | （整个返回值未定义结构） | | | | | |
| POST /api/v1/beneficiaries/{id}/update | UpdateBeneficiary（beneficiary.go） | | type, status | | request_id | | |
| POST /api/v1/beneficiaries/create | CreateBeneficiary（beneficiary.go） | | type, status | | request_id | | |
| POST /api/v1/beneficiaries/validate | ValidateBeneficiary（beneficiary.go） | （整个返回值未定义结构） | | | request_id | | |
| POST /api/v1/beneficiaries/verify_account | VerifyAccount（beneficiary.go） | code, details, message | valid, errors | entity_type, transfer_method, bank_details | request_id, beneficiary | | |
| POST /api/v1/beneficiary_api_schemas/generate | GenerateAPISchema（beneficiary.go） | （整个返回值未定义结构） | | provider | | | |
| POST /api/v1/beneficiary_form_schemas/generate | GenerateFormSchema（beneficiary.go） | （整个返回值未定义结构） | | provider | | | |
| GET /api/v1/transfers | ListTransfers（transfer.go） | failure | failure_reason, failure_type | | | | 【版本升级引起】见第三节 3.3 第 5 项 |
| GET /api/v1/transfers/{id} | GetTransfer（transfer.go） | failure | failure_reason, failure_type | | | | 【版本升级引起】同上 |
| POST /api/v1/transfers/{id}/cancel | CancelTransfer（transfer.go） | （整个返回值未定义结构） | | | | | |
| POST /api/v1/transfers/{id}/confirm_funding | ConfirmTransferFunding（transfer.go） | failure | failure_reason, failure_type | | | | 【版本升级引起】同上 |
| POST /api/v1/transfers/create | CreateTransfer（transfer.go） | failure | failure_reason, failure_type | | | | 【版本升级引起】同上 |
| POST /api/v1/transfers/validate | ValidateTransfer（transfer.go） | （整个返回值未定义结构） | | client_data, lock_rate_on_create | | | |

### 5.9 风控模块 risk（2 个）

| 接口地址 | Go 函数（所在文件） | 接口返回里缺的字段 | 代码里多出的字段 | 请求里缺的字段 | 请求里多的字段 | 查询参数缺 | 备注 |
|------|------|------|------|------|------|------|------|
| POST /api/v1/sellers/{id}/deactivate | DeactivateSeller（seller.go） | | details | | | | |
| POST /api/v1/sellers/create | CreateSeller（seller.go） | | details | | request_id | | |

### 5.10 商户账户模块 scale（21 个）

> 说明： 账户相关 9 行的"缺/多"字段完全相同，已在第一行全部列出，后面 8 行用"（同上）"表示。

| 接口地址 | Go 函数（所在文件） | 接口返回里缺的字段 | 代码里多出的字段 | 请求里缺的字段 | 请求里多的字段 | 查询参数缺 | 备注 |
|------|------|------|------|------|------|------|------|
| GET /api/v1/account | GetCurrentAccount（account.go） | customer_agreements, identifier, next_action, nickname, reactivate_details, requirements, suspend_details, view_type | email, legal_entity_id, legal_entity_type, account_type, business_details, individual_details, updated_at, kyc_status, kyc_documents, bank_accounts, settings, business_person_details, trustee_details, store_details | | | | |
| GET /api/v1/accounts | ListAccounts（account.go） | （同上） | （同上） | | | （`account_status` 过滤参数要支持新值 DORMANT、CLOSED） | 【版本升级引起】见第三节 3.1 第 1 项 |
| GET /api/v1/accounts/{id} | GetAccount（account.go） | （同上） | （同上） | | | | 【版本升级引起】同上 |
| POST /api/v1/accounts/{id}/reactivate | ReactivateAccount（account.go） | （同上） | （同上） | | | | |
| POST /api/v1/accounts/{id}/submit | SubmitAccount（account.go） | （同上） | （同上） | | | | |
| POST /api/v1/accounts/{id}/suspend | SuspendAccount（account.go） | （同上） | （同上） | | | | |
| POST /api/v1/accounts/{id}/terms_and_conditions/agree | AgreeToTermsAndConditions（account.go） | （同上） | （同上） | | | | |
| POST /api/v1/accounts/{id}/update | UpdateAccount（account.go） | （同上） | （同上） | metadata, nickname | business_details, individual_details, primary_contact, business_person_details, store_details | | 【版本升级引起】地址国家代码必填，见第三节 3.2 第 1 项 |
| POST /api/v1/accounts/create | CreateAccount（account.go） | （同上） | （同上） | customer_agreements, identifier, nickname | request_id, email, account_type, business_details, individual_details, store_details | | 【版本升级引起】同上 |
| GET /api/v1/charges | ListCharges（charges.go） | | description | | | | |
| GET /api/v1/charges/{id} | GetCharge（charges.go） | | description | | | | |
| POST /api/v1/charges/create | CreateCharge（charges.go） | | description | | description | | |
| GET /api/v1/connected_account_transfers | ListConnectedAccountTransfers（connected_account_transfers.go） | | description | | | | |
| GET /api/v1/connected_account_transfers/{id} | GetConnectedAccountTransfer（connected_account_transfers.go） | | description | | | | |
| POST /api/v1/connected_account_transfers/create | CreateConnectedAccountTransfer（connected_account_transfers.go） | | description | | description | | |
| GET /api/v1/platform_liquidity_programs/{id} | GetProgram（platform_liquidity_programs.go） | supported_connected_account_regions | | | | | |
| POST /api/v1/platform_liquidity_programs/{id}/deposit | DepositFunds（platform_liquidity_programs.go） | supported_connected_account_regions | | | | | |
| POST /api/v1/platform_liquidity_programs/{id}/withdraw | WithdrawFunds（platform_liquidity_programs.go） | supported_connected_account_regions | | | | | |
| GET /api/v1/psp_settlement_deposits | ListPSPSettlementDeposits（psp_settlement_deposits.go） | amount, currency, deposit_id, deposited_at, global_account_id, holding_account_id, payer, psp_settlement_intent_id, reference, requirements, status（官方文档把分页包裹字段也写在最外层，展示方式特殊，见第八节 8.1） | items, page_after, page_before | | | | |
| POST /api/v1/psp_settlement_intents/{id}/update | UpdatePSPSettlementIntent（psp_settlement_intents.go） | | | request_id | | | |
| GET /api/v1/psp_settlement_splits | ListPSPSettlementSplits（psp_settlement_splits.go） | has_more | page_after, page_before | | | from_created_at, global_account_id, holding_account_id, identifier, page_num, psp_settlement_intent_id, settlement_type, status, target_account_id, to_created_at | |

### 5.11 模拟模块 simulation（26 个，仅沙箱环境使用）

| 接口地址 | Go 函数（所在文件） | 接口返回里缺的字段 | 代码里多出的字段 | 请求里缺的字段 | 请求里多的字段 | 查询参数缺 | 备注 |
|------|------|------|------|------|------|------|------|
| POST /api/v1/simulation/account/amendments/{修正案编号}/approve | SimulateAccountAmendmentApprove（accounts.go） | （整个返回值未定义结构） | | | | | |
| POST /api/v1/simulation/account/amendments/{修正案编号}/reject | SimulateAccountAmendmentReject（accounts.go） | （整个返回值未定义结构） | | | | | |
| POST /api/v1/simulation/accounts/{账户编号}/update_status | SimulateAccountUpdateStatus（accounts.go） | （整个返回值未定义结构） | | | | | |
| POST /api/v1/simulation/billing/payment_sources/{编号}/fail_next_autocharge | SimulateBillingFailNextAutocharge（billing.go） | （整个返回值未定义结构） | | | | | |
| POST /api/v1/simulation/deposits/{存款编号}/reject | SimulateDirectDebitReject（deposits.go） | （整个返回值未定义结构） | | | | | |
| POST /api/v1/simulation/deposits/{存款编号}/reverse | SimulateDirectDebitReverse（deposits.go） | （整个返回值未定义结构） | | | | | |
| POST /api/v1/simulation/deposits/{存款编号}/settle | SimulateDirectDebitSettle（deposits.go） | （整个返回值未定义结构） | | | | | |
| POST /api/v1/simulation/issuing/card_transaction_lifecycles/{编号}/capture | SimulateIssuingTransactionCapture（issuing.go） | card_transaction_event_id, card_transaction_id, card_transaction_lifecycle_id, process_result, subtype, transacted_at, type, updated_at（共 8 个） | transaction_id, transaction_type, status, posted_date, transaction_date（共 5 个） | | | | 【版本升级引起】见第三节 3.1 第 6 项 |
| POST /api/v1/simulation/issuing/card_transaction_lifecycles/{编号}/reverse | SimulateIssuingTransactionReverse（issuing.go） | （同上一行的 8 个字段） | （同上一行的 5 个字段） | | | | 【版本升级引起】同上 |
| POST /api/v1/simulation/issuing/cardholders/{编号}/pass_review | SimulateIssuingCardholderPassReview（issuing.go） | （整个返回值未定义结构） | | | | | |
| POST /api/v1/simulation/issuing/create | SimulateIssuingTransactionCreate（issuing.go） | （同上的 8 个字段） | （同上的 5 个字段） | card_transaction_lifecycle_id | transaction_id | | 【版本升级引起】同上 |
| POST /api/v1/simulation/issuing/refund | SimulateIssuingTransactionRefund（issuing.go） | （同上的 8 个字段） | （同上的 5 个字段） | card_transaction_lifecycle_id | transaction_id | | 【版本升级引起】同上 |
| POST /api/v1/simulation/issuing/threeds/notify | SimulateIssuingThreedsNotify（issuing.go） | （整个返回值未定义结构） | | | | | |
| POST /api/v1/simulation/linked_accounts/{编号}/fail_microdeposits | SimulateLinkedAccountFailMicrodeposits（linked_accounts.go） | （整个返回值未定义结构） | | | | | |
| POST /api/v1/simulation/linked_accounts/{编号}/mandate/accept | SimulateLinkedAccountMandateAccept（linked_accounts.go） | （整个返回值未定义结构） | | | | | |
| POST /api/v1/simulation/linked_accounts/{编号}/mandate/cancel | SimulateLinkedAccountMandateCancel（linked_accounts.go） | （整个返回值未定义结构） | | | | | |
| POST /api/v1/simulation/linked_accounts/{编号}/mandate/reject | SimulateLinkedAccountMandateReject（linked_accounts.go） | （整个返回值未定义结构） | | | | | |
| POST /api/v1/simulation/pa/pos/terminals/confirm_payment_intent | SimulateTerminalConfirmPaymentIntent（terminals.go） | （整个返回值未定义结构） | | payment_scenario_name, terminal_id | payment_intent_id, scenario_id | | |
| POST /api/v1/simulation/pa/pos/terminals/generate_activation_code | SimulateTerminalGenerateActivationCode（terminals.go） | （整个返回值未定义结构） | | （整个请求未定义结构） | | | |
| POST /api/v1/simulation/pa/pos/terminals/turn_off | SimulateTerminalTurnOff（terminals.go） | （整个返回值未定义结构） | | （整个请求未定义结构） | | | |
| POST /api/v1/simulation/pa/pos/terminals/turn_on | SimulateTerminalTurnOn（terminals.go） | （整个返回值未定义结构） | | （整个请求未定义结构） | | | |
| POST /api/v1/simulation/pa/shopper_actions/{动作} | SimulateShopperAction（payments.go） | （整个返回值未定义结构） | | | | | |
| POST /api/v1/simulation/rfis/{编号}/close | SimulateRFIClose（rfis.go） | （整个返回值未定义结构） | | | | | |
| POST /api/v1/simulation/rfis/{编号}/follow_up | SimulateRFIFollowUp（rfis.go） | （整个返回值未定义结构） | | （整个请求未定义结构） | | | |
| POST /api/v1/simulation/rfis/create | SimulateRFICreate（rfis.go） | （整个返回值未定义结构） | | | | | |
| POST /api/v1/simulation/transfers/{id}/transition | SimulateTransferTransition（transfers.go） | application_fee_options | | | | | |

### 5.12 费用模块 spend（11 个）

| 接口地址 | Go 函数（所在文件） | 接口返回里缺的字段 | 代码里多出的字段 | 请求里缺的字段 | 请求里多的字段 | 查询参数缺 | 备注 |
|------|------|------|------|------|------|------|------|
| GET /api/v1/spend/bills | ListBills（bill.go） | | | | | page_size, from_updated_at, to_updated_at | |
| GET /api/v1/spend/expenses | ListExpenses（expense.go） | | | | | page_size, card_transaction, card_type | 【版本升级引起】`card_type`、`card_transaction` 见第三节 3.1 第 3 项 |
| GET /api/v1/spend/expenses/{id} | GetExpense（expense.go） | card_type, attendees, invoice_number | | | | | 【版本升级引起】见第三节 3.1 第 3 项 |
| POST /api/v1/spend/expenses/{id}/sync | SyncExpense（expense.go） | card_type, attendees, invoice_number | | | | | 【版本升级引起】同上 |
| GET /api/v1/spend/purchase_orders | ListPurchaseOrders（purchase_order.go） | | | | | page_size, from_updated_at, to_updated_at, external_id | |
| POST /api/v1/spend/purchase_orders/create | CreatePurchaseOrder（purchase_order.go） | | | attachments | | | 【版本升级引起】会计字段换新，见第三节 3.1 第 2 项 |
| GET /api/v1/spend/reimbursement_reports | ListReimbursementReports（reimbursement.go） | | | | | page_size | |
| GET /api/v1/spend/reimbursement_reports/{id} | GetReimbursementReport（reimbursement.go） | | accounting_field_selections | | | | |
| POST /api/v1/spend/reimbursement_reports/{id}/mark_as_paid | MarkReimbursementReportAsPaid（reimbursement.go） | | accounting_field_selections | | | | |
| GET /api/v1/spend/vendors | ListVendors（vendor.go） | | | | | page_size, from_updated_at, to_updated_at | |
| POST /api/v1/spend/vendors/create | CreateVendor（vendor.go） | | | attachments | | | |

### 5.13 辅助模块 supporting（1 个）

| 接口地址 | Go 函数（所在文件） | 接口返回里缺的字段 | 代码里多出的字段 | 请求里缺的字段 | 请求里多的字段 | 查询参数缺 | 备注 |
|------|------|------|------|------|------|------|------|
| POST /api/v1/files/upload | UploadFile（file.go） | | | file, purpose | | | |

### 5.14 嵌套字段逐层比对结果（2243 条差异）

上面的表只比了最外层字段。我们还把"字段里面套对象、对象里面再套字段"的每一层都比了一遍：

- **比对方法**： 把官方文档的字段列表按缩进层级还原成树状结构，把 Go 结构体按类型引用一层层展开，然后在每一层做"一个字段不多、一个字段不少"的比对；
- **覆盖范围**： 335 个接口调用里配对成功 334 个（包括第八节 8.3 的 9 个特殊拼接地址的接口和全部地址搬家的接口；唯一没配上的就是官方文档已删除的那个查询银行明细接口）；
- **完整明细**： `temp/nested-diff.md`（按模块、按函数分组，每条带完整字段路径，例如"响应.支付方式.银行卡.终端信息.终端编号"）；程序可读版本在 `temp/nested-diff.json`。

**差异类型分布**

| 差异类型 | 条数 | 意思 | 要做的事 |
|------|------|------|------|
| 文档有、代码没有 | 1244 | 嵌套层里代码缺字段 | 按明细逐条补 |
| 代码有、文档没有 | 884 | 可能是当初按真实返回数据加的（官方文档写得晚），也可能是废弃字段 | 先用沙箱环境实测，再决定保留还是删除 |
| 代码用万能类型、文档有完整定义 | 115 | 这些地方文档写明了子字段结构，但代码用 `map[string]any` 接收 | 改成结构体（正好和第六节清单互相印证） |
| 类型冲突 / 文档缺定义 | 0 | 没有发现 | 官方文档凡是标注"对象"的地方都列出了子字段，文档质量良好 |

**按模块分布**: 支付收款 616 ｜ 商户账户 511 ｜ 账单 341 ｜ 发卡 282 ｜ 付款 182 ｜ 核心资源 155 ｜ 模拟 82 ｜ 费用 49 ｜ 风控 11 ｜ 财务 9 ｜ 账户能力 3 ｜ 辅助 2

**人工抽查确认过的例子**（每一条都翻过官方原文核实，不是只看程序输出）：

1. 创建卡交易争议： 程序报了恰好 7 条——请求缺必填的 `card_transaction_event_id`、请求和返回都该删 `transaction_id`、缺 `additional_info`、多 `request_id`——和第三节 3.1 第 5 项完全对得上；
2. 查询结算报表： 恰好 4 条——缺 `settlement_id` 和 `report_status`、该删 `id` 和查询参数 `version`——和第三节 3.3 第 4 项完全对得上；
3. 查询单个收款人： 收款人银行信息下，代码多 `branch_code`（支行代码）、`city`（城市）、`country_code`（国家代码）三个字段。原因是银行信息字段随付款方式变化，官方文档只列公共子集，我们的代码是按真实返回数据取并集写的——**倾向保留**，等沙箱环境实测后定论；
4. 查询持卡人： `employers`（雇主信息）字段官方文档是嵌在 `individual`（个人详情）里面的，我们代码放在了顶层——属于层级放错位置，要移进 `individual` 子结构。

**万能类型出现最多的嵌套位置**（改成结构体的优先目标）: `beneficiary.additional_info`(12 处) ｜ `additional_info`(11 处) ｜ `latest_payment_attempt`(6 处) ｜ `requirements`(5 处) ｜ `supported_features` 和 `required_features`(共 8 处) ｜ `alert_settings`(4 处) ｜ `authorization_controls.transaction_limits`(4 处) ｜ `items.fee_details`(3 处) ｜ `primary_contact_details`(3 处) ｜ `remote_call_config` 和 `remote_provisioning_config`(共 6 处)

---

## 六、第三优先级：把用万能类型的地方改成结构体

**问题**： 代码里有不少地方用 `map[string]any`（万能键值容器）接收或发送数据。这样虽然不会报错，但调用方取字段得手写字符串键名，拼错了编译器也不会提醒。**只要官方文档明确定义了字段结构，就应该定义对应的结构体**。

### 6.1 结构体字段级别的万能类型（文档有明确定义，应改结构体）

全代码共 160 处用了万能类型，扣除以下两类正当场景后，需要修改的清单如下。

**可以保留万能类型、不用改的**（官方定义就是自由键值对）：
- 各个资源里的 `metadata` 字段（官方允许最多 50 个自定义键值对）；
- `billing/usage_event.go` 里的 `Properties`（自由属性）；
- 回调解析的泛型辅助函数 `UnmarshalData`。

**要改成结构体的**：

| 代码位置 | 字段 | 官方文档情况 | 要做的事 |
|---------|------|--------------|----------|
| `core/global_account.go` 第 116、128 行 | `SupportedFeatures`、`RequiredFeatures`（万能类型切片） | 文档有固定结构 | 定义结构体切片 |
| `core/global_account.go` 第 222 行 | 查询银行明细整个返回值是万能类型 | 文档页面已删除 | 先确认这个接口还存不存在（见第八节 8.1），再决定 |
| `core/deposit.go` 第 63 行 | `BankAccount` | 文档有结构 | 定义结构体 |
| `payouts/beneficiary.go` 第 165、219 行 | `AdditionalInfo` | 文档有结构 | 定义结构体 |
| `payouts/beneficiary.go` 第 294 行、`payouts/batch_transfer.go` 第 114 行 | `Errors`（万能类型切片） | 文档有结构 | 定义结构体切片 |
| `payouts/batch_transfer.go` 第 112 行 | `TransferDraft` | 文档有结构 | 定义结构体 |
| `scale/account.go` 第 140 至 152 行 | `KYCDocuments`、`BankAccounts`、`Settings`、`Metadata`（此处并非自由键值对）、`BusinessPersonDetails`、`TrusteeDetails`、`StoreDetails` | 文档有结构（部分嵌套在 `account_details` 里） | 逐个定义结构体 |
| `pa/payment_intent.go` 第 381、452、455、457 行 | `NextAction.Data`、`PaymentMethod`、`LatestPaymentAttempt`、`AdditionalInfo` | 文档有完整定义（支付方式对象按渠道有很多子结构，工作量最大） | 定义结构体，可按渠道分批做 |
| `pa/payment_attempts.go` 第 23、40、66、68 行 | `Details`、`PaymentMethod`、`AuthenticationData`、`PaymentMethodOptions` | 文档有定义 | 定义结构体 |
| `pa/payment_disputes.go` 第 23、53 至 59 行 | `Reason`、`Evidence`、`AcceptDetails`、`ChallengeDetails`、`Refunds` | 文档有定义 | 定义结构体 |
| `issuing/card.go` 第 115、126、227、230、236、251 行 | `TransactionLimits`、`Address`、`AlertSettings`、`AllCardVersions`、`ClientData`、`PrimaryContactDetails` | 文档有定义 | 定义结构体 |
| `issuing/card.go` 第 340 行 | 更新卡片接口的请求参数直接收万能类型 | 文档有定义 | 新建更新卡片请求结构体 |
| `issuing/authorization.go` 第 76、85、100 行；`issuing/transaction.go` 第 50、59、80 行；`issuing/card_transaction_events.go` 第 104、110、119、140 行 | `ClientData`、`FeeDetails`、`RiskDetails`、`ConversionDetails`、`DigitalWalletToken` | 文档有定义 | 定义结构体 |
| `issuing/config.go` 第 23 至 32、55 至 61 行 | `RemoteAuthSettings` 等 7 个万能类型字段 | 文档有定义 | 定义结构体 |
| `issuing/digital_wallet_tokens.go` 第 61、76 行 | `DeviceInformation`、`RiskInformation` | 文档有定义 | 定义结构体 |
| `issuing/cardholder.go` 第 158 行 | `Employers`（万能类型切片） | 文档有定义 | 定义结构体切片 |
| `webhook/events/spend.go` 第 87、100、178 行 | `AccountingFieldSelections`（万能类型切片） | 2026-08-21 版明确包含 `type`、`source_id`、`field_id` 等 | 定义结构体（和第三节 3.1 第 2 项相关） |
| `webhook/events/online_payments.go` 第 304 行 | `DSData` | 文档示例只写了空对象 `{}`，没有列字段 | 暂时保留万能类型，注释写明原因 |
| `simulation/terminals.go`、`simulation/rfis.go` | 多个请求和返回用万能类型 | 文档有定义 | 随 6.2 一并改成结构体 |

### 6.2 接口级别的万能类型（52 个接口整体没定义结构）

这些接口的返回值或请求体整个用 `map[string]any`，和"能定义结构体就不用万能类型"的目标冲突。官方文档都有完整的字段定义，应该逐个补结构体。

- 完整 52 条清单在 `temp/diff-report.json`（`resp_raw`、`body_raw` 为真的条目）；
- 分布： 模拟模块 21、账单模块 16、付款模块 7、核心资源 3、支付收款 2、财务 1、发卡 1、确认函 1；
- 建议顺序： 账单的列表接口（跟第四节地址搬家一起改）→ 付款的校验、取消、表单生成类 → 模拟模块（只在沙箱环境用，可以最后做）。

---

## 七、第三优先级：官方有、我们代码里还没有的接口（125 个）

> **✅ 本节已按文档端点全部实现（2026-11-22，阶段 5，方法总数 334→453）**：清单为估算数，实际按本地文档逐页核对后共实现 **119 个新方法**（部分条目数与原估不符，例如收银台会话实际 5 个端点、收款人税务档案实际 9 个端点、报销实际 7 个端点）；唯一未实现的是 **authentication 2 个**——`api_access_token/login` 由 SDK 认证层内部使用（`auth.go`，无需对外暴露），`embedded_components/authorize` 为嵌入式组件授权（需前端组件配合，暂不开放）。实施批次与实测发现见 8.5 节第 12-17 条。

完整清单在 `temp/true-missing-keys.txt`；每个接口对应的本地文档文件在 `temp/_doc_refs.md` 最后一段表格里（也可按第十一节的目录规则直接拼路径）。下表按业务对象分组，第三列列的是接口的操作名（英文保持原样，因为要用它拼官方文档地址；括号里给了中文解释）。**实现这些接口时请直接读本地文档文件，不要重新联网抓取。**

| 业务对象 | 数量 | 缺的接口 | 说明 |
|-----------|------|----------|------|
| 收银台会话 checkout_sessions | 6 | 创建 / 查询单个 / 查询列表 / 更新 / 取消 | **全新产品线**（官方托管的收银台页面） |
| 费用 expenses | 4 | 修改 / 添加明细行 / 更新明细行 / 删除明细行 | 其中"修改"是 2026-08-21 新增的，见第三节 3.1 第 3 项 |
| 报销 reimbursements | 5 | 报销单和转账的查询、列表、同步、标记已付系列 | 现有报销结构需要一起对齐 |
| 会计数据 accounting | 16 | 会计字段、会计字段值、总账科目、税码的增删改查 | 费用模块的会计数据管理 |
| 电子发票 e_invoicing_documents | 2 | 查询列表 / 查询单个 | 新业务对象 |
| 价目表 rate_cards | 8 | 创建、更新、查询、版本、明细项系列 | 新业务对象 |
| 账单其他 | 5 | 账单客户的银行转账说明、发票明细行分组、发票立即支付等 | |
| 全球账户 global_accounts | 7 | 别名系列 5 个、授权系列 2 个、生成流水证明函 | 新能力 |
| 关联账户 linked_accounts | 8 | 授权、完成授权、确认、暂停、验证小额打款、授权书、余额、刷新 | 新能力 |
| 卡片档案 card_profiles | 2 | 查询列表 / 查询单个 | |
| 卡交易 card_transactions | 3 | 查询列表 / 查询单个 | 官方三层卡交易模型的中间层 |
| 卡片 cards | 1 | 数字钱包令牌预置（provision_digital_token） | |
| 数字钱包令牌 digital_wallet_tokens | 1 | 生命周期管理 | |
| 支付意向 payment_intents | 2 | 继续确认（confirm_continue）、追加授权（increment_authorization） | **核心支付流程的缺口** |
| 支付授权 payment_consents | 4 | 验证、继续验证、更新、停用 | 核心订阅流程的缺口 |
| 支付争议 payment_disputes | 4 | 接受、抗辩、更新、查询关联支付意向 | 争议处理缺口 |
| 支付链接 payment_links | 4 | 更新、启用、停用、通知买家 | |
| 客户 customers | 1 | 生成客户端密钥（generate_client_secret） | |
| 客户余额交易 customer_balance_transactions | 1 | 查询单个 | |
| 资金拆分 funds_splits | 1 | 释放（release） | |
| 收款人税务档案 beneficiary_tax_profiles | 6 | 创建、查询、修正案、版本、下载系列 | |
| 收款人税务报表 beneficiary_tax_statements | 2 | 提交、下载 | |
| 收款人 beneficiaries | 1 | 查询支持的金融机构列表 | |
| 风控报表 risk_reports | 2 | 生成、查询 | |
| 商户账户 accounts | 3 | 修正案的创建和查询、钱包信息 | |
| 账户注销 offboardings | 2 | 查询列表 / 查询单个 | |
| 平台流动性计划 program_spending_accounts | 3 | 创建、查询、调整额度 | |
| 安全审计日志 | 1 | 查询安全审计日志 | |
| 参考数据 reference_data | 6 | 行业类目、无效兑换日期、订单商品配额等 | |
| 模拟模块 offboardings | 2 | 取消、完成 | 仅沙箱环境 |
| 登录 authentication | 2 | 登录、嵌入式组件授权 | 登录接口内部已经在用；授权接口没有对外开放 |
| 汇率 rates | 1 | 查询当前汇率 | 代码里已有对应方法（见第八节 8.3），只是没有按标准地址封装 |

---

## 八、第四优先级：文档本身的问题和需要实测确认的疑点

### 8.1 官方文档的问题（3 项）

1. **查询全球账户银行明细接口**（`GET /api/v1/global_accounts/{id}/bank_details`）: 新旧两个版本的文档里都没有这个页面（下载时官方服务器返回 404 不存在）。我们的代码 `core/global_account.go` 第 222 行还在调用它。要做的事： 向官方确认这个接口是否已下线；如果下线了，在我们的代码上标注"已废弃"；
2. **查询收单机构结算存款接口**（`GET /api/v1/psp_settlement_deposits`）: 文档把分页包裹字段和数据字段都写在最外层，展示方式和其他列表页不一致，可能是文档笔误。复核时以沙箱环境实测为准；
   **✅ 已实测落定（2026-11-22，探针 `temp/_scripts/psp_deposits_probe`）**： 真实信封为 `{"has_more", "items"}` 标准分页结构，文档平铺展示确系笔误；SDK 结构已按实测补 `HasMore` 字段；
3. 官网文档的侧边栏目录会漏掉一些资源（实测漏了费用模块、批量转账、账户能力），下载脚本里已经手工补全。以后刷新文档以 `temp/_scripts/download_docs.ps1` 里的清单为准。

### 8.2 代码里有、文档里没有的字段（要用真实环境确认后再定）

项目的方法论是"以真实接口返回为准修复代码，不盲信可能滞后的文档"。所以下面这些"代码多出来的字段"不能直接删，要在沙箱环境实际调用一次，看返回里到底有没有：

- 支付收款模块： 支付意向的 `original_amount`、`original_currency`、顶层 `payment_method`；支付授权的 `payment_method_id`、`next_trigger_date`；确认、更新、请款请求里的 `metadata`、`type`、`force_3ds`、`surcharge`、`tip`、`order`、`shipping`、`billing` 等；
- 发卡模块： 持卡人的 `employers`（已核实是层级放错，要移进 `individual` 里，见 5.14）；卡片的 `issue_to`、`name_on_card` 等 19 个列表返回字段；
- 核心资源模块： 全球账户的 `currency`、`bank_name`、`bank_swift_code`、`created_at`、`updated_at`；关联账户的 `account_name`、`currency`、`mandate`、`plaid`、`truelayer`、`egiro`；
- 商户账户模块： 账户返回的 `email`、`kyc_status` 等 14 个字段（推测文档把它们挪进了 `account_details` 嵌套对象里，而我们的代码是平铺的——需要按文档的嵌套结构调整）；
- 付款模块： 收款人的 `type`、`status`；卖家的 `details`；收费和关联账户转账的 `description`；
- 账单模块： 预览贷记单的 10 个字段；
- 账户能力模块： 启用接口返回的 6 个字段。

### 8.3 用变量拼接地址的 9 个接口（已人工配对完成）

有 9 个函数的请求地址是用变量拼出来的，自动比对程序认不出它们对应哪个文档页。已经逐个手工配对好并纳入了 5.14 节的嵌套比对（差异已计入总数）。这 9 个接口对应的本地文档文件路径见第十一节 11.2 的表格：

| 代码函数 | 对应的官方文档页 |
|----------|------------------|
| 查询当前汇率 GetRates | transactional_fx/rates/current |
| 查询支付方式类型 GetPaymentMethodTypes | payments/config/payment_method_types |
| 查询银行列表 GetBanks | payments/config/banks |
| 查询资金拆分列表 ListFundsSplits | payments/funds_splits/list |
| 查询资金拆分撤销列表 ListFundsSplitReversals | payments/funds_split_reversals/list |
| 查询结算记录列表 ListSettlementRecords | payments/settlement_records/list |
| 查询终端列表 ListTerminals | payments/terminals/list |
| 查询支持的金融机构 GetSupportedFinancialInstitutions | payouts/beneficiaries/supported_financial_institutions |
| 查询账单交易列表 ListBillingTransactions | billing/billing_transactions/list |

### 8.4 官方文档正确性检查结论

- 新旧两个版本的文档逐字段对比出 84 条差异，和官方变更日志**逐条吻合**（版本之间自洽）；
- 嵌套比对中没有发现"文档标注为对象却不列子字段"或"文档和代码类型冲突"的情况——**官方文档质量良好**；
- 发现的文档问题只有第八节 8.1 里的 2 项。

### 8.5 版本同步实施勘误与实测发现（2026-11-21，变更 sync-api-version-2026-08-21）

| 序号 | 发现 | 处理 |
|------|------|------|
| 1 | 3.3-5 所述"资金对象里的 `failure_reason` 改名为 `failure_details`"系**误读**：双版本文档中 `funding.failure_reason`（字符串）始终存在，`failure_details`（对象，含 code/iso_code/provider_failure_details）为并存字段；真正变更只有**顶层** `failure_reason`+`failure_type` 合并为 `failure` 对象 | 顶层已按文档改为 `Failure`+`FailureDetails`（details 内嵌 type/reason_codes）；`funding` 两字段未动，`failure_details` 对象补齐归入第五节字段回填 |
| 2 | 3.3-5 所述批量转账同款替换系误读：批量转账响应**两个版本都没有顶层 failure 字段**，`batch_transfer.go` 的 `FailureReason` 位于资金对象内、对应官方保留的 `funding.failure_reason` | 无需改动 |
| 3 | 3.2-2 所列 `webhook/events/issuing.go:217` 删 `lifecycle_id` 系误推：该处是 `issuing.card_transaction_lifecycle.*` 事件数据结构，`lifecycle_id` 是事件主键，官方变更日志未删；11 个新增 `card_transaction_data` 的事件实为 transaction.succeeded/failed 共用结构 + 9 个争议事件共用结构 | 按变更日志精确清单实施，lifecycle 事件结构保留原样 |
| 4 | 官方 webhook 载荷示例页（listen-for-webhook-events）的 issuing 数据段**未更新**出 `card_transaction_data`（文档站滞后于变更日志） | 示例页已补下载到 `temp/docs/_meta/webhook-examples/`；该对象字段按变更日志定义实施并验证 |
| 5 | ~~`simulation/deposits.go` 的 `CreateTime` 建模为 `int64`，但**双版本文档均为字符串时间戳**（预存错建，违反项目"时间戳一律 string"规则）；沙箱实测返回字符串导致解析失败（旧版本同样失败）~~ **已修复**（int64→string，随测试策略第三轮修正落地，模拟入账测试恢复） | 已完成 |
| 6 | 测试策略（用户指示，经三轮修正定稿）：**API 已被生命周期测试覆盖则不设独立测试（可集成的步骤并入生命周期）；未被生命周期覆盖的 API 必须有独立测试**。最终形态：15 包 354 个 API 方法全覆盖（程序核对零缺口）；持卡人删除、发票/信用票据/计量/结账子资源操作、用法事件撤销、报表创建、全球账户建改删、存款与关联账户创建、转账列表、账户提交/暂停/激活/条款、PSP 意向更新提交取消、兑换修正报价与查询、文件上传、支付方式更新、卡片更新等全部并入对应生命周期测试；BIN 查询与全球账户收款信息查询两个查询型接口保留独立测试；顺带修复 `simulation/deposits.go` 的 `create_time` 预存错建（int64→string，双版本文档背书）使模拟入账测试恢复；纯本地逻辑测试（验签/解码/序列化）维持删除 | `go test ./...` 15 包全绿、lint 0 issues |
| 7 | **4xx 全量审计（2026-11-22，用户指出"测试跑完不等于写对了"）**：verbose 日志实测共 63 个被软路径吞掉的 4xx，逐个溯源后分三类处置——(A) **SDK 缺陷 6 处已修复**：① `client.go` GET 请求结构体被当作请求体丢弃（28 个列表接口查询参数全部静默失效，测试靠默认值假绿；改为统一序列化为查询参数）② `core.CreateGlobalAccountRequest` 缺必填 `required_features` 且带不存在的 `currency`/`account_type` 字段 ③ 幽灵端点 `GetGlobalAccountBankDetails`（`/bank_details` 双版本文档均不存在，永远 404，已删除；收款信息内嵌于账户对象）④ `payouts.VerifyAccountRequest` 嵌套结构错误（官方为扁平 body）+ 响应结构 `{code,details,message}` 对不上 ⑤ `payouts.GetSupportedFinancialInstitutions` 路径错误（应为 `/beneficiary_form_schemas/supported_financial_institutions`）且查询参数全错（官方必填 `account_currency`/`bank_country_code`/`entity_type`/`transfer_method`）⑥ `pa.UpdatePaymentMethodRequest` 缺必填 `card` 容器；另 `simulation/terminals.go` 四个端点请求字段全错（`confirm_payment_intent` 应为 `payment_scenario_name`+`terminal_id`；`turn_on/off` 缺 `terminal_id`；`generate_activation_code` 缺 `request_id` 且丢弃返回的激活码）；`core.ListDeposits` 响应建模为裸切片（实际 `{has_more,items}`，已改 `sdk.ListResult`）+ `page_num` 的 `omitempty` 吞掉 0 值（存款列表要求 page_num/page_size 成对）；文件上传实为独立域名 `files.sandbox.airwallex.com`（新增 `WithFilesBaseURL`+`WithRequestFormFile`/`WithRequestFormField`，按环境自动推导）(B) **测试缺陷已修复**（发票先付款后作废的非法顺序、preview 缺订阅项、关联账户 entity_type 非法值、存款假资金源、终端伪造激活码→现走模拟生成真实激活码、持卡人 PENDING 状态未过审核就更新、平台报告非法枚举 SETTLEMENT、资金分账假 source_id、LookupBin 传 6 位 BIN 而非完整 PAN、结算日期格式应为 date 等）(C) **沙箱确实未开通的能力改为显式断言**（billing 5 类 401、spend 5 类 401、Seller 403、Scale 子账户/ PSP 持仓、发卡类型、Apple Pay 域名验证、Linked Accounts 集成清单等，全部断言精确错误码） | 剩余 44 个 4xx 全部为显式断言的负例或沙箱受限分支；15 包全绿、lint 0 issues；全球账户/终端/兑换修正/平台报告/文件上传/确认函/收款人核验/金融机构列表等从假绿变真 2xx |
| 8 | **跨 API 依赖链路迁移至 _examples（2026-11-22，用户要求"深度思考测试失败的包，有依赖就做到 _examples 而不是单元测试"）**：全量日志定位 13 处 `skipping` 假绿（测试体核心断言从未执行，靠空列表+log 过关）。逐包溯源依赖后处置——**(A) 依赖沙箱能力/资质（不可用 API 造出）**：scale charge/transfer/hosted flow/invitation link/program/split 六条链依赖平台商户资质（CreateAccount 400 "cannot onboard business accounts"）；PSP settlement intent 依赖持账资质（`holding_account` invalid_argument，实测用 GA 自身币种+ACTIVE 账户仍被挡，非测试缺陷）；spend 全域 401（Spend 管理）；billing coupon/credit_note/meter/usage_event 401（子能力）；webhook 端点管理 401；Seller 403；connected store 依赖外部平台 OAuth（无 API）。**(B) 依赖其他 API 产生的资源/异步事件**：risk fraud feedback 依赖发卡授权（真实卡交易）；RFI 依赖风控流程异步发起；issuing authorization/event/lifecycle/token/transaction/dispute 六条 get 链依赖真实卡交易（simulation 造交易也被卡号所有权挡）；pa dispute get 依赖 shopper 银行争议、settlement record 依赖 T+1 批处理（且 API 仅有 List 端点）；simulation transfer transition/direct debit 依赖既有转账/扣款记录。**(C) 迁移处置**：正路径完整链路迁入 `_examples`（新增 `scale_hosted_flow`/`scale_psp_settlement`/`billing_credit_note`/`billing_metering`/`webhook_endpoint` 五个，扩展 `scale`/`risk`/`issuing`/`payment_intent`/`simulation`/`spend` 六个，共 25 个示例）；单元测试只保留每次必然真实执行的部分——真实 2xx 列表调用 + invalid-ID 确定性负例（断言精确错误码），空集即诚实终态。**(D) 顺带修复**：① `sdk.APIError` 新增 `HTTPStatus` 字段（hosted_flows 等端点返回非标准错误体无 `code`，issuing 族错误码为大写 `BAD_REQUEST`/`NOT_FOUND`，标准小写码在 `source`，用 HTTP 状态码断言）② `scale.ReleasePSPSettlementSplit` 实测必须带 `request_id`（新增 `ReleasePSPSettlementSplitRequest`）③ `UpdatePSPSettlementIntent` 同样缺必填 `request_id`（已补）④ split 的 `settlement_type` 合法值仅 CREDIT/DEBIT（STANDARD 会先触发参数校验）⑤ GA 响应无顶层 `currency`（币种在 `required_features[].currency`）⑥ billing 订阅取消撞沙箱并发守卫 "The subscription is already updated."（改为对 validation_error+already updated 退避重试） | 15 包全绿、lint 0 issues、334 方法 0 缺口；已知遗留：354 个服务方法出错时仍返回非 nil 零值指针（`return &resp, err` 模式，曾致 405 假调用；本轮测试已绕开，系统性修复待后续专项） |
| 9 | **todo 阶段 2-3b 全量落地（2026-11-22，用户指示"先同步完 todo 里面的 api 变更，再回来测试"）**：**(A) 地址搬家**：第四节 11 组 57 处账单地址全部迁至 `/api/v1/billing/` 前缀（`usage_events/ingest` 经本地文档确认为同组一并迁移）。**(B) 账单列表结构化核验**：全部 List 接口已是 `ListResult[T]` 泛型强类型——diff-report 的 16 条 `resp_raw=True` 系比对工具无法解析泛型包装的误判，无实际缺口。**(C) 顶层字段补齐（数据驱动）**：以 diff-report 的 resp_missing/body_missing/query_missing 为清单、本地文档（2026-08-21 版）为类型依据，全部 15 包逐项补齐——billing（61 接口：tax/status 系列、billing_customer 快照、bank_transfer_instructions、e_invoicing_document_id、rate_card 系列、dimension_keys、lot、tax_code、proration_date 等及 4 个列表过滤参数）；pa（customer 2、payment_attempts 7、payment_consents 11+3、payment_disputes 4、payment_intent 17+请求 5 方法、payment_link 10+8、payment_method 7、refund 3+3、terminals 1）；issuing（card auto_close_date、card_transaction_events card_id/remote_auth 含新 RemoteAuthData 结构）；payouts（GenerateSchema provider、ValidateTransfer client_data/lock_rate_on_create）；core（GA swift_code+AlternateAccountIdentifiersInput、linked supported_currencies、balance request_id）；finance（additional_fields）；scale（Account 8 字段、Create 3、Update 2、Program supported_connected_account_regions、splits 列表 11 过滤参数+has_more）；spend（5 个列表请求 page_size/updated_at 系列过滤）；simulation（SimulatedTransfer application_fee_options 含 ApplicationFeeOption 结构）。**(D) 交叉验证防重做**：diff-report 生成于版本同步实施前，其中版本升级项（settlement_id、failure 对象、card_transaction_data、disputes 改名、simulation issuing 改版）与 4xx 审计项（VerifyAccount、required_features、UpdatePaymentMethod card、terminals 请求、psp request_id、文件上传 multipart）均已存在，逐项 grep 验证后跳过。**(E) 实施约定**：applepay/googlepay 支付方式按项目反模式约定不建模；嵌套不稳定对象按既有策略 `map[string]any` 兜底（第六节强类型化专项未动） | 15 包 `go test ./...` 全绿、golangci-lint 0 issues、vet/build/gofmt 干净；剩余：2243 条嵌套差异（nested-diff.md，第九节阶段 3c）、第六节万能类型强类型化（3d）、8.2 实测判定（阶段 4）、125 新接口（阶段 5） |
| 13 | **第七节新接口实现批 3（2026-11-22，阶段 5）**：新增 **14 个方法**（方法总数 354→368，全量覆盖核对 0 缺口）——**(A) 收银台会话（checkout 新包，2026-08-21 全新产品线）**：`CreateCheckoutSession`（25 个请求字段：account_id/mode/request_id 必填 + customer_data/line_items/payment_intent_data 等可选）、`GetCheckoutSession`、`UpdateCheckoutSession`（metadata）、`CancelCheckoutSession`、`ListCheckoutSessions`（7 个查询参数经 url.Values 构建）；新增 `CheckoutSession` 响应结构（20+ 字段，复杂嵌套按项目策略 map 承载）与 `Checkout()` 服务访问器（client.go 服务数 15→16）；**(B) 关联账户 9 个补齐**：`AuthLinkedAccount`（渠道授权，返回 `LinkedAccountAuthResponse`：egiro.auth_url / plaid.link_token 结构）、`CompleteLinkedAccountAuth`（返回 boolean）、`ConfirmLinkedAccount`（返回简单字符串）、`SuspendLinkedAccount`（返回 boolean）、`VerifyLinkedAccountMicrodeposits`、`CreateLinkedAccountMandate`/`GetLinkedAccountMandate`（复用并扩充 `Mandate`：补 accepted_at/status/reference/address）、`GetLinkedAccountBalances`（`ListResult[LinkedAccountBalance]`）、`RefreshLinkedAccountAuth`；**(C) 测试**：checkout 5 个（列表真实调用 + 4 个 invalid-ID 确定性负例，沙箱 401 受限显式断言）；core 9 个（auth 真实调用 + 8 个 invalid-ID 负例）；均非空跑 | 16 包全绿（新增 checkout 包）、lint 0 issues、368 方法 0 覆盖缺口；剩余 91 个新接口待后续批次 |
| 14 | **第七节新接口实现批 4（2026-11-22，阶段 5）**：新增 **25 个方法**（方法总数 368→393，全量覆盖核对 0 缺口；服务访问器 16→17）——**(A) accounting 新包（ERP 会计数据，16 个方法）**：`CreateAccountingFieldValue`/`GetAccountingFieldValue`/`UpdateAccountingFieldValue`/`ListAccountingFieldValues`、`CreateAccountingField`/`GetAccountingField`/`UpdateAccountingField`/`ListAccountingFields`、`CreateGLAccount`/`GetGLAccount`/`UpdateGLAccount`/`ListGLAccounts`、`CreateTaxCode`/`GetTaxCode`/`UpdateTaxCode`/`ListTaxCodes`；新增 `Service` + `Accounting()` 访问器；4 个资源各含响应结构与创建/更新请求结构（update 均含必填 `status`，create 均含必填 `request_id`），列表统一 `ListRequest` + `accountingListPath` 拼接 page/page_size/status/legal_entity_id。**(B) billing 价目表（Rate Cards，9 个方法，2026-08-21 新业务对象）**：`CreateRateCard`（currency/dimension_keys/items/meter_id/name/product_id/recurring/request_id 必填 + 明细项含 dimension_values/pricing_model/lot/tiers/unit_amount）、`GetRateCard`、`UpdateRateCard`（active/description/metadata/name）、`ListRateCards`、`CreateRateCardVersion`（新版本 items 可对旧项复用 id 或写新项）、`GetRateCardVersion`、`ListRateCardVersions`、`ListRateCardItems`（含 dimension_filters 过滤）、`GetRateCardItem`；新增 `RateCard`/`RateCardVersion`/`RateCardItemInput`/`RateCardTierInput` 结构与 `rateCardListPath`。**(C) 测试**：accounting 16 个（4 个资源各：真实列表调用 + 3 个 invalid-ID 确定性负例）；rate_cards 9 个（列表真实调用 + 存在数据时的 get/version/item 正路径 + 6 个 invalid-ID 负例）；两域沙箱均 401 受限，测试显式断言并日志说明。 | 17 包全绿（新增 accounting 包）、lint 0 issues、393 方法 0 覆盖缺口；剩余 66 个新接口（收款人税务档案/报表 8、报销 5、全球账户别名/授权 7、卡片档案/卡交易 5、参考数据 6、风控报表、注销、模拟 offboardings 等） |
| 15 | **第七节新接口实现批 5（2026-11-22，阶段 5）**：新增 **17 个方法**（方法总数 393→410，覆盖核对 0 缺口）——**(A) 全球账户别名/授权/流水证明函（core，11 个）**：`CreateGlobalAccountAlias`（local_clearing_system/request_id/type/value 必填）、`ListGlobalAccountAliases`（5 个查询参数）、`GetGlobalAccountAlias`、`CancelGlobalAccountAlias`、`InitiatePortGlobalAccountAlias`、`RequestNewVerificationCodeGlobalAccountAlias`、`SubmitVerificationCodeGlobalAccountAlias`（code 必填）、`ListGlobalAccountMandates`/`GetGlobalAccountMandate`、`CancelGlobalAccountMandate`（返回 boolean）、`GenerateGlobalAccountStatementLetter`（返回文件内容字符串）；新增 `GlobalAccountAlias`/`GlobalAccountMandate` 结构与 4 个请求结构。**(B) 卡档案与卡交易（issuing，4 个）**：`ListCardProfiles`/`GetCardProfile`（新增 `CardProfile` 结构）、`ListCardTransactions`/`GetCardTransaction`（新增 `CardTransaction` 结构，复用 `Merchant`/`FeeDetail`）——覆盖官方三层卡交易模型的中间层。**(C) 风控报表（risk，2 个）**：`GenerateRiskReport`（start_date/end_date/type 必填）、`GetRiskReport`；新增 `RiskReport` 结构。**实测发现并修正**：① 风控报表 `type` 合法枚举为 `PAYMENT_FRAUD_REPORT`（文档未列，其他值返回 `invalid_request`）——已补注释，且沙箱真实生成成功（PENDING→COMPLETED）；② 报表查询负例错误码为 `report_not_found`、卡档案端点返回 `feature_not_enabled`——`sdk` 新增两个错误码常量。 | 17 包全绿、lint 0 issues、410 方法 0 覆盖缺口；剩余 49 个新接口（收款人税务档案/报表 8、报销 5、参考数据 6、注销 2、模拟 offboardings 2、登录 2、支付争议/链接残项等） |
| 16 | **第七节新接口实现批 6（2026-11-22，阶段 5）**：新增 **21 个方法**（方法总数 410→431，覆盖核对 0 缺口）——**(A) 收款人税务档案/税务报表（payouts，13 个）**：`CreateBeneficiaryTaxProfile`（external_id/profile_details/signature_name/type 必填；profile_details 为 W-8/W-9 条件必填深层结构，按项目策略 map 承载）、`GetBeneficiaryTaxProfile`、`ListBeneficiaryTaxProfiles`（external_id/status/type 过滤）、`CreateBeneficiaryTaxProfileAmendment`/`GetBeneficiaryTaxProfileAmendment`、`ListBeneficiaryTaxProfileVersions`/`GetBeneficiaryTaxProfileVersion`、`DownloadBeneficiaryTaxProfile`/`DownloadBeneficiaryTaxProfileVersion`（返回 `DownloadLinkResponse{download_url,expires_at}`）、`SubmitBeneficiaryTaxStatement`、`DownloadBeneficiaryTaxStatement`、`ListBeneficiaryTaxStatements`（**tax_year 必填**）、`GetBeneficiaryTaxStatement`；新增 `BeneficiaryTaxProfile`/`BeneficiaryTaxStatement` 结构。**(B) 参考数据（supporting，6 个）**：`GetIndustryCategories`（返回 `[]IndustryCategory`，含嵌套子类目）、`GetInvalidConversionDates`（currency_pair 必填）、`GetOrderItemsQuota`/`GetOrderItemsExpiringQuota`（currency 必填）、`GetSupportedCurrencies`、`UploadOrderItems`；**实测修正**：官方请求体为**数组** `[{...}]`（文档字段表按单对象列出，cURL 示例才是真相）——已改为 `[]UploadOrderItem`，修正后服务器解析进入业务层（沙箱返回 `type CN_INBOUND is not enabled`，能力受限而非结构错误）；行业类目 13 项、AUDUSD 无效日期 10 条、配额/货币列表均**真实 2xx**。**(C) 报销关联转账（spend，2 个）**：`GetReimbursementTransfer`、`SyncReimbursementTransfer`（sync_status 必填）；新增 `ReimbursementTransfer` 结构。 | 17 包全绿、lint 0 issues、431 方法 0 覆盖缺口；剩余 28 个新接口（报销 3、注销 2、模拟 offboardings 2、登录 2、参考数据残项、客户余额交易、争议/链接残项等） |
| 17 | **第七节新接口实现批 7（2026-11-22，阶段 5 收尾）**：新增 **22 个方法**（方法总数 431→453，覆盖核对 0 缺口）——**(A) 电子发票与账单残项（billing，6 个）**：`ListEInvoicingDocuments`（type 必填 + 7 个过滤参数）、`GetEInvoicingDocument`、`GetBillingCustomerBankTransferInstructions`（返回**数组**）、`ListInvoiceLineItemGroups`/`GetInvoiceLineItemGroup`、`PayInvoice`；**(B) 客户余额交易（pa，1 个）**：`GetCustomerBalanceTransaction`；**(C) 安全审计日志（supporting，1 个）**：`ListSecurityAuditLogs`（沙箱返回 403 forbidden，显式断言）；**(D) 商户账户/计划（scale，9 个）**：注销流程 `CreateOffboarding`/`ListOffboardings`/`GetOffboarding`、账户修正案 `CreateAccountAmendment`（**实测真实创建成功，status=APPROVED**）/`GetAccountAmendment`、`GetWalletInfo`（**真实返回**）、平台流动性计划支出账户 `CreateProgramSpendingAccount`/`GetProgramSpendingAccount`/`AdjustProgramSpendingAccountLimits`（**实测真实端点按计划 ID 前缀**——`/platform_liquidity_programs/{id}/program_spending_accounts/...`，与清单假设的全局路径不同）；**(E) 模拟注销（simulation，2 个）**：`CancelOffboarding`/`CompleteOffboarding`；**(F) 卡令牌（issuing，2 个）**：`ManageDigitalWalletTokenLifecycle`（非法 ID 实测返回 HTTP 500，按错误对象断言）、`ProvisionDigitalToken`（Apple Pay/Google Pay 预置，需前端设备数据）；**(G) 报销报告级同步（spend，1 个）**：`SyncReimbursementReport`。 | 17 包全绿、lint 0 issues、453 方法 0 覆盖缺口；**第七节 125 个新接口至此全部实现**（authentication 2 个内部已用/未开放） |
| 12 | **第七节新接口实现批 1-2（2026-11-22，阶段 5）**：新增 **20 个方法**（SDK 方法总数 334→354，覆盖核对 0 缺口）——**(A) 支付意向**：`ConfirmPaymentIntentContinue`（`POST /pa/payment_intents/{id}/confirm_continue`，请求 card_pin_data/micro_deposit/type）、`IncrementAuthorization`（`.../increment_authorization`，amount+request_id）；**(B) 支付授权**：`VerifyPaymentConsent`（descriptor/device_data/payment_method/return_url/risk_control_options/verification_options）、`VerifyContinuePaymentConsent`、`UpdatePaymentConsent`、`DisablePaymentConsent`；**(C) 支付链接**：`UpdatePaymentLink`（10 个可选字段）、`ActivatePaymentLink`、`DeactivatePaymentLink`、`NotifyPaymentLinkShopper`（响应为简单字符串 `string`）；**(D) 客户/资金**：`GenerateCustomerClientSecret`（`GET .../generate_client_secret`，返回 client_secret+expired_time）、`ReleaseFundsSplit`（request_id 必填）；**(E) 支付争议**：`AcceptPaymentDispute`、`ChallengePaymentDispute`（16 个可选字段）、`UpdatePaymentDispute`（metadata 必填）、`ListRelatedPaymentIntentsOfDispute`（GET，page/page_size 经 url.Values 构建）；**(F) 费用写操作（2026-08-21 新增）**：`UpdateExpense`、`AddExpenseLineItems`、`UpdateExpenseLineItems`、`DeleteExpenseLineItems`（原"仅支持 List/Get/Sync"的 Deprecated 注释已更正为文档实况）。**测试**：pa 16 个方法用 invalid-ID 确定性负例（`requireDeterministicReject` 断言 404/400/validation/状态类错误之一，验证请求序列化与错误解码真实可达）；spend 4 个按该域 401 受限能力显式断言；均非空跑。 | 15 包全绿、lint 0 issues、354 方法 0 覆盖缺口；剩余 105 个新接口（收银台会话、会计数据、价目表、关联账户、收款人税务等）待后续批次 |
| 11 | **8.2 实测判定（2026-11-22，阶段 4）**：探针 `temp/_scripts/response_probe` 以 `map[string]any` 接收真实响应并输出键集合，逐组判定 8.2 清单——**(A) 确认"代码多出、真实未返回"**：payment_intent 的 `original_amount`/`original_currency`/顶层 `payment_method`、payment_consent 的 `payment_method_id`/`next_trigger_date`、account 顶层 `email`/`kyc_status` 等 14 个平铺字段、beneficiary 的 `type`/`status`、持卡人顶层 `employers` → 一律**保留向后兼容 + 代码注释标注实测结论与推荐读取路径**（不删除，避免 breaking change；`Account` 结构体头部加层级说明、`Cardholder.Employers` 标注新代码应读 `Individual.Employers`）。**(B) 确认真实存在**：capability 的 `comment`/`details`/`id`/`status`/`updated_at` 保留。**(C) 实测新发现（文档与代码均缺失的真实字段，已补）**：`PaymentIntent.MOREnabled`（mor_enabled）、`PaymentConsent.HasAIRIContext`（has_airi_context）/`Purpose`（purpose）、`AccountDetails.LegalEntityIdentifier`（legal_entity_identifier）。**(D) 无数据待验**：charges/connected_account_transfers 的 `description`（沙箱列表为空且要求 page_num+page_size 成对），按 8.5 既有"代码按真实返回取并集"结论保留。判定表见 8.6 节 | 15 包全绿、lint 0 issues、334 方法 0 缺口；剩余：第七节新接口（阶段 5，后续批次已推进） |
| 10 | **嵌套字段补齐 + 万能类型强类型化（2026-11-22，阶段 3c/3d）**：**(A) 比对工具修正**：`temp/_scripts/structscan` 增加匿名嵌入字段的递归平铺展开（Go JSON 平铺语义）——此前 `PreviewCreditNoteResponse`（嵌入 CreditNote）等被工具当作空结构，产生 13+ 条假差异；修复后 `doc_missing` 精准。**(B) 嵌套字段补齐（3c）**：以 nested-diff.json 为清单、本地文档逐条核对，`doc_missing` 由 **1244 → 27**（全部有意豁免：pa applepay/googlepay 16 依项目约定 + scale psp_settlement_deposits 11 经实测判定为文档笔误）：billing（PriceTier level/lot/unit_description、Price.product 复用 Product、PaymentMethodSaveOptions、行项输入 description/tax_included/tax_percent/rate_card_*/invoice_line_item_group_id、预览行项 tax 系列、结账行项 rate_card_*/tax_percent/coupon 对象）；pa（CardDetails 8 字段、CardPaymentMethod 7 字段、CreateOrderRequest 10 字段含 discount/products/sellers/shipping/tip 等、NextActionDCCData 6 字段、PaymentMethodOptions wechatpay/afterpay/klarna、PaymentMethodInput 补齐 60+ 支付方式字段（统一 map 载体，已强类型者保留强类型））；issuing（Merchant 5 字段、AuthorizationControls allowed_merchant_brands/countries、CardProgram bin/card_profile_id、CardholderIndividual.employers）；core（AccountDetails 8 嵌套对象、PrimaryContact.mobile、Mandate controls.schedule/identification_document、Plaid account/institution、NextAction.candidate_accounts、Institution address/city/zip_code/branch_name、AlternateAccountIdentifier.email、BalanceHistoryItem.reference、DepositPayer.stablecoin_wallet）；payouts（Funding/BatchTransferFunding failure_details、Beneficiary additional_info 18 字段/stablecoin_wallet、SupportedFinancialInstitution label/value + 专属响应信封 truncated）；scale（ProgramSpendingAccount limit_balances/limit_policy、BusinessDetails 26 字段、IndividualDetails 22 字段）；spend（列表 page_size/updated_at 过滤、附件、卡交易号）；simulation（RFI 问题 title/description 本地化 map + sources 结构、银行详情 9 字段、资金失败详情）。**(C) 万能类型强类型化（3d）**：`go_raw_map` 由 559 → 505（并因结构展开使真实嵌套可见）：issuing 61→32（client_data 修正为文档的 string 类型、FeeDetail/RiskDetail/ConversionDetail/DigitalWalletTokenRef 新结构、TransactionLimits 由切片修正为文档的 object、CardAlertSettings/CardVersionInfo/PrimaryContactDetail、UpdateCardRequest 由 map 改为结构体）；payouts 40→3（BeneficiaryAdditionalInfo 18 字段、StablecoinWallet、FundingFailureDetails+ProviderFailureDetails）；core 13→6（GlobalAccountSupportedFeature/GlobalAccountRoutingCode、CandidateAccount 10 字段、MandateSchedule、MandateIdentificationDocument、PlaidAccount/PlaidInstitution）；pa/card（复用的类型：LatestPaymentAttempt→*PaymentAttempt、PaymentConsent→*PaymentConsent、NextAction→*NextAction）；剩余 pa 支付方式对象（60+ 个，请求侧灵活传参）与 scale AccountDetails 深层（证件 identifications 3-4 层）按 AGENTS.md"嵌套不稳定对象 map 兜底、后续细化"策略保留。**(D) 沙箱配额问题**：`NO_MORE_VBA_ALLOWED`（US/USD 虚拟账户配额用尽）非代码缺陷，`sdk` 新增错误码常量 + `IsNoMoreVBAAllowed` 判断函数，core 测试对配额受限分支显式容忍并日志说明。**(E) 测试同步**：issuing 测试的 UpdateCard 调用改用结构体合法字段（原 `is_personalized` 为文档外字段） | 15 包 `go test ./...` 全绿、golangci-lint 0 issues、gofmt 干净、334 方法 0 覆盖缺口；剩余：`go_missing` 1334（阶段 4 实测判定）、125 新接口（阶段 5，批 1-2 已实现 20 个） |

---

### 8.6 8.2"代码多出字段"的沙箱实测判定（2026-11-22）

**方法**：探针 `temp/_scripts/response_probe` 以通用 `map[string]any` 接收真实响应，输出顶层键与关键子对象键，逐组验证 8.2 清单；实测结论已同时写入对应字段的代码注释。

| 8.2 条目 | 实测结果（沙箱 2026-11-22） | 判定与处置 |
|------|------|------|
| 支付意向 `original_amount`、`original_currency`、顶层 `payment_method` | 均**未返回**（实际返回 `amount/captured_amount/created_at/currency/descriptor/id/merchant_order_id/mor_enabled/request_id/status/updated_at`） | 保留字段以向后兼容（同类字段历史版本可能返回），代码注释标注"新代码勿依赖"；渠道数据读 `latest_payment_attempt.payment_method` / `additional_info` |
| 支付授权 `payment_method_id`、`next_trigger_date` | 均**未返回**（实际返回 `created_at/customer_id/has_airi_context/id/mandate/next_triggered_by/purpose/request_id/status/updated_at`） | 同上（保留 + 注释）；新代码读 `payment_method` 对象 |
| 商户账户顶层 `email`、`kyc_status` 等 14 个平铺字段 | 顶层**未返回**；实际只返回 `account_details/created_at/customer_agreements/id/nickname/primary_contact/status/view_type`，且 `account_details` 内含 `attachments/business_details/business_person_details/individual_details/legal_entity_id/legal_entity_type/store_details/trustee_details` | 8.2 推测**成立**：这些字段应读 `account_details` 内同名字段；顶层字段保留兼容，`Account` 结构体头部已加层级说明注释 |
| 持卡人 `employers` | 顶层**未返回**（实际返回 `cardholder_id/email/individual/status/type`；`individual` 内含 `address/date_of_birth/name`，本样本无雇主信息） | 5.14 判断**成立**：`employers` 定义在 `individual` 内；顶层字段保留兼容 + 注释，`CardholderIndividual.Employers` 已补 |
| 账户能力启用返回 `comment/details/entity_type/id/status/updated_at` | `comment/details/id/status/updated_at` **真实返回**（`details` 为空对象）；`entity_type` 未返回 | 前 5 项保留（真实存在）；`entity_type` 保留兼容 |
| 付款 `beneficiary.type`、`status` | **均未返回**（列表项为 `{beneficiary,id,payer_entity_type,transfer_methods}` 包装） | 保留兼容 + 注释 |
| 卖家 `details`、收费/关联账户转账 `description` | 列表无数据可验（charges/connected_account_transfers 沙箱为空且需 page_num+page_size 成对） | 无证伪，保留并按 8.5 既有结论"代码按真实返回取并集"处理 |
| 预览贷记单 10 个字段 | 见 8.5 第 10 条（`PreviewCreditNoteResponse` 结构已按文档拆分 line_items） | 已解决 |
| 转账 `failure_reason`/`failure_type` | 未返回（已按 3.3-5 改为 `failure` 对象） | 已完成（版本同步） |

**实测新发现（文档与代码均缺失的真实字段，已补入代码）**：

| 包 | 字段 | 说明 |
|---|---|---|
| pa | `PaymentIntent.MOREnabled`（`mor_enabled`） | 商户发起交易标志，文档 2026-08-21 版未列出 |
| pa | `PaymentConsent.HasAIRIContext`（`has_airi_context`）、`Purpose`（`purpose`） | 智能体上下文与授权用途，文档未列出 |
| scale | `AccountDetails.LegalEntityIdentifier`（`legal_entity_identifier`） | 账户法律实体标识，文档未列出 |

> 说明：`go_missing` 全量 1334 条中绝大多数是"代码按真实返回取并集"的合法超集（如 `BusinessDetails` 同时承载请求字段与响应字段、`Account` 顶层平铺兼容层），按 8.2 既定结论保留；本节按 8.2 的分类清单逐组落定，不再逐条列举。

---

## 九、建议的动手顺序

1. ~~**先做第三节的 15 项版本同步**~~ **已完成（2026-11-21，变更 `sync-api-version-2026-08-21`）**：版本常量已升 `2026-08-21`，沙箱全量测试通过，勘误见 8.5 节；
2. ~~**第四节地址搬家 + 账单列表接口的结构化**~~ **已完成（2026-11-22）**：11 组地址 57 处调用全部迁移至 `/api/v1/billing/` 前缀（含文档新确认的 `usage_events/ingest`）；账单全部列表接口经核已为 `ListResult[T]` 强类型（diff-report 的 `resp_raw` 系工具无法解析泛型包装的误判）；账单 61 个接口的顶层缺字段同步补齐（详见 8.5 节第 9 条）；
3. **第五节的字段补齐**（嵌套明细按 `temp/nested-diff.md` 逐条修，先做支付收款、发卡、财务这些高频模块，再做商户账户和费用；含 8.5 节第 1、5 条的 `failure_details` 与 `create_time` 修正）**——✅ 已完成（2026-11-22）**：顶层字段差距全部补齐；嵌套差异部分给比对工具 `structscan` 增加 **struct 嵌入展开**（修正 PreviewCreditNoteResponse 等嵌入结构被误判为空结构的假差异）后重跑，`doc_missing`（文档有/代码无）由 1244 条降至 **27 条且全部为有意豁免**（pa 的 applepay/googlepay 16 条依项目反模式约定不建模 + scale 的 psp_settlement_deposits 11 条经沙箱实测判定为文档笔误）。补字段明细见 8.5 节第 10 条；
4. **第八节 8.2 的实测判定**（在沙箱环境逐个调用，确认"代码多出来的字段"是保留还是删除；注意 8.5 节第 6 条的测试政策——新增测试须为沙箱生命周期测试）**——✅ 已完成（2026-11-22）**：8.2 清单逐组实测落定，判定表见 8.6 节；信封类疑点见 8.1 第 2 条；实测同时发现并补入 4 个"文档与代码均缺失"的真实字段（`mor_enabled`、`has_airi_context`、`purpose`、`legal_entity_identifier`）；
5. **第七节的 125 个新接口**按产品线分批实现（收银台会话和支付意向的"继续确认、追加授权"优先；含费用 Update 接口）**——✅ 已完成（2026-11-22）**：分批实现 **119 个新方法**（SDK 方法总数 334→453，覆盖核对 0 缺口），按本地文档逐页核对后覆盖第七节全部业务对象（收银台会话 5、费用写操作 4、报销 7、会计数据 16、电子发票 2、价目表 9、账单残项 6、全球账户 11、关联账户 9、卡片档案/卡交易/令牌 6、支付意向 2、支付授权 4、支付争议 4、支付链接 4、客户密钥 1、客户余额交易 1、资金拆分释放 1、收款人税务 13、风控报表 2、商户账户修正案/钱包 3、注销 3、平台支出账户 3、安全审计日志 1、参考数据 6、模拟注销 2、汇率等已存在）；新增 **checkout、accounting** 两个包及服务访问器（服务数 15→17）；唯一未实现为 authentication 2 个（login 由认证层内部使用、authorize 嵌入式组件未开放）。各批次实测发现（风控报表枚举、参考数据数组请求体、卡档案 feature_not_enabled、支付账户路径前缀、非法 ID 返回 500 等）见 8.5 节第 12-17 条；
6. **服务方法错误路径返回值收敛（`return &resp, err` → `return nil, err`）**——📋 **已规划为 OpenSpec 提案 `service-method-nil-on-error`，按用户要求暂不执行（2026-11-22）**：全库 **410 个**返回指针的服务方法（99 文件 / 16 包）在错误路径返回一个从未被写入过的零值结构体指针——`Client.doWithRetry` 在 `httpResp.IsError()` 时直接返回（`client.go:212`），响应目标一次都没被反序列化，故零值 100% 无信息量，调用方若判了 `err` 却不中断（`if err != nil { log }` 后继续、或 `resp, _ := ...`）会拿空 ID / 零金额继续跑。提案结论：**逐处展开为 4 行**，评估后**否决统一泛型 helper**（`sdk.Fetch[T]` / `sdk.Result` 均会把演化空间焊死）；**13 处值类型返回不改**——7 处切片/`[]byte`/map 零值已是 `nil`，6 处 bool/string 零值为 fail-safe；**签名 0 变化**，仅错误路径行为收紧。`openspec validate --strict` 通过，产出 4 个 artifact（`proposal.md`、`specs/service-result-contract/spec.md`、`design.md`、`tasks.md`），分批改造顺序与验证闭环见其 `tasks.md`；

---

## 十、核对方法与可信度说明

**已经过验证的**：

- 335 个接口调用的最外层字段逐一比对（程序自动比对 + 官方变更日志双向印证）；
- 嵌套字段逐层比对（334 个接口配对，2243 条差异，人工抽查 4 个接口全部属实）；
- 4 个版本共 15 项不兼容变更，每一项都定位到了具体的代码文件和行号；
- 9 个变量拼接地址的接口全部人工配对核对完毕；
- **全量单元测试基线（2026-11-29 复跑）**：`go test ./... -count=1 -v` 覆盖 **17 个含测试的包**，**115 个测试函数全部 PASS、0 FAIL、0 SKIP**；`go build ./...`、`go vet ./...`、`gofmt -l .` 干净；`GOTOOLCHAIN=go1.26.1 golangci-lint run` 报 `0 issues.`。这次复跑的意义在于它跑的是 2026-11-22 11:53 那次全量之后改动过的 **109 个 `.go` 文件**（含 `client.go`）——此前所有"全绿"日志都早于这批改动，不能为它们背书。

**留待后续做的**：

- 8.2 节"代码有、文档没有"的字段判定已落定在 8.6 节：确认为真实不返回的字段按向后兼容保留并在代码注释标注，4 个"文档与代码均缺失"的真实字段已补入代码；其余属合法超集，不需要再逐条判定；
- 第七节的新接口已实现 119 个方法、覆盖核对 0 缺口（见 8.5 节第 12–17 条）；未实现的只剩 authentication 2 个——`login` 由认证层内部使用、`embedded_components/authorize` 需前端组件配合；
- `docs/api-endpoints.md` 的 265 个非 `✅ PASS` 行只代表当前 sandbox 账号的能力切片；密钥权限或沙箱数据变化后须重新实测才能改状态（维护约定见 [`testing-limit.md`](testing-limit.md) 第 9 节）。2026-11-29 已把「端点实测 200、但测试传的是占位 id」的 4 行改成先用真实父集合 id 调用，四行全部转 `✅ PASS`（明细见该文件 §2.4）。

---

## 十一、本地文档对照表（修复时直接读本地文件，不要重新联网抓取官方文档）

官方文档已经按两个版本完整下载到本地：

- `temp/docs/2026-08-21/`： 最新版，**修复时以这套为准**；
- `temp/docs/2026-02-27/`： 我们当前锁定的旧版，用于对照"官方到底改了什么"；
- 两套目录的结构完全相同，文件名一一对应。

**文件组织规则**（按这个规则就能直接拼出任何一个接口的本地文件路径）：

1. 每个业务对象有一张"资源页"，路径是 `temp/docs/版本/产品/资源.md`，内容是对象说明、接口清单、事件清单；
2. 该对象的每个接口有单独一页，放在同名子目录里，路径是 `temp/docs/版本/产品/资源/操作.md`，**文件名和接口动作一致**（创建 `create.md`、查单个 `retrieve.md`、查列表 `list.md`、更新 `update.md`、取消 `cancel.md`、标记已付 `mark_as_paid.md`、同步 `sync.md`，以此类推）；
3. 逐个接口的"接口地址 → 本地文件"完整对照表（468 个接口，含代码里已有的接口和待实现的全部接口）在 `temp/_doc_refs.md`，由脚本 `temp/_scripts/Gen-DocRefs.ps1` 生成，可随时重新生成。

### 11.1 业务对象 → 本地目录对照（105 个资源）

| 资源页（temp/docs/ 下） | 接口文件所在目录（temp/docs/ 下） | 接口页数 |
|------|------|------|
| 2026-08-21/account_capability/account_capability.md | temp/docs/2026-08-21/account_capability/account_capability/ | 3 |
| 2026-08-21/accounting/accounting_field_values.md | temp/docs/2026-08-21/accounting/accounting_field_values/ | 4 |
| 2026-08-21/accounting/accounting_fields.md | temp/docs/2026-08-21/accounting/accounting_fields/ | 4 |
| 2026-08-21/accounting/general_ledger_accounts.md | temp/docs/2026-08-21/accounting/general_ledger_accounts/ | 4 |
| 2026-08-21/accounting/tax_codes.md | temp/docs/2026-08-21/accounting/tax_codes/ | 4 |
| 2026-08-21/authentication/api_access_token.md | temp/docs/2026-08-21/authentication/api_access_token/ | 1 |
| 2026-08-21/authentication/embedded_components.md | temp/docs/2026-08-21/authentication/embedded_components/ | 1 |
| 2026-08-21/billing/billing_checkouts.md | temp/docs/2026-08-21/billing/billing_checkouts/ | 5 |
| 2026-08-21/billing/billing_customers.md | temp/docs/2026-08-21/billing/billing_customers/ | 5 |
| 2026-08-21/billing/billing_transactions.md | temp/docs/2026-08-21/billing/billing_transactions/ | 2 |
| 2026-08-21/billing/coupons.md | temp/docs/2026-08-21/billing/coupons/ | 4 |
| 2026-08-21/billing/credit_notes.md | temp/docs/2026-08-21/billing/credit_notes/ | 13 |
| 2026-08-21/billing/e-invoicing_documents.md | temp/docs/2026-08-21/billing/e-invoicing_documents/ | 2 |
| 2026-08-21/billing/invoices.md | temp/docs/2026-08-21/billing/invoices/ | 17 |
| 2026-08-21/billing/meters.md | temp/docs/2026-08-21/billing/meters/ | 7 |
| 2026-08-21/billing/payment_sources.md | temp/docs/2026-08-21/billing/payment_sources/ | 3 |
| 2026-08-21/billing/prices.md | temp/docs/2026-08-21/billing/prices/ | 4 |
| 2026-08-21/billing/products.md | temp/docs/2026-08-21/billing/products/ | 4 |
| 2026-08-21/billing/rate_cards.md | temp/docs/2026-08-21/billing/rate_cards/ | 9 |
| 2026-08-21/billing/subscriptions.md | temp/docs/2026-08-21/billing/subscriptions/ | 7 |
| 2026-08-21/billing/usage_events.md | temp/docs/2026-08-21/billing/usage_events/ | 3 |
| 2026-08-21/checkout/checkout_sessions.md | temp/docs/2026-08-21/checkout/checkout_sessions/ | 5 |
| 2026-08-21/confirmation_letter/confirmation_letter.md | temp/docs/2026-08-21/confirmation_letter/confirmation_letter/ | 1 |
| 2026-08-21/core_resources/balances.md | temp/docs/2026-08-21/core_resources/balances/ | 2 |
| 2026-08-21/core_resources/deposits.md | temp/docs/2026-08-21/core_resources/deposits/ | 3 |
| 2026-08-21/core_resources/direct_debits.md | temp/docs/2026-08-21/core_resources/direct_debits/ | 3 |
| 2026-08-21/core_resources/global_accounts.md | temp/docs/2026-08-21/core_resources/global_accounts/ | 17 |
| 2026-08-21/core_resources/linked_accounts.md | temp/docs/2026-08-21/core_resources/linked_accounts/ | 12 |
| 2026-08-21/finance/financial_reports.md | temp/docs/2026-08-21/finance/financial_reports/ | 4 |
| 2026-08-21/finance/financial_transactions.md | temp/docs/2026-08-21/finance/financial_transactions/ | 2 |
| 2026-08-21/finance/settlements.md | temp/docs/2026-08-21/finance/settlements/ | 3 |
| 2026-08-21/issuing/authorizations.md | temp/docs/2026-08-21/issuing/authorizations/ | 2 |
| 2026-08-21/issuing/card_profiles.md | temp/docs/2026-08-21/issuing/card_profiles/ | 2 |
| 2026-08-21/issuing/card_transaction_events.md | temp/docs/2026-08-21/issuing/card_transaction_events/ | 2 |
| 2026-08-21/issuing/card_transaction_lifecycles.md | temp/docs/2026-08-21/issuing/card_transaction_lifecycles/ | 2 |
| 2026-08-21/issuing/card_transactions.md | temp/docs/2026-08-21/issuing/card_transactions/ | 2 |
| 2026-08-21/issuing/cardholders.md | temp/docs/2026-08-21/issuing/cardholders/ | 5 |
| 2026-08-21/issuing/cards.md | temp/docs/2026-08-21/issuing/cards/ | 8 |
| 2026-08-21/issuing/config.md | temp/docs/2026-08-21/issuing/config/ | 2 |
| 2026-08-21/issuing/digital_wallet_tokens.md | temp/docs/2026-08-21/issuing/digital_wallet_tokens/ | 3 |
| 2026-08-21/issuing/merchant_brands.md | temp/docs/2026-08-21/issuing/merchant_brands/ | 2 |
| 2026-08-21/issuing/transaction_disputes.md | temp/docs/2026-08-21/issuing/transaction_disputes/ | 6 |
| 2026-08-21/issuing/transactions.md | temp/docs/2026-08-21/issuing/transactions/ | 2 |
| 2026-08-21/payments/config.md | temp/docs/2026-08-21/payments/config/ | 7 |
| 2026-08-21/payments/conversion_quotes.md | temp/docs/2026-08-21/payments/conversion_quotes/ | 2 |
| 2026-08-21/payments/customer_balance_transactions.md | temp/docs/2026-08-21/payments/customer_balance_transactions/ | 1 |
| 2026-08-21/payments/customers.md | temp/docs/2026-08-21/payments/customers/ | 5 |
| 2026-08-21/payments/customs_declarations.md | temp/docs/2026-08-21/payments/customs_declarations/ | 4 |
| 2026-08-21/payments/funds_split_reversals.md | temp/docs/2026-08-21/payments/funds_split_reversals/ | 3 |
| 2026-08-21/payments/funds_splits.md | temp/docs/2026-08-21/payments/funds_splits/ | 4 |
| 2026-08-21/payments/payment_attempts.md | temp/docs/2026-08-21/payments/payment_attempts/ | 2 |
| 2026-08-21/payments/payment_consents.md | temp/docs/2026-08-21/payments/payment_consents/ | 7 |
| 2026-08-21/payments/payment_disputes.md | temp/docs/2026-08-21/payments/payment_disputes/ | 6 |
| 2026-08-21/payments/payment_intents.md | temp/docs/2026-08-21/payments/payment_intents/ | 9 |
| 2026-08-21/payments/payment_links.md | temp/docs/2026-08-21/payments/payment_links/ | 7 |
| 2026-08-21/payments/payment_methods.md | temp/docs/2026-08-21/payments/payment_methods/ | 5 |
| 2026-08-21/payments/reference_data.md | temp/docs/2026-08-21/payments/reference_data/ | 1 |
| 2026-08-21/payments/refunds.md | temp/docs/2026-08-21/payments/refunds/ | 3 |
| 2026-08-21/payments/settlement_records.md | temp/docs/2026-08-21/payments/settlement_records/ | 1 |
| 2026-08-21/payments/terminals.md | temp/docs/2026-08-21/payments/terminals/ | 10 |
| 2026-08-21/payouts/batch_transfers.md | temp/docs/2026-08-21/payouts/batch_transfers/ | 9 |
| 2026-08-21/payouts/beneficiaries.md | temp/docs/2026-08-21/payouts/beneficiaries/ | 10 |
| 2026-08-21/payouts/beneficiary_tax_profiles.md | temp/docs/2026-08-21/payouts/beneficiary_tax_profiles/ | 9 |
| 2026-08-21/payouts/beneficiary_tax_statements.md | temp/docs/2026-08-21/payouts/beneficiary_tax_statements/ | 4 |
| 2026-08-21/payouts/transfers.md | temp/docs/2026-08-21/payouts/transfers/ | 6 |
| 2026-08-21/risk/fraud_feedback_issuing.md | temp/docs/2026-08-21/risk/fraud_feedback_issuing/ | 1 |
| 2026-08-21/risk/request_for_information_rfi.md | temp/docs/2026-08-21/risk/request_for_information_rfi/ | 3 |
| 2026-08-21/risk/risk_reports.md | temp/docs/2026-08-21/risk/risk_reports/ | 2 |
| 2026-08-21/risk/sellers.md | temp/docs/2026-08-21/risk/sellers/ | 3 |
| 2026-08-21/risk/watchlist.md | temp/docs/2026-08-21/risk/watchlist/ | 4 |
| 2026-08-21/scale/accounts.md | temp/docs/2026-08-21/scale/accounts/ | 12 |
| 2026-08-21/scale/charges.md | temp/docs/2026-08-21/scale/charges/ | 3 |
| 2026-08-21/scale/connected_account_transfers.md | temp/docs/2026-08-21/scale/connected_account_transfers/ | 3 |
| 2026-08-21/scale/hosted_flows.md | temp/docs/2026-08-21/scale/hosted_flows/ | 3 |
| 2026-08-21/scale/invitation_links.md | temp/docs/2026-08-21/scale/invitation_links/ | 2 |
| 2026-08-21/scale/offboardings.md | temp/docs/2026-08-21/scale/offboardings/ | 3 |
| 2026-08-21/scale/platform_liquidity_programs.md | temp/docs/2026-08-21/scale/platform_liquidity_programs/ | 8 |
| 2026-08-21/scale/platform_reports.md | temp/docs/2026-08-21/scale/platform_reports/ | 2 |
| 2026-08-21/scale/psp_settlement_deposits.md | temp/docs/2026-08-21/scale/psp_settlement_deposits/ | 1 |
| 2026-08-21/scale/psp_settlement_intents.md | temp/docs/2026-08-21/scale/psp_settlement_intents/ | 6 |
| 2026-08-21/scale/psp_settlement_splits.md | temp/docs/2026-08-21/scale/psp_settlement_splits/ | 5 |
| 2026-08-21/security/activity_log.md | temp/docs/2026-08-21/security/activity_log/ | 1 |
| 2026-08-21/simulation/accounts.md | temp/docs/2026-08-21/simulation/accounts/ | 3 |
| 2026-08-21/simulation/billing.md | temp/docs/2026-08-21/simulation/billing/ | 1 |
| 2026-08-21/simulation/deposits.md | temp/docs/2026-08-21/simulation/deposits/ | 4 |
| 2026-08-21/simulation/issuing.md | temp/docs/2026-08-21/simulation/issuing/ | 6 |
| 2026-08-21/simulation/linked_accounts.md | temp/docs/2026-08-21/simulation/linked_accounts/ | 4 |
| 2026-08-21/simulation/offboardings.md | temp/docs/2026-08-21/simulation/offboardings/ | 2 |
| 2026-08-21/simulation/payments.md | temp/docs/2026-08-21/simulation/payments/ | 4 |
| 2026-08-21/simulation/request_for_information_rfi.md | temp/docs/2026-08-21/simulation/request_for_information_rfi/ | 3 |
| 2026-08-21/simulation/terminal_simulation.md | temp/docs/2026-08-21/simulation/terminal_simulation/ | 5 |
| 2026-08-21/simulation/transfers.md | temp/docs/2026-08-21/simulation/transfers/ | 1 |
| 2026-08-21/spend/bills.md | temp/docs/2026-08-21/spend/bills/ | 5 |
| 2026-08-21/spend/expenses.md | temp/docs/2026-08-21/spend/expenses/ | 7 |
| 2026-08-21/spend/purchase_orders.md | temp/docs/2026-08-21/spend/purchase_orders/ | 4 |
| 2026-08-21/spend/reimbursements.md | temp/docs/2026-08-21/spend/reimbursements/ | 8 |
| 2026-08-21/spend/vendors.md | temp/docs/2026-08-21/spend/vendors/ | 4 |
| 2026-08-21/supporting_services/connected_stores.md | temp/docs/2026-08-21/supporting_services/connected_stores/ | 2 |
| 2026-08-21/supporting_services/file_service.md | temp/docs/2026-08-21/supporting_services/file_service/ | 2 |
| 2026-08-21/supporting_services/reference_data.md | temp/docs/2026-08-21/supporting_services/reference_data/ | 6 |
| 2026-08-21/transactional_fx/conversion_amendments.md | temp/docs/2026-08-21/transactional_fx/conversion_amendments/ | 4 |
| 2026-08-21/transactional_fx/conversion.md | temp/docs/2026-08-21/transactional_fx/conversion/ | 3 |
| 2026-08-21/transactional_fx/quotes.md | temp/docs/2026-08-21/transactional_fx/quotes/ | 2 |
| 2026-08-21/transactional_fx/rates.md | temp/docs/2026-08-21/transactional_fx/rates/ | 1 |
| 2026-08-21/webhooks/webhooks.md | temp/docs/2026-08-21/webhooks/webhooks/ | 5 |

注： 上表去掉开头的 `2026-08-21/` 并换成 `2026-02-27/`，就是旧版本对应的本地文件路径。

### 11.2 特殊拼接地址的 9 个接口对应的本地文件

第八节 8.3 表里"官方文档页"一列的本地文件路径规则： `temp/docs/2026-08-21/<官方文档页>`。逐个列出如下：

| 代码函数 | 本地文档文件 |
|----------|--------------|
| 查询当前汇率 GetRates | temp/docs/2026-08-21/transactional_fx/rates/current.md |
| 查询支付方式类型 GetPaymentMethodTypes | temp/docs/2026-08-21/payments/config/payment_method_types.md |
| 查询银行列表 GetBanks | temp/docs/2026-08-21/payments/config/banks.md |
| 查询资金拆分列表 ListFundsSplits | temp/docs/2026-08-21/payments/funds_splits/list.md |
| 查询资金拆分撤销列表 ListFundsSplitReversals | temp/docs/2026-08-21/payments/funds_split_reversals/list.md |
| 查询结算记录列表 ListSettlementRecords | temp/docs/2026-08-21/payments/settlement_records/list.md |
| 查询终端列表 ListTerminals | temp/docs/2026-08-21/payments/terminals/list.md |
| 查询支持的金融机构 GetSupportedFinancialInstitutions | temp/docs/2026-08-21/payouts/beneficiaries/supported_financial_institutions.md |
| 查询账单交易列表 ListBillingTransactions | temp/docs/2026-08-21/billing/billing_transactions/list.md |

### 11.3 其他本地参考文件（都在 temp 目录下）

| 文件 | 内容 |
|------|------|
| temp/_doc_refs.md | 逐个接口的"接口地址 → 本地文档文件"对照表（468 个接口，含已实现和待实现的全部接口） |
| temp/doc-version-drift.md | 官方两个版本之间的 84 条字段变更，每条都标了对应的文档页文件 |
| temp/nested-diff.md | 嵌套字段差异完整明细（第五节 5.14 的数据来源） |
| temp/diff-report.json | 程序可读的逐接口比对结果，每个接口都有 `doc_file` 字段指向本地文档文件 |
| temp/INDEX.md | 以上全部文件的索引、目录结构和管线复跑说明 |

注意： 查询全球账户银行明细（GetGlobalAccountBankDetails）的文档页官方已删除，本地没有对应文件（见第八节 8.1）。
