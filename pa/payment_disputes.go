package pa

import (
	"context"
	"net/url"
	"strconv"

	"github.com/hakur/airwallex/sdk"
)

// PaymentDispute represents a payment dispute.
// PaymentDispute 表示支付争议信息。
type PaymentDispute struct {
	// ID 唯一标识符。必填。
	ID string `json:"id"`
	// PaymentIntentID 支付意图唯一标识符。可选。
	PaymentIntentID string `json:"payment_intent_id,omitempty"`
	// PaymentAttemptID 支付尝试唯一标识符。可选。
	PaymentAttemptID string `json:"payment_attempt_id,omitempty"`
	// Amount 争议金额。必填。
	Amount float64 `json:"amount"`
	// Currency 货币代码。必填。
	Currency sdk.Currency `json:"currency"`
	// Reason 争议原因。可选。
	Reason map[string]any `json:"reason,omitempty"`
	// Status 争议状态。必填。
	Status string `json:"status"`
	// Stage 争议阶段。可选。
	Stage string `json:"stage,omitempty"`
	// Mode 争议模式。可选。
	Mode string `json:"mode,omitempty"`
	// TransactionType 交易类型。可选。
	TransactionType string `json:"transaction_type,omitempty"`
	// CreatedAt 创建时间。必填。
	CreatedAt string `json:"created_at"`
	// UpdatedAt 更新时间。可选。
	UpdatedAt string `json:"updated_at,omitempty"`
	// DueAt 截止日期。可选。
	DueAt string `json:"due_at,omitempty"`
	// CustomerName 客户姓名。可选。
	CustomerName string `json:"customer_name,omitempty"`
	// MerchantOrderID 商户订单号。可选。
	MerchantOrderID string `json:"merchant_order_id,omitempty"`
	// AcquirerReferenceNumber 收单机构参考号。可选。
	AcquirerReferenceNumber string `json:"acquirer_reference_number,omitempty"`
	// CardBrand 卡品牌。可选。
	CardBrand string `json:"card_brand,omitempty"`
	// PaymentMethodType 支付方式类型。可选。
	PaymentMethodType string `json:"payment_method_type,omitempty"`
	// IssuerComment 发卡行评论。可选。
	IssuerComment string `json:"issuer_comment,omitempty"`
	// Metadata 元数据。可选。
	Metadata map[string]any `json:"metadata,omitempty"`
	// Evidence 争议证据。可选。
	Evidence map[string]any `json:"evidence,omitempty"`
	// AcceptDetails 接受详情。可选。
	AcceptDetails []map[string]any `json:"accept_details,omitempty"`
	// ChallengeDetails 挑战详情。可选。
	ChallengeDetails []map[string]any `json:"challenge_details,omitempty"`
	// Refunds 退款列表。可选。
	Refunds []map[string]any `json:"refunds,omitempty"`
	// AIDisputeAutomation AI 争议自动化处理信息。可选。
	AIDisputeAutomation map[string]any `json:"ai_dispute_automation,omitempty"`
	// ConnectedAccountID 关联账户唯一标识符。可选。
	ConnectedAccountID string `json:"connected_account_id,omitempty"`
	// CustomerID 客户唯一标识符。可选。
	CustomerID string `json:"customer_id,omitempty"`
	// IssuerDocuments 发卡行文档列表。可选。
	IssuerDocuments []string `json:"issuer_documents,omitempty"`
}

// GetPaymentDispute retrieves a payment dispute by ID.
// GetPaymentDispute 根据 ID 获取支付争议。
// 官方文档: https://www.airwallex.com/docs/api/payments/payment_disputes/retrieve.md
func (s *Service) GetPaymentDispute(ctx context.Context, id string, opts ...sdk.RequestOption) (*PaymentDispute, error) {
	var resp PaymentDispute
	err := s.doer.Do(ctx, "GET", "/api/v1/pa/payment_disputes/"+id, nil, &resp, opts...)
	return &resp, err
}

// ListPaymentDisputes lists payment disputes.
// ListPaymentDisputes 列出支付争议。
// 官方文档: https://www.airwallex.com/docs/api/payments/payment_disputes/list.md
// 注意：时间类过滤参数（due_at_from/due_at_to/updated_at_from/updated_at_to）
// 必须使用带显式时区的 ISO8601 格式（例如 Z 或 -04:00，2026-06-30 版起强制）。
func (s *Service) ListPaymentDisputes(ctx context.Context, opts ...sdk.RequestOption) (*sdk.ListResult[PaymentDispute], error) {
	var resp sdk.ListResult[PaymentDispute]
	err := s.doer.Do(ctx, "GET", "/api/v1/pa/payment_disputes", nil, &resp, opts...)
	return &resp, err
}

// AcceptPaymentDisputeRequest 接受争议请求。
type AcceptPaymentDisputeRequest struct {
	// RequestID 请求唯一标识符。必填。
	RequestID string `json:"request_id"`
	// AcceptedBy 接受方标识。可选。
	AcceptedBy string `json:"accepted_by,omitempty"`
	// Description 接受说明。可选。
	Description string `json:"description,omitempty"`
	// Reason 接受原因。可选。
	Reason string `json:"reason,omitempty"`
	// Refund 退款信息。可选。
	Refund map[string]any `json:"refund,omitempty"`
}

