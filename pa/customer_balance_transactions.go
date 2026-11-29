package pa

import (
	"context"

	"github.com/hakur/airwallex/sdk"
)

// CustomerBalanceTransaction 表示客户余额交易（充值/扣减等客户资金变动记录）。
type CustomerBalanceTransaction struct {
	// ID 唯一标识符。必填。
	ID string `json:"id"`
	// Type 交易类型（bank_transfer 等）。可选。
	Type string `json:"type,omitempty"`
	// CreatedAt 创建时间。可选。
	CreatedAt string `json:"created_at,omitempty"`
	// UpdatedAt 更新时间。可选。
	UpdatedAt string `json:"updated_at,omitempty"`
}

// GetCustomerBalanceTransaction retrieves a customer balance transaction by ID.
// GetCustomerBalanceTransaction 根据 ID 查询客户余额交易。
// 官方文档: https://www.airwallex.com/docs/api/payments/customer_balance_transactions/retrieve.md
func (s *Service) GetCustomerBalanceTransaction(ctx context.Context, id string, opts ...sdk.RequestOption) (*CustomerBalanceTransaction, error) {
	var resp CustomerBalanceTransaction
	err := s.doer.Do(ctx, "GET", "/api/v1/pa/customer_balance_transactions/"+id, nil, &resp, opts...)
	return &resp, err
}
