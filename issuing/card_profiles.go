package issuing

import (
	"context"

	"github.com/hakur/airwallex/sdk"
)

// CardProfile 表示卡档案（定义卡计划品牌、类型与可用 BIN 段）。
type CardProfile struct {
	// ID 唯一标识符。必填。
	ID string `json:"id"`
	// ProgramBrand 卡计划品牌。必填。
	ProgramBrand string `json:"program_brand"`
	// ProgramType 卡计划类型。必填。
	ProgramType string `json:"program_type"`
	// EligibleBINs 可用的 BIN 段列表。可选。
	EligibleBINs []map[string]any `json:"eligible_bins,omitempty"`
}

// ListCardProfiles lists card profiles.
// ListCardProfiles 列出卡档案。
// 官方文档: https://www.airwallex.com/docs/api/issuing/card_profiles/list.md
func (s *Service) ListCardProfiles(ctx context.Context, opts ...sdk.RequestOption) (*sdk.ListResult[CardProfile], error) {
	var resp sdk.ListResult[CardProfile]
	err := s.doer.Do(ctx, "GET", "/api/v1/issuing/card_profiles", nil, &resp, opts...)
	return &resp, err
}

// ProvisionDigitalTokenRequest 预置数字钱包令牌请求（Apple Pay / Google Pay 等）。
type ProvisionDigitalTokenRequest struct {
	// Type 令牌类型（APPLE_PAY/GOOGLE_PAY）。必填。
	Type string `json:"type"`
	// ClientCustomerID 客户端客户标识符。可选。
	ClientCustomerID string `json:"client_customer_id,omitempty"`
	// DeviceCerts 设备证书列表。可选。
	DeviceCerts []string `json:"device_certs,omitempty"`
	// DeviceID 设备标识符。可选。
	DeviceID string `json:"device_id,omitempty"`
	// Nonce 一次性随机数。可选。
	Nonce string `json:"nonce,omitempty"`
	// NonceSignature 随机数签名。可选。
	NonceSignature string `json:"nonce_signature,omitempty"`
	// ServerSessionID 服务端会话标识符。可选。
	ServerSessionID string `json:"server_session_id,omitempty"`
}

// ProvisionDigitalTokenResponse 预置数字钱包令牌响应（加密的激活数据）。
type ProvisionDigitalTokenResponse struct {
	// CardID 卡唯一标识符。可选。
	CardID string `json:"card_id,omitempty"`
	// ActivationData 激活数据。可选。
	ActivationData string `json:"activation_data,omitempty"`
	// EncryptedPassData 加密的支付数据。可选。
	EncryptedPassData string `json:"encrypted_pass_data,omitempty"`
	// EphemeralPublicKey 临时公钥。可选。
	EphemeralPublicKey string `json:"ephemeral_public_key,omitempty"`
}

// ProvisionDigitalToken provisions a digital wallet token for a card.
// ProvisionDigitalToken 为卡片预置数字钱包令牌（需前端 SDK 提供设备数据）。
// 官方文档: https://www.airwallex.com/docs/api/issuing/cards/provision_digital_token.md
func (s *Service) ProvisionDigitalToken(ctx context.Context, id string, req *ProvisionDigitalTokenRequest, opts ...sdk.RequestOption) (*ProvisionDigitalTokenResponse, error) {
	var resp ProvisionDigitalTokenResponse
	path := "/api/v1/issuing/cards/" + id + "/provision_digital_token"
	err := s.doer.Do(ctx, "POST", path, req, &resp, opts...)
	return &resp, err
}

// GetCardProfile retrieves a card profile by ID.
// GetCardProfile 根据 ID 查询卡档案。
// 官方文档: https://www.airwallex.com/docs/api/issuing/card_profiles/retrieve.md
func (s *Service) GetCardProfile(ctx context.Context, id string, opts ...sdk.RequestOption) (*CardProfile, error) {
	var resp CardProfile
	err := s.doer.Do(ctx, "GET", "/api/v1/issuing/card_profiles/"+id, nil, &resp, opts...)
	return &resp, err
}
