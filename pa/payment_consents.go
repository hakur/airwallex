package pa

import (
	"context"

	"github.com/hakur/airwallex/sdk"
)

// PaymentConsent represents a payment consent.
// PaymentConsent 表示支付授权信息。
type PaymentConsent struct {
	// ID is the unique identifier. Required.
	// ID 唯一标识符。必填。
	ID string `json:"id"`
	// RequestID is the unique request identifier. Optional.
	// RequestID 请求唯一标识符。可选。
	RequestID string `json:"request_id,omitempty"`
	// CustomerID is the customer unique identifier. Required.
	// CustomerID 客户唯一标识符。必填。
	CustomerID string `json:"customer_id"`
	// PaymentMethodID is the payment method unique identifier. Optional.
	// PaymentMethodID 支付方式唯一标识符。可选。
	// 实测备注（2026-11-22 沙箱采样）：文档未列出、沙箱 PaymentConsent 响应亦未返回；
	// 保留兼容，新代码应读取 payment_method 对象。
	PaymentMethodID string `json:"payment_method_id,omitempty"`
	// Status is the consent status. Required.
	// Status 授权状态。必填。
	Status string `json:"status"`
	// NextTriggerDate is the next trigger date. Optional.
	// NextTriggerDate 下次触发日期。可选。
	// 实测备注（2026-11-22）：文档未列出、沙箱响应亦未返回，保留兼容。
	NextTriggerDate string `json:"next_trigger_date,omitempty"`
	// Metadata is additional metadata. Optional.
	// Metadata 元数据。可选。
	Metadata map[string]any `json:"metadata,omitempty"`
	// CreatedAt is the creation time. Optional.
	// CreatedAt 创建时间。可选。
	CreatedAt string `json:"created_at,omitempty"`
	// UpdatedAt is the update time. Optional.
	// UpdatedAt 更新时间。可选。
	UpdatedAt string `json:"updated_at,omitempty"`
	// NextTriggeredBy is who will trigger the next payment. Required.
	// NextTriggeredBy 下次支付触发方（MERCHANT/CUSTOMER）。必填。
	NextTriggeredBy string `json:"next_triggered_by"`
	// ClientSecret is the client secret for frontend SDK initialization. Optional.
	// ClientSecret 前端 SDK 初始化用的客户端密钥。可选。
	ClientSecret string `json:"client_secret,omitempty"`
	// ConnectedAccountID is the connected account unique identifier. Optional.
	// ConnectedAccountID 关联账户唯一标识符。可选。
	ConnectedAccountID string `json:"connected_account_id,omitempty"`
	// DisableReason is the reason the consent was disabled. Optional.
	// DisableReason 授权被停用的原因。可选。
	DisableReason string `json:"disable_reason,omitempty"`
	// FailureReason is the failure reason. Optional.
	// FailureReason 失败原因。可选。
	FailureReason map[string]any `json:"failure_reason,omitempty"`
	// InitialPaymentIntentID is the initial payment intent unique identifier. Optional.
	// InitialPaymentIntentID 首次支付意图唯一标识符。可选。
	InitialPaymentIntentID string `json:"initial_payment_intent_id,omitempty"`
	// Mandate is the mandate information. Optional.
	// Mandate 授权委托信息。可选。
	Mandate map[string]any `json:"mandate,omitempty"`
	// MerchantTriggerReason is the merchant trigger reason. Optional.
	// MerchantTriggerReason 商户触发原因。可选。
	MerchantTriggerReason string `json:"merchant_trigger_reason,omitempty"`
	// NextAction is the next action to take. Optional.
	// NextAction 下一步操作。可选。
	NextAction *NextAction `json:"next_action,omitempty"`
	// PaymentMethod is the payment method information. Optional.
	// PaymentMethod 支付方式信息。可选。
	PaymentMethod map[string]any `json:"payment_method,omitempty"`
	// TermsOfUse is the terms of use information. Optional.
	// TermsOfUse 使用条款信息。可选。
	TermsOfUse map[string]any `json:"terms_of_use,omitempty"`
	// HasAIRIContext 是否具备 AIRI（智能体发起）上下文。可选。
	// 沙箱实测（2026-11-22）真实返回存在，官方文档未列出。
	HasAIRIContext bool `json:"has_airi_context,omitempty"`
	// Purpose 支付授权用途。可选。
	// 沙箱实测（2026-11-22）真实返回存在，官方文档未列出。
	Purpose string `json:"purpose,omitempty"`
}

