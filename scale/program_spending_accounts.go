package scale

import (
	"context"

	"github.com/hakur/airwallex/sdk"
)

// CreateProgramSpendingAccountRequest 创建平台流动性计划支出账户请求。
type CreateProgramSpendingAccountRequest struct {
	// ConnectedAccountID 连接账户唯一标识符。必填。
	ConnectedAccountID string `json:"connected_account_id"`
}

// AdjustProgramSpendingAccountLimitsRequest 调整支出账户限额请求。
type AdjustProgramSpendingAccountLimitsRequest struct {
	// LimitPolicy 限额策略。必填。
	LimitPolicy string `json:"limit_policy"`
	// RequestID 请求唯一标识符。必填。
	RequestID string `json:"request_id"`
	// LimitAdjustments 限额调整列表。可选。
	LimitAdjustments []map[string]any `json:"limit_adjustments,omitempty"`
}

// CreateProgramSpendingAccount creates a program spending account.
// CreateProgramSpendingAccount 为平台流动性计划创建支出账户。
// 官方文档: https://www.airwallex.com/docs/api/scale/platform_liquidity_programs/create_program_spending_accounts.md
func (s *Service) CreateProgramSpendingAccount(ctx context.Context, programID string, req *CreateProgramSpendingAccountRequest, opts ...sdk.RequestOption) (*ProgramSpendingAccount, error) {
	var resp ProgramSpendingAccount
	path := "/api/v1/platform_liquidity_programs/" + programID + "/program_spending_accounts/create"
	err := s.doer.Do(ctx, "POST", path, req, &resp, opts...)
	return &resp, err
}

// GetProgramSpendingAccount retrieves a program spending account by ID.
// GetProgramSpendingAccount 查询平台流动性计划的支出账户。
// 官方文档: https://www.airwallex.com/docs/api/scale/platform_liquidity_programs/retrieve_program_spending_accounts.md
func (s *Service) GetProgramSpendingAccount(ctx context.Context, programID, spendingAccountID string, opts ...sdk.RequestOption) (*ProgramSpendingAccount, error) {
	var resp ProgramSpendingAccount
	path := "/api/v1/platform_liquidity_programs/" + programID + "/program_spending_accounts/" + spendingAccountID
	err := s.doer.Do(ctx, "GET", path, nil, &resp, opts...)
	return &resp, err
}

// AdjustProgramSpendingAccountLimits adjusts limits of a program spending account.
// AdjustProgramSpendingAccountLimits 调整支出账户的限额策略。
// 官方文档: https://www.airwallex.com/docs/api/scale/platform_liquidity_programs/adjust_limits_program_spending_accounts.md
func (s *Service) AdjustProgramSpendingAccountLimits(ctx context.Context, programID, spendingAccountID string, req *AdjustProgramSpendingAccountLimitsRequest, opts ...sdk.RequestOption) (*ProgramSpendingAccount, error) {
	var resp ProgramSpendingAccount
	path := "/api/v1/platform_liquidity_programs/" + programID + "/program_spending_accounts/" + spendingAccountID + "/adjust_limits"
	err := s.doer.Do(ctx, "POST", path, req, &resp, opts...)
	return &resp, err
}
