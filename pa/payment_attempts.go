package pa

import (
	"context"

	"github.com/hakur/airwallex/sdk"
)

// FailureDetails represents failure details for a payment attempt.
// FailureDetails 表示支付尝试的失败详情。
type FailureDetails struct {
	// Code is the Airwallex failure code.
	// Code Airwallex 失败代码。
	Code string `json:"code,omitempty"`
	// Message is the human-readable failure description.
	// Message 失败描述。
	Message string `json:"message,omitempty"`
	// TraceID is the unique identifier for tracing the failure.
	// TraceID 用于追踪失败的唯一标识符。
	TraceID string `json:"trace_id,omitempty"`
	// Details is additional provider-specific details.
	// Details 额外的提供商特定详情（动态字段）。
	Details map[string]any `json:"details,omitempty"`
}

// PaymentAttempt represents a payment attempt.
// PaymentAttempt 表示支付尝试信息。
type PaymentAttempt struct {
	// ID 唯一标识符。必填。
	ID string `json:"id"`
	// PaymentIntentID 支付意图唯一标识符。必填。
	PaymentIntentID string `json:"payment_intent_id"`
	// Amount 金额。必填。
	Amount float64 `json:"amount"`
	// Currency 货币代码。必填。
	Currency sdk.Currency `json:"currency"`
	// Status 支付尝试状态。必填。
	Status string `json:"status"`
	// PaymentMethod 支付方式信息。可选。
	PaymentMethod map[string]any `json:"payment_method,omitempty"`
	// FailureCode 失败代码。可选。
	FailureCode string `json:"failure_code,omitempty"`
	// FailureDetails 失败详情。可选。
	FailureDetails *FailureDetails `json:"failure_details,omitempty"`
	// CreatedAt 创建时间。必填。
	CreatedAt string `json:"created_at"`
	// UpdatedAt 更新时间。可选。
	UpdatedAt string `json:"updated_at,omitempty"`
	// MerchantOrderID 商户订单号。可选。
	MerchantOrderID string `json:"merchant_order_id,omitempty"`
	// ProviderTransactionID 支付提供商交易号。可选。
	ProviderTransactionID string `json:"provider_transaction_id,omitempty"`
	// PaymentMethodTransactionID 支付方式交易号。可选。
	PaymentMethodTransactionID string `json:"payment_method_transaction_id,omitempty"`
	// ProviderOriginalResponseCode 支付提供商原始响应码。可选。
	ProviderOriginalResponseCode string `json:"provider_original_response_code,omitempty"`
	// AuthorizationCode 授权码。可选。
	AuthorizationCode string `json:"authorization_code,omitempty"`
	// CapturedAmount 已捕获金额。可选。
	CapturedAmount float64 `json:"captured_amount,omitempty"`
	// RefundedAmount 已退款金额。可选。
	RefundedAmount float64 `json:"refunded_amount,omitempty"`
	// SettleVia 结算方式。可选。
	SettleVia string `json:"settle_via,omitempty"`
	// AuthenticationData 认证数据。可选。
	AuthenticationData map[string]any `json:"authentication_data,omitempty"`
	// PaymentMethodOptions 支付方式选项。可选。
	PaymentMethodOptions map[string]any `json:"payment_method_options,omitempty"`
	// AcquirerReferenceNumber 收单机构参考号。可选。
	AcquirerReferenceNumber string `json:"acquirer_reference_number,omitempty"`
	// AgenticPaymentData 智能体支付数据。可选。
	AgenticPaymentData map[string]any `json:"agentic_payment_data,omitempty"`
	// DCCData 动态货币转换（DCC）数据。可选。
	DCCData map[string]any `json:"dcc_data,omitempty"`
	// MerchantAdviceCode 商户建议码。可选。
	MerchantAdviceCode string `json:"merchant_advice_code,omitempty"`
	// PaymentConsentID 支付授权唯一标识符。可选。
	PaymentConsentID string `json:"payment_consent_id,omitempty"`
	// ProviderOriginalResponseDescription 支付提供商原始响应描述。可选。
	ProviderOriginalResponseDescription string `json:"provider_original_response_description,omitempty"`
	// TerminalID 终端标识符（2026-06-30 版起替代 terminal_info.terminal_id）。可选。
	TerminalID string `json:"terminal_id,omitempty"`
}

// GetPaymentAttempt retrieves a payment attempt by ID.
// GetPaymentAttempt 根据 ID 获取支付尝试。
// 官方文档: https://www.airwallex.com/docs/api/payments/payment_attempts/retrieve.md
func (s *Service) GetPaymentAttempt(ctx context.Context, id string, opts ...sdk.RequestOption) (*PaymentAttempt, error) {
	var resp PaymentAttempt
	err := s.doer.Do(ctx, "GET", "/api/v1/pa/payment_attempts/"+id, nil, &resp, opts...)
	return &resp, err
}

// ListPaymentAttempts lists payment attempts.
// ListPaymentAttempts 列出支付尝试。
// 官方文档: https://www.airwallex.com/docs/api/payments/payment_attempts/list.md
func (s *Service) ListPaymentAttempts(ctx context.Context, opts ...sdk.RequestOption) (*sdk.ListResult[PaymentAttempt], error) {
	var resp sdk.ListResult[PaymentAttempt]
	err := s.doer.Do(ctx, "GET", "/api/v1/pa/payment_attempts", nil, &resp, opts...)
	return &resp, err
}
