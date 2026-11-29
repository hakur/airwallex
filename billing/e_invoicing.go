package billing

import (
	"context"
	"net/url"
	"strconv"

	"github.com/hakur/airwallex/sdk"
)

// EInvoicingDocument 表示电子发票文档（E-Invoicing Document，2026-08-21 版新业务对象）。
// 复杂嵌套（attachments/transport 等）按项目策略用 map 承载。
type EInvoicingDocument struct {
	// ID 唯一标识符。必填。
	ID string `json:"id"`
	// Type 文档类型（INVOICE/CREDIT_NOTE 等）。必填。
	Type string `json:"type"`
	// Status 文档状态。必填。
	Status string `json:"status"`
	// Attachments 附件列表。可选。
	Attachments []map[string]any `json:"attachments,omitempty"`
	// CreatedAt 创建时间。可选。
	CreatedAt string `json:"created_at,omitempty"`
	// UpdatedAt 更新时间。可选。
	UpdatedAt string `json:"updated_at,omitempty"`
}

// ListEInvoicingDocumentsRequest 列出电子发票文档查询参数。
type ListEInvoicingDocumentsRequest struct {
	// Type 文档类型（必填）。必填。
	Type string `json:"-"`
	// Status 状态过滤。可选。
	Status string `json:"-"`
	// FromCreatedAt 创建时间起始。可选。
	FromCreatedAt string `json:"-"`
	// ToCreatedAt 创建时间截止。可选。
	ToCreatedAt string `json:"-"`
	// FromUpdatedAt 更新时间起始。可选。
	FromUpdatedAt string `json:"-"`
	// ToUpdatedAt 更新时间截止。可选。
	ToUpdatedAt string `json:"-"`
	// Page 分页游标。可选。
	Page string `json:"-"`
	// PageSize 每页数量。可选。
	PageSize int32 `json:"-"`
}

// InvoiceLineItemGroup 表示发票行项分组。
type InvoiceLineItemGroup struct {
	// ID 唯一标识符。必填。
	ID string `json:"id"`
	// InvoiceID 所属发票唯一标识符。必填。
	InvoiceID string `json:"invoice_id"`
	// Label 分组标签。可选。
	Label string `json:"label,omitempty"`
	// PeriodEndsAt 计费周期结束时间。可选。
	PeriodEndsAt string `json:"period_ends_at,omitempty"`
	// PeriodStartsAt 计费周期开始时间。可选。
	PeriodStartsAt string `json:"period_starts_at,omitempty"`
	// CreatedAt 创建时间。可选。
	CreatedAt string `json:"created_at,omitempty"`
	// UpdatedAt 更新时间。可选。
	UpdatedAt string `json:"updated_at,omitempty"`
}

// PayInvoiceRequest 支付发票请求。
type PayInvoiceRequest struct {
	// PaymentSourceID 支付来源唯一标识符。必填。
	PaymentSourceID string `json:"payment_source_id"`
}

// ListEInvoicingDocuments lists e-invoicing documents.
// ListEInvoicingDocuments 列出电子发票文档（type 必填）。
// 官方文档: https://www.airwallex.com/docs/api/billing/e-invoicing_documents/list.md
func (s *Service) ListEInvoicingDocuments(ctx context.Context, req *ListEInvoicingDocumentsRequest, opts ...sdk.RequestOption) (*ListResult[EInvoicingDocument], error) {
	path := "/api/v1/billing/e_invoicing_documents"
	if req != nil {
		q := url.Values{}
		if req.Type != "" {
			q.Set("type", req.Type)
		}
		if req.Status != "" {
			q.Set("status", req.Status)
		}
		if req.FromCreatedAt != "" {
			q.Set("from_created_at", req.FromCreatedAt)
		}
		if req.ToCreatedAt != "" {
			q.Set("to_created_at", req.ToCreatedAt)
		}
		if req.FromUpdatedAt != "" {
			q.Set("from_updated_at", req.FromUpdatedAt)
		}
		if req.ToUpdatedAt != "" {
			q.Set("to_updated_at", req.ToUpdatedAt)
		}
		if req.Page != "" {
			q.Set("page", req.Page)
		}
		if req.PageSize > 0 {
			q.Set("page_size", strconv.Itoa(int(req.PageSize)))
		}
		if len(q) > 0 {
			path += "?" + q.Encode()
		}
	}
	var resp ListResult[EInvoicingDocument]
	err := s.doer.Do(ctx, "GET", path, nil, &resp, opts...)
	return &resp, err
}

