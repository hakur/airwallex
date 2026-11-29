# _examples/

**25 standalone `package main` examples demonstrating SDK usage across all business domains.**

除常规用法示例外，`_examples` 还是"依赖外部能力/前置资源的完整链路"的承接处：
沙箱无法开通的能力（平台商户资质、PSP 持账、Spend 管理、Webhook 端点管理、
Billing 子能力等）与依赖异步事件/其他 API 产生的资源（发卡授权、争议、RFI、
直接扣款）的正路径链路放在这里；单元测试只保留真实可达的调用与确定性负例。

## STRUCTURE

| Directory | Domain | What it shows |
|---|---|---|
| `quickstart/` | core | Minimal: load from .env, query balances |
| `payment_intent/` | pa | PaymentIntent lifecycle + disputes/settlement records query |
| `payout/` | payouts | Create beneficiary + transfer |
| `platform/` | core | Multi-merchant `OnBehalfOf` |
| `webhook_server/` | webhook | HTTP server receiving and verifying webhooks |
| `webhook_endpoint/` | webhook | Webhook endpoint register/update/delete (needs permission) |
| `fx_conversion/` | fx | Rates and conversions |
| `issuing/` | issuing | Cardholder + virtual card + authorizations/disputes (needs real card transactions) |
| `billing_invoice/` | billing | Create invoice |
| `billing_credit_note/` | billing | Credit note full chain (needs Billing CreditNote capability) |
| `billing_metering/` | billing | Meter + usage events + summaries (needs Billing Meter capability) |
| `global_account/` | core | Global account creation |
| `subscription_recurring/` | billing+pa | Recurring auto-charge |
| `capability/` | capability | Account capability queries |
| `confirmation/` | confirmation | Confirmation letters |
| `finance/` | finance | Financial transactions |
| `risk/` | risk | Sellers + fraud feedback + RFI (needs issuing auth / risk events) |
| `scale/` | scale | Platform accounts + charge + connected transfer (needs platform capability) |
| `scale_hosted_flow/` | scale | Hosted flow + invitation link + program funds (needs connected account) |
| `scale_psp_settlement/` | scale | PSP settlement intent → split → release chain (needs PSP holding account) |
| `simulation/` | simulation | Sandbox simulations + transfer transition + direct debit ops |
| `spend/` | spend | Bills + vendor/purchase order/reimbursement (needs Spend capability) |
| `supporting/` | supporting | Connected stores |
| `subscription_yearly_discount/` | billing | Yearly subscription + coupon discount |
| `payment_callback/` | webhook+pa | PaymentIntent lifecycle + webhook callback demo |

## WHERE TO LOOK

| Task | Location | Notes |
|---|---|---|
| Add new example | Create new subdir, single `main.go` | Follow `quickstart` pattern |
| Minimal example | `quickstart/main.go` | ~30 lines, best starting point |

## CONVENTIONS

- Each example is a self-contained `package main` with exactly one `main.go`
- All use `sdk.WithBaseURL(sdk.SandboxURL)` for safety
- Error handling: `log.Fatal(err)` — examples are not production code
- Context: uses `context.Background()`
- Pattern: create client → call API → print result

## ANTI-PATTERNS

- Do NOT add complex logic — examples should be copy-paste ready (under 100 lines)
- Do NOT require setup beyond `.env` with credentials
- Do NOT add tests to examples — tests live in domain packages