// AcceptPaymentDispute accepts a payment dispute.
// AcceptPaymentDispute 接受支付争议。
// 官方文档: https://www.airwallex.com/docs/api/payments/payment_disputes/accept.md
func (s *Service) AcceptPaymentDispute(ctx context.Context, id string, req *AcceptPaymentDisputeRequest, opts ...sdk.RequestOption) (*PaymentDispute, error) {
	var resp PaymentDispute
	err := s.doer.Do(ctx, "POST", "/api/v1/pa/payment_disputes/"+id+"/accept", req, &resp, opts...)
	return &resp, err
}

// ChallengePaymentDisputeRequest 抗辩争议请求。
type ChallengePaymentDisputeRequest struct {
	// RequestID 请求唯一标识符。必填。
	RequestID string `json:"request_id"`
	// ChallengeMethod 抗辩方式。可选。
	ChallengeMethod string `json:"challenge_method,omitempty"`
	// ChallengedBy 抗辩发起方。可选。
	ChallengedBy string `json:"challenged_by,omitempty"`
	// CustomerInfo 客户信息。可选。
	CustomerInfo map[string]any `json:"customer_info,omitempty"`
	// DeliveryInfo 配送信息。可选。
	DeliveryInfo map[string]any `json:"delivery_info,omitempty"`
	// Description 抗辩说明。可选。
	Description string `json:"description,omitempty"`
	// DuplicateChargeInfo 重复扣款说明。可选。
	DuplicateChargeInfo map[string]any `json:"duplicate_charge_info,omitempty"`
	// Evidence 证据材料。可选。
	Evidence map[string]any `json:"evidence,omitempty"`
	// OrderInfo 订单信息。可选。
	OrderInfo map[string]any `json:"order_info,omitempty"`
	// ProductDescription 商品描述。可选。
	ProductDescription string `json:"product_description,omitempty"`
	// ProductType 商品类型。可选。
	ProductType string `json:"product_type,omitempty"`
	// Reason 抗辩原因。可选。
	Reason string `json:"reason,omitempty"`
	// RefundRefusalReason 拒绝退款原因。可选。
	RefundRefusalReason string `json:"refund_refusal_reason,omitempty"`
	// SellerInfo 卖家信息。可选。
	SellerInfo map[string]any `json:"seller_info,omitempty"`
	// SupportingDocuments 证明文件。可选。
	SupportingDocuments map[string]any `json:"supporting_documents,omitempty"`
}

// ChallengePaymentDispute challenges a payment dispute.
// ChallengePaymentDispute 对支付争议发起抗辩。
// 官方文档: https://www.airwallex.com/docs/api/payments/payment_disputes/challenge.md
func (s *Service) ChallengePaymentDispute(ctx context.Context, id string, req *ChallengePaymentDisputeRequest, opts ...sdk.RequestOption) (*PaymentDispute, error) {
	var resp PaymentDispute
	err := s.doer.Do(ctx, "POST", "/api/v1/pa/payment_disputes/"+id+"/challenge", req, &resp, opts...)
	return &resp, err
}

// UpdatePaymentDisputeRequest 更新争议请求（metadata 必填）。
type UpdatePaymentDisputeRequest struct {
	// Metadata 元数据。必填。
	Metadata map[string]any `json:"metadata"`
}

// UpdatePaymentDispute updates a payment dispute.
// UpdatePaymentDispute 更新支付争议（当前仅支持 metadata）。
// 官方文档: https://www.airwallex.com/docs/api/payments/payment_disputes/update.md
func (s *Service) UpdatePaymentDispute(ctx context.Context, id string, req *UpdatePaymentDisputeRequest, opts ...sdk.RequestOption) (*PaymentDispute, error) {
	var resp PaymentDispute
	err := s.doer.Do(ctx, "POST", "/api/v1/pa/payment_disputes/"+id+"/update", req, &resp, opts...)
	return &resp, err
}

// ListRelatedPaymentIntentsRequest 查询争议关联支付意图请求。
type ListRelatedPaymentIntentsRequest struct {
	// Page 分页游标。可选。
	Page string `json:"-"`
	// PageSize 每页数量。可选。
	PageSize int32 `json:"-"`
}

// ListRelatedPaymentIntentsOfDispute lists payment intents related to a dispute.
// ListRelatedPaymentIntentsOfDispute 列出与支付争议关联的支付意图。
// 官方文档: https://www.airwallex.com/docs/api/payments/payment_disputes/related_payment_intents.md
func (s *Service) ListRelatedPaymentIntentsOfDispute(ctx context.Context, id string, req *ListRelatedPaymentIntentsRequest, opts ...sdk.RequestOption) (*sdk.ListResult[PaymentIntent], error) {
	path := "/api/v1/pa/payment_disputes/" + id + "/related_payment_intents"
	if req != nil {
		q := url.Values{}
		if req.Page != "" {
			q.Set("page", req.Page)
		}
		if req.PageSize > 0 {
			q.Set("page_size", strconv.Itoa(int(req.PageSize)))
		}
		if len(q) > 0 {
			path += "?" + q.Encode()
		}
	}
	var resp sdk.ListResult[PaymentIntent]
	err := s.doer.Do(ctx, "GET", path, nil, &resp, opts...)
	return &resp, err
}
