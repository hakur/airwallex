package issuing

import (
	"context"

	"github.com/hakur/airwallex/sdk"
)

// CardTransactionEventType represents the card transaction event type.
// CardTransactionEventType 卡片交易事件类型。
type CardTransactionEventType = string

const (
	// CardTransactionEventTypeAuthorization is an authorization event.
	// CardTransactionEventTypeAuthorization 授权事件
	CardTransactionEventTypeAuthorization CardTransactionEventType = "AUTHORIZATION"
	// CardTransactionEventTypeClearing is a clearing event.
	// CardTransactionEventTypeClearing 清算事件
	CardTransactionEventTypeClearing CardTransactionEventType = "CLEARING"
	// CardTransactionEventTypeReversalAuth is a reversal authorization event.
	// CardTransactionEventTypeReversalAuth 逆向授权事件
	CardTransactionEventTypeReversalAuth CardTransactionEventType = "REVERSAL_AUTH"
)

// CardTransactionEventSubtype represents the card transaction event subtype.
// CardTransactionEventSubtype 卡片交易事件子类型。
type CardTransactionEventSubtype = string

const (
	// CardTransactionEventSubtypeAuthorization is an authorization subtype.
	// CardTransactionEventSubtypeAuthorization 授权
	CardTransactionEventSubtypeAuthorization CardTransactionEventSubtype = "AUTHORIZATION"
	// CardTransactionEventSubtypeIncrementalAuthorization is an incremental authorization subtype.
	// CardTransactionEventSubtypeIncrementalAuthorization 增量授权
	CardTransactionEventSubtypeIncrementalAuthorization CardTransactionEventSubtype = "INCREMENTAL_AUTHORIZATION"
	// CardTransactionEventSubtypeVerification is a verification subtype.
	// CardTransactionEventSubtypeVerification 验证
	CardTransactionEventSubtypeVerification CardTransactionEventSubtype = "VERIFICATION"
	// CardTransactionEventSubtypeReversal is a reversal subtype.
	// CardTransactionEventSubtypeReversal 撤销
	CardTransactionEventSubtypeReversal CardTransactionEventSubtype = "REVERSAL"
	// CardTransactionEventSubtypePartialReversal is a partial reversal subtype.
	// CardTransactionEventSubtypePartialReversal 部分撤销
	CardTransactionEventSubtypePartialReversal CardTransactionEventSubtype = "PARTIAL_REVERSAL"
	// CardTransactionEventSubtypeExpiredAuthorization is an expired authorization subtype.
	// CardTransactionEventSubtypeExpiredAuthorization 过期授权
	CardTransactionEventSubtypeExpiredAuthorization CardTransactionEventSubtype = "EXPIRED_AUTHORIZATION"
	// CardTransactionEventSubtypeClearing is a clearing subtype.
	// CardTransactionEventSubtypeClearing 清算
	CardTransactionEventSubtypeClearing CardTransactionEventSubtype = "CLEARING"
	// CardTransactionEventSubtypePartialClearing is a partial clearing subtype.
	// CardTransactionEventSubtypePartialClearing 部分清算
	CardTransactionEventSubtypePartialClearing CardTransactionEventSubtype = "PARTIAL_CLEARING"
	// CardTransactionEventSubtypeClearingReversal is a clearing reversal subtype.
	// CardTransactionEventSubtypeClearingReversal 清算撤销
	CardTransactionEventSubtypeClearingReversal CardTransactionEventSubtype = "CLEARING_REVERSAL"
)

// CardTransactionEventProcessResult represents the card transaction event process result.
// CardTransactionEventProcessResult 卡片交易事件处理结果。
type CardTransactionEventProcessResult = string

const (
	// CardTransactionEventProcessResultApproved indicates the event was approved.
	// CardTransactionEventProcessResultApproved 批准
	CardTransactionEventProcessResultApproved CardTransactionEventProcessResult = "APPROVED"
	// CardTransactionEventProcessResultDeclined indicates the event was declined.
	// CardTransactionEventProcessResultDeclined 拒绝
	CardTransactionEventProcessResultDeclined CardTransactionEventProcessResult = "DECLINED"
	// CardTransactionEventProcessResultPending indicates the event is pending.
	// CardTransactionEventProcessResultPending 待处理
	CardTransactionEventProcessResultPending CardTransactionEventProcessResult = "PENDING"
)

