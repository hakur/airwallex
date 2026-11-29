# Webhook 测试与取证方法

> 本文描述的是**方法**，不是覆盖证明。读完应该知道：webhook 这一块怎么验、每一层做到什么程度算过、哪些层其实不需要你的服务器。
>
> 文中的代码事实核对于 2026-11-24，引用的行号以当时代码为准。相关文件（尤其是 `webhook/verify.go`）变更后请同步本文对应小节。

## 1. 这份文档解决什么问题

webhook 是这个 SDK 里唯一一类**无法用 API key 自证**的能力：注册地址只能去控制台改，回调只能等对方来发。于是它天然成了测试的盲区——`webhook/` 包下的验签与解析函数至今没有任何测试覆盖，而文档表格里却有显示它们"通过"的行。

本文把 webhook 取证拆成三层，每层给出**可判定的通过标准**：

| 层 | 你要回答的问题 |
|---|---|
| L1 契约层 | 验签与解析这两个纯函数，按我们理解的约定工作吗？ |
| L2 传输层 | 公网上的真实请求，真的能落到本机吗？ |
| L3 语义层 | 对方真实发来的报文，我们的类型定义吃得下吗？ |

关键结论先说：**L1 和 L3 完全不需要服务器、不需要隧道、不需要公网地址**。只有 L2 需要你自备一条通道，而且它做一次就够，不必常驻。

## 2. 为什么 webhook 只能外部取证

四条实证，都可在仓库里复核：

| 事实 | 位置 | 影响 |
|---|---|---|
| webhook 管理 API 对本仓库使用的 key 返回 401 | `docs/api-endpoints.md:588-592`（5 行全为 `🔒 401` / `⚠️ 未认证`） | 注册了什么地址、订阅了哪些事件，代码里读不出来 |
| 包内唯一的测试第一步就退出 | `webhook/webhook_test.go:37-41`：`ListWebhooks` 返回 401 后直接 `return` | 后续断言从不执行，等于没有测试 |
| 该测试文件从未调用验签函数 | `webhook/webhook_test.go` 中 `VerifySignature` 命中数为 0 | 验签、解析、类型全部为 0 覆盖 |
| 表格里唯一的 `✅ PASS` 缺乏依据 | `docs/api-endpoints.md:587` 的"测试"列写 `webhook_test.go`，该文件未调用该函数 | 不能拿它当"已测过"的前提 |

> 如果你的 key 有 webhook 管理权限，也可以直接用 `webhook.Service` 做 CRUD（`endpoint.go`）。本文假定你没有——这是更常见的情况。

## 3. 三层模型总览

```mermaid
flowchart TB
    subgraph L1["L1 契约层 · 全离线"]
        A["VerifySignature<br/>HMAC 约定是否正确"]
        B["ParseEvent<br/>事件外壳能否解析"]
    end
    subgraph L2["L2 传输层 · 手工一次性"]
        C["公网地址 → 隧道 → 本机监听"]
        D["判据：公网请求出现在本机日志"]
    end
    subgraph L3["L3 语义层 · 需要真实报文"]
        E["真实三元组<br/>body + x-timestamp + x-signature"]
        F["DisallowUnknownFields<br/>找出报文有、结构体无的字段"]
    end
    C --> D
    D -->|"捕获"| E
    E --> F
    F -->|"字段缺失"| G["修 webhook/events/*"]
    A --> H["go test ./webhook/..."]
    B --> H
```

| 层 | 判定标准 | 前置条件 | 可复现性 | 当前状态 |
|---|---|---|---|---|
| L1 契约 | `go test ./webhook/...` 通过，且测试真的调用了验签与解析 | 无 | 任何人 | **0 覆盖** |
| L2 传输 | 从公网发起的请求出现在本机日志 | 公网域名 + 隧道 + 本机监听 | 需自备隧道 | **未跑通** |
| L3 语义 | 真实报文能被类型解析，且在 `DisallowUnknownFields` 下无未知字段 | L2 捕获的真实报文 | 任何人（用 testdata） | **无报文** |

## 4. L1 契约层：验签与解析（全离线）

这一层只涉及纯函数，输入输出都在内存里，**不需要网络、不需要客户端实例**：

- `webhook.VerifySignature(payload, timestampHeader, signatureHeader, secret)` — 5 分钟容差
- `webhook.VerifySignatureWithTolerance(...)` — 自定义容差，传 0 跳过时间检查
- `webhook.ParseEvent(payload)` — 解析事件外壳
- `webhook.UnmarshalDataObject[T]` / `webhook.UnmarshalData[T]` — 取 `data.object` 或平铺解析
- `events.ParseEventAs[T]` — 直接解析为强类型事件

