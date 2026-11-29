package pa

import (
	"context"

	"github.com/hakur/airwallex/sdk"
)

// PaymentLink represents a payment link.
// PaymentLink 表示支付链接信息。
type PaymentLink struct {
	// ID is the unique identifier. Required.
	// ID 唯一标识符。必填。
	ID string `json:"id"`
	// URL is the payment link URL. Required.
	// URL 支付链接地址。必填。
	URL string `json:"url"`
	// Amount is the amount. Required.
	// Amount 金额。必填。
	Amount float64 `json:"amount"`
	// Currency is the currency code. Required.
	// Currency 货币代码。必填。
	Currency sdk.Currency `json:"currency"`
	// Status is the status. Required.
	// Status 状态。必填。
	Status string `json:"status"`
	// Title is the title. Optional.
	// Title 标题。可选。
	Title string `json:"title,omitempty"`
	// Reusable 是否可重复使用。可选。
	Reusable bool `json:"reusable,omitempty"`
	// Description 描述。可选。
	Description string `json:"description,omitempty"`
	// Metadata is additional metadata. Optional.
	// Metadata 元数据。可选。
	Metadata map[string]any `json:"metadata,omitempty"`
	// CreatedAt is the creation time. Optional.
	// CreatedAt 创建时间。可选。
	CreatedAt string `json:"created_at,omitempty"`
	// UpdatedAt is the update time. Optional.
	// UpdatedAt 更新时间。可选。
	UpdatedAt string `json:"updated_at,omitempty"`
	// Active 是否活跃。可选。
	Active bool `json:"active,omitempty"`
	// CollectableShopperInfo 可采集的买家信息配置。可选。
	CollectableShopperInfo map[string]any `json:"collectable_shopper_info,omitempty"`
	// CustomerID 客户唯一标识符。可选。
	CustomerID string `json:"customer_id,omitempty"`
	// DefaultCurrency 默认货币代码。可选。
	DefaultCurrency string `json:"default_currency,omitempty"`
	// ExpiresAt 过期时间。可选。
	ExpiresAt string `json:"expires_at,omitempty"`
	// LatestSuccessfulPaymentIntentID 最近成功支付意图唯一标识符。可选。
	LatestSuccessfulPaymentIntentID string `json:"latest_successful_payment_intent_id,omitempty"`
	// Reference 商户参考号。可选。
	Reference string `json:"reference,omitempty"`
	// SuccessfulPaymentIntentCount 成功支付意图计数。可选。
	SuccessfulPaymentIntentCount int64 `json:"successful_payment_intent_count,omitempty"`
	// SupportedCurrencies 支持的货币代码列表。可选。
	SupportedCurrencies []string `json:"supported_currencies,omitempty"`
	// UIOptions 托管页 UI 配置。可选。
	UIOptions map[string]any `json:"ui_options,omitempty"`
}

// CreatePaymentLinkRequest is the request to create a payment link.
// CreatePaymentLinkRequest 创建支付链接请求。
type CreatePaymentLinkRequest struct {
	// RequestID is the unique request identifier. Required.
	// RequestID 请求唯一标识符。必填。
	RequestID string `json:"request_id"`
	// Title is the title. Required.
	// Title 标题。必填。
	Title string `json:"title"`
	// Amount is the amount. Required.
	// Amount 金额。必填。
	Amount float64 `json:"amount"`
	// Currency is the currency code. Required.
	// Currency 货币代码。必填。
	Currency sdk.Currency `json:"currency"`
	// Reusable indicates whether the link is reusable. Optional.
	// Reusable 是否可重复使用。可选。
	Reusable bool `json:"reusable,omitempty"`
	// Description is the description. Optional.
	// Description 描述。可选。
	Description string `json:"description,omitempty"`
	// Metadata is additional metadata. Optional.
	// Metadata 元数据。可选。
	Metadata map[string]any `json:"metadata,omitempty"`
	// CollectableShopperInfo 可采集的买家信息配置。可选。
	CollectableShopperInfo map[string]any `json:"collectable_shopper_info,omitempty"`
	// ConnectedAccountID 关联账户唯一标识符。可选。
	ConnectedAccountID string `json:"connected_account_id,omitempty"`
	// CustomerID 客户唯一标识符。可选。
	CustomerID string `json:"customer_id,omitempty"`
	// DefaultCurrency 默认货币代码。可选。
	DefaultCurrency string `json:"default_currency,omitempty"`
	// ExpiresAt 过期时间。可选。
	ExpiresAt string `json:"expires_at,omitempty"`
	// Reference 商户参考号。可选。
	Reference string `json:"reference,omitempty"`
	// SupportedCurrencies 支持的货币代码列表。可选。
	SupportedCurrencies []string `json:"supported_currencies,omitempty"`
	// UIOptions 托管页 UI 配置。可选。
	UIOptions map[string]any `json:"ui_options,omitempty"`
}

