# API 端点状态跟踪

> 自动同步用。每行 = 一个 API 端点 + Go 函数 + Go 文件 + 测试状态。
> 规则：如果端点已在 Lifecycle 测试中调用，标注 lifecycle 测试名，不单独写测试。状态口径（2026-11-22 沙箱实测）：只有实测到 HTTP 2xx 才记 `✅ PASS`；401/403 及其他实测状态码记 `🔒 <code>`；无可达 2xx 且无确定性状态码记 `⚠️ 未认证`；本地计算、无 HTTP 语义且无测试覆盖的记 `⏭️ 未测试`；官方已移除的端点记 `🚫`。
> 记账口径：**除 `✅ PASS` 外的每一行都在状态后用括号写明无法认证的原因**，各类原因的成因、影响范围与能否靠换权限解决，见 [`docs/testing-limit.md`](testing-limit.md)。`⚠️ 未认证` 与 `⏭️ 未测试` 都不等于通过，不得当作可用性证据。

## Payment Acceptance (pa)

### 支付尝试与争议
| 端点 | 函数 | Go 文件 | 测试 | 状态 |
|------|------|------|------|------|
| `GET /api/v1/pa/payment_attempts/{id}` | GetPaymentAttempt | payment_attempts.go | TestPaymentAttemptLifecycle | ✅ PASS |
| `GET /api/v1/pa/payment_attempts` | ListPaymentAttempts | payment_attempts.go | TestPaymentAttemptLifecycle | ✅ PASS |
| `GET /api/v1/pa/payment_disputes/{id}` | GetPaymentDispute | payment_disputes.go | TestPaymentDisputeLifecycle | 🔒 404（对象不存在或路由未上线） |
| `GET /api/v1/pa/payment_disputes` | ListPaymentDisputes | payment_disputes.go | TestPaymentDisputeLifecycle | ✅ PASS |
| `POST /api/v1/pa/payment_disputes/{id}/accept` | AcceptPaymentDispute | payment_disputes.go | TestPaymentLinkCustomerFundsDisputeNewFlows | 🔒 404（对象不存在或路由未上线） |
| `POST /api/v1/pa/payment_disputes/{id}/challenge` | ChallengePaymentDispute | payment_disputes.go | TestPaymentLinkCustomerFundsDisputeNewFlows | 🔒 404（对象不存在或路由未上线） |
| `POST /api/v1/pa/payment_disputes/{id}/update` | UpdatePaymentDispute | payment_disputes.go | TestPaymentLinkCustomerFundsDisputeNewFlows | 🔒 404（对象不存在或路由未上线） |
| `GET /api/v1/pa/payment_disputes/{id}/related_payment_intents` | ListRelatedPaymentIntentsOfDispute | payment_disputes.go | TestPaymentLinkCustomerFundsDisputeNewFlows | 🔒 404（对象不存在或路由未上线） |

### 配置
| 端点 | 函数 | Go 文件 | 测试 | 状态 |
|------|------|------|------|------|
| `GET /api/v1/pa/config/payment_method_types` | GetPaymentMethodTypes | config.go | TestConfigLifecycle | ✅ PASS |
| `GET /api/v1/pa/config/banks` | GetBanks | config.go | TestConfigLifecycle | ✅ PASS |
| `GET /api/v1/pa/config/convertible_shopper_currencies` | GetConvertibleShopperCurrencies | config.go | TestConfigLifecycle | ✅ PASS |
| `GET /api/v1/pa/config/reserve_plan` | GetReservePlan | config.go | TestConfigLifecycle | ✅ PASS |
| `GET /api/v1/pa/config/applepay/registered_domains` | GetApplePayDomains | config.go | TestConfigLifecycle | ✅ PASS |
| `POST /api/v1/pa/config/applepay/registered_domains/add_items` | AddApplePayDomains | config.go | TestConfigLifecycle | 🔒 400（参数/前置对象/账户能力不满足） |
| `POST /api/v1/pa/config/applepay/registered_domains/remove_items` | RemoveApplePayDomains | config.go | TestConfigLifecycle | ✅ PASS |

### 配置与报价
| 端点 | 函数 | Go 文件 | 测试 | 状态 |
|------|------|------|------|------|
| `POST /api/v1/pa/conversion_quotes/create` | CreateConversionQuote | conversion_quotes.go | TestConversionQuoteLifecycle | ✅ PASS |
| `GET /api/v1/pa/conversion_quotes/{id}` | GetConversionQuote | conversion_quotes.go | TestConversionQuoteLifecycle | ✅ PASS |

### 客户管理
| 端点 | 函数 | Go 文件 | 测试 | 状态 |
|------|------|------|------|------|
| `POST /api/v1/pa/customers/create` | CreateCustomer | customer.go | TestCustomerLifecycle | ✅ PASS |
| `GET /api/v1/pa/customers/{id}` | GetCustomer | customer.go | TestCustomerLifecycle | ✅ PASS |
| `POST /api/v1/pa/customers/{id}/update` | UpdateCustomer | customer.go | TestCustomerLifecycle | ✅ PASS |
| `GET /api/v1/pa/customers` | ListCustomers | customer.go | TestCustomerLifecycle | ✅ PASS |
| `GET /api/v1/pa/customers/{id}/generate_client_secret` | GenerateCustomerClientSecret | customer.go | TestPaymentLinkCustomerFundsDisputeNewFlows | ✅ PASS |
| `GET /api/v1/pa/customer_balance_transactions/{id}` | GetCustomerBalanceTransaction | customer_balance_transactions.go | TestPaymentLinkCustomerFundsDisputeNewFlows | 🔒 404（对象不存在或路由未上线） |

### 参考数据
| 端点 | 函数 | Go 文件 | 测试 | 状态 |
|------|------|------|------|------|
| `GET /api/v1/pa/reference/bin/lookup` | LookupBin | pa_reference_data.go | TestLookupBin | ✅ PASS |

### 终端 (POS)
| 端点 | 函数 | Go 文件 | 测试 | 状态 |
|------|------|------|------|------|
| `POST /api/v1/pa/pos/terminals/create` | CreateTerminal | terminals.go | TestTerminalLifecycle | ✅ PASS |
| `GET /api/v1/pa/pos/terminals/{id}` | GetTerminal | terminals.go | TestTerminalLifecycle | ✅ PASS |
| `POST /api/v1/pa/pos/terminals/{id}/update` | UpdateTerminal | terminals.go | TestTerminalLifecycle | ✅ PASS |
| `GET /api/v1/pa/pos/terminals` | ListTerminals | terminals.go | TestTerminalLifecycle | ✅ PASS |
| `POST /api/v1/pa/pos/terminals/{id}/activate` | ActivateTerminal | terminals.go | TestTerminalLifecycle | ✅ PASS |
| `POST /api/v1/pa/pos/terminals/{id}/deactivate` | DeactivateTerminal | terminals.go | TestTerminalLifecycle | ✅ PASS |
| `POST /api/v1/pa/pos/terminals/{id}/terminate` | TerminateTerminal | terminals.go | TestTerminalLifecycle | ✅ PASS |
| `POST /api/v1/pa/pos/terminals/{id}/reset_password` | ResetTerminalPassword | terminals.go | TestTerminalLifecycle | ✅ PASS |
| `POST /api/v1/pa/pos/terminals/{id}/cancel_current_operation` | CancelCurrentOperation | terminals.go | TestTerminalLifecycle | 🔒 400（参数/前置对象/账户能力不满足） |
| `POST /api/v1/pa/pos/terminals/{id}/process_payment_intent` | ProcessPaymentIntentInTerminal | terminals.go | TestTerminalLifecycle | ✅ PASS |

### 支付链接
| 端点 | 函数 | Go 文件 | 测试 | 状态 |
|------|------|------|------|------|
| `POST /api/v1/pa/payment_links/create` | CreatePaymentLink | payment_link.go | TestPaymentLinkLifecycle | ✅ PASS |
| `GET /api/v1/pa/payment_links/{id}` | GetPaymentLink | payment_link.go | TestPaymentLinkLifecycle | ✅ PASS |
| `GET /api/v1/pa/payment_links` | ListPaymentLinks | payment_link.go | TestPaymentLinkLifecycle | ✅ PASS |
| `POST /api/v1/pa/payment_links/{id}/update` | UpdatePaymentLink | payment_link.go | TestPaymentLinkCustomerFundsDisputeNewFlows | 🔒 400（参数/前置对象/账户能力不满足） |
| `POST /api/v1/pa/payment_links/{id}/activate` | ActivatePaymentLink | payment_link.go | TestPaymentLinkCustomerFundsDisputeNewFlows | 🔒 400（参数/前置对象/账户能力不满足） |
| `POST /api/v1/pa/payment_links/{id}/deactivate` | DeactivatePaymentLink | payment_link.go | TestPaymentLinkCustomerFundsDisputeNewFlows | 🔒 400（参数/前置对象/账户能力不满足） |
| `POST /api/v1/pa/payment_links/{id}/notify_shopper` | NotifyPaymentLinkShopper | payment_link.go | TestPaymentLinkCustomerFundsDisputeNewFlows | 🔒 400（参数/前置对象/账户能力不满足） |

### 退款与支付方式
| 端点 | 函数 | Go 文件 | 测试 | 状态 |
|------|------|------|------|------|
| `POST /api/v1/pa/refunds/create` | CreateRefund | refund.go | TestRefundLifecycle | ✅ PASS |
| `GET /api/v1/pa/refunds/{id}` | GetRefund | refund.go | TestRefundLifecycle | ✅ PASS |
| `GET /api/v1/pa/refunds` | ListRefunds | refund.go | TestRefundLifecycle | ✅ PASS |
| `POST /api/v1/pa/payment_methods/create` | CreatePaymentMethod | payment_method.go | TestPaymentMethodLifecycle | ✅ PASS |
| `GET /api/v1/pa/payment_methods/{id}` | GetPaymentMethod | payment_method.go | TestPaymentMethodLifecycle | ✅ PASS |
| `GET /api/v1/pa/payment_methods` | ListPaymentMethods | payment_method.go | TestPaymentMethodLifecycle | ✅ PASS |
| `POST /api/v1/pa/payment_methods/{id}/disable` | DisablePaymentMethod | payment_method.go | TestPaymentMethodLifecycle | ✅ PASS |
| `POST /api/v1/pa/payment_methods/{id}/update` | UpdatePaymentMethod | payment_method.go | TestPaymentMethodLifecycle | ✅ PASS |

