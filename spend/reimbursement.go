package spend

import (
	"context"

	"github.com/hakur/airwallex/sdk"
)

// ReimbursementReportStatus represents the reimbursement report status.
// ReimbursementReportStatus 报销报告状态。
type ReimbursementReportStatus = string

const (
	ReimbursementReportStatusDraft             ReimbursementReportStatus = "DRAFT"
	ReimbursementReportStatusAwaitingApproval  ReimbursementReportStatus = "AWAITING_APPROVAL"
	ReimbursementReportStatusAwaitingPayment   ReimbursementReportStatus = "AWAITING_PAYMENT"
	ReimbursementReportStatusPaymentInProgress ReimbursementReportStatus = "PAYMENT_IN_PROGRESS"
	ReimbursementReportStatusPaid              ReimbursementReportStatus = "PAID"
	ReimbursementReportStatusRejected          ReimbursementReportStatus = "REJECTED"
	ReimbursementReportStatusMarkedAsPaid      ReimbursementReportStatus = "MARKED_AS_PAID"
	ReimbursementReportStatusDeleted           ReimbursementReportStatus = "DELETED"
)

// ReimbursementReportSyncStatus represents the reimbursement report sync status with the accounting system.
// ReimbursementReportSyncStatus 报销报告会计系统同步状态。
type ReimbursementReportSyncStatus = string

const (
	ReimbursementReportSyncStatusNotSynced  ReimbursementReportSyncStatus = "NOT_SYNCED"
	ReimbursementReportSyncStatusSynced     ReimbursementReportSyncStatus = "SYNCED"
	ReimbursementReportSyncStatusSyncFailed ReimbursementReportSyncStatus = "SYNC_FAILED"
)

// ReimbursementReport represents a reimbursement report.
// ReimbursementReport 表示报销报告。
type ReimbursementReport struct {
	ID                             string                        `json:"id"`
	LegalEntityID                  string                        `json:"legal_entity_id"`
	Name                           string                        `json:"name,omitempty"`
	Status                         ReimbursementReportStatus     `json:"status"`
	SyncStatus                     ReimbursementReportSyncStatus `json:"sync_status"`
	BillingCurrency                string                        `json:"billing_currency,omitempty"`
	Approvers                      []string                      `json:"approvers"`
	CreatedBy                      string                        `json:"created_by,omitempty"`
	CreatedAt                      string                        `json:"created_at"`
	UpdatedAt                      string                        `json:"updated_at"`
	BeneficiaryID                  string                        `json:"beneficiary_id,omitempty"`
	Comments                       []Comment                     `json:"comments"`
	ReimbursementReportTransferIDs []string                      `json:"reimbursement_report_transfer_ids"`
	AccountingFieldSelections      []AccountingFieldSelection    `json:"accounting_field_selections"`
}

// ListReimbursementReportsRequest represents query parameters for listing reimbursement reports.
// ListReimbursementReportsRequest 报销报告列表查询参数。
type ListReimbursementReportsRequest struct {
	Page          string   `json:"page,omitempty"`
	PageSize      int32    `json:"page_size,omitempty"`
	FromUpdatedAt string   `json:"from_updated_at,omitempty"`
	ToUpdatedAt   string   `json:"to_updated_at,omitempty"`
	Status        []string `json:"status,omitempty"`
	SyncStatus    []string `json:"sync_status,omitempty"`
	LegalEntityID string   `json:"legal_entity_id,omitempty"`
	Approver      string   `json:"approver,omitempty"`
}

// ListReimbursementReportsResponse represents a reimbursement report list response with cursor pagination.
// ListReimbursementReportsResponse 报销报告列表响应（cursor 分页）。
type ListReimbursementReportsResponse struct {
	Items      []ReimbursementReport `json:"items"`
	PageAfter  string                `json:"page_after,omitempty"`
	PageBefore string                `json:"page_before,omitempty"`
}

// ListReimbursementReports lists all reimbursement reports.
// ListReimbursementReports 列出报销报告。
// 官方文档: https://www.airwallex.com/docs/api/spend/reimbursements/reimbursement_reports.md
func (s *Service) ListReimbursementReports(ctx context.Context, req *ListReimbursementReportsRequest, opts ...sdk.RequestOption) (*ListReimbursementReportsResponse, error) {
	var resp ListReimbursementReportsResponse
	err := s.doer.Do(ctx, "GET", "/api/v1/spend/reimbursement_reports", req, &resp, opts...)
	return &resp, err
}

