package simulation

import (
	"context"

	"github.com/hakur/airwallex/sdk"
)

// SimulatedTransactionType represents the simulated issuing transaction type.
// SimulatedTransactionType 模拟发卡交易类型（2026-08-21 版起替代 transaction_type）。
type SimulatedTransactionType = string

const (
	// SimulatedTransactionTypeAuthorization 授权。
	SimulatedTransactionTypeAuthorization SimulatedTransactionType = "AUTHORIZATION"
	// SimulatedTransactionTypeClearing 清算。
	SimulatedTransactionTypeClearing SimulatedTransactionType = "CLEARING"
	// SimulatedTransactionTypeReversalAuth 授权反转。
	SimulatedTransactionTypeReversalAuth SimulatedTransactionType = "REVERSAL_AUTH"
)

// SimulatedTransactionProcessResult represents the process result of a simulated issuing transaction.
// SimulatedTransactionProcessResult 模拟发卡交易处理结果（2026-08-21 版起替代 status）。
type SimulatedTransactionProcessResult = string

const (
	// SimulatedProcessResultApproved 已批准。
	SimulatedProcessResultApproved SimulatedTransactionProcessResult = "APPROVED"
	// SimulatedProcessResultDeclined 已拒绝。
	SimulatedProcessResultDeclined SimulatedTransactionProcessResult = "DECLINED"
)

// SimulatedTransactionSubtype represents the subtype of a simulated issuing transaction.
// SimulatedTransactionSubtype 模拟发卡交易子类型（2026-08-21 版起与 type 配对替代 transaction_type）。
type SimulatedTransactionSubtype = string

const (
	// SimulatedSubtypeAuthorization 授权。
	SimulatedSubtypeAuthorization SimulatedTransactionSubtype = "AUTHORIZATION"
	// SimulatedSubtypeIncrementalAuthorization 增量授权。
	SimulatedSubtypeIncrementalAuthorization SimulatedTransactionSubtype = "INCREMENTAL_AUTHORIZATION"
	// SimulatedSubtypeVerification 交易验证。
	SimulatedSubtypeVerification SimulatedTransactionSubtype = "VERIFICATION"
	// SimulatedSubtypeReversal 反转。
	SimulatedSubtypeReversal SimulatedTransactionSubtype = "REVERSAL"
	// SimulatedSubtypePartialReversal 部分反转。
	SimulatedSubtypePartialReversal SimulatedTransactionSubtype = "PARTIAL_REVERSAL"
	// SimulatedSubtypeExpiredAuthorization 过期授权。
	SimulatedSubtypeExpiredAuthorization SimulatedTransactionSubtype = "EXPIRED_AUTHORIZATION"
	// SimulatedSubtypeClearing 清算。
	SimulatedSubtypeClearing SimulatedTransactionSubtype = "CLEARING"
	// SimulatedSubtypePartialClearing 部分清算。
	SimulatedSubtypePartialClearing SimulatedTransactionSubtype = "PARTIAL_CLEARING"
	// SimulatedSubtypeClearingReversal 清算反转。
	SimulatedSubtypeClearingReversal SimulatedTransactionSubtype = "CLEARING_REVERSAL"
)

