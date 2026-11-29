package spend

import (
	"context"

	"github.com/hakur/airwallex/sdk"
)

// ExpenseStatus represents the expense approval status.
// ExpenseStatus 费用审批状态。
type ExpenseStatus string

const (
	ExpenseStatusDraft            ExpenseStatus = "DRAFT"
	ExpenseStatusAwaitingApproval ExpenseStatus = "AWAITING_APPROVAL"
	ExpenseStatusRejected         ExpenseStatus = "REJECTED"
	ExpenseStatusApproved         ExpenseStatus = "APPROVED"
	ExpenseStatusArchived         ExpenseStatus = "ARCHIVED"
	ExpenseStatusDeleted          ExpenseStatus = "DELETED"
)

// ExpenseSyncStatus represents the expense sync status.
// ExpenseSyncStatus 费用同步状态。
type ExpenseSyncStatus string

const (
	ExpenseSyncStatusNotSynced   ExpenseSyncStatus = "NOT_SYNCED"
	ExpenseSyncStatusReadyToSync ExpenseSyncStatus = "READY_TO_SYNC"
	ExpenseSyncStatusSynced      ExpenseSyncStatus = "SYNCED"
	ExpenseSyncStatusSyncFailed  ExpenseSyncStatus = "SYNC_FAILED"
)

// ExpenseCardTransactionStatus represents the card transaction status.
// ExpenseCardTransactionStatus 卡交易状态。
type ExpenseCardTransactionStatus string

const (
	ExpenseCardTxStatusAuthorized ExpenseCardTransactionStatus = "AUTHORIZED"
	ExpenseCardTxStatusCleared    ExpenseCardTransactionStatus = "CLEARED"
	ExpenseCardTxStatusDeclined   ExpenseCardTransactionStatus = "DECLINED"
	ExpenseCardTxStatusReversed   ExpenseCardTransactionStatus = "REVERSED"
)

// ExpenseCardType represents whether the expense was made using a company card or an employee card.
// ExpenseCardType 费用卡片类型（公司卡/员工卡）。
type ExpenseCardType = string

const (
	// ExpenseCardTypeCompany 公司卡。
	ExpenseCardTypeCompany ExpenseCardType = "COMPANY"
	// ExpenseCardTypeEmployee 员工卡。
	ExpenseCardTypeEmployee ExpenseCardType = "EMPLOYEE"
)

// Expense represents an expense.
// Expense 表示费用。
type Expense struct {
	ID              string                 `json:"id"`
	AccountID       string                 `json:"account_id"`
	LegalEntityID   string                 `json:"legal_entity_id"`
	CardID          string                 `json:"card_id"`
	Status          ExpenseStatus          `json:"status"`
	CardTransaction ExpenseCardTransaction `json:"card_transaction"`
	SyncStatus      ExpenseSyncStatus      `json:"sync_status"`
	BillingCurrency string                 `json:"billing_currency"`
	BillingAmount   string                 `json:"billing_amount"`
	// CardType 费用卡片类型（公司卡/员工卡，2026-08-21 版新增）。
	CardType    ExpenseCardType `json:"card_type"`
	Description string          `json:"description,omitempty"`
	Merchant    string          `json:"merchant,omitempty"`
	// InvoiceNumber 发票号（2026-08-21 版新增）。可选。
	InvoiceNumber string `json:"invoice_number,omitempty"`
	// Attendees 费用参与者列表（内部员工与外部宾客，2026-08-21 版新增）。可选。
	Attendees                 []ExpenseAttendee          `json:"attendees,omitempty"`
	Approvers                 []string                   `json:"approvers"`
	CreatedAt                 string                     `json:"created_at"`
	UpdatedAt                 string                     `json:"updated_at"`
	SettledAt                 string                     `json:"settled_at,omitempty"`
	AccountingFieldSelections []AccountingFieldSelection `json:"accounting_field_selections"`
	Attachments               []Attachment               `json:"attachments"`
	LineItems                 []ExpenseLineItem          `json:"line_items"`
	Comments                  []Comment                  `json:"comments"`
}

// ExpenseAttendee represents an attendee of an expense.
// ExpenseAttendee 费用参与者（内部员工或外部宾客）。
type ExpenseAttendee struct {
	// External 是否为组织外部宾客。必填。
	External bool `json:"external"`
	// Name 参与者姓名。必填。
	Name string `json:"name"`
	// Email 参与者邮箱（仅内部员工有）。可选。
	Email string `json:"email,omitempty"`
}