### 核心支付
| 端点 | 函数 | Go 文件 | 测试 | 状态 |
|------|------|------|------|------|
| `POST /api/v1/pa/payment_intents/create` | CreatePaymentIntent | payment_intent.go | TestPaymentIntentLifecycle | ✅ PASS |
| `GET /api/v1/pa/payment_intents/{id}` | GetPaymentIntent | payment_intent.go | TestPaymentIntentLifecycle | ✅ PASS |
| `POST /api/v1/pa/payment_intents/{id}/update` | UpdatePaymentIntent | payment_intent.go | TestPaymentIntentLifecycle | ✅ PASS |
| `POST /api/v1/pa/payment_intents/{id}/cancel` | CancelPaymentIntent | payment_intent.go | TestPaymentIntentLifecycle | ✅ PASS |
| `GET /api/v1/pa/payment_intents` | ListPaymentIntents | payment_intent.go | TestPaymentIntentLifecycle | ✅ PASS |
| `POST /api/v1/pa/payment_intents/{id}/confirm` | ConfirmPaymentIntent | payment_intent.go | TestPaymentIntentLifecycle | ✅ PASS |
| `POST /api/v1/pa/payment_intents/{id}/capture` | CapturePaymentIntent | payment_intent.go | TestPaymentIntentLifecycle | ⚠️ 未认证（无可达 2xx，也未拿到确定性状态码） |
| `POST /api/v1/pa/payment_intents/{id}/confirm_continue` | ConfirmPaymentIntentContinue | payment_intent.go | TestPaymentIntentAndConsentNewFlows | 🔒 404（对象不存在或路由未上线） |
| `POST /api/v1/pa/payment_intents/{id}/increment_authorization` | IncrementAuthorization | payment_intent.go | TestPaymentIntentAndConsentNewFlows | 🔒 404（对象不存在或路由未上线） |

### 海关申报与资金拆分
| 端点 | 函数 | Go 文件 | 测试 | 状态 |
|------|------|------|------|------|
| `POST /api/v1/pa/customs_declarations/create` | CreateCustomsDeclaration | customs_declarations.go | TestCustomsDeclarationLifecycle | 🔒 400（参数/前置对象/账户能力不满足） |
| `GET /api/v1/pa/customs_declarations/{id}` | GetCustomsDeclaration | customs_declarations.go | TestCustomsDeclarationLifecycle | 🔒 404（对象不存在或路由未上线） |
| `POST /api/v1/pa/customs_declarations/{id}/update` | UpdateCustomsDeclaration | customs_declarations.go | TestCustomsDeclarationLifecycle | ⚠️ 未认证（无可达 2xx，也未拿到确定性状态码） |
| `POST /api/v1/pa/customs_declarations/{id}/redeclare` | RedeclareCustomsDeclaration | customs_declarations.go | TestCustomsDeclarationLifecycle | ⚠️ 未认证（无可达 2xx，也未拿到确定性状态码） |
| `POST /api/v1/pa/funds_splits/create` | CreateFundsSplit | funds_splits.go | TestFundsSplitLifecycle | 🔒 400（参数/前置对象/账户能力不满足） |
| `GET /api/v1/pa/funds_splits/{id}` | GetFundsSplit | funds_splits.go | TestFundsSplitLifecycle | 🔒 404（对象不存在或路由未上线） |
| `GET /api/v1/pa/funds_splits` | ListFundsSplits | funds_splits.go | TestFundsSplitLifecycle | ✅ PASS |
| `POST /api/v1/pa/funds_split_reversals/create` | CreateFundsSplitReversal | funds_split_reversals.go | TestFundsSplitReversalLifecycle | ⚠️ 未认证（无可达 2xx，也未拿到确定性状态码） |
| `GET /api/v1/pa/funds_split_reversals/{id}` | GetFundsSplitReversal | funds_split_reversals.go | TestFundsSplitReversalLifecycle | 🔒 404（对象不存在或路由未上线） |
| `GET /api/v1/pa/funds_split_reversals` | ListFundsSplitReversals | funds_split_reversals.go | TestFundsSplitReversalLifecycle | ✅ PASS |
| `POST /api/v1/pa/funds_splits/{id}/release` | ReleaseFundsSplit | funds_splits.go | TestPaymentLinkCustomerFundsDisputeNewFlows | 🔒 404（对象不存在或路由未上线） |

### 支付同意
| 端点 | 函数 | Go 文件 | 测试 | 状态 |
|------|------|------|------|------|
| `POST /api/v1/pa/payment_consents/create` | CreatePaymentConsent | payment_consents.go | TestPaymentConsentLifecycle | ✅ PASS |
| `GET /api/v1/pa/payment_consents/{id}` | GetPaymentConsent | payment_consents.go | TestPaymentConsentLifecycle | ✅ PASS |
| `GET /api/v1/pa/payment_consents` | ListPaymentConsents | payment_consents.go | TestPaymentConsentLifecycle | ✅ PASS |
| `POST /api/v1/pa/payment_consents/{id}/update` | UpdatePaymentConsent | payment_consents.go | TestPaymentIntentAndConsentNewFlows | 🔒 404（对象不存在或路由未上线） |
| `POST /api/v1/pa/payment_consents/{id}/disable` | DisablePaymentConsent | payment_consents.go | TestPaymentIntentAndConsentNewFlows | 🔒 404（对象不存在或路由未上线） |
| `POST /api/v1/pa/payment_consents/{id}/verify` | VerifyPaymentConsent | payment_consents.go | TestPaymentIntentAndConsentNewFlows | 🔒 404（对象不存在或路由未上线） |
| `POST /api/v1/pa/payment_consents/{id}/verify_continue` | VerifyContinuePaymentConsent | payment_consents.go | TestPaymentIntentAndConsentNewFlows | 🔒 404（对象不存在或路由未上线） |

### 结算
| 端点 | 函数 | Go 文件 | 测试 | 状态 |
|------|------|------|------|------|
| `GET /api/v1/pa/settlement_records` | ListSettlementRecords | settlement_records.go | TestSettlementRecordLifecycle | ✅ PASS |

---

## Core Resources (core)

| 端点 | 函数 | Go 文件 | 测试 | 状态 |
|------|------|------|------|------|
| `GET /api/v1/balances/current` | GetCurrentBalances | balance.go | TestGetCurrentBalances | ✅ PASS |
| `GET /api/v1/balances/history` | GetBalanceHistory | balance.go | TestBalanceHistory | ✅ PASS |
| `POST /api/v1/deposits/create` | CreateDeposit | deposit.go | TestDepositLifecycle | 🔒 400（参数/前置对象/账户能力不满足） |
| `GET /api/v1/deposits/{id}` | GetDeposit | deposit.go | TestDepositLifecycle | ✅ PASS |
| `GET /api/v1/deposits` | ListDeposits | deposit.go | TestDepositLifecycle | ✅ PASS |
| `GET /api/v1/direct_debits/{id}` | GetDirectDebit | direct_debits.go | TestDirectDebitsListAndGet | 🔒 400（参数/前置对象/账户能力不满足） |
| `GET /api/v1/direct_debits` | ListDirectDebits | direct_debits.go | TestDirectDebitsListAndGet | ✅ PASS |
| `POST /api/v1/direct_debits/{id}/cancel` | CancelDirectDebit | direct_debits.go | TestDirectDebitsListAndGet | ⚠️ 未认证（无可达 2xx，也未拿到确定性状态码） |
| `POST /api/v1/global_accounts/create` | CreateGlobalAccount | global_account.go | TestGlobalAccountLifecycle | 🔒 400（参数/前置对象/账户能力不满足） |
| `POST /api/v1/global_accounts/{id}/close` | DeleteGlobalAccount | global_account.go | TestGlobalAccountLifecycle | ⚠️ 未认证（无可达 2xx，也未拿到确定性状态码） |
| `GET /api/v1/global_accounts/{id}` | GetGlobalAccount | global_account.go | TestGlobalAccountLifecycle | ✅ PASS |
| `GET /api/v1/global_accounts/{id}/bank_details` | GetGlobalAccountBankDetails | global_account.go | TestGlobalAccountLifecycle | 🚫 已移除 |
| `GET /api/v1/global_accounts/{id}/transactions` | GetGlobalAccountTransactions | global_account.go | TestGlobalAccountLifecycle | 🔒 400（参数/前置对象/账户能力不满足） |
| `GET /api/v1/global_accounts` | ListGlobalAccounts | global_account.go | TestGlobalAccountLifecycle | ✅ PASS |
| `POST /api/v1/global_accounts/{id}/update` | UpdateGlobalAccount | global_account.go | TestGlobalAccountLifecycle | ⚠️ 未认证（无可达 2xx，也未拿到确定性状态码） |
| `POST /api/v1/linked_accounts/create` | CreateLinkedAccount | linked_account.go | TestLinkedAccountLifecycle | 🔒 400（参数/前置对象/账户能力不满足） |
| `GET /api/v1/linked_accounts/{id}` | GetLinkedAccount | linked_account.go | TestLinkedAccountLifecycle | 🔒 400（参数/前置对象/账户能力不满足） |
| `GET /api/v1/linked_accounts` | ListLinkedAccounts | linked_account.go | TestLinkedAccountLifecycle | ✅ PASS |
| `GET /api/v1/global_accounts/{id}/aliases` | ListGlobalAccountAliases | global_account.go | TestGlobalAccountNewFlows | ✅ PASS |
| `GET /api/v1/global_accounts/{id}/aliases/{id}` | GetGlobalAccountAlias | global_account.go | TestGlobalAccountNewFlows | 🔒 400（参数/前置对象/账户能力不满足） |
| `POST /api/v1/global_accounts/{id}/aliases/create` | CreateGlobalAccountAlias | global_account.go | TestGlobalAccountNewFlows | 🔒 400（参数/前置对象/账户能力不满足） |
| `POST /api/v1/global_accounts/{id}/aliases/{id}/cancel` | CancelGlobalAccountAlias | global_account.go | TestGlobalAccountNewFlows | 🔒 400（参数/前置对象/账户能力不满足） |
| `POST /api/v1/global_accounts/{id}/aliases/{id}/initiate_port` | InitiatePortGlobalAccountAlias | global_account.go | TestGlobalAccountNewFlows | 🔒 400（参数/前置对象/账户能力不满足） |
| `POST /api/v1/global_accounts/{id}/aliases/{id}/request_new_verification_code` | RequestNewVerificationCodeGlobalAccountAlias | global_account.go | TestGlobalAccountNewFlows | 🔒 400（参数/前置对象/账户能力不满足） |
| `POST /api/v1/global_accounts/{id}/aliases/{id}/submit_verification_code` | SubmitVerificationCodeGlobalAccountAlias | global_account.go | TestGlobalAccountNewFlows | 🔒 400（参数/前置对象/账户能力不满足） |
| `GET /api/v1/global_accounts/{id}/mandates` | ListGlobalAccountMandates | global_account.go | TestGlobalAccountNewFlows | ✅ PASS |
| `GET /api/v1/global_accounts/{id}/mandates/{id}` | GetGlobalAccountMandate | global_account.go | TestGlobalAccountNewFlows | 🔒 400（参数/前置对象/账户能力不满足） |
| `POST /api/v1/global_accounts/{id}/mandates/{id}/cancel` | CancelGlobalAccountMandate | global_account.go | TestGlobalAccountNewFlows | 🔒 400（参数/前置对象/账户能力不满足） |
| `POST /api/v1/global_accounts/{id}/generate_statement_letter` | GenerateGlobalAccountStatementLetter | global_account.go | TestGlobalAccountNewFlows | 🔒 400（参数/前置对象/账户能力不满足） |
| `POST /api/v1/linked_accounts/auth` | AuthLinkedAccount | linked_account.go | TestLinkedAccountNewFlows | 🔒 400（参数/前置对象/账户能力不满足） |
| `POST /api/v1/linked_accounts/{id}/auth` | RefreshLinkedAccountAuth | linked_account.go | TestLinkedAccountNewFlows | 🔒 400（参数/前置对象/账户能力不满足） |
| `POST /api/v1/linked_accounts/{id}/complete_auth` | CompleteLinkedAccountAuth | linked_account.go | TestLinkedAccountNewFlows | 🔒 400（参数/前置对象/账户能力不满足） |
| `POST /api/v1/linked_accounts/{id}/confirm` | ConfirmLinkedAccount | linked_account.go | TestLinkedAccountNewFlows | 🔒 400（参数/前置对象/账户能力不满足） |
| `POST /api/v1/linked_accounts/{id}/suspend` | SuspendLinkedAccount | linked_account.go | TestLinkedAccountNewFlows | 🔒 400（参数/前置对象/账户能力不满足） |
| `POST /api/v1/linked_accounts/{id}/verify_microdeposits` | VerifyLinkedAccountMicrodeposits | linked_account.go | TestLinkedAccountNewFlows | 🔒 400（参数/前置对象/账户能力不满足） |
| `GET /api/v1/linked_accounts/{id}/mandate` | GetLinkedAccountMandate | linked_account.go | TestLinkedAccountNewFlows | 🔒 400（参数/前置对象/账户能力不满足） |
| `POST /api/v1/linked_accounts/{id}/mandate` | CreateLinkedAccountMandate | linked_account.go | TestLinkedAccountNewFlows | 🔒 400（参数/前置对象/账户能力不满足） |
| `GET /api/v1/linked_accounts/{id}/balances` | GetLinkedAccountBalances | linked_account.go | TestLinkedAccountNewFlows | 🔒 400（参数/前置对象/账户能力不满足） |
---

