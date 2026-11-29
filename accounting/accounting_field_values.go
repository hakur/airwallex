package accounting

import (
	"context"
	"net/url"
	"strconv"

	"github.com/hakur/airwallex/sdk"
)

// AccountingFieldValue 表示会计字段值（会计字段下可选的一个取值，如某个成本中心）。
type AccountingFieldValue struct {
	// ID 唯一标识符。必填。
	ID string `json:"id"`
	// AccountingFieldID 所属会计字段唯一标识符。必填。
	AccountingFieldID string `json:"accounting_field_id"`
	// Value 取值。必填。
	Value string `json:"value"`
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

// CreateAccountingFieldValueRequest 创建会计字段值请求。
type CreateAccountingFieldValueRequest struct {
	// AccountingFieldID 所属会计字段唯一标识符。必填。
	AccountingFieldID string `json:"accounting_field_id"`
	// RequestID 请求唯一标识符。必填。
	RequestID string `json:"request_id"`
	// Value 取值。必填。
	Value string `json:"value"`
	// ExternalID 外部标识符。可选。
	ExternalID string `json:"external_id,omitempty"`
	// LegalEntityIDs 适用法律实体列表。可选。
	LegalEntityIDs []string `json:"legal_entity_ids,omitempty"`
	// ValueLabel 取值展示标签。可选。
	ValueLabel string `json:"value_label,omitempty"`
}

// UpdateAccountingFieldValueRequest 更新会计字段值请求。
type UpdateAccountingFieldValueRequest struct {
	// AccountingFieldID 所属会计字段唯一标识符。必填。
	AccountingFieldID string `json:"accounting_field_id"`
	// Status 状态。必填。
	Status string `json:"status"`
	// Value 取值。必填。
	Value string `json:"value"`
	// ExternalID 外部标识符。可选。
	ExternalID string `json:"external_id,omitempty"`
	// LegalEntityIDs 适用法律实体列表。可选。
	LegalEntityIDs []string `json:"legal_entity_ids,omitempty"`
	// ValueLabel 取值展示标签。可选。
	ValueLabel string `json:"value_label,omitempty"`
}

// CreateAccountingFieldValue creates an accounting field value.
// CreateAccountingFieldValue 创建会计字段值。
// 官方文档: https://www.airwallex.com/docs/api/accounting/accounting_field_values/create.md
func (s *Service) CreateAccountingFieldValue(ctx context.Context, req *CreateAccountingFieldValueRequest, opts ...sdk.RequestOption) (*AccountingFieldValue, error) {
	var resp AccountingFieldValue
	err := s.doer.Do(ctx, "POST", "/api/v1/accounting/accounting_field_values/create", req, &resp, opts...)
	return &resp, err
}

// GetAccountingFieldValue retrieves an accounting field value by ID.
// GetAccountingFieldValue 根据 ID 查询会计字段值。
// 官方文档: https://www.airwallex.com/docs/api/accounting/accounting_field_values/retrieve.md
func (s *Service) GetAccountingFieldValue(ctx context.Context, id string, opts ...sdk.RequestOption) (*AccountingFieldValue, error) {
	var resp AccountingFieldValue
	err := s.doer.Do(ctx, "GET", "/api/v1/accounting/accounting_field_values/"+id, nil, &resp, opts...)
	return &resp, err
}

// UpdateAccountingFieldValue updates an accounting field value.
// UpdateAccountingFieldValue 更新会计字段值。
// 官方文档: https://www.airwallex.com/docs/api/accounting/accounting_field_values/update.md
func (s *Service) UpdateAccountingFieldValue(ctx context.Context, id string, req *UpdateAccountingFieldValueRequest, opts ...sdk.RequestOption) (*AccountingFieldValue, error) {
	var resp AccountingFieldValue
	err := s.doer.Do(ctx, "POST", "/api/v1/accounting/accounting_field_values/"+id+"/update", req, &resp, opts...)
	return &resp, err
}

// ListAccountingFieldValues lists accounting field values.
// ListAccountingFieldValues 列出会计字段值。
// 官方文档: https://www.airwallex.com/docs/api/accounting/accounting_field_values/list.md
func (s *Service) ListAccountingFieldValues(ctx context.Context, req *ListRequest, opts ...sdk.RequestOption) (*sdk.ListResult[AccountingFieldValue], error) {
	var resp sdk.ListResult[AccountingFieldValue]
	err := s.doer.Do(ctx, "GET", accountingListPath("/api/v1/accounting/accounting_field_values", req), nil, &resp, opts...)
	return &resp, err
}

// accountingListPath 按通用列表参数拼接查询串（会计数据各资源共用）。
func accountingListPath(path string, req *ListRequest) string {
	if req == nil {
		return path
	}
	q := url.Values{}
	if req.Page != "" {
		q.Set("page", req.Page)
	}
	if req.PageSize > 0 {
		q.Set("page_size", strconv.Itoa(int(req.PageSize)))
	}
	if req.Status != "" {
		q.Set("status", req.Status)
	}
	if req.LegalEntityID != "" {
		q.Set("legal_entity_id", req.LegalEntityID)
	}
	if len(q) > 0 {
		return path + "?" + q.Encode()
	}
	return path
}
