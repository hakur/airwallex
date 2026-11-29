package accounting

import (
	"context"

	"github.com/hakur/airwallex/sdk"
)

// TaxCode 表示税码（税率定义，供费用/发票的会计字段选择引用）。
type TaxCode struct {
	// ID 唯一标识符。必填。
	ID string `json:"id"`
	// Value 取值（税码）。必填。
	Value string `json:"value"`
	// RatePercent 税率百分比（十进制字符串）。必填。
	RatePercent string `json:"rate_percent"`
	// Status 状态。必填。
	Status string `json:"status"`
	// CreatedAt 创建时间。必填。
	CreatedAt string `json:"created_at"`
	// UpdatedAt 更新时间。必填。
	UpdatedAt string `json:"updated_at"`
	// ExternalID 外部标识符。可选。
	ExternalID string `json:"external_id,omitempty"`
	// LegalEntityIDs 适用法律实体列表。可选。
	LegalEntityIDs []string `json:"legal_entity_ids,omitempty"`
	// ValueLabel 取值展示标签。可选。
	ValueLabel string `json:"value_label,omitempty"`
}

// CreateTaxCodeRequest 创建税码请求。
type CreateTaxCodeRequest struct {
	// RatePercent 税率百分比（十进制字符串）。必填。
	RatePercent string `json:"rate_percent"`
	// RequestID 请求唯一标识符。必填。
	RequestID string `json:"request_id"`
	// Value 取值（税码）。必填。
	Value string `json:"value"`
	// ExternalID 外部标识符。可选。
	ExternalID string `json:"external_id,omitempty"`
	// LegalEntityIDs 适用法律实体列表。可选。
	LegalEntityIDs []string `json:"legal_entity_ids,omitempty"`
	// ValueLabel 取值展示标签。可选。
	ValueLabel string `json:"value_label,omitempty"`
}

// UpdateTaxCodeRequest 更新税码请求。
type UpdateTaxCodeRequest struct {
	// RatePercent 税率百分比（十进制字符串）。必填。
	RatePercent string `json:"rate_percent"`
	// Status 状态。必填。
	Status string `json:"status"`
	// Value 取值（税码）。必填。
	Value string `json:"value"`
	// ExternalID 外部标识符。可选。
	ExternalID string `json:"external_id,omitempty"`
	// LegalEntityIDs 适用法律实体列表。可选。
	LegalEntityIDs []string `json:"legal_entity_ids,omitempty"`
	// ValueLabel 取值展示标签。可选。
	ValueLabel string `json:"value_label,omitempty"`
}

// CreateTaxCode creates a tax code.
// CreateTaxCode 创建税码。
// 官方文档: https://www.airwallex.com/docs/api/accounting/tax_codes/create.md
func (s *Service) CreateTaxCode(ctx context.Context, req *CreateTaxCodeRequest, opts ...sdk.RequestOption) (*TaxCode, error) {
	var resp TaxCode
	err := s.doer.Do(ctx, "POST", "/api/v1/accounting/tax_codes/create", req, &resp, opts...)
	return &resp, err
}

// GetTaxCode retrieves a tax code by ID.
// GetTaxCode 根据 ID 查询税码。
// 官方文档: https://www.airwallex.com/docs/api/accounting/tax_codes/retrieve.md
func (s *Service) GetTaxCode(ctx context.Context, id string, opts ...sdk.RequestOption) (*TaxCode, error) {
	var resp TaxCode
	err := s.doer.Do(ctx, "GET", "/api/v1/accounting/tax_codes/"+id, nil, &resp, opts...)
	return &resp, err
}

// UpdateTaxCode updates a tax code.
// UpdateTaxCode 更新税码。
// 官方文档: https://www.airwallex.com/docs/api/accounting/tax_codes/update.md
func (s *Service) UpdateTaxCode(ctx context.Context, id string, req *UpdateTaxCodeRequest, opts ...sdk.RequestOption) (*TaxCode, error) {
	var resp TaxCode
	err := s.doer.Do(ctx, "POST", "/api/v1/accounting/tax_codes/"+id+"/update", req, &resp, opts...)
	return &resp, err
}

// ListTaxCodes lists tax codes.
// ListTaxCodes 列出税码。
// 官方文档: https://www.airwallex.com/docs/api/accounting/tax_codes/list.md
func (s *Service) ListTaxCodes(ctx context.Context, req *ListRequest, opts ...sdk.RequestOption) (*sdk.ListResult[TaxCode], error) {
	var resp sdk.ListResult[TaxCode]
	err := s.doer.Do(ctx, "GET", accountingListPath("/api/v1/accounting/tax_codes", req), nil, &resp, opts...)
	return &resp, err
}
