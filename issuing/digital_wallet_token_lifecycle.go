package issuing

import (
	"context"

	"github.com/hakur/airwallex/sdk"
)

// ManageDigitalWalletTokenLifecycleRequest 数字钱包令牌生命周期操作请求。
type ManageDigitalWalletTokenLifecycleRequest struct {
	// OperationType 操作类型（SUSPEND/RESUME/DELETE 等）。必填。
	OperationType string `json:"operation_type"`
	// ActivationCode 激活码（特定操作需要）。可选。
	ActivationCode string `json:"activation_code,omitempty"`
	// OperationReason 操作原因。可选。
	OperationReason string `json:"operation_reason,omitempty"`
}

// ManageDigitalWalletTokenLifecycle performs a lifecycle operation on a digital wallet token.
// ManageDigitalWalletTokenLifecycle 对数字钱包令牌执行生命周期操作（暂停/恢复/删除等）。
// 官方文档: https://www.airwallex.com/docs/api/issuing/digital_wallet_tokens/lifecycle.md
func (s *Service) ManageDigitalWalletTokenLifecycle(ctx context.Context, id string, req *ManageDigitalWalletTokenLifecycleRequest, opts ...sdk.RequestOption) (*DigitalWalletToken, error) {
	var resp DigitalWalletToken
	path := "/api/v1/issuing/digital_wallet_tokens/" + id + "/lifecycle"
	err := s.doer.Do(ctx, "POST", path, req, &resp, opts...)
	return &resp, err
}
