package accounting

import (
	"context"

	"github.com/hakur/airwallex/sdk"
)

// GLAccount 表示总账账户（General Ledger Account）。
type GLAccount struct {
	// ID 唯一标识符。必填。
	ID string `json:"id"`
	// Value 取值。必填。
	Value string `json:"value"`
	// Status 状态。必填。
	Status string `json:"status"`
	// CreatedAt 创建时间。必填。
	CreatedAt string `json:"created_at"`
	// UpdatedAt 更新时间。必填。
	UpdatedAt string `json:"updated_at"`
	// Code 总账科目代码。可选。
	Code string `json:"code,omitempty"`
	// ExternalID 外部标识符。可选。
	ExternalID string `json:"external_id,omitempty"`
	// LegalEntityIDs 适用法律实体列表。可选。
	LegalEntityIDs []string `json:"legal_entity_ids,omitempty"`
	// ValueLabel 取值展示标签。可选。
	ValueLabel string `json:"value_label,omitempty"`
}

// CreateGLAccountRequest 创建总账账户请求。
type CreateGLAccountRequest struct {
	// RequestID 请求唯一标识符。必填。
	RequestID string `json:"request_id"`
	// Value 取值。必填。
	Value string `json:"value"`
	// Code 总账科目代码。可选。
	Code string `json:"code,omitempty"`
	// ExternalID 外部标识符。可选。
	ExternalID string `json:"external_id,omitempty"`
	// LegalEntityIDs 适用法律实体列表。可选。
	LegalEntityIDs []string `json:"legal_entity_ids,omitempty"`
	// ValueLabel 取值展示标签。可选。
	ValueLabel string `json:"value_label,omitempty"`
}

// UpdateGLAccountRequest 更新总账账户请求。
type UpdateGLAccountRequest struct {
	// Status 状态。必填。
	Status string `json:"status"`
	// Value 取值。必填。
	Value string `json:"value"`
	// Code 总账科目代码。可选。
	Code string `json:"code,omitempty"`
	// ExternalID 外部标识符。可选。
	ExternalID string `json:"external_id,omitempty"`
	// LegalEntityIDs 适用法律实体列表。可选。
	LegalEntityIDs []string `json:"legal_entity_ids,omitempty"`
	// ValueLabel 取值展示标签。可选。
	ValueLabel string `json:"value_label,omitempty"`
}

// CreateGLAccount creates a general ledger account.
// CreateGLAccount 创建总账账户。
// 官方文档: https://www.airwallex.com/docs/api/accounting/general_ledger_accounts/create_gl_accounts.md
func (s *Service) CreateGLAccount(ctx context.Context, req *CreateGLAccountRequest, opts ...sdk.RequestOption) (*GLAccount, error) {
	var resp GLAccount
	err := s.doer.Do(ctx, "POST", "/api/v1/accounting/gl_accounts/create", req, &resp, opts...)
	return &resp, err
}

// GetGLAccount retrieves a general ledger account by ID.
// GetGLAccount 根据 ID 查询总账账户。
// 官方文档: https://www.airwallex.com/docs/api/accounting/general_ledger_accounts/retrieve_gl_accounts.md
func (s *Service) GetGLAccount(ctx context.Context, id string, opts ...sdk.RequestOption) (*GLAccount, error) {
	var resp GLAccount
	err := s.doer.Do(ctx, "GET", "/api/v1/accounting/gl_accounts/"+id, nil, &resp, opts...)
	return &resp, err
}

// UpdateGLAccount updates a general ledger account.
// UpdateGLAccount 更新总账账户。
// 官方文档: https://www.airwallex.com/docs/api/accounting/general_ledger_accounts/update_gl_accounts.md
func (s *Service) UpdateGLAccount(ctx context.Context, id string, req *UpdateGLAccountRequest, opts ...sdk.RequestOption) (*GLAccount, error) {
	var resp GLAccount
	err := s.doer.Do(ctx, "POST", "/api/v1/accounting/gl_accounts/"+id+"/update", req, &resp, opts...)
	return &resp, err
}

// ListGLAccounts lists general ledger accounts.
// ListGLAccounts 列出总账账户。
// 官方文档: https://www.airwallex.com/docs/api/accounting/general_ledger_accounts/gl_accounts.md
func (s *Service) ListGLAccounts(ctx context.Context, req *ListRequest, opts ...sdk.RequestOption) (*sdk.ListResult[GLAccount], error) {
	var resp sdk.ListResult[GLAccount]
	err := s.doer.Do(ctx, "GET", accountingListPath("/api/v1/accounting/gl_accounts", req), nil, &resp, opts...)
	return &resp, err
}