// CreatePaymentLink creates a payment link.
// CreatePaymentLink 创建支付链接。
// 官方文档: https://www.airwallex.com/docs/api/payments/payment_links/create.md
func (s *Service) CreatePaymentLink(ctx context.Context, req *CreatePaymentLinkRequest, opts ...sdk.RequestOption) (*PaymentLink, error) {
	var resp PaymentLink
	err := s.doer.Do(ctx, "POST", "/api/v1/pa/payment_links/create", req, &resp, opts...)
	return &resp, err
}

// GetPaymentLink retrieves a payment link by ID.
// GetPaymentLink 根据 ID 获取支付链接。
// 官方文档: https://www.airwallex.com/docs/api/payments/payment_links/retrieve.md
func (s *Service) GetPaymentLink(ctx context.Context, id string, opts ...sdk.RequestOption) (*PaymentLink, error) {
	var resp PaymentLink
	err := s.doer.Do(ctx, "GET", "/api/v1/pa/payment_links/"+id, nil, &resp, opts...)
	return &resp, err
}

// ListPaymentLinks lists payment links.
// ListPaymentLinks 列出支付链接。
// 官方文档: https://www.airwallex.com/docs/api/payments/payment_links/list.md
func (s *Service) ListPaymentLinks(ctx context.Context, opts ...sdk.RequestOption) (*sdk.ListResult[PaymentLink], error) {
	var resp sdk.ListResult[PaymentLink]
	err := s.doer.Do(ctx, "GET", "/api/v1/pa/payment_links", nil, &resp, opts...)
	return &resp, err
}

// UpdatePaymentLinkRequest 更新支付链接请求。
type UpdatePaymentLinkRequest struct {
	// Amount 金额。可选。
	Amount float64 `json:"amount,omitempty"`
	// CollectableShopperInfo 可采集的买家信息配置。可选。
	CollectableShopperInfo map[string]any `json:"collectable_shopper_info,omitempty"`
	// Currency 货币代码。可选。
	Currency sdk.Currency `json:"currency,omitempty"`
	// DefaultCurrency 默认货币代码。可选。
	DefaultCurrency string `json:"default_currency,omitempty"`
	// Description 描述。可选。
	Description string `json:"description,omitempty"`
	// Metadata 元数据。可选。
	Metadata map[string]any `json:"metadata,omitempty"`
	// Reference 商户参考号。可选。
	Reference string `json:"reference,omitempty"`
	// SupportedCurrencies 支持的货币代码列表。可选。
	SupportedCurrencies []string `json:"supported_currencies,omitempty"`
	// Title 标题。可选。
	Title string `json:"title,omitempty"`
	// UIOptions 托管页 UI 配置。可选。
	UIOptions map[string]any `json:"ui_options,omitempty"`
}

// UpdatePaymentLink updates a payment link.
// UpdatePaymentLink 更新支付链接。
// 官方文档: https://www.airwallex.com/docs/api/payments/payment_links/update.md
func (s *Service) UpdatePaymentLink(ctx context.Context, id string, req *UpdatePaymentLinkRequest, opts ...sdk.RequestOption) (*PaymentLink, error) {
	var resp PaymentLink
	err := s.doer.Do(ctx, "POST", "/api/v1/pa/payment_links/"+id+"/update", req, &resp, opts...)
	return &resp, err
}

// ActivatePaymentLink activates a payment link.
// ActivatePaymentLink 启用支付链接。
// 官方文档: https://www.airwallex.com/docs/api/payments/payment_links/activate.md
func (s *Service) ActivatePaymentLink(ctx context.Context, id string, opts ...sdk.RequestOption) (*PaymentLink, error) {
	var resp PaymentLink
	err := s.doer.Do(ctx, "POST", "/api/v1/pa/payment_links/"+id+"/activate", nil, &resp, opts...)
	return &resp, err
}

// DeactivatePaymentLink deactivates a payment link.
// DeactivatePaymentLink 停用支付链接。
// 官方文档: https://www.airwallex.com/docs/api/payments/payment_links/deactivate.md
func (s *Service) DeactivatePaymentLink(ctx context.Context, id string, opts ...sdk.RequestOption) (*PaymentLink, error) {
	var resp PaymentLink
	err := s.doer.Do(ctx, "POST", "/api/v1/pa/payment_links/"+id+"/deactivate", nil, &resp, opts...)
	return &resp, err
}

// NotifyShopperRequest 通知买家请求。
type NotifyShopperRequest struct {
	// ShopperEmail 买家邮箱。必填。
	ShopperEmail string `json:"shopper_email"`
}

// NotifyPaymentLinkShopper notifies the shopper of a payment link.
// NotifyPaymentLinkShopper 向买家发送支付链接通知（接口返回简单字符串）。
// 官方文档: https://www.airwallex.com/docs/api/payments/payment_links/notify_shopper.md
func (s *Service) NotifyPaymentLinkShopper(ctx context.Context, id string, req *NotifyShopperRequest, opts ...sdk.RequestOption) (string, error) {
	var resp string
	err := s.doer.Do(ctx, "POST", "/api/v1/pa/payment_links/"+id+"/notify_shopper", req, &resp, opts...)
	return resp, err
}