判定标准：`go test ./webhook/...` 通过，且测试**确实调用**了上述函数（不是只测 webhook 管理 API）。

当前状态：**0 覆盖**。`webhook/` 下只有一个测试文件、两个测试函数，其中 `TestWebhookLifecycle` 在第一个 401 就返回。所以 `docs/api-endpoints.md:587` 把 `VerifySignature` 标为 `✅ PASS` 是缺依据的——**不要把那一行当作这一层已经通过的证据**。

补测试时注意一条边界：L1 能证明的是"实现符合我们理解的约定"，不能证明"我们理解的约定与 Airwallex 一致"。后者只能靠 L3。

## 5. L2 传输层：公网 → 本机（手工、一次性）

这一层要做的事只有三件，缺一不可：

```mermaid
sequenceDiagram
    participant AWX as Airwallex
    participant CF as 公网入口
    participant TUN as 隧道客户端
    participant APP as 本机监听
    AWX->>CF: POST <你的域名>
    CF->>TUN: 转发
    TUN->>APP: 回源到 <你的端口>
    APP-->>AWX: 200
```

**① 公网入口**：一个能解析到你的隧道服务的域名 `<你的域名>`。

**② 隧道客户端**：把公网流量回源到本机 `<你的端口>`。具体的隧道产品不重要，重要的是**判断入口是否真的指向了你的监听端口**。

**③ 本机监听**：一个最小接收器。它必须具备三条性质：

- **原样读 body**：`io.ReadAll(r.Body)` 之后直接用于验签，绝不解析成结构体再序列化回去。
- **永远回 200**：包括验签失败时。非 2xx 会让对方进入重试，调试期很难分清"重发"与"新事件"。
- **把验签结果当作日志字段**：`signature_ok=true/false`、`event_name`、`payload_len`，用日志表达结果而不是用 HTTP 状态码。

验签需要 `<你的 webhook 密钥>`，它在控制台查看。按本项目约定，这类值只能由环境变量注入，不写进代码、不提交进仓库。

`_examples/webhook_server` 是一个可参考的接收器骨架，但它把监听端口写死在代码里（`main.go:81`），且验签失败时回 401——照抄前必须改这两点。它定位是示例，不是给你直接部署的成品。

**判定标准**：从公网主动发一次请求，本机日志里出现它。就这一条。

**如何判断卡在哪一步**：直接对 `<你的域名>` 发一次 GET，看返回码。

| 现象 | 含义 | 下一步 |
|---|---|---|
| `502 Bad Gateway`，`server: cloudflare` 之类 | 边缘已路由到隧道，但回源无人应答 | 检查本机监听是否真的起来了、端口是否一致 |
| `1033` / `530` 隧道类错误 | 隧道本身没连上或未配置该主机名 | 检查隧道进程与入口配置 |
| `2xx` / `405` | 回源通了 | 换成真实 webhook 事件继续 |

**一次性说明**：L2 只在捕获阶段需要。拿到真实报文之后，接收器可以关掉——后续验证都在 L3，不再依赖公网。

在控制台把回调地址指向 `<你的域名>` 时，注意该地址的**注册状态无法从这个 SDK 读回**：本仓库使用的 key 对 webhook 管理 API 是 401，注册成功与否只能靠"是否收到请求"来确认。

## 6. L3 语义层：真实报文喂类型

`webhook/events/` 下 21 个 `.go` 文件（20 个领域 + 1 个通用外壳）、`webhook/types.go` 里 250 个事件名常量，这些**全部是从官方文档推导来的，从未被真实报文验证过**。

这一层的做法：把 L2 捕获到的原始 body 存成 `testdata`，然后用 `DisallowUnknownFields` 解析，让"报文里有、结构体里没有"的字段当场暴露。

```go
dec := json.NewDecoder(bytes.NewReader(payload))
dec.DisallowUnknownFields()
var evt events.PaymentIntentSucceededEvent
if err := dec.Decode(&evt); err != nil {
    // 未知字段会在这里报错，且错误信息里带字段名
}
```

判定标准：真实报文在该解码器下**零错误**。一旦报未知字段，说明 `webhook/events/*` 少了字段，应据实补齐——这正是 `AGENTS.md` 里"测试应使用 `DisallowUnknownFields` 及时发现字段缺失（当前未实现）"那条约定的落地方式。

两条纪律：

- **不要用伪造报文代替真实报文。** 本项目禁止纯 mock 测试；手工拼的 payload 只能证明"解析器能读我们自己写的东西"。
- **testdata 里存原始字节**，不要重新格式化。格式化会改变字节，验签类断言随之失效。

## 7. 三个坑

### 7.1 自己算一遍签名再自己验，等于没验

