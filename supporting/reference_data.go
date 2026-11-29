package supporting

import (
	"context"

	"github.com/hakur/airwallex/sdk"
)

// IndustryCategory 表示行业类目（含嵌套子类目）。
type IndustryCategory struct {
	// Answer 回答提示。可选。
	Answer string `json:"answer,omitempty"`
	// Name 类目名称。可选。
	Name string `json:"name,omitempty"`
	// Question 问题提示。可选。
	Question string `json:"question,omitempty"`
	// Type 类目类型（LIST 等）。可选。
	Type string `json:"type,omitempty"`
	// Value 类目取值。可选。
	Value string `json:"value,omitempty"`
	// Values 子类目列表。可选。
	Values []IndustryCategory `json:"values,omitempty"`
}

// InvalidConversionDates 表示货币对无效兑换日期响应。
type InvalidConversionDates struct {
	// CurrencyPair 货币对（如 AUDUSD）。必填。
	CurrencyPair string `json:"currency_pair"`
	// InvalidConversionDates 无效日期列表。可选。
	InvalidConversionDates []InvalidConversionDate `json:"invalid_conversion_dates,omitempty"`
}

// InvalidConversionDate 表示单个无效兑换日期。
type InvalidConversionDate struct {
	// Date 日期。可选。
	Date string `json:"date,omitempty"`
	// Reason 原因（如节假日）。可选。
	Reason string `json:"reason,omitempty"`
}

// OrderItemsQuota 表示订单商品配额。
type OrderItemsQuota struct {
	// AvailableOrderAmount 可用下单额度。必填。
	AvailableOrderAmount float64 `json:"available_order_amount"`
	// Currency 币种。必填。
	Currency sdk.Currency `json:"currency"`
	// HistoryOrderAmount 历史下单额度。可选。
	HistoryOrderAmount float64 `json:"history_order_amount,omitempty"`
}

// OrderItemsExpiringQuota 表示即将过期的订单商品配额。
type OrderItemsExpiringQuota struct {
	// Currency 币种。必填。
	Currency sdk.Currency `json:"currency"`
	// ExpireBy 过期日期。可选。
	ExpireBy string `json:"expire_by,omitempty"`
	// ExpiringOrderAmount 即将过期的下单额度。可选。
	ExpiringOrderAmount float64 `json:"expiring_order_amount,omitempty"`
}

// SupportedCurrencies 表示支持的货币列表响应（按业务场景分组，结构随版本演进用 map 承载）。
type SupportedCurrencies struct {
	// Conversion 兑换场景支持的货币。可选。
	Conversion map[string]any `json:"conversion,omitempty"`
}

// UploadOrderItem 表示单条订单商品上报数据（官方请求体为数组，每元素一条）。
type UploadOrderItem struct {
	// Category 类目（如 goods_trade_online）。必填。
	Category string `json:"category"`
	// Currency 币种。必填。
	Currency sdk.Currency `json:"currency"`
	// ItemName 商品名称。必填。
	ItemName string `json:"item_name"`
	// ItemQuantity 商品数量。必填。
	ItemQuantity float64 `json:"item_quantity"`
	// ItemUnitPrice 商品单价。必填。
	ItemUnitPrice float64 `json:"item_unit_price"`
	// ItemURL 商品链接。必填。
	ItemURL string `json:"item_url"`
	// LineTotal 行总额。必填。
	LineTotal float64 `json:"line_total"`
	// OrderDatetime 下单时间。必填。
	OrderDatetime string `json:"order_datetime"`
	// OrderID 订单唯一标识符。必填。
	OrderID string `json:"order_id"`
	// ShipmentProvider 物流承运商。必填。
	ShipmentProvider string `json:"shipment_provider"`
	// ShipmentTrackingNumber 物流单号。必填。
	ShipmentTrackingNumber string `json:"shipment_tracking_number"`
	// Description 描述。可选。
	Description string `json:"description,omitempty"`
	// ItemReference 商品参考号。可选。
	ItemReference string `json:"item_reference,omitempty"`
}

// GetIndustryCategories retrieves industry categories.
// GetIndustryCategories 查询行业类目列表。
// 官方文档: https://www.airwallex.com/docs/api/supporting_services/reference_data/industry_categories.md
func (s *Service) GetIndustryCategories(ctx context.Context, opts ...sdk.RequestOption) ([]IndustryCategory, error) {
	var resp []IndustryCategory
	err := s.doer.Do(ctx, "GET", "/api/v1/reference/industry_categories", nil, &resp, opts...)
	return resp, err
}

// GetInvalidConversionDates retrieves invalid conversion dates.
// GetInvalidConversionDates 查询货币对的无效兑换日期（节假日等）。
// 官方文档: https://www.airwallex.com/docs/api/supporting_services/reference_data/invalid_conversion_dates.md
func (s *Service) GetInvalidConversionDates(ctx context.Context, currencyPair string, opts ...sdk.RequestOption) (*InvalidConversionDates, error) {
	var resp InvalidConversionDates
	path := "/api/v1/reference/invalid_conversion_dates?currency_pair=" + currencyPair
	err := s.doer.Do(ctx, "GET", path, nil, &resp, opts...)
	return &resp, err
}

// GetOrderItemsQuota retrieves order items quota.
// GetOrderItemsQuota 查询订单商品可用配额。
// 官方文档: https://www.airwallex.com/docs/api/supporting_services/reference_data/quota.md
func (s *Service) GetOrderItemsQuota(ctx context.Context, currency sdk.Currency, opts ...sdk.RequestOption) (*OrderItemsQuota, error) {
	var resp OrderItemsQuota
	path := "/api/v1/reference/order_items/quota?currency=" + string(currency)
	err := s.doer.Do(ctx, "GET", path, nil, &resp, opts...)
	return &resp, err
}

// GetOrderItemsExpiringQuota retrieves expiring order items quota.
// GetOrderItemsExpiringQuota 查询即将过期的订单商品配额。
// 官方文档: https://www.airwallex.com/docs/api/supporting_services/reference_data/expiring_quota.md
func (s *Service) GetOrderItemsExpiringQuota(ctx context.Context, currency sdk.Currency, opts ...sdk.RequestOption) (*OrderItemsExpiringQuota, error) {
	var resp OrderItemsExpiringQuota
	path := "/api/v1/reference/order_items/expiring_quota?currency=" + string(currency)
	err := s.doer.Do(ctx, "GET", path, nil, &resp, opts...)
	return &resp, err
}

// GetSupportedCurrencies retrieves supported currencies.
// GetSupportedCurrencies 查询支持的货币列表（按业务场景分组）。
// 官方文档: https://www.airwallex.com/docs/api/supporting_services/reference_data/supported_currencies.md
func (s *Service) GetSupportedCurrencies(ctx context.Context, opts ...sdk.RequestOption) (*SupportedCurrencies, error) {
	var resp SupportedCurrencies
	err := s.doer.Do(ctx, "GET", "/api/v1/reference/supported_currencies", nil, &resp, opts...)
	return &resp, err
}

// UploadOrderItems uploads order items.
// UploadOrderItems 上传订单商品数据（风控/合规上报；请求体为数组，成功返回空响应体）。
// 官方文档: https://www.airwallex.com/docs/api/supporting_services/reference_data/upload_order_items.md
func (s *Service) UploadOrderItems(ctx context.Context, items []UploadOrderItem, opts ...sdk.RequestOption) error {
	return s.doer.Do(ctx, "POST", "/api/v1/reference/order_items/upload", items, nil, opts...)
}
