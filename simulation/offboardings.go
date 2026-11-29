package simulation

import (
	"context"

	"github.com/hakur/airwallex/sdk"
)

// SimulatedOffboarding 表示模拟的账户注销流程（仅沙箱环境使用）。
type SimulatedOffboarding struct {
	// ID 唯一标识符。必填。
	ID string `json:"id"`
	// ReasonCode 注销原因码。可选。
	ReasonCode string `json:"reason_code,omitempty"`
	// Comment 注销备注。可选。
	Comment string `json:"comment,omitempty"`
	// Status 注销状态。可选。
	Status string `json:"status,omitempty"`
	// CreatedAt 创建时间。可选。
	CreatedAt string `json:"created_at,omitempty"`
}

// CancelOffboarding simulates cancelling an offboarding.
// CancelOffboarding 模拟取消账户注销流程。
// 官方文档: https://www.airwallex.com/docs/api/simulation/offboardings/cancel.md
func (s *Service) CancelOffboarding(ctx context.Context, accountID, offboardingID string, opts ...sdk.RequestOption) (*SimulatedOffboarding, error) {
	var resp SimulatedOffboarding
	path := "/api/v1/simulation/accounts/" + accountID + "/offboardings/" + offboardingID + "/cancel"
	err := s.doer.Do(ctx, "POST", path, nil, &resp, opts...)
	return &resp, err
}

// CompleteOffboarding simulates completing an offboarding.
// CompleteOffboarding 模拟完成账户注销流程。
// 官方文档: https://www.airwallex.com/docs/api/simulation/offboardings/complete.md
func (s *Service) CompleteOffboarding(ctx context.Context, accountID, offboardingID string, opts ...sdk.RequestOption) (*SimulatedOffboarding, error) {
	var resp SimulatedOffboarding
	path := "/api/v1/simulation/accounts/" + accountID + "/offboardings/" + offboardingID + "/complete"
	err := s.doer.Do(ctx, "POST", path, nil, &resp, opts...)
	return &resp, err
}