`_examples/payment_callback/main.go:140-168` 是一段"演示 webhook 验证"的代码，但它自己用 `computeHMACSignature`（定义在 `main.go:266`，拼接在 `main.go:267`）算出签名，再交给 `webhook.VerifySignature` 验。

两处各写了一遍同样的假设——`main.go:267` 的 `timestamp + string(body)` 与 `webhook/verify.go:52` 的 `timestampHeader + string(payload)`。**两端同错时示例依然通过**，例如真实约定若是带分隔符或用秒级时间戳，这段代码不会报错。

结论：验证签名约定只能用**对方真实发出来的**三元组，不能用我们自己算的。

### 7.2 验签必须用原始字节

`webhook/verify.go:52` 把时间戳字符串与 body **逐字节**拼起来做 HMAC。任何一处字节变化都会失配：

- 解析成结构体再 `json.Marshal` 回去（字段顺序、空格、转义都会变）
- 先做 trim、编码转换、换行归一化
- 中间件提前读走了 body，下游拿到的是空 body

所以接收器里 body 只读一次，读到就用它验签，同时把它原样落盘。

### 7.3 验签失败不要回 401

时间戳容差是 300 秒（`webhook/verify.go:29` 的 `300*1000`）。本机时钟漂移、隧道重试导致的延迟，都可能让一条"其实合法"的请求落在窗口外。

如果此时回 401，对方会按失败策略重试，于是你会看到同一事件反复到达——而真正的新事件反而被淹在重试里。正确做法是**一律回 200**，把 `signature_ok=false` 与失败原因写进日志，事后分析。

## 8. 验证状态

**结论：三层里只剩 L1 验签没做，且已决定不做——`docs/api-endpoints.md:588` 的 `webhook.VerifySignature(...)` 已由 `✅ PASS` 改为 `⏭️ 未测试`。**

| 层 | 状态 | 原因 | 现有证据 |
|---|---|---|---|
| L1 契约 | **未测试（已放弃）** | 验签要 `webhook` 密钥，而本仓库 `.env` 只有 `AIRWALLEX_CLIENT_ID` / `AIRWALLEX_API_KEY`；webhook 管理 API 对当前 key 返回 401（第 5 节），所以密钥读不回来。`webhook_test.go` 本身也从未调用过 `VerifySignature` | `webhook/webhook_test.go` 全文 70 行无一次调用；`docs/api-endpoints.md:588` 记 `⏭️ 未测试` |
| L2 传输 | **已验证通过** | 公网入口确实把流量送到了本机监听，这一层不用再怀疑 | 捕获请求带 `Cf-Ray`、`Cf-Connecting-Ip`、`Cf-Ipcountry`、`X-Forwarded-Proto: https`；本机侧源地址 `[::1]`（cloudflared 出口），公网侧回 `200 ok` |
| L3 语义 | **已有真实报文** | 平台主动投递成功了，真实三元组已落盘；只是按决定没有把它固化成测试 | 2 条真实事件：`payment_intent.created`（`evt_sgpv6bng7hogmq3b5en_q39zqm`，`X-Timestamp: 1795529194795`，`X-Signature: 670188aa…1154fb57`）与 `payment_intent.requires_payment_method`（`evt_sgpv6bng7hogmq3b99k_q39zqm`，`X-Timestamp: 1795529199296`，`X-Signature: 1a01f8ba…73bac84`），来源 `34.142.189.194`（`Cf-Ipcountry: SG`），`User-Agent: ReactorNetty/1.1.23`，body 为原始字节 |

### 8.1 触发方式（不需要人去控制台点任何东西）

在沙箱里正常创建一个 PaymentIntent 就够了：

```bash
POST /api/v1/pa/payment_intents/create   # 100 USD
# → 201，status = REQUIRES_PAYMENT_METHOD
```

平台随后会向已注册的回调地址投递两条事件：`payment_intent.created` 与 `payment_intent.requires_payment_method`。`X-Timestamp` 与 `X-Signature` 都由平台真实生成，body 是平台的原始字节。

也就是说，**L3 需要的「真实报文」可以自己造出来，不需要等人操作**；这条路缺的只有密钥，而密钥不在这台机器上。

上表 L1 / L3 的状态变化时，请连同「证据」列一起更新，不要只改状态。L2 已验证，除非隧道机制改变，不必复查。

## 9. 相关文档

- [`docs/api-endpoints.md`](api-endpoints.md) — Webhook 段的 5 个管理端点行，以及全文状态口径（第 4 行）
- [`docs/full-usage.md`](full-usage.md) — 测试规范与常见陷阱，其中「硬编码 Fake ID」一节与本层的负例写法直接相关
- `webhook/verify.go` — 验签实现，本文所有签名相关论断的依据
- `webhook/events/` — 20 个领域类型文件，L3 要校准的对象
