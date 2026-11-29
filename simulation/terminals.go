package simulation

import (
	"context"

	"github.com/hakur/airwallex/sdk"
)

// TerminalPaymentScenario represents a terminal payment scenario.
// TerminalPaymentScenario 表示终端支付场景。
type TerminalPaymentScenario struct {
	// ID 场景唯一标识符。可选。
	ID string `json:"id,omitempty"`
	// Name 场景名称。可选。
	Name string `json:"name,omitempty"`
	// Description 场景描述。可选。
	Description string `json:"description,omitempty"`
}

// TerminalPaymentScenariosResponse represents a response containing payment scenarios.
// TerminalPaymentScenariosResponse 表示支付场景列表响应。
type TerminalPaymentScenariosResponse struct {
	// Items 场景列表。可选。
	Items []TerminalPaymentScenario `json:"items,omitempty"`
}

// SimulateTerminalConfirmPaymentIntentRequest represents a request to confirm a terminal payment intent.
// SimulateTerminalConfirmPaymentIntentRequest 终端场景确认支付请求。
type SimulateTerminalConfirmPaymentIntentRequest struct {
	// PaymentScenarioName 支付场景名称。必填。可用值通过支付场景列表接口获取。
	// PaymentScenarioName 支付场景名称。必填。
	PaymentScenarioName string `json:"payment_scenario_name"`
	// TerminalID 终端唯一标识符。必填。
	// TerminalID 终端唯一标识符。必填。
	TerminalID string `json:"terminal_id"`
}

// TerminalConfirmedPaymentIntent 表示终端场景确认支付返回的支付意图摘要。
// TerminalConfirmedPaymentIntent is the confirmed payment intent summary.
type TerminalConfirmedPaymentIntent struct {
	// ID 支付意图唯一标识符。可选。
	// ID 支付意图唯一标识符。可选。
	ID string `json:"id,omitempty"`
	// Status 支付意图状态。可选。
	// Status 支付意图状态。可选。
	Status string `json:"status,omitempty"`
}

// SimulateTerminalConfirmPaymentIntentResponse represents a response of terminal payment confirmation.
// SimulateTerminalConfirmPaymentIntentResponse 终端场景确认支付响应。
type SimulateTerminalConfirmPaymentIntentResponse struct {
	// PaymentIntent 被确认的支付意图摘要。可选。
	// PaymentIntent 被确认的支付意图摘要。可选。
	PaymentIntent *TerminalConfirmedPaymentIntent `json:"payment_intent,omitempty"`
	// TerminalID 终端唯一标识符。可选。
	// TerminalID 终端唯一标识符。可选。
	TerminalID string `json:"terminal_id,omitempty"`
}

// SimulateTerminalGenerateActivationCodeRequest represents a request to generate an activation code.
// SimulateTerminalGenerateActivationCodeRequest 生成激活码请求。
type SimulateTerminalGenerateActivationCodeRequest struct {
	// RequestID 请求唯一标识符。必填。
	// RequestID 请求唯一标识符。必填。
	RequestID string `json:"request_id"`
}

// SimulateTerminalActivationCode 表示生成的终端激活码。
// SimulateTerminalActivationCode is the generated terminal activation code.
type SimulateTerminalActivationCode struct {
	// ActivationCode 终端激活码。可选。
	// ActivationCode 终端激活码。可选。
	ActivationCode string `json:"activation_code,omitempty"`
	// ExpiresAt 激活码过期时间戳（秒）。可选。
	// ExpiresAt 激活码过期时间戳（秒）。可选。
	ExpiresAt int64 `json:"expires_at,omitempty"`
}

// SimulateTerminalTurnOffRequest represents a request to turn off a terminal.
// SimulateTerminalTurnOffRequest 关闭终端请求。
type SimulateTerminalTurnOffRequest struct {
	// TerminalID 终端唯一标识符。必填。
	// TerminalID 终端唯一标识符。必填。
	TerminalID string `json:"terminal_id"`
}

// SimulateTerminalTurnOnRequest represents a request to turn on a terminal.
// SimulateTerminalTurnOnRequest 打开终端请求。
type SimulateTerminalTurnOnRequest struct {
	// TerminalID 终端唯一标识符。必填。
	// TerminalID 终端唯一标识符。必填。
	TerminalID string `json:"terminal_id"`
}

// SimulateTerminalConfirmPaymentIntent confirms a terminal payment intent using a payment scenario.
// SimulateTerminalConfirmPaymentIntent 终端场景确认支付。
// 官方文档: https://www.airwallex.com/docs/api/simulation/terminal_simulation/confirm_payment_intent_terminals.md
func (s *Service) SimulateTerminalConfirmPaymentIntent(ctx context.Context, req *SimulateTerminalConfirmPaymentIntentRequest, opts ...sdk.RequestOption) (*SimulateTerminalConfirmPaymentIntentResponse, error) {
	var resp SimulateTerminalConfirmPaymentIntentResponse
	err := s.doer.Do(ctx, "POST", "/api/v1/simulation/pa/pos/terminals/confirm_payment_intent", req, &resp, opts...)
	return &resp, err
}

// SimulateTerminalGenerateActivationCode generates a terminal activation code.
// SimulateTerminalGenerateActivationCode 生成终端激活码。
// 官方文档: https://www.airwallex.com/docs/api/simulation/terminal_simulation/generate_activation_code_terminals.md
func (s *Service) SimulateTerminalGenerateActivationCode(ctx context.Context, req *SimulateTerminalGenerateActivationCodeRequest, opts ...sdk.RequestOption) (*SimulateTerminalActivationCode, error) {
	var resp SimulateTerminalActivationCode
	err := s.doer.Do(ctx, "POST", "/api/v1/simulation/pa/pos/terminals/generate_activation_code", req, &resp, opts...)
	return &resp, err
}

// SimulateTerminalPaymentScenarios retrieves terminal payment scenario list.
// SimulateTerminalPaymentScenarios 获取终端支付场景列表。
// 官方文档: https://www.airwallex.com/docs/api/simulation/terminal_simulation/payment_scenarios.md
func (s *Service) SimulateTerminalPaymentScenarios(ctx context.Context, opts ...sdk.RequestOption) (*TerminalPaymentScenariosResponse, error) {
	var resp TerminalPaymentScenariosResponse
	err := s.doer.Do(ctx, "GET", "/api/v1/simulation/pa/pos/terminals/payment_scenarios", nil, &resp, opts...)
	return &resp, err
}

// SimulateTerminalTurnOff turns off a terminal.
// SimulateTerminalTurnOff 关闭终端。
// 官方文档: https://www.airwallex.com/docs/api/simulation/terminal_simulation/turn_off_terminals.md
func (s *Service) SimulateTerminalTurnOff(ctx context.Context, req *SimulateTerminalTurnOffRequest, opts ...sdk.RequestOption) error {
	return s.doer.Do(ctx, "POST", "/api/v1/simulation/pa/pos/terminals/turn_off", req, nil, opts...)
}

// SimulateTerminalTurnOn turns on a terminal.
// SimulateTerminalTurnOn 打开终端。
// 官方文档: https://www.airwallex.com/docs/api/simulation/terminal_simulation/turn_on_terminals.md
func (s *Service) SimulateTerminalTurnOn(ctx context.Context, req *SimulateTerminalTurnOnRequest, opts ...sdk.RequestOption) error {
	return s.doer.Do(ctx, "POST", "/api/v1/simulation/pa/pos/terminals/turn_on", req, nil, opts...)
}
