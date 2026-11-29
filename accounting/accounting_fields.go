package accounting

import (
	"context"

	"github.com/hakur/airwallex/sdk"
)

// AccountingField 表示会计字段（如成本中心、部门等自定义会计维度）。
type AccountingField struct {
	// ID 唯一标识符。必填。
	ID string `json:"id"`
	// Name 字段名称。必填。
	Name string `json:"name"`
	// Status 状态。必填。
	Status string `json:"status"`
	// CreatedAt 创建时间。必填。
	CreatedAt string `json:"created_at"`
	// UpdatedAt 更新时间。必填。
	UpdatedAt string `json:"updated_at"`
	// NameLabel 名称展示标签。可选。
	NameLabel string `json:"name_label,omitempty"`
}

// CreateAccountingFieldRequest 创建会计字段请求。
type CreateAccountingFieldRequest struct {
	// Name 字段名称。必填。
	Name string `json:"name"`
	// RequestID 请求唯一标识符。必填。
	RequestID string `json:"request_id"`
	// NameLabel 名称展示标签。可选。
	NameLabel string `json:"name_label,omitempty"`
}

// UpdateAccountingFieldRequest 更新会计字段请求。
type UpdateAccountingFieldRequest struct {
	// Name 字段名称。必填。
	Name string `json:"name"`
	// NameLabel 名称展示标签。可选。
	NameLabel string `json:"name_label,omitempty"`
}

// CreateAccountingField creates an accounting field.
// CreateAccountingField 创建会计字段。
// 官方文档: https://www.airwallex.com/docs/api/accounting/accounting_fields/create.md
func (s *Service) CreateAccountingField(ctx context.Context, req *CreateAccountingFieldRequest, opts ...sdk.RequestOption) (*AccountingField, error) {
	var resp AccountingField
	err := s.doer.Do(ctx, "POST", "/api/v1/accounting/accounting_fields/create", req, &resp, opts...)
	return &resp, err
}

// GetAccountingField retrieves an accounting field by ID.
// GetAccountingField 根据 ID 查询会计字段。
// 官方文档: https://www.airwallex.com/docs/api/accounting/accounting_fields/retrieve.md
func (s *Service) GetAccountingField(ctx context.Context, id string, opts ...sdk.RequestOption) (*AccountingField, error) {
	var resp AccountingField
	err := s.doer.Do(ctx, "GET", "/api/v1/accounting/accounting_fields/"+id, nil, &resp, opts...)
	return &resp, err
}

// UpdateAccountingField updates an accounting field.
// UpdateAccountingField 更新会计字段。
// 官方文档: https://www.airwallex.com/docs/api/accounting/accounting_fields/update.md
func (s *Service) UpdateAccountingField(ctx context.Context, id string, req *UpdateAccountingFieldRequest, opts ...sdk.RequestOption) (*AccountingField, error) {
	var resp AccountingField
	err := s.doer.Do(ctx, "POST", "/api/v1/accounting/accounting_fields/"+id+"/update", req, &resp, opts...)
	return &resp, err
}

// ListAccountingFields lists accounting fields.
// ListAccountingFields 列出会计字段。
// 官方文档: https://www.airwallex.com/docs/api/accounting/accounting_fields/list.md
func (s *Service) ListAccountingFields(ctx context.Context, req *ListRequest, opts ...sdk.RequestOption) (*sdk.ListResult[AccountingField], error) {
	var resp sdk.ListResult[AccountingField]
	err := s.doer.Do(ctx, "GET", accountingListPath("/api/v1/accounting/accounting_fields", req), nil, &resp, opts...)
	return &resp, err
}