// ExpenseCardTransaction represents card transaction details.
// ExpenseCardTransaction 卡交易详情。
type ExpenseCardTransaction struct {
	Status   ExpenseCardTransactionStatus `json:"status"`
	Amount   string                       `json:"amount"`
	Currency string                       `json:"currency"`
	// CardTransactionID 卡片交易编号。
	CardTransactionID string `json:"card_transaction_id,omitempty"`
}

// ExpenseLineItem represents an expense line item.
// ExpenseLineItem 费用行项目。
type ExpenseLineItem struct {
	ID                        string                     `json:"id"`
	TransactionAmount         string                     `json:"transaction_amount,omitempty"`
	Description               string                     `json:"description,omitempty"`
	AccountingFieldSelections []AccountingFieldSelection `json:"accounting_field_selections"`
}

// SyncExpenseRequest represents a request to sync an expense.
// SyncExpenseRequest 同步费用请求。
type SyncExpenseRequest struct {
	SyncStatus ExpenseSyncStatus `json:"sync_status"`
}

// ListExpensesRequest represents query parameters for listing expenses.
// ListExpensesRequest 费用列表查询参数。
type ListExpensesRequest struct {
	Page          string   `json:"page,omitempty"`
	PageSize      int32    `json:"page_size,omitempty"`
	FromCreatedAt string   `json:"from_created_at,omitempty"`
	ToCreatedAt   string   `json:"to_created_at,omitempty"`
	Status        []string `json:"status,omitempty"`
	SyncStatus    []string `json:"sync_status,omitempty"`
	LegalEntityID string   `json:"legal_entity_id,omitempty"`
	// CardType 按卡片类型过滤（COMPANY 公司卡 / EMPLOYEE 员工卡，2026-08-21 版新增）。可选。
	CardType []ExpenseCardType `json:"card_type,omitempty"`
	// CardTransaction 按卡交易状态过滤（AUTHORIZED/CLEARED/DECLINED/REVERSED，2026-08-21 版新增）。可选。
	CardTransaction []ExpenseCardTransactionStatus `json:"card_transaction,omitempty"`
}

// ListExpensesResponse represents an expense list response with cursor pagination.
// ListExpensesResponse 费用列表响应（cursor 分页）。
type ListExpensesResponse struct {
	Items      []Expense `json:"items"`
	PageAfter  string    `json:"page_after,omitempty"`
	PageBefore string    `json:"page_before,omitempty"`
}

// ListExpenses lists all expenses.
// ListExpenses 列出费用。
// 官方文档: https://www.airwallex.com/docs/api/spend/expenses/list.md
func (s *Service) ListExpenses(ctx context.Context, req *ListExpensesRequest, opts ...sdk.RequestOption) (*ListExpensesResponse, error) {
	var resp ListExpensesResponse
	err := s.doer.Do(ctx, "GET", "/api/v1/spend/expenses", req, &resp, opts...)
	return &resp, err
}

// GetExpense retrieves expense details.
// GetExpense 获取费用详情。
// 官方文档: https://www.airwallex.com/docs/api/spend/expenses/retrieve.md
func (s *Service) GetExpense(ctx context.Context, id string, opts ...sdk.RequestOption) (*Expense, error) {
	var resp Expense
	err := s.doer.Do(ctx, "GET", "/api/v1/spend/expenses/"+id, nil, &resp, opts...)
	return &resp, err
}

// SyncExpense updates the expense sync status.
// SyncExpense 更新费用同步状态。
// 官方文档: https://www.airwallex.com/docs/api/spend/expenses/sync.md
func (s *Service) SyncExpense(ctx context.Context, id string, req *SyncExpenseRequest, opts ...sdk.RequestOption) (*Expense, error) {
	var resp Expense
	err := s.doer.Do(ctx, "POST", "/api/v1/spend/expenses/"+id+"/sync", req, &resp, opts...)
	return &resp, err
}

// --- Deprecated ---
// CreateExpense 已移除。官方 API 不支持通过 API 创建费用（费用由卡交易产生）；
// UpdateExpense 已恢复（2026-08-21 版新增 POST /spend/expenses/{id}/update，见 UpdateExpense）。

