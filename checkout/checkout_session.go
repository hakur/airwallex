package checkout

import (
	"context"
	"net/url"
	"strconv"

	"github.com/hakur/airwallex/sdk"
)

// CheckoutSession 表示收银台会话（官方托管的收银台页面，2026-08-21 版新产品线）。
// 复杂嵌套对象（customer_data / line_items / payment_options 等）按项目策略用 map 承载，
// 待真实调用需求明确后再细化。
type CheckoutSession struct {
	// ID 唯一标识符。必填。
	ID string `json:"id"`
	// AccountID 收款账户唯一标识符。必填。
	AccountID string `json:"account_id"`
	// Mode 会话模式（PAYMENT/SUBSCRIPTION/SETUP）。必填。
	Mode string `json:"mode"`
	// Status 会话状态（ACTIVE/COMPLETED/CANCELLED/EXPIRED）。必填。
	Status string `json:"status"`
	// UIMode UI 模式（HOSTED/EMBEDDED/ELEMENTS）。必填。
	UIMode string `json:"ui_mode"`
	// AutomaticTaxStatus 自动税务状态。必填。
	AutomaticTaxStatus string `json:"automatic_tax_status"`
	// EnableAutomaticTax 是否启用自动税务。必填。
	EnableAutomaticTax bool `json:"enable_automatic_tax"`
	// CreatedAt 创建时间。必填。
	CreatedAt string `json:"created_at"`
	// UpdatedAt 更新时间。必填。
	UpdatedAt string `json:"updated_at"`
	// ExpiresAt 过期时间。必填。
	ExpiresAt string `json:"expires_at"`
	// Discounts 折扣列表。必填。
	Discounts []map[string]any `json:"discounts"`
	// LineItems 行项目列表。必填。
	LineItems []map[string]any `json:"line_items"`
	// BackURL 返回跳转地址。可选。
	BackURL string `json:"back_url,omitempty"`
	// BillingCustomer 账单客户快照。可选。
	BillingCustomer map[string]any `json:"billing_customer,omitempty"`
	// BillingCustomerID 账单客户唯一标识符。可选。
	BillingCustomerID string `json:"billing_customer_id,omitempty"`
	// CancelledAt 取消时间。可选。
	CancelledAt string `json:"cancelled_at,omitempty"`
	// ClientSecret 客户端密钥（EMBEDDED/ELEMENTS 模式）。可选。
	ClientSecret string `json:"client_secret,omitempty"`
	// CompletedAt 完成时间。可选。
	CompletedAt string `json:"completed_at,omitempty"`
	// Currency 货币代码。可选。
	Currency sdk.Currency `json:"currency,omitempty"`
	// CustomerData 预填客户信息。可选。
	CustomerData map[string]any `json:"customer_data,omitempty"`
	// CustomerDataCollection 客户信息采集配置。可选。
	CustomerDataCollection map[string]any `json:"customer_data_collection,omitempty"`
	// CustomerID 客户唯一标识符。可选。
	CustomerID string `json:"customer_id,omitempty"`
	// HostedCompletionPage 托管完成页配置。可选。
	HostedCompletionPage map[string]any `json:"hosted_completion_page,omitempty"`
	// InvoiceCreation 发票创建配置。可选。
	InvoiceCreation map[string]any `json:"invoice_creation,omitempty"`
	// LegalEntityID 法律实体唯一标识符。可选。
	LegalEntityID string `json:"legal_entity_id,omitempty"`
	// Locale 界面语言。可选。
	Locale string `json:"locale,omitempty"`
	// Metadata 元数据。可选。
	Metadata map[string]any `json:"metadata,omitempty"`
	// PaymentIntentData 支付意图数据配置。可选。
	PaymentIntentData map[string]any `json:"payment_intent_data,omitempty"`
	// PaymentOptions 支付选项。可选。
	PaymentOptions map[string]any `json:"payment_options,omitempty"`
	// ReturnURL 认证后跳转地址。可选。
	ReturnURL string `json:"return_url,omitempty"`
	// SubscriptionData 订阅数据配置。可选。
	SubscriptionData map[string]any `json:"subscription_data,omitempty"`
	// SuccessURL 成功跳转地址。可选。
	SuccessURL string `json:"success_url,omitempty"`
	// UIOptions 托管页 UI 配置。可选。
	UIOptions map[string]any `json:"ui_options,omitempty"`
	// URL 收银台页面地址。可选。
	URL string `json:"url,omitempty"`
}

