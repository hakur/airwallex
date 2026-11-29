package issuing

import (
	"context"

	"github.com/hakur/airwallex/sdk"
)

// CardTransaction 表示卡交易（官方三层卡交易模型的中间层：一次卡交易聚合多条交易事件）。
type CardTransaction struct {
	// ID 唯一标识符。必填。
	ID string `json:"id"`
	// Status 交易状态。可选。
	Status string `json:"status,omitempty"`
	// CardID 卡唯一标识符。可选。
	CardID string `json:"card_id,omitempty"`
	// LifecycleID 交易生命周期编号。可选。
	LifecycleID string `json:"lifecycle_id,omitempty"`
	// MaskedCardNumber 掩码卡号。可选。
	MaskedCardNumber string `json:"masked_card_number,omitempty"`
	// FundDirection 资金方向。可选。
	FundDirection string `json:"fund_direction,omitempty"`
	// FailureReason 失败原因。可选。
	FailureReason string `json:"failure_reason,omitempty"`
	// ExpiryDate 授权过期时间。可选。
	ExpiryDate string `json:"expiry_date,omitempty"`
	// CreatedAt 创建时间。可选。
	CreatedAt string `json:"created_at,omitempty"`
	// UpdatedAt 更新时间。可选。
	UpdatedAt string `json:"updated_at,omitempty"`
	// BillingAmounts 计费金额信息。可选。
	BillingAmounts map[string]any `json:"billing_amounts,omitempty"`
	// TransactionAmounts 交易金额信息。可选。
	TransactionAmounts map[string]any `json:"transaction_amounts,omitempty"`
	// DigitalWalletToken 数字钱包令牌信息。可选。
	DigitalWalletToken map[string]any `json:"digital_wallet_token,omitempty"`
	// Merchant 商户信息。可选。
	Merchant *Merchant `json:"merchant,omitempty"`
	// FeeDetails 费用明细列表。可选。
	FeeDetails []FeeDetail `json:"fee_details,omitempty"`
}

// ListCardTransactions lists card transactions.
// ListCardTransactions 列出卡交易。
// 官方文档: https://www.airwallex.com/docs/api/issuing/card_transactions/list.md
func (s *Service) ListCardTransactions(ctx context.Context, opts ...sdk.RequestOption) (*sdk.ListResult[CardTransaction], error) {
	var resp sdk.ListResult[CardTransaction]
	err := s.doer.Do(ctx, "GET", "/api/v1/issuing/card_transactions", nil, &resp, opts...)
	return &resp, err
}

// GetCardTransaction retrieves a card transaction by ID.
// GetCardTransaction 根据 ID 查询卡交易。
// 官方文档: https://www.airwallex.com/docs/api/issuing/card_transactions/retrieve.md
func (s *Service) GetCardTransaction(ctx context.Context, id string, opts ...sdk.RequestOption) (*CardTransaction, error) {
	var resp CardTransaction
	err := s.doer.Do(ctx, "GET", "/api/v1/issuing/card_transactions/"+id, nil, &resp, opts...)
	return &resp, err
}