// UpdateExpenseRequest 修改费用请求（2026-08-21 版新增接口）。
type UpdateExpenseRequest struct {
	// Attendees 费用参与者列表。可选。
	Attendees []ExpenseAttendee `json:"attendees,omitempty"`
	// Description 描述。可选。
	Description string `json:"description,omitempty"`
	// InvoiceNumber 发票号。可选。
	InvoiceNumber string `json:"invoice_number,omitempty"`
	// Merchant 商户名称。可选。
	Merchant string `json:"merchant,omitempty"`
}

// UpdateExpense updates an expense.
// UpdateExpense 修改费用（参与者/描述/发票号/商户）。
// 官方文档: https://www.airwallex.com/docs/api/spend/expenses/update.md
func (s *Service) UpdateExpense(ctx context.Context, id string, req *UpdateExpenseRequest, opts ...sdk.RequestOption) (*Expense, error) {
	var resp Expense
	err := s.doer.Do(ctx, "POST", "/api/v1/spend/expenses/"+id+"/update", req, &resp, opts...)
	return &resp, err
}

// ExpenseLineItemInput 新增费用行项输入。
type ExpenseLineItemInput struct {
	// AccountingFieldSelections 会计字段选择列表。可选。
	AccountingFieldSelections []AccountingFieldSelection `json:"accounting_field_selections,omitempty"`
	// Description 描述。可选。
	Description string `json:"description,omitempty"`
	// TransactionAmount 交易金额（十进制字符串）。必填。
	TransactionAmount string `json:"transaction_amount"`
}

// AddExpenseLineItemsRequest 新增费用行项请求。
type AddExpenseLineItemsRequest struct {
	// LineItems 行项目列表。必填。
	LineItems []ExpenseLineItemInput `json:"line_items"`
	// RequestID 请求唯一标识符。必填。
	RequestID string `json:"request_id"`
}

// AddExpenseLineItems adds line items to an expense.
// AddExpenseLineItems 为费用新增行项目。
// 官方文档: https://www.airwallex.com/docs/api/spend/expenses/add_line_items.md
func (s *Service) AddExpenseLineItems(ctx context.Context, id string, req *AddExpenseLineItemsRequest, opts ...sdk.RequestOption) (*Expense, error) {
	var resp Expense
	err := s.doer.Do(ctx, "POST", "/api/v1/spend/expenses/"+id+"/add_line_items", req, &resp, opts...)
	return &resp, err
}

// UpdateExpenseLineItemInput 更新费用行项输入。
type UpdateExpenseLineItemInput struct {
	// ID 行项目唯一标识符。必填。
	ID string `json:"id"`
	// AccountingFieldSelections 会计字段选择列表。可选。
	AccountingFieldSelections []AccountingFieldSelection `json:"accounting_field_selections,omitempty"`
	// Description 描述。可选。
	Description string `json:"description,omitempty"`
	// TransactionAmount 交易金额（十进制字符串）。可选。
	TransactionAmount string `json:"transaction_amount,omitempty"`
}

// UpdateExpenseLineItemsRequest 更新费用行项请求。
type UpdateExpenseLineItemsRequest struct {
	// LineItems 行项目列表。必填。
	LineItems []UpdateExpenseLineItemInput `json:"line_items"`
}

// UpdateExpenseLineItems updates line items on an expense.
// UpdateExpenseLineItems 更新费用行项目。
// 官方文档: https://www.airwallex.com/docs/api/spend/expenses/update_line_items.md
func (s *Service) UpdateExpenseLineItems(ctx context.Context, id string, req *UpdateExpenseLineItemsRequest, opts ...sdk.RequestOption) (*Expense, error) {
	var resp Expense
	err := s.doer.Do(ctx, "POST", "/api/v1/spend/expenses/"+id+"/update_line_items", req, &resp, opts...)
	return &resp, err
}

// DeleteExpenseLineItemsRequest 删除费用行项请求。
type DeleteExpenseLineItemsRequest struct {
	// LineItemIDs 行项目唯一标识符列表。必填。
	LineItemIDs []string `json:"line_item_ids"`
}

// DeleteExpenseLineItems deletes line items from an expense.
// DeleteExpenseLineItems 删除费用行项目。
// 官方文档: https://www.airwallex.com/docs/api/spend/expenses/delete_line_items.md
func (s *Service) DeleteExpenseLineItems(ctx context.Context, id string, req *DeleteExpenseLineItemsRequest, opts ...sdk.RequestOption) (*Expense, error) {
	var resp Expense
	err := s.doer.Do(ctx, "POST", "/api/v1/spend/expenses/"+id+"/delete_line_items", req, &resp, opts...)
	return &resp, err
}