// GetEInvoicingDocument retrieves an e-invoicing document by ID.
// GetEInvoicingDocument 根据 ID 查询电子发票文档。
// 官方文档: https://www.airwallex.com/docs/api/billing/e-invoicing_documents/retrieve.md
func (s *Service) GetEInvoicingDocument(ctx context.Context, id string, opts ...sdk.RequestOption) (*EInvoicingDocument, error) {
	var resp EInvoicingDocument
	err := s.doer.Do(ctx, "GET", "/api/v1/billing/e_invoicing_documents/"+id, nil, &resp, opts...)
	return &resp, err
}

// GetBillingCustomerBankTransferInstructions retrieves bank transfer instructions of a billing customer.
// GetBillingCustomerBankTransferInstructions 查询账单客户的银行转账付款说明（返回数组）。
// 官方文档: https://www.airwallex.com/docs/api/billing/billing_customers/bank_transfer_instructions.md
func (s *Service) GetBillingCustomerBankTransferInstructions(ctx context.Context, id string, opts ...sdk.RequestOption) ([]BankTransferInstructions, error) {
	var resp []BankTransferInstructions
	path := "/api/v1/billing/billing_customers/" + id + "/bank_transfer_instructions"
	err := s.doer.Do(ctx, "GET", path, nil, &resp, opts...)
	return resp, err
}

// ListInvoiceLineItemGroups lists line item groups of an invoice.
// ListInvoiceLineItemGroups 列出发票行项分组。
// 官方文档: https://www.airwallex.com/docs/api/billing/invoices/line_item_groups.md
func (s *Service) ListInvoiceLineItemGroups(ctx context.Context, id string, req *InvoiceLineItemGroupsRequest, opts ...sdk.RequestOption) (*ListResult[InvoiceLineItemGroup], error) {
	path := "/api/v1/billing/invoices/" + id + "/line_item_groups"
	if req != nil {
		q := url.Values{}
		if req.Page != "" {
			q.Set("page", req.Page)
		}
		if req.PageSize > 0 {
			q.Set("page_size", strconv.Itoa(int(req.PageSize)))
		}
		if len(q) > 0 {
			path += "?" + q.Encode()
		}
	}
	var resp ListResult[InvoiceLineItemGroup]
	err := s.doer.Do(ctx, "GET", path, nil, &resp, opts...)
	return &resp, err
}

// InvoiceLineItemGroupsRequest 发票行项分组列表查询参数。
type InvoiceLineItemGroupsRequest struct {
	// Page 分页游标。可选。
	Page string `json:"-"`
	// PageSize 每页数量。可选。
	PageSize int32 `json:"-"`
}

// GetInvoiceLineItemGroup retrieves a line item group of an invoice.
// GetInvoiceLineItemGroup 查询发票的单个行项分组。
// 官方文档: https://www.airwallex.com/docs/api/billing/invoices/retrieve_line_item_groups.md
func (s *Service) GetInvoiceLineItemGroup(ctx context.Context, id, groupID string, opts ...sdk.RequestOption) (*InvoiceLineItemGroup, error) {
	var resp InvoiceLineItemGroup
	path := "/api/v1/billing/invoices/" + id + "/line_item_groups/" + groupID
	err := s.doer.Do(ctx, "GET", path, nil, &resp, opts...)
	return &resp, err
}

// PayInvoice pays an invoice with a payment source.
// PayInvoice 使用指定支付来源支付发票。
// 官方文档: https://www.airwallex.com/docs/api/billing/invoices/pay.md
func (s *Service) PayInvoice(ctx context.Context, id string, req *PayInvoiceRequest, opts ...sdk.RequestOption) (*Invoice, error) {
	var resp Invoice
	path := "/api/v1/billing/invoices/" + id + "/pay"
	err := s.doer.Do(ctx, "POST", path, req, &resp, opts...)
	return &resp, err
}