// CreatePaymentConsentRequest is the request to create a payment consent.
// CreatePaymentConsentRequest 创建支付授权请求。
type CreatePaymentConsentRequest struct {
	// RequestID is the unique request identifier. Required.
	// RequestID 请求唯一标识符。必填。
	RequestID string `json:"request_id"`
	// CustomerID is the customer unique identifier. Required.
	// CustomerID 客户唯一标识符。必填。
	CustomerID string `json:"customer_id"`
	// PaymentMethodID is the payment method unique identifier. Optional.
	// PaymentMethodID 支付方式唯一标识符。可选。
	PaymentMethodID string `json:"payment_method_id,omitempty"`
	// NextTriggeredBy is the next trigger initiator. Required.
	// NextTriggeredBy 下次触发方。必填。
	NextTriggeredBy PaymentConsentTrigger `json:"next_triggered_by"`
	// ConnectedAccountID is the connected account unique identifier. Optional.
	// ConnectedAccountID 关联账户唯一标识符。可选。
	ConnectedAccountID string `json:"connected_account_id,omitempty"`
	// MerchantTriggerReason is the merchant trigger reason. Optional.
	// MerchantTriggerReason 商户触发原因。可选。
	MerchantTriggerReason string `json:"merchant_trigger_reason,omitempty"`
	// TermsOfUse is the terms of use information. Optional.
	// TermsOfUse 使用条款信息。可选。
	TermsOfUse map[string]any `json:"terms_of_use,omitempty"`
	// Metadata is additional metadata. Optional.
	// Metadata 元数据。可选。
	Metadata map[string]any `json:"metadata,omitempty"`
}

// CreatePaymentConsent creates a payment consent.
// CreatePaymentConsent 创建支付授权。
// 官方文档: https://www.airwallex.com/docs/api/payments/payment_consents/create.md
func (s *Service) CreatePaymentConsent(ctx context.Context, req *CreatePaymentConsentRequest, opts ...sdk.RequestOption) (*PaymentConsent, error) {
	var resp PaymentConsent
	err := s.doer.Do(ctx, "POST", "/api/v1/pa/payment_consents/create", req, &resp, opts...)
	return &resp, err
}

// GetPaymentConsent retrieves a payment consent by ID.
// GetPaymentConsent 根据 ID 获取支付授权。
// 官方文档: https://www.airwallex.com/docs/api/payments/payment_consents/retrieve.md
func (s *Service) GetPaymentConsent(ctx context.Context, id string, opts ...sdk.RequestOption) (*PaymentConsent, error) {
	var resp PaymentConsent
	err := s.doer.Do(ctx, "GET", "/api/v1/pa/payment_consents/"+id, nil, &resp, opts...)
	return &resp, err
}

// ListPaymentConsents lists payment consents.
// ListPaymentConsents 列出支付授权。
// 官方文档: https://www.airwallex.com/docs/api/payments/payment_consents/list.md
func (s *Service) ListPaymentConsents(ctx context.Context, opts ...sdk.RequestOption) (*sdk.ListResult[PaymentConsent], error) {
	var resp sdk.ListResult[PaymentConsent]
	err := s.doer.Do(ctx, "GET", "/api/v1/pa/payment_consents", nil, &resp, opts...)
	return &resp, err
}