// CardTransactionEvent represents card transaction event information.
// CardTransactionEvent 表示卡片交易事件信息。
type CardTransactionEvent struct {
	// ID is the unique identifier. Required.
	// ID 唯一标识符。必填。
	ID string `json:"id"`
	// Type is the event type. Required.
	// Type 事件类型。必填。
	Type CardTransactionEventType `json:"type"`
	// ProcessResult is the process result. Required.
	// ProcessResult 处理结果。必填。
	ProcessResult CardTransactionEventProcessResult `json:"process_result"`
	// AcquiringInstitutionIdentifier is the acquiring institution identifier. Optional.
	// AcquiringInstitutionIdentifier 收单机构标识符。可选。
	AcquiringInstitutionIdentifier string `json:"acquiring_institution_identifier,omitempty"`
	// AuthCode is the authorization code. Optional.
	// AuthCode 授权码。可选。
	AuthCode string `json:"auth_code,omitempty"`
	// BillingAmount is the billing amount. Optional.
	// BillingAmount 账单金额。可选。
	BillingAmount float64 `json:"billing_amount,omitempty"`
	// BillingCurrency is the billing currency. Optional.
	// BillingCurrency 账单币种。可选。
	BillingCurrency sdk.Currency `json:"billing_currency,omitempty"`
	// CardTransactionID is the card transaction ID. Optional.
	// CardTransactionID 卡片交易ID。可选。
	CardTransactionID string `json:"card_transaction_id,omitempty"`
	// ConversionDetails contains conversion details. Optional.
	// ConversionDetails 币种转换详情。可选。
	ConversionDetails *ConversionDetail `json:"conversion_details,omitempty"`
	// CreatedAt is the creation time. Optional.
	// CreatedAt 创建时间。可选。
	CreatedAt string `json:"created_at,omitempty"`
	// DigitalWalletToken contains digital wallet token information. Optional.
	// DigitalWalletToken 数字钱包令牌信息。可选。
	DigitalWalletToken *DigitalWalletTokenRef `json:"digital_wallet_token,omitempty"`
	// ExpiryDate is the expiry date. Optional.
	// ExpiryDate 到期日期。可选。
	ExpiryDate string `json:"expiry_date,omitempty"`
	// FailureReason is the failure reason. Optional.
	// FailureReason 失败原因。可选。
	FailureReason string `json:"failure_reason,omitempty"`
	// FeeDetails contains fee details. Optional.
	// FeeDetails 费用详情列表。可选。
	FeeDetails []FeeDetail `json:"fee_details,omitempty"`
	// LifecycleID is the lifecycle ID. Optional.
	// LifecycleID 生命周期ID。可选。
	LifecycleID string `json:"lifecycle_id,omitempty"`
	// MaskedCardNumber is the masked card number. Optional.
	// MaskedCardNumber 掩码卡号。可选。
	MaskedCardNumber string `json:"masked_card_number,omitempty"`
	// Merchant contains merchant information. Optional.
	// Merchant 商户信息。可选。
	Merchant *Merchant `json:"merchant,omitempty"`
	// NetworkTransactionID is the network transaction ID. Optional.
	// NetworkTransactionID 网络交易ID。可选。
	NetworkTransactionID string `json:"network_transaction_id,omitempty"`
	// PosEntryMode is the POS entry mode. Optional.
	// PosEntryMode POS输入模式。可选。
	PosEntryMode string `json:"pos_entry_mode,omitempty"`
	// RetrievalRef is the retrieval reference number. Optional.
	// RetrievalRef 检索参考号。可选。
	RetrievalRef string `json:"retrieval_ref,omitempty"`
	// RiskDetails contains risk details. Optional.
	// RiskDetails 风险详情。可选。
	RiskDetails *RiskDetail `json:"risk_details,omitempty"`
	// Subtype is the event subtype. Optional.
	// Subtype 子类型。可选。
	Subtype CardTransactionEventSubtype `json:"subtype,omitempty"`
	// TransactionAmount is the transaction amount. Optional.
	// TransactionAmount 交易金额。可选。
	TransactionAmount float64 `json:"transaction_amount,omitempty"`
	// TransactionCategory is the transaction category. Optional.
	// TransactionCategory 交易类别。可选。
	TransactionCategory string `json:"transaction_category,omitempty"`
	// TransactionCurrency is the transaction currency. Optional.
	// TransactionCurrency 交易币种。可选。
	TransactionCurrency sdk.Currency `json:"transaction_currency,omitempty"`
	// TransactedAt is the transaction date and time. Optional.
	// TransactedAt 交易时间（2026-08-21 版起替代 transaction_date_time）。可选。
	TransactedAt string `json:"transacted_at,omitempty"`
	// CardID is the unique card identifier. Optional.
	// CardID 卡片唯一标识符。可选。
	CardID string `json:"card_id,omitempty"`
	// RemoteAuth contains remote authentication call result. Optional.
	// RemoteAuth 远程认证调用结果（交易经 Remote Auth 处理时返回）。可选。
	RemoteAuth *RemoteAuthData `json:"remote_auth,omitempty"`
	// UpdatedAt is the update time. Optional.
	// UpdatedAt 更新时间。可选。
	UpdatedAt string `json:"updated_at,omitempty"`
}