## Payouts (payouts)

| 端点 | 函数 | Go 文件 | 测试 | 状态 |
|------|------|------|------|------|
| `POST /api/v1/batch_transfers/create` | CreateBatchTransfer | batch_transfer.go | TestBatchTransferLifecycle | ✅ PASS |
| `GET /api/v1/batch_transfers/{id}` | GetBatchTransfer | batch_transfer.go | TestBatchTransferLifecycle | ✅ PASS |
| `GET /api/v1/batch_transfers` | ListBatchTransfers | batch_transfer.go | TestBatchTransferLifecycle | ✅ PASS |
| `POST /api/v1/batch_transfers/{id}/delete` | DeleteBatchTransfer | batch_transfer.go | TestBatchTransferLifecycle | ✅ PASS |
| `POST /api/v1/batch_transfers/{id}/add_items` | AddBatchTransferItems | batch_transfer.go | TestBatchTransferLifecycle | ✅ PASS |
| `POST /api/v1/batch_transfers/{id}/delete_items` | DeleteBatchTransferItems | batch_transfer.go | TestBatchTransferLifecycle | ✅ PASS |
| `GET /api/v1/batch_transfers/{id}/items` | ListBatchTransferItems | batch_transfer.go | TestBatchTransferLifecycle | ✅ PASS |
| `POST /api/v1/batch_transfers/{id}/quote` | QuoteBatchTransfer | batch_transfer.go | TestBatchTransferLifecycle | ✅ PASS |
| `POST /api/v1/batch_transfers/{id}/submit` | SubmitBatchTransfer | batch_transfer.go | TestBatchTransferLifecycle | 🔒 400（参数/前置对象/账户能力不满足） |
| `POST /api/v1/beneficiaries/create` | CreateBeneficiary | beneficiary.go | TestBeneficiaryLifecycle | ✅ PASS |
| `POST /api/v1/beneficiaries/{id}/delete` | DeleteBeneficiary | beneficiary.go | TestBeneficiaryLifecycle | ✅ PASS |
| `GET /api/v1/beneficiaries/{id}` | GetBeneficiary | beneficiary.go | TestBeneficiaryLifecycle | ✅ PASS |
| `GET /api/v1/beneficiaries` | ListBeneficiaries | beneficiary.go | TestBeneficiaryLifecycle | ✅ PASS |
| `POST /api/v1/beneficiaries/{id}/update` | UpdateBeneficiary | beneficiary.go | TestBeneficiaryLifecycle | ✅ PASS |
| `POST /api/v1/beneficiaries/validate` | ValidateBeneficiary | beneficiary.go | TestBeneficiaryLifecycle | ✅ PASS |
| `POST /api/v1/beneficiaries/verify_account` | VerifyAccount | beneficiary.go | TestBeneficiaryLifecycle | ✅ PASS |
| `POST /api/v1/beneficiary_api_schemas/generate` | GenerateAPISchema | beneficiary.go | TestBeneficiaryLifecycle | ✅ PASS |
| `POST /api/v1/beneficiary_form_schemas/generate` | GenerateFormSchema | beneficiary.go | TestBeneficiaryLifecycle | ✅ PASS |
| `GET /api/v1/beneficiary_form_schemas/supported_financial_institutions` | GetSupportedFinancialInstitutions | beneficiary.go | TestBeneficiaryLifecycle | ✅ PASS |
| `POST /api/v1/transfers/{id}/cancel` | CancelTransfer | transfer.go | TestTransferLifecycle | 🔒 400（参数/前置对象/账户能力不满足） |
| `POST /api/v1/transfers/create` | CreateTransfer | transfer.go | TestTransferLifecycle | ✅ PASS |
| `GET /api/v1/transfers/{id}` | GetTransfer | transfer.go | TestTransferLifecycle | ✅ PASS |
| `GET /api/v1/transfers` | ListTransfers | transfer.go | TestTransferLifecycle | ✅ PASS |
| `POST /api/v1/transfers/validate` | ValidateTransfer | transfer.go | TestTransferLifecycle | ✅ PASS |
| `POST /api/v1/transfers/{id}/confirm_funding` | ConfirmTransferFunding | transfer.go | TestTransferLifecycle | 🔒 400（参数/前置对象/账户能力不满足） |
| `GET /api/v1/beneficiary_tax_profiles` | ListBeneficiaryTaxProfiles | beneficiary_tax.go | TestBeneficiaryTaxLifecycle | ✅ PASS |
| `GET /api/v1/beneficiary_tax_profiles/{id}` | GetBeneficiaryTaxProfile | beneficiary_tax.go | TestBeneficiaryTaxLifecycle | 🔒 400（参数/前置对象/账户能力不满足） |
| `POST /api/v1/beneficiary_tax_profiles/create` | CreateBeneficiaryTaxProfile | beneficiary_tax.go | TestBeneficiaryTaxLifecycle | 🔒 400（参数/前置对象/账户能力不满足） |
| `GET /api/v1/beneficiary_tax_profiles/{id}/versions` | ListBeneficiaryTaxProfileVersions | beneficiary_tax.go | TestBeneficiaryTaxLifecycle | 🔒 400（参数/前置对象/账户能力不满足） |
| `GET /api/v1/beneficiary_tax_profiles/{id}/versions/{id}` | GetBeneficiaryTaxProfileVersion | beneficiary_tax.go | TestBeneficiaryTaxLifecycle | 🔒 400（参数/前置对象/账户能力不满足） |
| `POST /api/v1/beneficiary_tax_profiles/{id}/versions/{id}/download` | DownloadBeneficiaryTaxProfileVersion | beneficiary_tax.go | TestBeneficiaryTaxLifecycle | 🔒 400（参数/前置对象/账户能力不满足） |
| `GET /api/v1/beneficiary_tax_profiles/{id}/amendments/{id}` | GetBeneficiaryTaxProfileAmendment | beneficiary_tax.go | TestBeneficiaryTaxLifecycle | 🔒 400（参数/前置对象/账户能力不满足） |
| `POST /api/v1/beneficiary_tax_profiles/{id}/amendments/create` | CreateBeneficiaryTaxProfileAmendment | beneficiary_tax.go | TestBeneficiaryTaxLifecycle | 🔒 400（参数/前置对象/账户能力不满足） |
| `POST /api/v1/beneficiary_tax_profiles/{id}/download` | DownloadBeneficiaryTaxProfile | beneficiary_tax.go | TestBeneficiaryTaxLifecycle | 🔒 400（参数/前置对象/账户能力不满足） |
| `GET /api/v1/beneficiary_tax_statements` | ListBeneficiaryTaxStatements | beneficiary_tax.go | TestBeneficiaryTaxLifecycle | ✅ PASS |
| `GET /api/v1/beneficiary_tax_statements/{id}` | GetBeneficiaryTaxStatement | beneficiary_tax.go | TestBeneficiaryTaxLifecycle | 🔒 400（参数/前置对象/账户能力不满足） |
| `POST /api/v1/beneficiary_tax_statements/{id}/submit` | SubmitBeneficiaryTaxStatement | beneficiary_tax.go | TestBeneficiaryTaxLifecycle | 🔒 400（参数/前置对象/账户能力不满足） |
| `POST /api/v1/beneficiary_tax_statements/{id}/download` | DownloadBeneficiaryTaxStatement | beneficiary_tax.go | TestBeneficiaryTaxLifecycle | 🔒 400（参数/前置对象/账户能力不满足） |
---

## Transactional FX (fx)

| 端点 | 函数 | Go 文件 | 测试 | 状态 |
|------|------|------|------|------|
| `POST /api/v1/fx/conversions/create` | CreateConversion | conversion.go | TestConversionLifecycle | ✅ PASS |
| `GET /api/v1/fx/conversions/{id}` | GetConversion | conversion.go | TestConversionLifecycle | ✅ PASS |
| `GET /api/v1/fx/conversions` | ListConversions | conversion.go | TestConversionLifecycle | ✅ PASS |
| `POST /api/v1/fx/conversion_amendments/create` | CreateConversionAmendment | conversion_amendment.go | TestConversionAmendmentLifecycle | ✅ PASS |
| `POST /api/v1/fx/quotes/create` | CreateQuote | quote.go | TestQuoteLifecycle | ✅ PASS |
| `GET /api/v1/fx/quotes/{id}` | GetQuote | quote.go | TestQuoteLifecycle | ✅ PASS |
| `GET /api/v1/fx/rates/current` | GetRates | rate.go | TestRateLifecycle | ✅ PASS |
| `GET /api/v1/fx/conversion_amendments` | ListConversionAmendments | conversion_amendment.go | TestConversionAmendmentLifecycle | ✅ PASS |
| `GET /api/v1/fx/conversion_amendments/{id}` | GetConversionAmendment | conversion_amendment.go | TestConversionAmendmentLifecycle | ✅ PASS |
| `POST /api/v1/fx/conversion_amendments/quote` | CreateConversionAmendmentQuote | conversion_amendment.go | TestConversionAmendmentLifecycle | 🔒 400（参数/前置对象/账户能力不满足） |
---

## Issuing (issuing)