// IssuingTransaction represents an issuing transaction response.
// IssuingTransaction 表示发卡交易响应（2026-08-21 版起标识符与状态字段全面改版）。
type IssuingTransaction struct {
	// CardTransactionEventID is the unique card transaction event identifier. Optional.
	// CardTransactionEventID 卡片交易事件编号。可选。
	CardTransactionEventID string `json:"card_transaction_event_id,omitempty"`
	// CardTransactionID is the unique card transaction identifier. Optional.
	// CardTransactionID 卡片交易编号。可选。
	CardTransactionID string `json:"card_transaction_id,omitempty"`
	// CardTransactionLifecycleID is the card transaction lifecycle identifier. Optional.
	// CardTransactionLifecycleID 卡片交易生命周期编号。可选。
	CardTransactionLifecycleID string `json:"card_transaction_lifecycle_id,omitempty"`
	// UpdatedAt is the last update time. Optional.
	// UpdatedAt 最近更新时间。可选。
	UpdatedAt string `json:"updated_at,omitempty"`
	// ProcessResult is the process result. Optional.
	// ProcessResult 处理结果（替代旧 status 字段）。可选。
	ProcessResult SimulatedTransactionProcessResult `json:"process_result,omitempty"`
	// TransactedAt is the transaction date and time. Optional.
	// TransactedAt 交易时间（替代旧 transaction_date 字段）。可选。
	TransactedAt string `json:"transacted_at,omitempty"`
	// Type is the transaction type. Optional.
	// Type 交易类型（替代旧 transaction_type 字段）。可选。
	Type SimulatedTransactionType `json:"type,omitempty"`
	// Subtype is the transaction subtype. Optional.
	// Subtype 交易子类型。可选。
	Subtype SimulatedTransactionSubtype `json:"subtype,omitempty"`
	// AuthCode is the authorization code. Optional.
	// AuthCode 授权码。可选。
	AuthCode string `json:"auth_code,omitempty"`
	// TransactionAmount is the transaction amount. Optional.
	// TransactionAmount 交易金额。可选。
	TransactionAmount float64 `json:"transaction_amount,omitempty"`
	// TransactionCurrency is the transaction currency. Optional.
	// TransactionCurrency 交易币种。可选。
	TransactionCurrency string `json:"transaction_currency,omitempty"`
	// BillingAmount is the billing amount. Optional.
	// BillingAmount 账单金额。可选。
	BillingAmount float64 `json:"billing_amount,omitempty"`
	// BillingCurrency is the billing currency. Optional.
	// BillingCurrency 账单币种。可选。
	BillingCurrency string `json:"billing_currency,omitempty"`
	// CardID is the unique card identifier. Optional.
	// CardID 卡片唯一标识符。可选。
	CardID string `json:"card_id,omitempty"`
	// CardNickname is the card nickname. Optional.
	// CardNickname 卡片昵称。可选。
	CardNickname string `json:"card_nickname,omitempty"`
	// MaskedCardNumber is the masked card number. Optional.
	// MaskedCardNumber 掩码卡号。可选。
	MaskedCardNumber string `json:"masked_card_number,omitempty"`
	// ClientData is the client data. Optional.
	// ClientData 客户端数据。可选。
	ClientData string `json:"client_data,omitempty"`
	// FailureReason is the failure reason. Optional.
	// FailureReason 失败原因。可选。
	FailureReason string `json:"failure_reason,omitempty"`
	// NetworkTransactionID is the network transaction ID. Optional.
	// NetworkTransactionID 网络交易ID。可选。
	NetworkTransactionID string `json:"network_transaction_id,omitempty"`
	// RetrievalRef is the retrieval reference number. Optional.
	// RetrievalRef 检索参考号。可选。
	RetrievalRef string `json:"retrieval_ref,omitempty"`
	// Merchant is the merchant information. Optional.
	// Merchant 商户信息。可选。
	Merchant *Merchant `json:"merchant,omitempty"`
}

// Merchant represents merchant information.
// Merchant 表示商户信息。
type Merchant struct {
	// CategoryCode is the merchant category code. Optional.
	// CategoryCode 商户类别代码。可选。
	CategoryCode string `json:"category_code,omitempty"`
	// City is the city. Optional.
	// City 城市。可选。
	City string `json:"city,omitempty"`
	// Country is the country. Optional.
	// Country 国家。可选。
	Country string `json:"country,omitempty"`
	// Name is the merchant name. Optional.
	// Name 商户名称。可选。
	Name string `json:"name,omitempty"`
}

// SimulateIssuingTransactionCreateRequest represents a request to create an issuing transaction.
// SimulateIssuingTransactionCreateRequest 创建发卡交易请求。
type SimulateIssuingTransactionCreateRequest struct {
	CardID                     string  `json:"card_id,omitempty"`
	CardNumber                 string  `json:"card_number,omitempty"`
	TransactionAmount          float64 `json:"transaction_amount"`
	TransactionCurrency        string  `json:"transaction_currency"`
	AuthCode                   string  `json:"auth_code,omitempty"`
	MerchantCategoryCode       string  `json:"merchant_category_code,omitempty"`
	MerchantInfo               string  `json:"merchant_info,omitempty"`
	SinglePhase                bool    `json:"single_phase,omitempty"`
	TransactionFailureReason   string  `json:"transaction_failure_reason,omitempty"`
	CardTransactionLifecycleID string  `json:"card_transaction_lifecycle_id,omitempty"`
}

// SimulateIssuingTransactionRefundRequest represents a request to refund an issuing transaction.
// SimulateIssuingTransactionRefundRequest 退款发卡交易请求。
type SimulateIssuingTransactionRefundRequest struct {
	CardID                     string  `json:"card_id,omitempty"`
	CardNumber                 string  `json:"card_number,omitempty"`
	TransactionAmount          float64 `json:"transaction_amount"`
	TransactionCurrency        string  `json:"transaction_currency"`
	MerchantCategoryCode       string  `json:"merchant_category_code,omitempty"`
	MerchantInfo               string  `json:"merchant_info,omitempty"`
	CardTransactionLifecycleID string  `json:"card_transaction_lifecycle_id,omitempty"`
}

// SimulateIssuingTransactionCaptureRequest represents a request to capture an issuing transaction.
// SimulateIssuingTransactionCaptureRequest 捕获发卡交易请求。
type SimulateIssuingTransactionCaptureRequest struct {
	TransactionAmount float64 `json:"transaction_amount,omitempty"`
	MerchantInfo      string  `json:"merchant_info,omitempty"`
}

// SimulateIssuingTransactionReverseRequest represents a request to reverse an issuing transaction.
// SimulateIssuingTransactionReverseRequest 撤销发卡交易请求。
type SimulateIssuingTransactionReverseRequest struct {
	TransactionAmount float64 `json:"transaction_amount,omitempty"`
}

