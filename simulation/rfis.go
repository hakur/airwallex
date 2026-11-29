package simulation

import (
	"context"

	"github.com/hakur/airwallex/sdk"
)

// RFIType represents the RFI type enum.
// RFIType RFI 类型枚举。
type RFIType = string

const (
	RFITypeKYC               RFIType = "KYC"
	RFITypeKYCOngoing        RFIType = "KYC_ONGOING"
	RFITypeCardholder        RFIType = "CARDHOLDER"
	RFITypeTransaction       RFIType = "TRANSACTION"
	RFITypePaymentEnablement RFIType = "PAYMENT_ENABLEMENT"
	RFITypeMerchantRisk      RFIType = "MERCHANT_RISK"
)

// RFIQuestionAnswerType represents the question answer type enum.
// RFIQuestionAnswerType 问题回答类型枚举。
type RFIQuestionAnswerType = string

const (
	RFIQuestionAnswerTypeAddress          RFIQuestionAnswerType = "ADDRESS"
	RFIQuestionAnswerTypeAttachment       RFIQuestionAnswerType = "ATTACHMENT"
	RFIQuestionAnswerTypeConfirmation     RFIQuestionAnswerType = "CONFIRMATION"
	RFIQuestionAnswerTypeIdentityDocument RFIQuestionAnswerType = "IDENTITY_DOCUMENT"
	RFIQuestionAnswerTypeLiveness         RFIQuestionAnswerType = "LIVENESS"
	RFIQuestionAnswerTypeText             RFIQuestionAnswerType = "TEXT"
)

// RFIQuestion represents an RFI question.
// RFIQuestion 表示 RFI 问题。
type RFIQuestion struct {
	// Answer is the answer type. Required.
	// Answer 回答类型。必填。
	Answer struct {
		// Type is the answer type. Required.
		// Type 回答类型。必填。
		Type RFIQuestionAnswerType `json:"type"`
	} `json:"answer"`
	// Title is the localized question title (keyed by language code en/zh/fr/vi). Optional.
	// Title 本地化问题标题（按语言代码 en/zh/fr/vi 为键；提供时 en 必填）。可选。
	Title map[string]string `json:"title,omitempty"`
	// ID is the question unique identifier. Optional.
	// ID 问题唯一标识符。可选。
	ID string `json:"id,omitempty"`
	// Description is the localized question description (keyed by language code en/zh/fr/vi). Optional.
	// Description 本地化问题描述（按语言代码 en/zh/fr/vi 为键；提供时 en 必填）。可选。
	Description map[string]string `json:"description,omitempty"`
	// Sources is the list of question data sources. Optional.
	// Sources 问题数据来源列表。可选。
	Sources []RFIQuestionSource `json:"sources,omitempty"`
}

// RFIQuestionSource 表示 RFI 问题的数据来源（如持卡人）。
type RFIQuestionSource struct {
	// ID 来源唯一标识符。必填。
	ID string `json:"id"`
	// Type 来源类型（随 RFI 类型取值不同）。必填。
	Type string `json:"type"`
}

// SimulateRFICreateRequest represents a request to create an RFI.
// SimulateRFICreateRequest 创建 RFI 请求。
type SimulateRFICreateRequest struct {
	// Type is the RFI type. Required.
	// Type RFI 类型。必填。
	Type RFIType `json:"type"`
	// Questions is the list of questions. Optional.
	// Questions 问题列表。可选。
	Questions []RFIQuestion `json:"questions,omitempty"`
}

// SimulateRFIFollowUpRequest represents a request to follow up on an RFI.
// SimulateRFIFollowUpRequest 跟进 RFI 请求。
type SimulateRFIFollowUpRequest struct {
	// Questions 追加问题列表。可选。
	// Questions 追加问题列表。可选。
	Questions []RFIQuestion `json:"questions,omitempty"`
}

// SimulateRFICreate creates an RFI simulation.
// SimulateRFICreate 创建 RFI。
// 官方文档: https://www.airwallex.com/docs/api/simulation/request_for_information_rfi/create.md
func (s *Service) SimulateRFICreate(ctx context.Context, req *SimulateRFICreateRequest, opts ...sdk.RequestOption) error {
	return s.doer.Do(ctx, "POST", "/api/v1/simulation/rfis/create", req, nil, opts...)
}

// SimulateRFIClose closes an RFI simulation.
// SimulateRFIClose 关闭 RFI。
// 官方文档: https://www.airwallex.com/docs/api/simulation/request_for_information_rfi/close_rfis.md
func (s *Service) SimulateRFIClose(ctx context.Context, rfiID string, opts ...sdk.RequestOption) error {
	return s.doer.Do(ctx, "POST", "/api/v1/simulation/rfis/"+rfiID+"/close", nil, nil, opts...)
}

// SimulateRFIFollowUp follows up on an RFI simulation.
// SimulateRFIFollowUp 跟进 RFI。
// 官方文档: https://www.airwallex.com/docs/api/simulation/request_for_information_rfi/follow_up_rfis.md
func (s *Service) SimulateRFIFollowUp(ctx context.Context, rfiID string, req *SimulateRFIFollowUpRequest, opts ...sdk.RequestOption) error {
	return s.doer.Do(ctx, "POST", "/api/v1/simulation/rfis/"+rfiID+"/follow_up", req, nil, opts...)
}