| 端点 | 函数 | Go 文件 | 测试 | 状态 |
|------|------|------|------|------|
| `GET /api/v1/issuing/authorizations/{id}` | GetAuthorization | authorization.go | TestAuthorizationLifecycle | 🔒 400（参数/前置对象/账户能力不满足） |
| `GET /api/v1/issuing/authorizations` | ListAuthorizations | authorization.go | TestAuthorizationLifecycle | ✅ PASS |
| `POST /api/v1/issuing/cards/create` | CreateCard | card.go | TestCardLifecycle | 🔒 400（参数/前置对象/账户能力不满足） |
| `GET /api/v1/issuing/cards/{id}` | GetCard | card.go | TestCardLifecycle | 🔒 400（参数/前置对象/账户能力不满足） |
| `GET /api/v1/issuing/cards` | ListCards | card.go | TestCardLifecycle | ✅ PASS |
| `POST /api/v1/issuing/cards/{id}/update` | UpdateCard | card.go | TestCardLifecycle | ⚠️ 未认证（无可达 2xx，也未拿到确定性状态码） |
| `POST /api/v1/issuing/cards/{id}/activate` | ActivateCard | card.go | TestCardLifecycle | ⚠️ 未认证（无可达 2xx，也未拿到确定性状态码） |
| `GET /api/v1/issuing/cards/{id}/details` | GetCardDetails | card.go | TestCardLifecycle | 🔒 400（参数/前置对象/账户能力不满足） |
| `GET /api/v1/issuing/cards/{id}/limits` | GetCardLimits | card.go | TestCardLifecycle | 🔒 400（参数/前置对象/账户能力不满足） |
| `GET /api/v1/issuing/card_transaction_events/{id}` | GetCardTransactionEvent | card_transaction_events.go | TestCardTransactionEventLifecycle | 🔒 400（参数/前置对象/账户能力不满足） |
| `GET /api/v1/issuing/card_transaction_events` | ListCardTransactionEvents | card_transaction_events.go | TestCardTransactionEventLifecycle | ✅ PASS |
| `GET /api/v1/issuing/lifecycles/{id}` | GetLifecycle | card_transaction_lifecycles.go | TestCardTransactionLifecycleLifecycle | 🔒 400（参数/前置对象/账户能力不满足） |
| `GET /api/v1/issuing/lifecycles` | ListLifecycles | card_transaction_lifecycles.go | TestCardTransactionLifecycleLifecycle | ✅ PASS |
| `POST /api/v1/issuing/cardholders/create` | CreateCardholder | cardholder.go | TestCardholderLifecycle | ✅ PASS |
| `GET /api/v1/issuing/cardholders/{id}` | GetCardholder | cardholder.go | TestCardholderLifecycle | ✅ PASS |
| `GET /api/v1/issuing/cardholders` | ListCardholders | cardholder.go | TestCardholderLifecycle | ✅ PASS |
| `POST /api/v1/issuing/cardholders/{id}/update` | UpdateCardholder | cardholder.go | TestCardholderLifecycle | ✅ PASS |
| `POST /api/v1/issuing/cardholders/{id}/delete` | DeleteCardholder | cardholder.go | TestCardholderLifecycle | ✅ PASS |
| `GET /api/v1/issuing/config` | GetConfig | config.go | TestConfig | ✅ PASS |
| `POST /api/v1/issuing/config/update` | UpdateConfig | config.go | TestConfig | ✅ PASS |
| `GET /api/v1/issuing/digital_wallet_tokens/{id}` | GetDigitalWalletToken | digital_wallet_tokens.go | TestDigitalWalletTokenLifecycle | 🔒 400（参数/前置对象/账户能力不满足） |
| `GET /api/v1/issuing/digital_wallet_tokens` | ListDigitalWalletTokens | digital_wallet_tokens.go | TestDigitalWalletTokenLifecycle | ✅ PASS |
| `GET /api/v1/issuing/merchant_brands/{id}` | GetMerchantBrand | merchant_brands.go | TestMerchantBrandLifecycle | ✅ PASS |
| `GET /api/v1/issuing/merchant_brands` | ListMerchantBrands | merchant_brands.go | TestMerchantBrandLifecycle | ✅ PASS |
| `GET /api/v1/issuing/transactions/{id}` | GetTransaction | transaction.go | TestTransactionLifecycle | 🔒 400（参数/前置对象/账户能力不满足） |
| `GET /api/v1/issuing/transactions` | ListTransactions | transaction.go | TestTransactionLifecycle | ✅ PASS |
| `POST /api/v1/issuing/transaction_disputes/create` | CreateTransactionDispute | transaction_disputes.go | TestTransactionDisputeLifecycle | 🔒 400（参数/前置对象/账户能力不满足） |
| `GET /api/v1/issuing/transaction_disputes/{id}` | GetTransactionDispute | transaction_disputes.go | TestTransactionDisputeLifecycle | 🔒 400（参数/前置对象/账户能力不满足） |
| `GET /api/v1/issuing/transaction_disputes` | ListTransactionDisputes | transaction_disputes.go | TestTransactionDisputeLifecycle | ✅ PASS |
| `POST /api/v1/issuing/transaction_disputes/{id}/update` | UpdateTransactionDispute | transaction_disputes.go | TestTransactionDisputeLifecycle | 🔒 400（参数/前置对象/账户能力不满足） |
| `POST /api/v1/issuing/transaction_disputes/{id}/cancel` | CancelTransactionDispute | transaction_disputes.go | TestTransactionDisputeLifecycle | 🔒 400（参数/前置对象/账户能力不满足） |
| `POST /api/v1/issuing/transaction_disputes/{id}/submit` | SubmitTransactionDispute | transaction_disputes.go | TestTransactionDisputeLifecycle | 🔒 400（参数/前置对象/账户能力不满足） |
| `GET /api/v1/issuing/card_profiles` | ListCardProfiles | card_profiles.go | TestCardProfileAndTransactionLifecycle | 🔒 400（参数/前置对象/账户能力不满足） |
| `GET /api/v1/issuing/card_profiles/{id}` | GetCardProfile | card_profiles.go | TestCardProfileAndTransactionLifecycle | 🔒 400（参数/前置对象/账户能力不满足） |
| `GET /api/v1/issuing/card_transactions` | ListCardTransactions | card_transactions.go | TestCardProfileAndTransactionLifecycle | ✅ PASS |
| `GET /api/v1/issuing/card_transactions/{id}` | GetCardTransaction | card_transactions.go | TestCardProfileAndTransactionLifecycle | 🔒 400（参数/前置对象/账户能力不满足） |
| `POST /api/v1/issuing/cards/{id}/provision_digital_token` | ProvisionDigitalToken | card_profiles.go | TestDigitalWalletTokenLifecycleOperation | 🔒 500（服务端内部错误） |
| `POST /api/v1/issuing/digital_wallet_tokens/{id}/lifecycle` | ManageDigitalWalletTokenLifecycle | digital_wallet_token_lifecycle.go | TestDigitalWalletTokenLifecycleOperation | 🔒 500（服务端内部错误） |
---

## Billing (billing)