// GetReimbursementReport retrieves reimbursement report details.
// GetReimbursementReport 获取报销报告详情。
// 官方文档: https://www.airwallex.com/docs/api/spend/reimbursements/retrieve_reimbursement_reports.md
func (s *Service) GetReimbursementReport(ctx context.Context, id string, opts ...sdk.RequestOption) (*ReimbursementReport, error) {
	var resp ReimbursementReport
	err := s.doer.Do(ctx, "GET", "/api/v1/spend/reimbursement_reports/"+id, nil, &resp, opts...)
	return &resp, err
}

// MarkReimbursementReportAsPaid marks a reimbursement report as paid outside Airwallex.
// MarkReimbursementReportAsPaid 标记报销报告为 Airwallex 外已付款。
// 官方文档: https://www.airwallex.com/docs/api/spend/reimbursements/mark_as_paid_reimbursement_reports.md
func (s *Service) MarkReimbursementReportAsPaid(ctx context.Context, id string, opts ...sdk.RequestOption) (*ReimbursementReport, error) {
	var resp ReimbursementReport
	err := s.doer.Do(ctx, "POST", "/api/v1/spend/reimbursement_reports/"+id+"/mark_as_paid", nil, &resp, opts...)
	return &resp, err
}

// ReimbursementTransfer 表示报销报告关联的转账（打款到员工/收款人）。
type ReimbursementTransfer struct {
	// ID 转账记录唯一标识符。必填。
	ID string `json:"id"`
	// SyncStatus 会计系统同步状态。必填。
	SyncStatus ReimbursementReportSyncStatus `json:"sync_status"`
	// AccountID 付款账户唯一标识符。可选。
	AccountID string `json:"account_id,omitempty"`
	// BeneficiaryID 收款人唯一标识符。可选。
	BeneficiaryID string `json:"beneficiary_id,omitempty"`
	// TransferID 转账唯一标识符。可选。
	TransferID string `json:"transfer_id,omitempty"`
	// CreatedAt 创建时间。可选。
	CreatedAt string `json:"created_at,omitempty"`
	// UpdatedAt 更新时间。可选。
	UpdatedAt string `json:"updated_at,omitempty"`
}

// SyncReimbursementTransferRequest 同步报销转账请求。
type SyncReimbursementTransferRequest struct {
	// SyncStatus 同步状态。必填。
	SyncStatus ReimbursementReportSyncStatus `json:"sync_status"`
}

// SyncReimbursementReport syncs a reimbursement report.
// SyncReimbursementReport 同步报销报告的会计系统状态。
// 官方文档: https://www.airwallex.com/docs/api/spend/reimbursements/sync_reimbursement_reports.md
func (s *Service) SyncReimbursementReport(ctx context.Context, id string, req *SyncReimbursementReportRequest, opts ...sdk.RequestOption) (*ReimbursementReport, error) {
	var resp ReimbursementReport
	path := "/api/v1/spend/reimbursement_reports/" + id + "/sync"
	err := s.doer.Do(ctx, "POST", path, req, &resp, opts...)
	return &resp, err
}

// SyncReimbursementReportRequest 同步报销报告请求。
type SyncReimbursementReportRequest struct {
	// SyncStatus 同步状态。必填。
	SyncStatus ReimbursementReportSyncStatus `json:"sync_status"`
}

// GetReimbursementTransfer retrieves a transfer of a reimbursement report.
// GetReimbursementTransfer 查询报销报告关联的转账。
// 官方文档: https://www.airwallex.com/docs/api/spend/reimbursements/retrieve_transfers.md
func (s *Service) GetReimbursementTransfer(ctx context.Context, reportID, transferID string, opts ...sdk.RequestOption) (*ReimbursementTransfer, error) {
	var resp ReimbursementTransfer
	path := "/api/v1/spend/reimbursement_reports/" + reportID + "/transfers/" + transferID
	err := s.doer.Do(ctx, "GET", path, nil, &resp, opts...)
	return &resp, err
}

// SyncReimbursementTransfer syncs a transfer of a reimbursement report.
// SyncReimbursementTransfer 同步报销报告关联转账的会计状态。
// 官方文档: https://www.airwallex.com/docs/api/spend/reimbursements/sync_transfers.md
func (s *Service) SyncReimbursementTransfer(ctx context.Context, reportID, transferID string, req *SyncReimbursementTransferRequest, opts ...sdk.RequestOption) (*ReimbursementTransfer, error) {
	var resp ReimbursementTransfer
	path := "/api/v1/spend/reimbursement_reports/" + reportID + "/transfers/" + transferID + "/sync"
	err := s.doer.Do(ctx, "POST", path, req, &resp, opts...)
	return &resp, err
}

// --- Deprecated 说明 ---
// 旧版 CreateReimbursement/GetReimbursement/UpdateReimbursement/ListReimbursements 已移除。
// 对应端点 POST/GET /api/v1/spend/reimbursements/* 在官方 API 文档中不存在。
// 请使用 ReimbursementReport 相关函数。
