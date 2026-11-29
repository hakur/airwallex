# 端点测试边界

> 本文件记录的是**为什么某些端点无法被证明可用**，是 [`docs/api-endpoints.md`](api-endpoints.md) 状态列里那些括号原因的直接出处。状态判定仍以实测 HTTP 2xx 为准——本文件只解释原因，不把任何未拿到 2xx 的行改绿。
>
> 本文件回答的核心问题：表格里那一大片 `🔒`，**有多少是换一个权限更高的 key 就能变绿的？**
>
> 两层结构：**[第 2 节](#2-全量原因分类265-行)** 是 265 个非 PASS 行的全量总账（分类、计数、每类成因）；**第 3–8 节** 是其中 40 个只读端点的逐个实测深挖（2026-11-29 已把其中 4 个转成 `✅ PASS`，见 [§2.4](#24-已修复的-4-个端点)）。

「不可认证」不等于「端点坏了」。它只是说：在当前 sandbox 账户下，我们构造不出一个能拿到 2xx 的请求。

## 1. 方法与数据来源

- 实测时间：2026-11-24，sandbox `https://api-demo.airwallex.com`
- 对象范围：两层。**第一层**是 `docs/api-endpoints.md` 全部 **265 个非 `✅ PASS` 行**，按状态类别与失败归因做全量分类（第 2 节）；**第二层**是其中状态为请求侧失败（400/404/406/5xx）的**只读端点 40 个**，逐个实测深挖（第 3–8 节）
- 方法：第二层的做法是，对每个端点先调用提供其路径参数的前置集合、取首项 `id`，再用真实 id 打目标端点；只有实测 2xx 才记为「可认证」
- 判据：父集合为空、或找不到任何可用的 id 发现路径，即判为不可认证并归入原因类别

## 2. 全量原因分类（265 行）

`docs/api-endpoints.md` 共 455 行数据，其中 `✅ PASS` 190 行，剩下 **265 行全部带原因括注**。这 265 行按取证方式先分成四块：

```mermaid
flowchart TD
    A["265 行非 PASS"] --> B["152 行 请求侧失败<br/>400 / 404 / 406 / 500"]
    A --> C["111 行 认证侧或无结果<br/>401 / 403 / 未认证"]
    A --> D["1 行 未测试<br/>webhook 验签"]
    A --> E["1 行 官方已移除"]
    B --> B1["已逐行归因 → 2.2"]
    C --> C1["上游调用先被拦下 → 2.3"]
```

### 2.1 按状态类别

| 状态 | 行数 | 直接原因 | 换更高权限的 key / 补数据能变绿吗 |
|---|---:|---|---|
| `✅ PASS` | 190 | 实测 HTTP 2xx | — |
| `⏭️ 未测试` | 1 | `webhook.VerifySignature` 是本地计算，`webhook_test.go` 从未调用它。真实回调报文已捕获 2 条，缺的只是 webhook 密钥（见 [`docs/webhook-testing.md`](webhook-testing.md) 第 8 节） | **能**：拿到 webhook 密钥即可 |
| `⚠️ 未认证` | 45 | 45 行**逐行都是 POST 状态变更端点**；测试在更早的前置调用上就被 401/403 拦下并提前 `return`，被测端点一次请求都没发出 | **部分**：要先修前置链路 |
| `🔒 400` | 111 | 参数、前置对象或账户能力不满足 | **部分** |
| `🔒 401` | 61 | 当前 API key 没有该 API 的权限 | **可能** |
| `🔒 403` | 5 | 密钥权限不足以访问该资源 | **可能** |
| `🔒 404` | 35 | 对象不存在，或网关根本没有这条路由 | **部分** |
| `🔒 406` | 1 | 服务端拒收该请求形态 | **否** |
| `🔒 500` | 5 | 服务端内部错误 | **否** |
| `🚫 已移除` | 1 | 官方下线 `global_accounts/{id}/bank_details` | **否** |
| **合计** | **455** | | |

`⚠️ 未认证` 那 45 行的机制可复核：17 个 `*_test.go` 文件里共 **84 处** `IsUnauthorized` 判定，写法都是「拿到 401 就 `require.True` 通过然后 `return`」（`webhook/webhook_test.go:39`、`risk/risk_test.go:101`、`supporting/supporting_test.go:88` 都是这个形状）。请求被权限拦下时整套测试仍然绿，而被测端点永远拿不到证据——这就是 `⏭️ 未测试` 与 `⚠️ 未认证` 都不能当作可用性证据的原因。

### 2.2 152 个请求侧失败的逐行归因

111 × 400 + 35 × 404 + 1 × 406 + 5 × 500 = 152 行，已逐行核过，按真实原因分七类（2026-11-29 已修掉其中 4 个「占位 ID」，见 [§2.4](#24-已修复的-4-个端点)）：

| 归因 | 行数 | 落到 | 典型证据（沙箱实测） | 修复路径 | 谁能修 |
|---|---:|---|---|---|---|
| 占位 ID | 109 | 400 × 80 / 404 × 29 | `GET /api/v1/billing/invoices/invalid-id-00000000/line_item_groups` → 400 `{"code":"validation_error","message":"The ID should start with one of the allowed prefixes: 'inv_'","source":"id"}` | 先真实创建前置资源，再用返回的 id 调用 | 测试作者 |
| 测试未触达 | 16 | 400 × 11 / 404 × 4 / 406 × 1 | 探针取到了状态，但测试本身从未发出该请求 | 先写一个会真正调用它的测试 | 测试作者 |
| 平台限制 | 9 | 400 × 9 | `POST /api/v1/global_accounts/create` → 400 `{"code":"NO_MORE_VBA_ALLOWED","message":"no more GA is allowed for currencies: [USD], location: US, provider: CFSB"}` | 沙箱账号无此能力 | 换 key / 找 Airwallex |
| 前置状态 | 8 | 400 × 7 / 404 × 1 | `POST /api/v1/billing/payment_sources/create` → 400 `No verified payment consent is found for payment method 'mtd_...'` | 先把资源驱动到目标状态 | 测试作者 |
| 服务端错误 | 5 | 500 × 5 | `POST /api/v1/issuing/cards/{id}/provision_digital_token` → 500 `{"code":"operation_failed","message":"Request can not be processed. Please contact customer support (ER01 - 0b37bc7c-...)"}` | 服务端 5xx，只能标注 | Airwallex |
| 缺必填字段 | 4 | 400 × 4 | `POST /api/v1/linked_accounts/auth` → 400 `{"code":"invalid_argument","message":" is not of the expected type..."}`（报错里连字段名都是空的） | 补齐必填字段、改正类型 | 测试作者 |
| 路由缺失 | 1 | 404 × 1 | `GET /api/v1/pa/customer_balance_transactions/{id}` → 404 `text/html`（网关未注册该路由，不是 JSON 错误体） | 确认是文档侧路径错还是网关未上线 | Airwallex |

七类里**只有「平台限制」「服务端错误」「路由缺失」共 15 行不是本项目能自己修的**；109 + 16 + 8 + 4 = **137 行的问题在测试侧**——属于「能测但没测对」，不是「不可测」。

### 2.3 111 个认证侧或无结果

| 状态 | 行数 | 成因 |
|---|---:|---|
| `🔒 401` | 61 | 请求发出去了，网关回 401：当前 key 对这些 API 无权限（webhook 管理、部分账户级端点最集中） |
| `🔒 403` | 5 | 请求发出去了，网关回 403：权限不足以访问该资源 |
| `⚠️ 未认证` | 45 | 请求没发出去：测试在前置调用上被拦下后提前 `return`，该端点到不了 |

这批的共性是**卡在权限或前置链路上，不是端点本身有问题**。换一个权限更全的 key，61 + 5 行有机会转绿；45 行则要先修前置链路。

### 2.4 已修复的 4 个端点

这 4 行原记在非 PASS 里：端点本身实测 200，但测试传的是占位 id。2026-11-29 已把测试改成先取父集合的真实 id 再调用，**4 行全部转为 `✅ PASS`**：

| 端点 | 原状态 | 现在 | 2026-11-29 实测证据 |
|---|---|---|---|
| `GET /api/v1/billing/invoices/{id}/line_item_groups` | `🔒 400` | `✅ PASS` | 取 `ListInvoices` 首项的 id → `200` `{"items":[]}` |
| `GET /api/v1/global_accounts/{id}/aliases` | `🔒 400` | `✅ PASS` | 取 `ListGlobalAccounts` 首项的 id → `200` `{"items":[]}` |
| `GET /api/v1/global_accounts/{id}/mandates` | `🔒 400` | `✅ PASS` | 同一个账户 id → `200`，`items` 为空 |
| `GET /api/v1/pa/customers/{id}/generate_client_secret` | `🔒 404` | `✅ PASS` | 取 `ListCustomers` 首项的 id → `200`，返回真实 JWT（`client_secret` 非空，`expired_time` 为签发后 60 分钟） |

> 证据里的资源 id 是沙箱实时数据，每次跑测试都会重建，因此这里只记「怎么取 id + 拿到了什么形状」，不钉具体 id；端点状态本身才是需要稳定的结论。

这 4 行的 `🔒` 从来不是「不可测」，而是**测试自己传了个不成立的 id**——与 2.2 节那 137 行属同一类欠账，只是这 4 个先还掉了。改法可复用：先 `List` 父集合取 `items[0].id` 再调用；父集合为空时退回 invalid-ID 确定性负例，不做无条件跳过。

**受影响的账**：`✅ PASS` 186→190、`🔒 400` 114→111、`🔒 404` 36→35、非 PASS 269→265；「占位 ID」一类 113→109（400 × 83→80、404 × 30→29），测试侧欠账 141→137。

## 3. 前置集合实测

可达性完全取决于这一张表。**只有 3 个集合有数据**：

| 集合 | HTTP | 条数 | 结论 |
|---|---:|---:|---|
| `GET /api/v1/billing/invoices` | 200 | 10 | 可用 |
| `GET /api/v1/pa/customers` | 200 | 10 | 可用 |
| `GET /api/v1/global_accounts` | 200 | 10 | 可用 |
| `GET /api/v1/linked_accounts` | 200 | 0 | 空 |
| `GET /api/v1/beneficiary_tax_profiles` | 200 | 0 | 空 |
| `GET /api/v1/pa/payment_disputes` | 200 | 0 | 空 |
| `GET /api/v1/rfis` | 200 | 0 | 空 |
| `GET /api/v1/charges` | 200 | 0 | 空 |
| `GET /api/v1/connected_account_transfers` | 200 | 0 | 空 |
| `GET /api/v1/psp_settlement_intents` | 200 | 0 | 空 |
| `GET /api/v1/psp_settlement_splits` | 200 | 0 | 空 |
| `GET /api/v1/accounts` | 200 | 0 | 空 |
| `GET /api/v1/issuing/*`（7 个列表） | 200 | 0 | 空 |
| `GET /api/v1/issuing/card_profiles` | 400 | — | `feature_not_enabled` |
| `GET /api/v1/accounts/invitation_links` | 400 | — | `BINDING_NOT_FOUND` |
| `GET /api/v1/risk/risk_reports` | 404 | — | 路由不存在 |
| `GET /api/v1/hosted_flows` | 404 | — | 路由不存在 |
| `GET /api/v1/account/amendments` | 404 | — | 路由不存在 |
| `GET /api/v1/platform_liquidity_programs` | 404 | — | 路由不存在（官方文档亦无 list） |

## 4. 结论

```mermaid
flowchart LR
    A["40 个只读端点"] --> B["4 可认证<br/>实测 2xx"]
    A --> C["20 集合为空<br/>数据未预置"]
    A --> D["8 issuing 族<br/>列表通但空 / 子能力未开通"]
    A --> E["7 无发现路径<br/>路由 404 且无 List 方法"]
    A --> F["1 平台绑定缺失<br/>BINDING_NOT_FOUND"]
```

| 原因 | 数量 | 换更高权限的 key 能解决吗 |
|---|---:|---|
| **可认证**（实测 2xx） | **4** | 已解决 —— 2026-11-29 全部转为 `✅ PASS` |
| 集合为空（数据未预置） | 20 | **可能** —— 多半是账户能力或沙箱数据未开通 |
| issuing 族 | 8 | **部分** —— 列表已通但无数据；`card_profiles` 明确 `feature_not_enabled` |
| 无发现路径（路由 404 + SDK 无 List） | 7 | **不能** —— 拿不到 id，与权限无关 |
| 平台绑定缺失 | 1 | **可能** —— 需把账户绑定到平台 |

## 5. 已转 PASS 的 4 个端点

这 4 个在 2026-11-24 实测到 2xx；2026-11-29 已把测试改为用真实父 id 调用并全部转为 `✅ PASS`（见 [§2.4](#24-已修复的-4-个端点)）：

| 包 | 端点 | 实测响应 |
|---|---|---|
| billing | `GET /api/v1/billing/invoices/{id}/line_item_groups` | `200` `{"items":[]}` |
| core | `GET /api/v1/global_accounts/{id}/aliases` | `200` `{"items":[]}` |
| core | `GET /api/v1/global_accounts/{id}/mandates` | `200` `{"has_more":false,"items":[],"total_count":0}` |
| pa | `GET /api/v1/pa/customers/{id}/generate_client_secret` | `200`，返回真实 `client_secret`（JWT，未在此摘录） |

注意这 4 个的共同点：**它们都是「挂在某个父资源下的集合端点」**，只需要父 id 存在即可，子集合为空也是合法 2xx。这正是它们可认证、而同族 `{id}` 端点不可认证的原因。

## 6. 完整矩阵（40 行）

| # | 包 | 端点 | 类型 | 原因 |
|---:|---|---|---|---|
| 1 | billing | `GET /api/v1/billing/invoices/{id}/line_item_groups` | 集合 | **可认证** |
| 2 | billing | `GET /api/v1/billing/invoices/{id}/line_item_groups/{id}` | 实例 | 集合为空 |
| 3 | core | `GET /api/v1/global_accounts/{id}/aliases` | 集合 | **可认证** |
| 4 | core | `GET /api/v1/global_accounts/{id}/aliases/{id}` | 实例 | 集合为空 |
| 5 | core | `GET /api/v1/global_accounts/{id}/mandates` | 集合 | **可认证** |
| 6 | core | `GET /api/v1/global_accounts/{id}/mandates/{id}` | 实例 | 集合为空 |
| 7 | core | `GET /api/v1/linked_accounts/{id}/balances` | 集合 | 集合为空 |
| 8 | core | `GET /api/v1/linked_accounts/{id}/mandate` | 集合 | 集合为空 |
| 9 | issuing | `GET /api/v1/issuing/authorizations/{id}` | 实例 | issuing 族 |
| 10 | issuing | `GET /api/v1/issuing/card_profiles/{id}` | 实例 | issuing 族（未开通） |
| 11 | issuing | `GET /api/v1/issuing/card_transaction_events/{id}` | 实例 | issuing 族 |
| 12 | issuing | `GET /api/v1/issuing/card_transactions/{id}` | 实例 | issuing 族 |
| 13 | issuing | `GET /api/v1/issuing/digital_wallet_tokens/{id}` | 实例 | issuing 族 |
| 14 | issuing | `GET /api/v1/issuing/lifecycles/{id}` | 实例 | issuing 族 |
| 15 | issuing | `GET /api/v1/issuing/transaction_disputes/{id}` | 实例 | issuing 族 |
| 16 | issuing | `GET /api/v1/issuing/transactions/{id}` | 实例 | issuing 族 |
| 17 | pa | `GET /api/v1/pa/customers/{id}/generate_client_secret` | 集合 | **可认证** |
| 18 | pa | `GET /api/v1/pa/payment_disputes/{id}` | 实例 | 集合为空 |
| 19 | pa | `GET /api/v1/pa/payment_disputes/{id}/related_payment_intents` | 集合 | 集合为空 |
| 20 | payouts | `GET /api/v1/beneficiary_tax_profiles/{id}` | 实例 | 集合为空 |
| 21 | payouts | `GET /api/v1/beneficiary_tax_profiles/{id}/amendments/{id}` | 实例 | 集合为空 |
| 22 | payouts | `GET /api/v1/beneficiary_tax_profiles/{id}/versions` | 集合 | 集合为空 |
| 23 | payouts | `GET /api/v1/beneficiary_tax_profiles/{id}/versions/{id}` | 实例 | 集合为空 |
| 24 | payouts | `GET /api/v1/beneficiary_tax_statements/{id}` | 实例 | 集合为空（需 `tax_year`，补上后 200/0 条） |
| 25 | risk | `GET /api/v1/rfis/{id}` | 实例 | 集合为空 |
| 26 | risk | `GET /api/v1/risk/risk_reports/{id}` | 实例 | 无发现路径 |
| 27 | scale | `GET /api/v1/account/amendments/{id}` | 实例 | 无发现路径 |
| 28 | scale | `GET /api/v1/accounts/invitation_links/{id}` | 实例 | 平台绑定缺失 |
| 29 | scale | `GET /api/v1/accounts/{id}` | 实例 | 集合为空 |
| 30 | scale | `GET /api/v1/accounts/{id}/offboardings` | 集合 | 集合为空 |
| 31 | scale | `GET /api/v1/accounts/{id}/offboardings/{id}` | 实例 | 集合为空 |
| 32 | scale | `GET /api/v1/charges/{id}` | 实例 | 集合为空 |
| 33 | scale | `GET /api/v1/connected_account_transfers/{id}` | 实例 | 集合为空 |
| 34 | scale | `GET /api/v1/hosted_flows/{id}` | 实例 | 无发现路径 |
| 35 | scale | `GET /api/v1/platform_liquidity_programs/{id}` | 实例 | 无发现路径 |
| 36 | scale | `GET /api/v1/platform_liquidity_programs/{id}/program_spending_accounts` | 集合 | 无发现路径 |
| 37 | scale | `GET /api/v1/platform_liquidity_programs/{id}/program_spending_accounts/{id}` | 实例 | 无发现路径 |
| 38 | scale | `GET /api/v1/platform_liquidity_programs/{id}/transactions` | 集合 | 无发现路径 |
| 39 | scale | `GET /api/v1/psp_settlement_intents/{id}` | 实例 | 集合为空 |
| 40 | scale | `GET /api/v1/psp_settlement_splits/{id}` | 实例 | 集合为空 |

「集合」= 路径末段不是 `{id}`，只需父 id 即可；「实例」= 路径末段是 `{id}`，必须沙箱里真有那个对象。

## 7. 三个超出本轮的发现

### 7.1 三个资源没有任何发现路径

`GET /api/v1/risk/risk_reports`、`GET /api/v1/hosted_flows`、`GET /api/v1/account/amendments` 的**列表路由都返回 404**（Spring 风格错误体，形如 `{"status":404,"error":"Not Found","path":"..."}`），并且 SDK 里也没有对应的 `List` 方法。

`platform_liquidity_programs` 更彻底：官方文档本身就没有 list 端点，8 个端点全是 `{id}` 形式（`temp/docs/2026-08-21/scale/platform_liquidity_programs.md`），program id 只能由对方开户时提供。

**这 7 个端点换任何 key 都不会变绿**，除非资源 id 从别处（控制台、对方提供）拿到。

### 7.2 `invitation_links` 缺的是平台绑定，不是参数

`GET /api/v1/accounts/invitation_links` 返回 `400` `{"code":"invalid_argument","message":"BINDING_NOT_FOUND"}`。换成「账户未绑定到平台商户」而不是「参数写错」，与 `source` 为空也吻合。

### 7.3 `generate_client_secret` 真的能用

`GET /api/v1/pa/customers/{id}/generate_client_secret` 返回了可解析的 JWT `client_secret`，说明 pa 的 shopper 侧凭据签发链路是通的。这一条比「返回空列表」更有价值，建议在表格里同步标为通过。

## 8. 复现方法

1. `POST /api/v1/authentication/login`，带 `x-client-id` / `x-api-key` 换 token
2. 后续请求带 `Authorization: Bearer <token>` 与 `x-api-version: 2026-08-21`
3. 按第 3 节的表逐个调前置集合，取 `items[0].id`
4. 用它替换目标端点里的 `{id}`，再请求一次，看状态码

只读 GET，无副作用；不需要创建任何资源。

## 9. 维护约定

- 本文件只记录**原因**，不改任何状态判定。表里的 `✅ PASS` 仍只能由实测 2xx 产生。
- 若某个集合后来有了数据（例如账户开通新能力、沙箱预置了对象），对应行应从「集合为空」移入「可认证」，并同步更新 `docs/api-endpoints.md` 的状态。
- 若某个 404 路由后来上线，对应行同理迁出「无发现路径」。
- 与 `docs/api-endpoints.md` 引用的状态口径（该文件第 4–5 行）保持一致：`✅ PASS | 🔒 <code> | ⚠️ 未认证 | ⏭️ 未测试 | 🚫`，且除 `✅ PASS` 外每行都带原因括注；括号里的原因若发生分类变化，本文件第 2 节的总账与计数要同步改。
- 某一行的原因从「不可测」变成「测过且 2xx」时，先改证据再改状态：本文件对应条目 + `docs/api-endpoints.md` 状态列必须一起动，不许只把状态刷绿。