| 端点 | 函数 | Go 文件 | 测试 | 状态 |
|------|------|------|------|------|
| `POST /api/v1/billing/billing_customers/create` | CreateBillingCustomer | billing_customers.go | TestBillingCustomerLifecycle | ✅ PASS |
| `GET /api/v1/billing/billing_customers/{id}` | GetBillingCustomer | billing_customers.go | TestBillingCustomerLifecycle | ✅ PASS |
| `GET /api/v1/billing/billing_customers` | ListBillingCustomers | billing_customers.go | TestBillingCustomerLifecycle | ✅ PASS |
| `POST /api/v1/billing/billing_customers/{id}/update` | UpdateBillingCustomer | billing_customers.go | TestBillingCustomerLifecycle | ✅ PASS |
| `GET /api/v1/billing/billing_transactions/{id}` | GetBillingTransaction | billing_transactions.go | TestBillingTransactionLifecycle | 🔒 400（参数/前置对象/账户能力不满足） |
| `GET /api/v1/billing/billing_transactions` | ListBillingTransactions | billing_transactions.go | TestBillingTransactionLifecycle | ✅ PASS |
| `POST /api/v1/billing/billing_checkouts/{id}/cancel` | CancelCheckout | checkouts.go | TestCheckoutLifecycle | ✅ PASS |
| `POST /api/v1/billing/billing_checkouts/create` | CreateCheckout | checkouts.go | TestCheckoutLifecycle | ✅ PASS |
| `GET /api/v1/billing/billing_checkouts/{id}` | GetCheckout | checkouts.go | TestCheckoutLifecycle | ✅ PASS |
| `GET /api/v1/billing/billing_checkouts` | ListCheckouts | checkouts.go | TestCheckoutLifecycle | ✅ PASS |
| `POST /api/v1/billing/billing_checkouts/{id}/update` | UpdateCheckout | checkouts.go | TestCheckoutLifecycle | ✅ PASS |
| `POST /api/v1/billing/coupons/create` | CreateCoupon | coupons.go | TestCouponLifecycle | 🔒 401（当前密钥无该 API 权限） |
| `GET /api/v1/billing/coupons/{id}` | GetCoupon | coupons.go | TestCouponLifecycle | 🔒 401（当前密钥无该 API 权限） |
| `GET /api/v1/billing/coupons` | ListCoupons | coupons.go | TestCouponLifecycle | 🔒 401（当前密钥无该 API 权限） |
| `POST /api/v1/billing/coupons/{id}/update` | UpdateCoupon | coupons.go | TestCouponLifecycle | ⚠️ 未认证（无可达 2xx，也未拿到确定性状态码） |
| `POST /api/v1/billing/credit_notes/{id}/add_line_items` | AddCreditNoteLineItems | credit_notes.go | TestCreditNoteLifecycle | ⚠️ 未认证（无可达 2xx，也未拿到确定性状态码） |
| `POST /api/v1/billing/credit_notes/create` | CreateCreditNote | credit_notes.go | TestCreditNoteLifecycle | 🔒 401（当前密钥无该 API 权限） |
| `POST /api/v1/billing/credit_notes/{id}/delete` | DeleteCreditNote | credit_notes.go | TestCreditNoteLifecycle | ⚠️ 未认证（无可达 2xx，也未拿到确定性状态码） |
| `POST /api/v1/billing/credit_notes/{id}/delete_line_items` | DeleteCreditNoteLineItems | credit_notes.go | TestCreditNoteLifecycle | ⚠️ 未认证（无可达 2xx，也未拿到确定性状态码） |
| `POST /api/v1/billing/credit_notes/{id}/finalize` | FinalizeCreditNote | credit_notes.go | TestCreditNoteLifecycle | ⚠️ 未认证（无可达 2xx，也未拿到确定性状态码） |
| `GET /api/v1/billing/credit_notes/{id}` | GetCreditNote | credit_notes.go | TestCreditNoteLifecycle | 🔒 401（当前密钥无该 API 权限） |
| `GET /api/v1/billing/credit_notes/{id}/line_items/{id}` | GetCreditNoteLineItem | credit_notes.go | TestCreditNoteLifecycle | 🔒 401（当前密钥无该 API 权限） |
| `GET /api/v1/billing/credit_notes/{id}/line_items` | ListCreditNoteLineItems | credit_notes.go | TestCreditNoteLifecycle | 🔒 401（当前密钥无该 API 权限） |
| `GET /api/v1/billing/credit_notes` | ListCreditNotes | credit_notes.go | TestCreditNoteLifecycle | 🔒 401（当前密钥无该 API 权限） |
| `POST /api/v1/billing/credit_notes/preview` | PreviewCreditNote | credit_notes.go | TestCreditNoteLifecycle | ⚠️ 未认证（无可达 2xx，也未拿到确定性状态码） |
| `POST /api/v1/billing/credit_notes/{id}/update` | UpdateCreditNote | credit_notes.go | TestCreditNoteLifecycle | ⚠️ 未认证（无可达 2xx，也未拿到确定性状态码） |
| `POST /api/v1/billing/credit_notes/{id}/update_line_items` | UpdateCreditNoteLineItems | credit_notes.go | TestCreditNoteLifecycle | ⚠️ 未认证（无可达 2xx，也未拿到确定性状态码） |
| `POST /api/v1/billing/credit_notes/{id}/void` | VoidCreditNote | credit_notes.go | TestCreditNoteLifecycle | ⚠️ 未认证（无可达 2xx，也未拿到确定性状态码） |
| `POST /api/v1/billing/invoices/{id}/add_line_items` | AddInvoiceLineItems | invoice.go | TestInvoiceLifecycle | ✅ PASS |
| `POST /api/v1/billing/invoices/create` | CreateInvoice | invoice.go | TestInvoiceLifecycle | ✅ PASS |
| `POST /api/v1/billing/invoices/{id}/delete` | DeleteInvoice | invoice.go | TestInvoiceLifecycle | ✅ PASS |
| `POST /api/v1/billing/invoices/{id}/delete_line_items` | DeleteInvoiceLineItems | invoice.go | TestInvoiceLifecycle | ✅ PASS |
| `POST /api/v1/billing/invoices/{id}/finalize` | FinalizeInvoice | invoice.go | TestInvoiceLifecycle | ✅ PASS |
| `GET /api/v1/billing/invoices/{id}` | GetInvoice | invoice.go | TestInvoiceLifecycle | ✅ PASS |
| `GET /api/v1/billing/invoices/{id}/line_items/{id}` | GetInvoiceLineItem | invoice.go | TestInvoiceLifecycle | ✅ PASS |
| `GET /api/v1/billing/invoices/{id}/line_items` | ListInvoiceLineItems | invoice.go | TestInvoiceLifecycle | ✅ PASS |
| `GET /api/v1/billing/invoices` | ListInvoices | invoice.go | TestInvoiceLifecycle | ✅ PASS |
| `POST /api/v1/billing/invoices/{id}/mark_as_paid` | MarkInvoiceAsPaid | invoice.go | TestInvoiceLifecycle | ✅ PASS |
| `POST /api/v1/billing/invoices/preview` | PreviewInvoice | invoice.go | TestInvoiceLifecycle | ✅ PASS |
| `POST /api/v1/billing/invoices/{id}/update` | UpdateInvoice | invoice.go | TestInvoiceLifecycle | ✅ PASS |
| `POST /api/v1/billing/invoices/{id}/update_line_items` | UpdateInvoiceLineItems | invoice.go | TestInvoiceLifecycle | ✅ PASS |
| `POST /api/v1/billing/invoices/{id}/void` | VoidInvoice | invoice.go | TestInvoiceLifecycle | ✅ PASS |
| `POST /api/v1/billing/meters/{id}/archive` | ArchiveMeter | meters.go | TestMeterLifecycle | ⚠️ 未认证（无可达 2xx，也未拿到确定性状态码） |
| `POST /api/v1/billing/meters/create` | CreateMeter | meters.go | TestMeterLifecycle | 🔒 401（当前密钥无该 API 权限） |
| `GET /api/v1/billing/meters/{id}` | GetMeter | meters.go | TestMeterLifecycle | 🔒 401（当前密钥无该 API 权限） |
| `GET /api/v1/billing/meters/{id}/summaries` | GetMeterSummaries | meters.go | TestMeterLifecycle | 🔒 401（当前密钥无该 API 权限） |
| `GET /api/v1/billing/meters` | ListMeters | meters.go | TestMeterLifecycle | 🔒 401（当前密钥无该 API 权限） |
| `POST /api/v1/billing/meters/{id}/restore` | RestoreMeter | meters.go | TestMeterLifecycle | ⚠️ 未认证（无可达 2xx，也未拿到确定性状态码） |
| `POST /api/v1/billing/meters/{id}/update` | UpdateMeter | meters.go | TestMeterLifecycle | ⚠️ 未认证（无可达 2xx，也未拿到确定性状态码） |
| `POST /api/v1/billing/payment_sources/create` | CreatePaymentSource | payment_sources.go | TestPaymentSourceLifecycle | 🔒 400（参数/前置对象/账户能力不满足） |
| `GET /api/v1/billing/payment_sources/{id}` | GetPaymentSource | payment_sources.go | TestPaymentSourceLifecycle | 🔒 400（参数/前置对象/账户能力不满足） |
| `GET /api/v1/billing/payment_sources` | ListPaymentSources | payment_sources.go | TestPaymentSourceLifecycle | ✅ PASS |
| `POST /api/v1/billing/prices/create` | CreatePrice | prices.go | TestPriceLifecycle | ✅ PASS |
| `GET /api/v1/billing/prices/{id}` | GetPrice | prices.go | TestPriceLifecycle | ✅ PASS |
| `GET /api/v1/billing/prices` | ListPrices | prices.go | TestPriceLifecycle | ✅ PASS |
| `POST /api/v1/billing/prices/{id}/update` | UpdatePrice | prices.go | TestPriceLifecycle | ✅ PASS |
| `POST /api/v1/billing/products/create` | CreateProduct | product.go | TestProductLifecycle | ✅ PASS |
| `GET /api/v1/billing/products/{id}` | GetProduct | product.go | TestProductLifecycle | ✅ PASS |
| `GET /api/v1/billing/products` | ListProducts | product.go | TestProductLifecycle | ✅ PASS |
| `POST /api/v1/billing/products/{id}/update` | UpdateProduct | product.go | TestProductLifecycle | ✅ PASS |
| `POST /api/v1/billing/subscriptions/{id}/cancel` | CancelSubscription | subscription.go | TestSubscriptionLifecycle | ✅ PASS |
| `POST /api/v1/billing/subscriptions/create` | CreateSubscription | subscription.go | TestSubscriptionLifecycle | ✅ PASS |
| `GET /api/v1/billing/subscriptions/{id}` | GetSubscription | subscription.go | TestSubscriptionLifecycle | ✅ PASS |
| `GET /api/v1/billing/subscriptions/{id}/items/{id}` | GetSubscriptionItem | subscription.go | TestSubscriptionLifecycle | ✅ PASS |
| `GET /api/v1/billing/subscriptions/{id}/items` | ListSubscriptionItems | subscription.go | TestSubscriptionLifecycle | ✅ PASS |
| `GET /api/v1/billing/subscriptions` | ListSubscriptions | subscription.go | TestSubscriptionLifecycle | ✅ PASS |
| `POST /api/v1/billing/subscriptions/{id}/update` | UpdateSubscription | subscription.go | TestSubscriptionLifecycle | ✅ PASS |
| `POST /api/v1/billing/usage_events/batch_ingest` | BatchIngestUsageEvents | usage_event.go | TestUsageEventLifecycle | ⚠️ 未认证（无可达 2xx，也未拿到确定性状态码） |
| `POST /api/v1/billing/usage_events/ingest` | IngestUsageEvent | usage_event.go | TestUsageEventLifecycle | 🔒 401（当前密钥无该 API 权限） |
| `POST /api/v1/billing/usage_events/void` | VoidUsageEvent | usage_event.go | TestUsageEventLifecycle | ⚠️ 未认证（无可达 2xx，也未拿到确定性状态码） |
| `GET /api/v1/billing/billing_customers/{id}/bank_transfer_instructions` | GetBillingCustomerBankTransferInstructions | e_invoicing.go | TestEInvoicingAndInvoiceExtras | 🔒 401（当前密钥无该 API 权限） |
| `GET /api/v1/billing/e_invoicing_documents` | ListEInvoicingDocuments | e_invoicing.go | TestEInvoicingAndInvoiceExtras | 🔒 401（当前密钥无该 API 权限） |
| `GET /api/v1/billing/e_invoicing_documents/{id}` | GetEInvoicingDocument | e_invoicing.go | TestEInvoicingAndInvoiceExtras | 🔒 401（当前密钥无该 API 权限） |
| `GET /api/v1/billing/invoices/{id}/line_item_groups` | ListInvoiceLineItemGroups | e_invoicing.go | TestEInvoicingAndInvoiceExtras | ✅ PASS |
| `GET /api/v1/billing/invoices/{id}/line_item_groups/{id}` | GetInvoiceLineItemGroup | e_invoicing.go | TestEInvoicingAndInvoiceExtras | 🔒 400（参数/前置对象/账户能力不满足） |
| `POST /api/v1/billing/invoices/{id}/pay` | PayInvoice | e_invoicing.go | TestEInvoicingAndInvoiceExtras | 🔒 400（参数/前置对象/账户能力不满足） |
| `GET /api/v1/billing/rate_cards` | ListRateCards | rate_cards.go | TestRateCardLifecycle | 🔒 401（当前密钥无该 API 权限） |
| `GET /api/v1/billing/rate_cards/{id}` | GetRateCard | rate_cards.go | TestRateCardLifecycle | 🔒 401（当前密钥无该 API 权限） |
| `POST /api/v1/billing/rate_cards/create` | CreateRateCard | rate_cards.go | TestRateCardLifecycle | 🔒 401（当前密钥无该 API 权限） |
| `POST /api/v1/billing/rate_cards/{id}/update` | UpdateRateCard | rate_cards.go | TestRateCardLifecycle | 🔒 401（当前密钥无该 API 权限） |
| `GET /api/v1/billing/rate_cards/{id}/versions` | ListRateCardVersions | rate_cards.go | TestRateCardLifecycle | 🔒 401（当前密钥无该 API 权限） |
| `POST /api/v1/billing/rate_cards/{id}/versions/create` | CreateRateCardVersion | rate_cards.go | TestRateCardLifecycle | 🔒 401（当前密钥无该 API 权限） |
| `GET /api/v1/billing/rate_cards/{id}/versions/{id}` | GetRateCardVersion | rate_cards.go | TestRateCardLifecycle | 🔒 401（当前密钥无该 API 权限） |
| `GET /api/v1/billing/rate_cards/{id}/versions/{id}/items` | ListRateCardItems | rate_cards.go | TestRateCardLifecycle | 🔒 401（当前密钥无该 API 权限） |
| `GET /api/v1/billing/rate_cards/{id}/versions/{id}/items/{id}` | GetRateCardItem | rate_cards.go | TestRateCardLifecycle | 🔒 401（当前密钥无该 API 权限） |
---

## Finance (finance)

| 端点 | 函数 | Go 文件 | 测试 | 状态 |
|------|------|------|------|------|
| `POST /api/v1/finance/financial_reports/create` | CreateFinancialReport | financial_reports.go | TestFinancialReportsLifecycle | ✅ PASS |
| `GET /api/v1/finance/financial_reports/{id}` | GetFinancialReport | financial_reports.go | TestFinancialReportsLifecycle | ✅ PASS |
| `GET /api/v1/finance/financial_reports/{id}/content` | GetFinancialReportContent | financial_reports.go | TestFinancialReportsLifecycle | 🔒 406（服务端拒收该请求形态） |
| `GET /api/v1/finance/financial_reports` | ListFinancialReports | financial_reports.go | TestFinancialReportsLifecycle | ✅ PASS |
| `GET /api/v1/financial_transactions/{id}` | GetFinancialTransaction | financial_transaction.go | TestListFinancialTransactions | ✅ PASS |
| `GET /api/v1/financial_transactions` | ListFinancialTransactions | financial_transaction.go | TestListFinancialTransactions | ✅ PASS |
| `GET /api/v1/pa/financial/settlements/{id}` | GetSettlement | settlement.go | TestSettlementLifecycle | 🔒 400（参数/前置对象/账户能力不满足） |
| `GET /api/v1/pa/financial/settlements` | ListSettlements | settlement.go | TestSettlementLifecycle | ✅ PASS |
| `GET /api/v1/pa/financial/settlements/{id}/report` | GetSettlementReport | settlement.go | TestSettlementLifecycle | 🔒 400（参数/前置对象/账户能力不满足） |
---