// SimulateIssuingThreedsNotifyRequest represents a 3DS notification request.
// SimulateIssuingThreedsNotifyRequest 3DS 通知请求。
type SimulateIssuingThreedsNotifyRequest struct {
	CardNumber   string                     `json:"card_number"`
	MerchantInfo *ThreedsNotifyMerchantInfo `json:"merchant_info,omitempty"`
}

// ThreedsNotifyMerchantInfo represents 3DS notification merchant information.
// ThreedsNotifyMerchantInfo 3DS 通知商户信息。
type ThreedsNotifyMerchantInfo struct {
	AcquirerID           string `json:"acquirer_id,omitempty"`
	MerchantCategoryCode string `json:"merchant_category_code,omitempty"`
	MerchantCountryCode  string `json:"merchant_country_code,omitempty"`
	MerchantID           string `json:"merchant_id,omitempty"`
	MerchantName         string `json:"merchant_name,omitempty"`
	MerchantURL          string `json:"merchant_url,omitempty"`
}

// SimulateIssuingTransactionCreate creates an issuing transaction.
// SimulateIssuingTransactionCreate 创建发卡交易。
// 官方文档: https://www.airwallex.com/docs/api/simulation/issuing/create.md
func (s *Service) SimulateIssuingTransactionCreate(ctx context.Context, req *SimulateIssuingTransactionCreateRequest, opts ...sdk.RequestOption) (*IssuingTransaction, error) {
	var resp IssuingTransaction
	err := s.doer.Do(ctx, "POST", "/api/v1/simulation/issuing/create", req, &resp, opts...)
	return &resp, err
}

// SimulateIssuingTransactionRefund refunds an issuing transaction.
// SimulateIssuingTransactionRefund 退款发卡交易。
// 官方文档: https://www.airwallex.com/docs/api/simulation/issuing/refund.md
func (s *Service) SimulateIssuingTransactionRefund(ctx context.Context, req *SimulateIssuingTransactionRefundRequest, opts ...sdk.RequestOption) (*IssuingTransaction, error) {
	var resp IssuingTransaction
	err := s.doer.Do(ctx, "POST", "/api/v1/simulation/issuing/refund", req, &resp, opts...)
	return &resp, err
}

// SimulateIssuingTransactionCapture captures an issuing transaction.
// SimulateIssuingTransactionCapture 捕获发卡交易。
// 官方文档: https://www.airwallex.com/docs/api/simulation/issuing/capture_card_transaction_lifecycles.md
func (s *Service) SimulateIssuingTransactionCapture(ctx context.Context, cardTransactionLifecycleID string, req *SimulateIssuingTransactionCaptureRequest, opts ...sdk.RequestOption) (*IssuingTransaction, error) {
	var resp IssuingTransaction
	err := s.doer.Do(ctx, "POST", "/api/v1/simulation/issuing/card_transaction_lifecycles/"+cardTransactionLifecycleID+"/capture", req, &resp, opts...)
	return &resp, err
}

// SimulateIssuingTransactionReverse reverses an issuing transaction.
// SimulateIssuingTransactionReverse 撤销发卡交易。
// 官方文档: https://www.airwallex.com/docs/api/simulation/issuing/reverse_card_transaction_lifecycles.md
func (s *Service) SimulateIssuingTransactionReverse(ctx context.Context, cardTransactionLifecycleID string, req *SimulateIssuingTransactionReverseRequest, opts ...sdk.RequestOption) (*IssuingTransaction, error) {
	var resp IssuingTransaction
	err := s.doer.Do(ctx, "POST", "/api/v1/simulation/issuing/card_transaction_lifecycles/"+cardTransactionLifecycleID+"/reverse", req, &resp, opts...)
	return &resp, err
}

// SimulateIssuingThreedsNotify sends a 3DS notification.
// SimulateIssuingThreedsNotify 发送 3DS 通知。
// 官方文档: https://www.airwallex.com/docs/api/simulation/issuing/notify_threeds.md
func (s *Service) SimulateIssuingThreedsNotify(ctx context.Context, req *SimulateIssuingThreedsNotifyRequest, opts ...sdk.RequestOption) error {
	return s.doer.Do(ctx, "POST", "/api/v1/simulation/issuing/threeds/notify", req, nil, opts...)
}

// SimulateIssuingCardholderPassReview passes a cardholder review.
// SimulateIssuingCardholderPassReview 持卡人审核通过。
// 官方文档: https://www.airwallex.com/docs/api/simulation/issuing/pass_review_cardholders.md
func (s *Service) SimulateIssuingCardholderPassReview(ctx context.Context, cardholderID string, opts ...sdk.RequestOption) error {
	return s.doer.Do(ctx, "POST", "/api/v1/simulation/issuing/cardholders/"+cardholderID+"/pass_review", nil, nil, opts...)
}