// RemoteAuthData contains the result of a remote authentication call.
// RemoteAuthData 远程认证调用结果。
type RemoteAuthData struct {
	// DefaultResponseUsed indicates whether the fallback action from the remote auth configuration was applied. Required.
	// DefaultResponseUsed 是否应用了远程认证配置的兜底动作。必填。
	DefaultResponseUsed bool `json:"default_response_used"`
	// DurationMs is the response time of remote authorization in milliseconds. Required.
	// DurationMs 远程认证响应耗时（毫秒）。必填。
	DurationMs int32 `json:"duration_ms"`
	// Reason is the reason for the remote authorization decision. Required.
	// Reason 远程认证决策原因。必填。
	Reason string `json:"reason"`
	// Response is the response status of the remote auth call (AUTHORIZED/DECLINED). Required.
	// Response 远程认证响应状态（AUTHORIZED/DECLINED）。必填。
	Response string `json:"response"`
	// TimedOut indicates whether the remote auth call timed out. Required.
	// TimedOut 远程认证调用是否超时。必填。
	TimedOut bool `json:"timed_out"`
}

// FeeDetail 表示交易费用明细（授权/交易/事件响应共用）。
type FeeDetail struct {
	// Amount 费用金额。可选。
	Amount float64 `json:"amount,omitempty"`
	// Currency 计费币种（3 字母 ISO-4217）。可选。
	Currency sdk.Currency `json:"currency,omitempty"`
	// Type 费用类型（如 ATM_ACCESS_FEE）。可选。
	Type string `json:"type,omitempty"`
}

// RiskDetail 表示交易风险详情（授权/交易/事件响应共用）。
type RiskDetail struct {
	// RiskActionsPerformed 已执行的风险动作列表。可选。
	RiskActionsPerformed []string `json:"risk_actions_performed,omitempty"`
	// RiskFactors 风险因素列表。可选。
	RiskFactors []string `json:"risk_factors,omitempty"`
	// ThreeDSecureOutcome 3DS 认证结果（ATTEMPTED/AUTHENTICATED/FAILED/NOT_APPLICABLE/NOT_REQUESTED）。可选。
	ThreeDSecureOutcome string `json:"three_dsecure_outcome,omitempty"`
}

// ConversionDetail 表示币种转换详情（计费币种与交易币种不一致时返回）。
type ConversionDetail struct {
	// FromCurrency 源币种（3 字母 ISO-4217）。可选。
	FromCurrency sdk.Currency `json:"from_currency,omitempty"`
	// Rate 含加价后的有效汇率（from -> to 方向）。可选。
	Rate float64 `json:"rate,omitempty"`
	// ToCurrency 目标币种（3 字母 ISO-4217）。可选。
	ToCurrency sdk.Currency `json:"to_currency,omitempty"`
}

// DigitalWalletTokenRef 表示交易使用的数字钱包令牌。
type DigitalWalletTokenRef struct {
	// ID 数字令牌唯一标识符。可选。
	ID string `json:"id,omitempty"`
	// PaymentMethod 使用的支付方式（APPLE_PAY/GOOGLE_PAY/CARD_ON_FILE）。可选。
	PaymentMethod string `json:"payment_method,omitempty"`
}

// ListCardTransactionEvents lists card transaction events.
// 官方文档: https://www.airwallex.com/docs/api/issuing/card_transaction_events/list.md
// ListCardTransactionEvents 列出卡片交易事件。
func (s *Service) ListCardTransactionEvents(ctx context.Context, opts ...sdk.RequestOption) (*sdk.ListResult[CardTransactionEvent], error) {
	var resp sdk.ListResult[CardTransactionEvent]
	err := s.doer.Do(ctx, "GET", "/api/v1/issuing/card_transaction_events", nil, &resp, opts...)
	return &resp, err
}

// GetCardTransactionEvent retrieves a card transaction event by ID.
// 官方文档: https://www.airwallex.com/docs/api/issuing/card_transaction_events/retrieve.md
// GetCardTransactionEvent 根据 ID 获取卡片交易事件。
func (s *Service) GetCardTransactionEvent(ctx context.Context, id string, opts ...sdk.RequestOption) (*CardTransactionEvent, error) {
	var resp CardTransactionEvent
	err := s.doer.Do(ctx, "GET", "/api/v1/issuing/card_transaction_events/"+id, nil, &resp, opts...)
	return &resp, err
}