## Checkout (checkout)

| 端点 | 函数 | Go 文件 | 测试 | 状态 |
|------|------|------|------|------|
| `GET /api/v1/checkout/checkout_sessions` | ListCheckoutSessions | checkout_session.go | TestCheckoutSessionLifecycle | 🔒 401（当前密钥无该 API 权限） |
| `GET /api/v1/checkout/checkout_sessions/{id}` | GetCheckoutSession | checkout_session.go | TestCheckoutSessionLifecycle | 🔒 401（当前密钥无该 API 权限） |
| `POST /api/v1/checkout/checkout_sessions/create` | CreateCheckoutSession | checkout_session.go | TestCheckoutSessionLifecycle | 🔒 401（当前密钥无该 API 权限） |
| `POST /api/v1/checkout/checkout_sessions/{id}/update` | UpdateCheckoutSession | checkout_session.go | TestCheckoutSessionLifecycle | 🔒 401（当前密钥无该 API 权限） |
| `POST /api/v1/checkout/checkout_sessions/{id}/cancel` | CancelCheckoutSession | checkout_session.go | TestCheckoutSessionLifecycle | 🔒 401（当前密钥无该 API 权限） |
---

## Accounting (accounting)

| 端点 | 函数 | Go 文件 | 测试 | 状态 |
|------|------|------|------|------|
| `GET /api/v1/accounting/accounting_fields` | ListAccountingFields | accounting_fields.go | TestAccountingFieldsLifecycle | 🔒 401（当前密钥无该 API 权限） |
| `GET /api/v1/accounting/accounting_fields/{id}` | GetAccountingField | accounting_fields.go | TestAccountingFieldsLifecycle | 🔒 401（当前密钥无该 API 权限） |
| `POST /api/v1/accounting/accounting_fields/create` | CreateAccountingField | accounting_fields.go | TestAccountingFieldsLifecycle | 🔒 401（当前密钥无该 API 权限） |
| `POST /api/v1/accounting/accounting_fields/{id}/update` | UpdateAccountingField | accounting_fields.go | TestAccountingFieldsLifecycle | 🔒 401（当前密钥无该 API 权限） |
| `GET /api/v1/accounting/accounting_field_values` | ListAccountingFieldValues | accounting_field_values.go | TestAccountingFieldValuesLifecycle | 🔒 401（当前密钥无该 API 权限） |
| `GET /api/v1/accounting/accounting_field_values/{id}` | GetAccountingFieldValue | accounting_field_values.go | TestAccountingFieldValuesLifecycle | 🔒 401（当前密钥无该 API 权限） |
| `POST /api/v1/accounting/accounting_field_values/create` | CreateAccountingFieldValue | accounting_field_values.go | TestAccountingFieldValuesLifecycle | 🔒 401（当前密钥无该 API 权限） |
| `POST /api/v1/accounting/accounting_field_values/{id}/update` | UpdateAccountingFieldValue | accounting_field_values.go | TestAccountingFieldValuesLifecycle | 🔒 401（当前密钥无该 API 权限） |
| `GET /api/v1/accounting/gl_accounts` | ListGLAccounts | gl_accounts.go | TestGLAccountsLifecycle | 🔒 401（当前密钥无该 API 权限） |
| `GET /api/v1/accounting/gl_accounts/{id}` | GetGLAccount | gl_accounts.go | TestGLAccountsLifecycle | 🔒 401（当前密钥无该 API 权限） |
| `POST /api/v1/accounting/gl_accounts/create` | CreateGLAccount | gl_accounts.go | TestGLAccountsLifecycle | 🔒 401（当前密钥无该 API 权限） |
| `POST /api/v1/accounting/gl_accounts/{id}/update` | UpdateGLAccount | gl_accounts.go | TestGLAccountsLifecycle | 🔒 401（当前密钥无该 API 权限） |
| `GET /api/v1/accounting/tax_codes` | ListTaxCodes | tax_codes.go | TestTaxCodesLifecycle | 🔒 401（当前密钥无该 API 权限） |
| `GET /api/v1/accounting/tax_codes/{id}` | GetTaxCode | tax_codes.go | TestTaxCodesLifecycle | 🔒 401（当前密钥无该 API 权限） |
| `POST /api/v1/accounting/tax_codes/create` | CreateTaxCode | tax_codes.go | TestTaxCodesLifecycle | 🔒 401（当前密钥无该 API 权限） |
| `POST /api/v1/accounting/tax_codes/{id}/update` | UpdateTaxCode | tax_codes.go | TestTaxCodesLifecycle | 🔒 401（当前密钥无该 API 权限） |
---

## Scale (scale)

| 端点 | 函数 | Go 文件 | 测试 | 状态 |
|------|------|------|------|------|
| `POST /api/v1/accounts/create` | CreateAccount | account.go | TestAccountLifecycle | 🔒 400（参数/前置对象/账户能力不满足） |
| `GET /api/v1/accounts/{id}` | GetAccount | account.go | TestAccountLifecycle | 🔒 400（参数/前置对象/账户能力不满足） |
| `GET /api/v1/accounts` | ListAccounts | account.go | TestAccountLifecycle | ✅ PASS |
| `POST /api/v1/charges/create` | CreateCharge | charges.go | TestChargeLifecycle | 🔒 403（密钥权限不足以访问该资源） |
| `GET /api/v1/charges/{id}` | GetCharge | charges.go | TestChargeLifecycle | 🔒 404（对象不存在或路由未上线） |
| `GET /api/v1/charges` | ListCharges | charges.go | TestChargeLifecycle | ✅ PASS |
| `POST /api/v1/connected_account_transfers/create` | CreateConnectedAccountTransfer | connected_account_transfers.go | TestConnectedAccountTransferLifecycle | 🔒 403（密钥权限不足以访问该资源） |
| `GET /api/v1/connected_account_transfers/{id}` | GetConnectedAccountTransfer | connected_account_transfers.go | TestConnectedAccountTransferLifecycle | 🔒 404（对象不存在或路由未上线） |
| `GET /api/v1/connected_account_transfers` | ListConnectedAccountTransfers | connected_account_transfers.go | TestConnectedAccountTransferLifecycle | ✅ PASS |
| `POST /api/v1/hosted_flows/{id}/authorize` | AuthorizeHostedFlow | hosted_flows.go | TestHostedFlowLifecycle | 🔒 404（对象不存在或路由未上线） |
| `POST /api/v1/hosted_flows/create` | CreateHostedFlow | hosted_flows.go | TestHostedFlowLifecycle | 🔒 400（参数/前置对象/账户能力不满足） |
| `GET /api/v1/hosted_flows/{id}` | GetHostedFlow | hosted_flows.go | TestHostedFlowLifecycle | 🔒 404（对象不存在或路由未上线） |
| `POST /api/v1/accounts/invitation_links/create` | CreateInvitationLink | invitation_links.go | TestInvitationLinkLifecycle | 🔒 400（参数/前置对象/账户能力不满足） |
| `GET /api/v1/accounts/invitation_links/{id}` | GetInvitationLink | invitation_links.go | TestInvitationLinkLifecycle | 🔒 400（参数/前置对象/账户能力不满足） |
| `POST /api/v1/platform_liquidity_programs/{id}/deposit` | DepositFunds | platform_liquidity_programs.go | TestProgramLifecycle | 🔒 400（参数/前置对象/账户能力不满足） |
| `GET /api/v1/platform_liquidity_programs/{id}` | GetProgram | platform_liquidity_programs.go | TestProgramLifecycle | 🔒 400（参数/前置对象/账户能力不满足） |
| `GET /api/v1/platform_liquidity_programs/{id}/program_spending_accounts` | ListProgramSpendingAccounts | platform_liquidity_programs.go | TestProgramLifecycle | 🔒 400（参数/前置对象/账户能力不满足） |
| `GET /api/v1/platform_liquidity_programs/{id}/transactions` | ListProgramTransactions | platform_liquidity_programs.go | TestProgramLifecycle | 🔒 400（参数/前置对象/账户能力不满足） |
| `POST /api/v1/platform_liquidity_programs/{id}/withdraw` | WithdrawFunds | platform_liquidity_programs.go | TestProgramLifecycle | 🔒 400（参数/前置对象/账户能力不满足） |
| `POST /api/v1/platform_reports/create` | CreatePlatformReport | platform_reports.go | TestPlatformReportLifecycle | ✅ PASS |
| `GET /api/v1/platform_reports/{id}` | GetPlatformReport | platform_reports.go | TestPlatformReportLifecycle | ✅ PASS |
| `GET /api/v1/psp_settlement_deposits` | ListPSPSettlementDeposits | psp_settlement_deposits.go | TestPSPSettlementDepositLifecycle | ✅ PASS |
| `POST /api/v1/psp_settlement_intents/create` | CreatePSPSettlementIntent | psp_settlement_intents.go | TestPSPSettlementIntentLifecycle | 🔒 400（参数/前置对象/账户能力不满足） |
| `GET /api/v1/psp_settlement_intents/{id}` | GetPSPSettlementIntent | psp_settlement_intents.go | TestPSPSettlementIntentLifecycle | 🔒 404（对象不存在或路由未上线） |
| `GET /api/v1/psp_settlement_intents` | ListPSPSettlementIntents | psp_settlement_intents.go | TestPSPSettlementIntentLifecycle | ✅ PASS |
| `POST /api/v1/psp_settlement_splits/{id}/cancel` | CancelPSPSettlementSplit | psp_settlement_splits.go | TestPSPSettlementSplitLifecycle | 🔒 404（对象不存在或路由未上线） |
| `GET /api/v1/psp_settlement_splits/{id}` | GetPSPSettlementSplit | psp_settlement_splits.go | TestPSPSettlementSplitLifecycle | 🔒 404（对象不存在或路由未上线） |
| `GET /api/v1/psp_settlement_splits` | ListPSPSettlementSplits | psp_settlement_splits.go | TestPSPSettlementSplitLifecycle | ✅ PASS |
| `POST /api/v1/psp_settlement_splits/{id}/release` | ReleasePSPSettlementSplit | psp_settlement_splits.go | TestPSPSettlementSplitLifecycle | 🔒 404（对象不存在或路由未上线） |
| `POST /api/v1/psp_settlement_intents/{id}/split` | SplitPSPSettlementIntent | psp_settlement_splits.go | TestPSPSettlementSplitLifecycle | 🔒 404（对象不存在或路由未上线） |
| `GET /api/v1/account` | GetCurrentAccount | account.go | TestAccountLifecycle | ✅ PASS |
| `POST /api/v1/accounts/{id}/update` | UpdateAccount | account.go | TestAccountLifecycle | 🔒 400（参数/前置对象/账户能力不满足） |
| `POST /api/v1/accounts/{id}/submit` | SubmitAccount | account.go | TestAccountLifecycle | 🔒 400（参数/前置对象/账户能力不满足） |
| `POST /api/v1/accounts/{id}/suspend` | SuspendAccount | account.go | TestAccountLifecycle | 🔒 400（参数/前置对象/账户能力不满足） |
| `POST /api/v1/accounts/{id}/reactivate` | ReactivateAccount | account.go | TestAccountLifecycle | 🔒 400（参数/前置对象/账户能力不满足） |
| `POST /api/v1/accounts/{id}/terms_and_conditions/agree` | AgreeToTermsAndConditions | account.go | TestAccountLifecycle | 🔒 403（密钥权限不足以访问该资源） |
| `GET /api/v1/account/amendments/{id}` | GetAccountAmendment | account_amendments.go | TestScaleNewFlows | 🔒 400（参数/前置对象/账户能力不满足） |
| `POST /api/v1/account/amendments/create` | CreateAccountAmendment | account_amendments.go | TestScaleNewFlows | ✅ PASS |
| `GET /api/v1/account/wallet_info` | GetWalletInfo | account_amendments.go | TestScaleNewFlows | ✅ PASS |
| `GET /api/v1/accounts/{id}/offboardings` | ListOffboardings | offboardings.go | TestScaleNewFlows | 🔒 400（参数/前置对象/账户能力不满足） |
| `GET /api/v1/accounts/{id}/offboardings/{id}` | GetOffboarding | offboardings.go | TestScaleNewFlows | 🔒 400（参数/前置对象/账户能力不满足） |
| `POST /api/v1/accounts/{id}/offboardings/create` | CreateOffboarding | offboardings.go | TestScaleNewFlows | 🔒 400（参数/前置对象/账户能力不满足） |
| `GET /api/v1/platform_liquidity_programs/{id}/program_spending_accounts/{id}` | GetProgramSpendingAccount | program_spending_accounts.go | TestScaleNewFlows | 🔒 400（参数/前置对象/账户能力不满足） |
| `POST /api/v1/platform_liquidity_programs/{id}/program_spending_accounts/create` | CreateProgramSpendingAccount | program_spending_accounts.go | TestScaleNewFlows | 🔒 400（参数/前置对象/账户能力不满足） |
| `POST /api/v1/platform_liquidity_programs/{id}/program_spending_accounts/{id}/adjust_limits` | AdjustProgramSpendingAccountLimits | program_spending_accounts.go | TestScaleNewFlows | 🔒 400（参数/前置对象/账户能力不满足） |
| `POST /api/v1/psp_settlement_intents/{id}/update` | UpdatePSPSettlementIntent | psp_settlement_intents.go | TestPSPSettlementIntentLifecycle | 🔒 404（对象不存在或路由未上线） |
| `POST /api/v1/psp_settlement_intents/{id}/submit` | SubmitPSPSettlementIntent | psp_settlement_intents.go | TestPSPSettlementIntentLifecycle | 🔒 404（对象不存在或路由未上线） |
| `POST /api/v1/psp_settlement_intents/{id}/cancel` | CancelPSPSettlementIntent | psp_settlement_intents.go | TestPSPSettlementIntentLifecycle | 🔒 404（对象不存在或路由未上线） |
---