// CreateCheckoutSessionRequest 创建收银台会话请求。
type CreateCheckoutSessionRequest struct {
	// AccountID 收款账户唯一标识符。必填。
	AccountID string `json:"account_id"`
	// Mode 会话模式（PAYMENT/SUBSCRIPTION/SETUP）。必填。
	Mode string `json:"mode"`
	// RequestID 请求唯一标识符。必填。
	RequestID string `json:"request_id"`
	// BackURL 返回跳转地址。可选。
	BackURL string `json:"back_url,omitempty"`
	// BillingCustomerID 账单客户唯一标识符。可选。
	BillingCustomerID string `json:"billing_customer_id,omitempty"`
	// Currency 货币代码。可选。
	Currency sdk.Currency `json:"currency,omitempty"`
	// CustomerData 预填客户信息。可选。
	CustomerData map[string]any `json:"customer_data,omitempty"`
	// CustomerDataCollection 客户信息采集配置。可选。
	CustomerDataCollection map[string]any `json:"customer_data_collection,omitempty"`
	// CustomerID 客户唯一标识符。可选。
	CustomerID string `json:"customer_id,omitempty"`
	// Discounts 折扣列表。可选。
	Discounts []map[string]any `json:"discounts,omitempty"`
	// EnableAutomaticTax 是否启用自动税务。可选。
	EnableAutomaticTax bool `json:"enable_automatic_tax,omitempty"`
	// HostedCompletionPage 托管完成页配置。可选。
	HostedCompletionPage map[string]any `json:"hosted_completion_page,omitempty"`
	// InvoiceCreation 发票创建配置。可选。
	InvoiceCreation map[string]any `json:"invoice_creation,omitempty"`
	// LegalEntityID 法律实体唯一标识符。可选。
	LegalEntityID string `json:"legal_entity_id,omitempty"`
	// LineItems 行项目列表。可选。
	LineItems []map[string]any `json:"line_items,omitempty"`
	// Locale 界面语言。可选。
	Locale string `json:"locale,omitempty"`
	// Metadata 元数据。可选。
	Metadata map[string]any `json:"metadata,omitempty"`
	// PaymentIntentData 支付意图数据配置。可选。
	PaymentIntentData map[string]any `json:"payment_intent_data,omitempty"`
	// PaymentOptions 支付选项。可选。
	PaymentOptions map[string]any `json:"payment_options,omitempty"`
	// ReturnURL 认证后跳转地址。可选。
	ReturnURL string `json:"return_url,omitempty"`
	// SubscriptionData 订阅数据配置。可选。
	SubscriptionData map[string]any `json:"subscription_data,omitempty"`
	// SuccessURL 成功跳转地址。可选。
	SuccessURL string `json:"success_url,omitempty"`
	// UIMode UI 模式。可选。
	UIMode string `json:"ui_mode,omitempty"`
	// UIOptions 托管页 UI 配置。可选。
	UIOptions map[string]any `json:"ui_options,omitempty"`
}

// UpdateCheckoutSessionRequest 更新收银台会话请求。
type UpdateCheckoutSessionRequest struct {
	// Metadata 元数据。可选。
	Metadata map[string]any `json:"metadata,omitempty"`
}

// ListCheckoutSessionsRequest 列出收银台会话请求。
type ListCheckoutSessionsRequest struct {
	// AccountID 收款账户唯一标识符过滤。可选。
	AccountID string `json:"-"`
	// FromCreatedAt 创建时间起始。可选。
	FromCreatedAt string `json:"-"`
	// Page 分页游标。可选。
	Page string `json:"-"`
	// PageSize 每页数量。可选。
	PageSize int32 `json:"-"`
	// Status 会话状态过滤。可选。
	Status string `json:"-"`
	// SubscriptionID 订阅唯一标识符过滤。可选。
	SubscriptionID string `json:"-"`
	// ToCreatedAt 创建时间截止。可选。
	ToCreatedAt string `json:"-"`
}