// VerifyPaymentConsentRequest 验证支付授权请求（首次验证）。
type VerifyPaymentConsentRequest struct {
	// RequestID 请求唯一标识符。必填。
	RequestID string `json:"request_id"`
	// Descriptor 交易描述。可选。
	Descriptor string `json:"descriptor,omitempty"`
	// DeviceData 设备数据。可选。
	DeviceData map[string]any `json:"device_data,omitempty"`
	// PaymentMethod 支付方式详情。可选。
	PaymentMethod map[string]any `json:"payment_method,omitempty"`
	// ReturnURL 认证后跳转地址。可选。
	ReturnURL string `json:"return_url,omitempty"`
	// RiskControlOptions 风控选项。可选。
	RiskControlOptions map[string]any `json:"risk_control_options,omitempty"`
	// VerificationOptions 验证选项。可选。
	VerificationOptions map[string]any `json:"verification_options,omitempty"`
}

// VerifyPaymentConsent verifies a payment consent.
// VerifyPaymentConsent 验证支付授权（发起首次验证）。
// 官方文档: https://www.airwallex.com/docs/api/payments/payment_consents/verify.md
func (s *Service) VerifyPaymentConsent(ctx context.Context, id string, req *VerifyPaymentConsentRequest, opts ...sdk.RequestOption) (*PaymentConsent, error) {
	var resp PaymentConsent
	err := s.doer.Do(ctx, "POST", "/api/v1/pa/payment_consents/"+id+"/verify", req, &resp, opts...)
	return &resp, err
}

// VerifyContinuePaymentConsentRequest 继续验证支付授权请求。
type VerifyContinuePaymentConsentRequest struct {
	// RequestID 请求唯一标识符。必填。
	RequestID string `json:"request_id"`
	// MicroDeposit 小额打款验证数据。可选。
	MicroDeposit map[string]any `json:"micro_deposit,omitempty"`
	// Type 继续验证的类型。可选。
	Type string `json:"type,omitempty"`
}

// VerifyContinuePaymentConsent continues verifying a payment consent.
// VerifyContinuePaymentConsent 携带附加数据继续验证支付授权。
// 官方文档: https://www.airwallex.com/docs/api/payments/payment_consents/verify_continue.md
func (s *Service) VerifyContinuePaymentConsent(ctx context.Context, id string, req *VerifyContinuePaymentConsentRequest, opts ...sdk.RequestOption) (*PaymentConsent, error) {
	var resp PaymentConsent
	err := s.doer.Do(ctx, "POST", "/api/v1/pa/payment_consents/"+id+"/verify_continue", req, &resp, opts...)
	return &resp, err
}

// UpdatePaymentConsentRequest 更新支付授权请求。
type UpdatePaymentConsentRequest struct {
	// RequestID 请求唯一标识符。必填。
	RequestID string `json:"request_id"`
	// Metadata 元数据。可选。
	Metadata map[string]any `json:"metadata,omitempty"`
}

// UpdatePaymentConsent updates a payment consent.
// UpdatePaymentConsent 更新支付授权。
// 官方文档: https://www.airwallex.com/docs/api/payments/payment_consents/update.md
func (s *Service) UpdatePaymentConsent(ctx context.Context, id string, req *UpdatePaymentConsentRequest, opts ...sdk.RequestOption) (*PaymentConsent, error) {
	var resp PaymentConsent
	err := s.doer.Do(ctx, "POST", "/api/v1/pa/payment_consents/"+id+"/update", req, &resp, opts...)
	return &resp, err
}

// DisablePaymentConsentRequest 停用支付授权请求。
type DisablePaymentConsentRequest struct {
	// RequestID 请求唯一标识符。必填。
	RequestID string `json:"request_id"`
}

// DisablePaymentConsent disables a payment consent.
// DisablePaymentConsent 停用支付授权。
// 官方文档: https://www.airwallex.com/docs/api/payments/payment_consents/disable.md
func (s *Service) DisablePaymentConsent(ctx context.Context, id string, req *DisablePaymentConsentRequest, opts ...sdk.RequestOption) (*PaymentConsent, error) {
	var resp PaymentConsent
	err := s.doer.Do(ctx, "POST", "/api/v1/pa/payment_consents/"+id+"/disable", req, &resp, opts...)
	return &resp, err
}