## Simulation (simulation)

| 端点 | 函数 | Go 文件 | 测试 | 状态 |
|------|------|------|------|------|
| `POST /api/v1/simulation/account/amendments/{id}/approve` | SimulateAccountAmendmentApprove | accounts.go | TestSimulateAccountAmendmentApprove_InvalidID | 🔒 400（参数/前置对象/账户能力不满足） |
| `POST /api/v1/simulation/account/amendments/{id}/reject` | SimulateAccountAmendmentReject | accounts.go | TestSimulateAccountAmendmentReject_InvalidID | 🔒 400（参数/前置对象/账户能力不满足） |
| `POST /api/v1/simulation/accounts/{id}/update_status` | SimulateAccountUpdateStatus | accounts.go | TestSimulateAccountUpdateStatus | 🔒 401（当前密钥无该 API 权限） |
| `POST /api/v1/simulation/billing/payment_sources/{id}/fail_next_autocharge` | SimulateBillingFailNextAutocharge | billing.go | TestSimulateBillingFailNextAutocharge | 🔒 400（参数/前置对象/账户能力不满足） |
| `POST /api/v1/simulation/deposits/{id}/reject` | SimulateDirectDebitReject | deposits.go | TestSimulateDirectDebitOperations | 🔒 400（参数/前置对象/账户能力不满足） |
| `POST /api/v1/simulation/deposits/{id}/reverse` | SimulateDirectDebitReverse | deposits.go | TestSimulateDirectDebitOperations | 🔒 400（参数/前置对象/账户能力不满足） |
| `POST /api/v1/simulation/deposits/{id}/settle` | SimulateDirectDebitSettle | deposits.go | TestSimulateDirectDebitOperations | 🔒 400（参数/前置对象/账户能力不满足） |
| `POST /api/v1/simulation/deposit/create` | SimulateGlobalAccountDeposit | deposits.go | TestSimulateGlobalAccountDeposit | ✅ PASS |
| `POST /api/v1/simulation/issuing/cardholders/{id}/pass_review` | SimulateIssuingCardholderPassReview | issuing.go | TestSimulateIssuingCardholderPassReview | ✅ PASS |
| `POST /api/v1/simulation/issuing/threeds/notify` | SimulateIssuingThreedsNotify | issuing.go | TestSimulateIssuingThreedsNotify | 🔒 500（服务端内部错误） |
| `POST /api/v1/simulation/issuing/card_transaction_lifecycles/{id}/capture` | SimulateIssuingTransactionCapture | issuing.go | TestSimulateIssuingTransactionLifecycle | ⚠️ 未认证（无可达 2xx，也未拿到确定性状态码） |
| `POST /api/v1/simulation/issuing/create` | SimulateIssuingTransactionCreate | issuing.go | TestSimulateIssuingTransactionLifecycle | 🔒 400（参数/前置对象/账户能力不满足） |
| `POST /api/v1/simulation/issuing/refund` | SimulateIssuingTransactionRefund | issuing.go | TestSimulateIssuingTransactionLifecycle | ⚠️ 未认证（无可达 2xx，也未拿到确定性状态码） |
| `POST /api/v1/simulation/issuing/card_transaction_lifecycles/{id}/reverse` | SimulateIssuingTransactionReverse | issuing.go | TestSimulateIssuingTransactionLifecycle | ⚠️ 未认证（无可达 2xx，也未拿到确定性状态码） |
| `POST /api/v1/simulation/linked_accounts/{id}/fail_microdeposits` | SimulateLinkedAccountFailMicrodeposits | linked_accounts.go | TestSimulateLinkedAccountOperations_InvalidID | 🔒 400（参数/前置对象/账户能力不满足） |
| `POST /api/v1/simulation/linked_accounts/{id}/mandate/accept` | SimulateLinkedAccountMandateAccept | linked_accounts.go | TestSimulateLinkedAccountOperations_InvalidID | 🔒 400（参数/前置对象/账户能力不满足） |
| `POST /api/v1/simulation/linked_accounts/{id}/mandate/cancel` | SimulateLinkedAccountMandateCancel | linked_accounts.go | TestSimulateLinkedAccountOperations_InvalidID | 🔒 400（参数/前置对象/账户能力不满足） |
| `POST /api/v1/simulation/linked_accounts/{id}/mandate/reject` | SimulateLinkedAccountMandateReject | linked_accounts.go | TestSimulateLinkedAccountOperations_InvalidID | 🔒 400（参数/前置对象/账户能力不满足） |
| `POST /api/v1/simulation/pa/payment_disputes/create` | SimulatePaymentDisputeCreate | payments.go | TestSimulatePaymentDisputeLifecycle | 🔒 500（服务端内部错误） |
| `POST /api/v1/simulation/pa/payment_disputes/{id}/escalate` | SimulatePaymentDisputeEscalate | payments.go | TestSimulatePaymentDisputeLifecycle | ⚠️ 未认证（无可达 2xx，也未拿到确定性状态码） |
| `POST /api/v1/simulation/pa/payment_disputes/{id}/resolve` | SimulatePaymentDisputeResolve | payments.go | TestSimulatePaymentDisputeLifecycle | ⚠️ 未认证（无可达 2xx，也未拿到确定性状态码） |
| `POST /api/v1/simulation/pa/shopper_actions/{id}` | SimulateShopperAction | payments.go | TestSimulateShopperAction | 🔒 400（参数/前置对象/账户能力不满足） |
| `POST /api/v1/simulation/rfis/{id}/close` | SimulateRFIClose | rfis.go | TestSimulateRFIOperations_InvalidRequests | 🔒 404（对象不存在或路由未上线） |
| `POST /api/v1/simulation/rfis/create` | SimulateRFICreate | rfis.go | TestSimulateRFIOperations_InvalidRequests | 🔒 400（参数/前置对象/账户能力不满足） |
| `POST /api/v1/simulation/rfis/{id}/follow_up` | SimulateRFIFollowUp | rfis.go | TestSimulateRFIOperations_InvalidRequests | 🔒 400（参数/前置对象/账户能力不满足） |
| `POST /api/v1/simulation/pa/pos/terminals/confirm_payment_intent` | SimulateTerminalConfirmPaymentIntent | terminals.go | TestSimulateTerminalLifecycle | 🔒 404（对象不存在或路由未上线） |
| `POST /api/v1/simulation/pa/pos/terminals/generate_activation_code` | SimulateTerminalGenerateActivationCode | terminals.go | TestSimulateTerminalLifecycle | ✅ PASS |
| `GET /api/v1/simulation/pa/pos/terminals/payment_scenarios` | SimulateTerminalPaymentScenarios | terminals.go | TestSimulateTerminalLifecycle | ✅ PASS |
| `POST /api/v1/simulation/pa/pos/terminals/turn_off` | SimulateTerminalTurnOff | terminals.go | TestSimulateTerminalLifecycle | ✅ PASS |
| `POST /api/v1/simulation/pa/pos/terminals/turn_on` | SimulateTerminalTurnOn | terminals.go | TestSimulateTerminalLifecycle | ✅ PASS |
| `POST /api/v1/simulation/transfers/{id}/transition` | SimulateTransferTransition | transfers.go | TestSimulateTransferTransition | ✅ PASS |
| `POST /api/v1/simulation/accounts/{id}/offboardings/{id}/cancel` | CancelOffboarding | offboardings.go | TestOffboardingSimulation | 🔒 400（参数/前置对象/账户能力不满足） |
| `POST /api/v1/simulation/accounts/{id}/offboardings/{id}/complete` | CompleteOffboarding | offboardings.go | TestOffboardingSimulation | 🔒 400（参数/前置对象/账户能力不满足） |
---

## Spend (spend)

> Bills/Expenses 不支持 Create/Update（官方 API 无此端点）。所有 Spend API 在 Sandbox 返回 401（权限不足）。

