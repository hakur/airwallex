package scale

import (
	"context"

	"github.com/hakur/airwallex/sdk"
)

// AccountAmendment 表示账户信息修正案（提交变更后由风控审批生效）。
type AccountAmendment struct {
	// ID 唯一标识符。必填。
	ID string `json:"id"`
	// Status 修正案状态。可选。
	Status string `json:"status,omitempty"`
	// Target 修正目标字段。可选。
	Target string `json:"target,omitempty"`
	// PrimaryContact 修正后的主要联系人。可选。
	PrimaryContact map[string]any `json:"primary_contact,omitempty"`
	// StoreDetails 修正后的店铺详情。可选。
	StoreDetails map[string]any `json:"store_details,omitempty"`
	// CreatedAt 创建时间。可选。
	CreatedAt string `json:"created_at,omitempty"`
	// UpdatedAt 更新时间。可选。
	UpdatedAt string `json:"updated_at,omitempty"`
}

// CreateAccountAmendmentRequest 创建账户信息修正案请求。
type CreateAccountAmendmentRequest struct {
	// PrimaryContact 修正后的主要联系人。可选。
	PrimaryContact map[string]any `json:"primary_contact,omitempty"`
	// StoreDetails 修正后的店铺详情。可选。
	StoreDetails map[string]any `json:"store_details,omitempty"`
	// Target 修正目标字段。可选。
	Target string `json:"target,omitempty"`
}

// WalletInfo 表示账户钱包信息。
type WalletInfo struct {
	// AccountName 账户户名。可选。
	AccountName string `json:"account_name,omitempty"`
	// AccountNumber 钱包账号。可选。
	AccountNumber string `json:"account_number,omitempty"`
}

// CreateAccountAmendment creates an account amendment.
// CreateAccountAmendment 创建主营账户信息修正案。
// 官方文档: https://www.airwallex.com/docs/api/scale/accounts/create_amendments.md
func (s *Service) CreateAccountAmendment(ctx context.Context, req *CreateAccountAmendmentRequest, opts ...sdk.RequestOption) (*AccountAmendment, error) {
	var resp AccountAmendment
	err := s.doer.Do(ctx, "POST", "/api/v1/account/amendments/create", req, &resp, opts...)
	return &resp, err
}

// GetAccountAmendment retrieves an account amendment by ID.
// GetAccountAmendment 查询账户信息修正案。
// 官方文档: https://www.airwallex.com/docs/api/scale/accounts/retrieve_amendments.md
func (s *Service) GetAccountAmendment(ctx context.Context, amendmentID string, opts ...sdk.RequestOption) (*AccountAmendment, error) {
	var resp AccountAmendment
	err := s.doer.Do(ctx, "GET", "/api/v1/account/amendments/"+amendmentID, nil, &resp, opts...)
	return &resp, err
}

// GetWalletInfo retrieves the wallet information of the current account.
// GetWalletInfo 查询当前账户的钱包信息。
// 官方文档: https://www.airwallex.com/docs/api/scale/accounts/wallet_info.md
func (s *Service) GetWalletInfo(ctx context.Context, opts ...sdk.RequestOption) (*WalletInfo, error) {
	var resp WalletInfo
	err := s.doer.Do(ctx, "GET", "/api/v1/account/wallet_info", nil, &resp, opts...)
	return &resp, err
}