// CreateCheckoutSession creates a checkout session.
// CreateCheckoutSession 创建收银台会话。
// 官方文档: https://www.airwallex.com/docs/api/checkout/checkout_sessions/create.md
func (s *Service) CreateCheckoutSession(ctx context.Context, req *CreateCheckoutSessionRequest, opts ...sdk.RequestOption) (*CheckoutSession, error) {
	var resp CheckoutSession
	err := s.doer.Do(ctx, "POST", "/api/v1/checkout/checkout_sessions/create", req, &resp, opts...)
	return &resp, err
}

// GetCheckoutSession retrieves a checkout session by ID.
// GetCheckoutSession 根据 ID 查询收银台会话。
// 官方文档: https://www.airwallex.com/docs/api/checkout/checkout_sessions/retrieve.md
func (s *Service) GetCheckoutSession(ctx context.Context, id string, opts ...sdk.RequestOption) (*CheckoutSession, error) {
	var resp CheckoutSession
	err := s.doer.Do(ctx, "GET", "/api/v1/checkout/checkout_sessions/"+id, nil, &resp, opts...)
	return &resp, err
}

// UpdateCheckoutSession updates a checkout session.
// UpdateCheckoutSession 更新收银台会话（当前仅支持 metadata）。
// 官方文档: https://www.airwallex.com/docs/api/checkout/checkout_sessions/update.md
func (s *Service) UpdateCheckoutSession(ctx context.Context, id string, req *UpdateCheckoutSessionRequest, opts ...sdk.RequestOption) (*CheckoutSession, error) {
	var resp CheckoutSession
	err := s.doer.Do(ctx, "POST", "/api/v1/checkout/checkout_sessions/"+id+"/update", req, &resp, opts...)
	return &resp, err
}

// CancelCheckoutSession cancels a checkout session.
// CancelCheckoutSession 取消收银台会话。
// 官方文档: https://www.airwallex.com/docs/api/checkout/checkout_sessions/cancel.md
func (s *Service) CancelCheckoutSession(ctx context.Context, id string, opts ...sdk.RequestOption) (*CheckoutSession, error) {
	var resp CheckoutSession
	err := s.doer.Do(ctx, "POST", "/api/v1/checkout/checkout_sessions/"+id+"/cancel", nil, &resp, opts...)
	return &resp, err
}

// ListCheckoutSessions lists checkout sessions.
// ListCheckoutSessions 列出租银台会话。
// 官方文档: https://www.airwallex.com/docs/api/checkout/checkout_sessions/list.md
func (s *Service) ListCheckoutSessions(ctx context.Context, req *ListCheckoutSessionsRequest, opts ...sdk.RequestOption) (*sdk.ListResult[CheckoutSession], error) {
	path := "/api/v1/checkout/checkout_sessions"
	if req != nil {
		q := url.Values{}
		if req.AccountID != "" {
			q.Set("account_id", req.AccountID)
		}
		if req.FromCreatedAt != "" {
			q.Set("from_created_at", req.FromCreatedAt)
		}
		if req.Page != "" {
			q.Set("page", req.Page)
		}
		if req.PageSize > 0 {
			q.Set("page_size", strconv.Itoa(int(req.PageSize)))
		}
		if req.Status != "" {
			q.Set("status", req.Status)
		}
		if req.SubscriptionID != "" {
			q.Set("subscription_id", req.SubscriptionID)
		}
		if req.ToCreatedAt != "" {
			q.Set("to_created_at", req.ToCreatedAt)
		}
		if len(q) > 0 {
			path += "?" + q.Encode()
		}
	}
	var resp sdk.ListResult[CheckoutSession]
	err := s.doer.Do(ctx, "GET", path, nil, &resp, opts...)
	return &resp, err
}