| 端点 | 函数 | Go 文件 | 测试 | 状态 |
|------|------|------|------|------|
| `GET /api/v1/spend/bills/{id}` | GetBill | bill.go | TestBillLifecycle | 🔒 401（当前密钥无该 API 权限） |
| `GET /api/v1/spend/bills` | ListBills | bill.go | TestBillLifecycle | 🔒 401（当前密钥无该 API 权限） |
| `POST /api/v1/spend/bills/{id}/sync` | SyncBill | bill.go | TestBillLifecycle | ⚠️ 未认证（无可达 2xx，也未拿到确定性状态码） |
| `GET /api/v1/spend/expenses/{id}` | GetExpense | expense.go | TestExpenseLifecycle | 🔒 401（当前密钥无该 API 权限） |
| `GET /api/v1/spend/expenses` | ListExpenses | expense.go | TestExpenseLifecycle | 🔒 401（当前密钥无该 API 权限） |
| `POST /api/v1/spend/expenses/{id}/sync` | SyncExpense | expense.go | TestExpenseLifecycle | ⚠️ 未认证（无可达 2xx，也未拿到确定性状态码） |
| `POST /api/v1/spend/purchase_orders/create` | CreatePurchaseOrder | purchase_order.go | TestPurchaseOrderLifecycle | ⚠️ 未认证（无可达 2xx，也未拿到确定性状态码） |
| `GET /api/v1/spend/purchase_orders/{id}` | GetPurchaseOrder | purchase_order.go | TestPurchaseOrderLifecycle | 🔒 401（当前密钥无该 API 权限） |
| `GET /api/v1/spend/purchase_orders` | ListPurchaseOrders | purchase_order.go | TestPurchaseOrderLifecycle | 🔒 401（当前密钥无该 API 权限） |
| `POST /api/v1/spend/purchase_orders/{id}/sync` | SyncPurchaseOrder | purchase_order.go | TestPurchaseOrderLifecycle | ⚠️ 未认证（无可达 2xx，也未拿到确定性状态码） |
| `GET /api/v1/spend/reimbursement_reports/{id}` | GetReimbursementReport | reimbursement.go | TestReimbursementLifecycle | 🔒 401（当前密钥无该 API 权限） |
| `GET /api/v1/spend/reimbursement_reports` | ListReimbursementReports | reimbursement.go | TestReimbursementLifecycle | 🔒 401（当前密钥无该 API 权限） |
| `POST /api/v1/spend/reimbursement_reports/{id}/mark_as_paid` | MarkReimbursementReportAsPaid | reimbursement.go | TestReimbursementLifecycle | ⚠️ 未认证（无可达 2xx，也未拿到确定性状态码） |
| `POST /api/v1/spend/vendors/create` | CreateVendor | vendor.go | TestVendorLifecycle | 🔒 401（当前密钥无该 API 权限） |
| `GET /api/v1/spend/vendors/{id}` | GetVendor | vendor.go | TestVendorLifecycle | 🔒 401（当前密钥无该 API 权限） |
| `GET /api/v1/spend/vendors` | ListVendors | vendor.go | TestVendorLifecycle | 🔒 401（当前密钥无该 API 权限） |
| `POST /api/v1/spend/vendors/{id}/sync` | SyncVendor | vendor.go | TestVendorLifecycle | ⚠️ 未认证（无可达 2xx，也未拿到确定性状态码） |
| `POST /api/v1/spend/expenses/{id}/update` | UpdateExpense | expense.go | TestExpenseUpdateAndLineItems | ⚠️ 未认证（无可达 2xx，也未拿到确定性状态码） |
| `POST /api/v1/spend/expenses/{id}/add_line_items` | AddExpenseLineItems | expense.go | TestExpenseUpdateAndLineItems | ⚠️ 未认证（无可达 2xx，也未拿到确定性状态码） |
| `POST /api/v1/spend/expenses/{id}/update_line_items` | UpdateExpenseLineItems | expense.go | TestExpenseUpdateAndLineItems | ⚠️ 未认证（无可达 2xx，也未拿到确定性状态码） |
| `POST /api/v1/spend/expenses/{id}/delete_line_items` | DeleteExpenseLineItems | expense.go | TestExpenseUpdateAndLineItems | ⚠️ 未认证（无可达 2xx，也未拿到确定性状态码） |
| `GET /api/v1/spend/reimbursement_reports/{id}/transfers/{id}` | GetReimbursementTransfer | reimbursement.go | TestReimbursementTransferLifecycle | 🔒 401（当前密钥无该 API 权限） |
| `POST /api/v1/spend/reimbursement_reports/{id}/sync` | SyncReimbursementReport | reimbursement.go | TestReimbursementTransferLifecycle | ⚠️ 未认证（无可达 2xx，也未拿到确定性状态码） |
| `POST /api/v1/spend/reimbursement_reports/{id}/transfers/{id}/sync` | SyncReimbursementTransfer | reimbursement.go | TestReimbursementTransferLifecycle | ⚠️ 未认证（无可达 2xx，也未拿到确定性状态码） |
---

## Risk (risk)

| 端点 | 函数 | Go 文件 | 测试 | 状态 |
|------|------|------|------|------|
| `POST /api/v1/risk/issuing/fraud_feedback` | CreateFraudFeedback | fraud_feedback.go | TestFraudFeedbackLifecycle | 🔒 404（对象不存在或路由未上线） |
| `GET /api/v1/rfis/{id}` | GetRFI | rfi.go | TestRFILifecycle | 🔒 404（对象不存在或路由未上线） |
| `GET /api/v1/rfis` | ListRFIs | rfi.go | TestRFILifecycle | ✅ PASS |
| `POST /api/v1/rfis/{id}/respond` | RespondRFI | rfi.go | TestRFILifecycle | 🔒 404（对象不存在或路由未上线） |
| `POST /api/v1/sellers/create` | CreateSeller | seller.go | TestSellerLifecycle | 🔒 403（密钥权限不足以访问该资源） |
| `GET /api/v1/sellers/{id}` | GetSeller | seller.go | TestSellerLifecycle | 🔒 404（对象不存在或路由未上线） |
| `POST /api/v1/risk/watchlist/create` | CreateWatchlistEntry | watchlist.go | TestWatchlistLifecycle | ✅ PASS |
| `GET /api/v1/risk/watchlist/{id}` | GetWatchlistEntry | watchlist.go | TestWatchlistLifecycle | ✅ PASS |
| `GET /api/v1/risk/watchlist` | ListWatchlistEntries | watchlist.go | TestWatchlistLifecycle | ✅ PASS |
| `POST /api/v1/risk/watchlist/{id}/update` | UpdateWatchlistEntry | watchlist.go | TestWatchlistLifecycle | ✅ PASS |
| `POST /api/v1/risk/risk_reports/generate` | GenerateRiskReport | risk_reports.go | TestRiskReportLifecycle | ✅ PASS |
| `GET /api/v1/risk/risk_reports/{id}` | GetRiskReport | risk_reports.go | TestRiskReportLifecycle | 🔒 404（对象不存在或路由未上线） |
| `POST /api/v1/sellers/{id}/deactivate` | DeactivateSeller | seller.go | TestSellerLifecycle | ⚠️ 未认证（无可达 2xx，也未拿到确定性状态码） |
---

## Supporting (supporting)

| 端点 | 函数 | Go 文件 | 测试 | 状态 |
|------|------|------|------|------|
| `GET /api/v1/ecosystem/connected_stores/{id}` | GetConnectedStore | connected_store.go | TestConnectedStoreLifecycle | 🔒 500（服务端内部错误） |
| `GET /api/v1/ecosystem/connected_stores` | ListConnectedStores | connected_store.go | TestConnectedStoreLifecycle | ✅ PASS |
| `POST /api/v1/files/download_links` | GetDownloadLinks | file.go | TestFileLifecycle | ✅ PASS |
| `POST /api/v1/files/upload` | UploadFile | file.go | TestFileLifecycle | ⚠️ 未认证（无可达 2xx，也未拿到确定性状态码） |
| `GET /api/v1/reference/industry_categories` | GetIndustryCategories | reference_data.go | TestReferenceDataLifecycle | ✅ PASS |
| `GET /api/v1/reference/supported_currencies` | GetSupportedCurrencies | reference_data.go | TestReferenceDataLifecycle | ✅ PASS |
| `GET /api/v1/reference/order_items/quota?currency={id}` | GetOrderItemsQuota | reference_data.go | TestReferenceDataLifecycle | ✅ PASS |
| `GET /api/v1/reference/order_items/expiring_quota?currency={id}` | GetOrderItemsExpiringQuota | reference_data.go | TestReferenceDataLifecycle | ✅ PASS |
| `GET /api/v1/reference/invalid_conversion_dates?currency_pair={id}` | GetInvalidConversionDates | reference_data.go | TestReferenceDataLifecycle | 🔒 400（参数/前置对象/账户能力不满足） |
| `POST /api/v1/reference/order_items/upload` | UploadOrderItems | reference_data.go | TestReferenceDataLifecycle | 🔒 400（参数/前置对象/账户能力不满足） |
| `GET /api/v1/audit_log/security_audit_logs` | ListSecurityAuditLogs | security_audit_logs.go | TestReferenceDataLifecycle | 🔒 403（密钥权限不足以访问该资源） |
---

## Webhook (webhook)

| 端点 | 函数 | Go 文件 | 测试 | 状态 |
|------|------|------|------|------|
| ``webhook.VerifySignature(...)`` | — (本地计算) | verify.go | webhook_test.go | ⏭️ 未测试（webhook_test.go 从未调用 VerifySignature；验签需 webhook 密钥，本机没有） |
| `POST /api/v1/webhooks/create` | CreateWebhook | endpoint.go | TestWebhookLifecycle | ⚠️ 未认证（无可达 2xx，也未拿到确定性状态码） |
| `POST /api/v1/webhooks/{id}/delete` | DeleteWebhook | endpoint.go | TestWebhookLifecycle | ⚠️ 未认证（无可达 2xx，也未拿到确定性状态码） |
| `GET /api/v1/webhooks/{id}` | GetWebhook | endpoint.go | TestWebhookLifecycle | 🔒 401（当前密钥无该 API 权限） |
| `GET /api/v1/webhooks` | ListWebhooks | endpoint.go | TestWebhookLifecycle | 🔒 401（当前密钥无该 API 权限） |
| `POST /api/v1/webhooks/{id}/update` | UpdateWebhook | endpoint.go | TestWebhookLifecycle | ⚠️ 未认证（无可达 2xx，也未拿到确定性状态码） |
---

## Account Capability (capability)

| 端点 | 函数 | Go 文件 | 测试 | 状态 |
|------|------|------|------|------|
| `POST /api/v1/account_capabilities/{id}/enable` | EnableAccountCapability | account_capability.go | TestEnableAccountCapability | ✅ PASS |
| `GET /api/v1/account_capabilities/{id}` | GetAccountCapability | account_capability.go | TestGetAccountCapability | ✅ PASS |
| `GET /api/v1/account_capabilities/funding_limits` | GetFundingLimits | account_capability.go | TestGetFundingLimits | ✅ PASS |
---

## Confirmation Letter (confirmation)

| 端点 | 函数 | Go 文件 | 测试 | 状态 |
|------|------|------|------|------|
| `POST /api/v1/confirmation_letters/create` | CreateConfirmationLetter | confirmation_letter.go | TestConfirmationLetterCreate | ✅ PASS |
---

