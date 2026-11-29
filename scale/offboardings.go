package scale

import (
	"context"
	"net/url"
	"strconv"

	"github.com/hakur/airwallex/sdk"
)

// Offboarding 表示商户（连接）账户的注销流程记录。
type Offboarding struct {
	// ID 唯一标识符。必填。
	ID string `json:"id"`
	// ReasonCode 注销原因码。必填。
	ReasonCode string `json:"reason_code"`
	// Comment 注销备注。可选。
	Comment string `json:"comment,omitempty"`
	// Status 注销状态。可选。
	Status string `json:"status,omitempty"`
	// CreatedAt 创建时间。可选。
	CreatedAt string `json:"created_at,omitempty"`
	// UpdatedAt 更新时间。可选。
	UpdatedAt string `json:"updated_at,omitempty"`
}

// CreateOffboardingRequest 创建注销流程请求。
type CreateOffboardingRequest struct {
	// ReasonCode 注销原因码。必填。
	ReasonCode string `json:"reason_code"`
	// Comment 注销备注。可选。
	Comment string `json:"comment,omitempty"`
}

// ListOffboardingsRequest 列出注销流程查询参数。
type ListOffboardingsRequest struct {
	// FromCreatedAt 创建时间起始。可选。
	FromCreatedAt string `json:"-"`
	// Page 分页游标。可选。
	Page string `json:"-"`
	// PageSize 每页数量。可选。
	PageSize int32 `json:"-"`
	// Status 状态过滤。可选。
	Status string `json:"-"`
	// ToCreatedAt 创建时间截止。可选。
	ToCreatedAt string `json:"-"`
}

// CreateOffboarding creates an offboarding.
// CreateOffboarding 为商户账户创建注销流程。
// 官方文档: https://www.airwallex.com/docs/api/scale/offboardings/create.md
func (s *Service) CreateOffboarding(ctx context.Context, accountID string, req *CreateOffboardingRequest, opts ...sdk.RequestOption) (*Offboarding, error) {
	var resp Offboarding
	path := "/api/v1/accounts/" + accountID + "/offboardings/create"
	err := s.doer.Do(ctx, "POST", path, req, &resp, opts...)
	return &resp, err
}

// ListOffboardings lists offboardings of an account.
// ListOffboardings 列出商户账户的注销流程。
// 官方文档: https://www.airwallex.com/docs/api/scale/offboardings/list.md
func (s *Service) ListOffboardings(ctx context.Context, accountID string, req *ListOffboardingsRequest, opts ...sdk.RequestOption) (*sdk.ListResult[Offboarding], error) {
	path := "/api/v1/accounts/" + accountID + "/offboardings"
	if req != nil {
		q := url.Values{}
		if req.FromCreatedAt != "" {
			q.Set("from_created_at", req.FromCreatedAt)
		}
		if req.Page != "" {
			q.Set("page", req.Page)
		}
		if req.PageSize > 0 {
			q.Set("page_size", strconv.Itoa(int(req.PageSize)))
		}
		if req.Status != "" {
			q.Set("status", req.Status)
		}
		if req.ToCreatedAt != "" {
			q.Set("to_created_at", req.ToCreatedAt)
		}
		if len(q) > 0 {
			path += "?" + q.Encode()
		}
	}
	var resp sdk.ListResult[Offboarding]
	err := s.doer.Do(ctx, "GET", path, nil, &resp, opts...)
	return &resp, err
}

// GetOffboarding retrieves an offboarding by ID.
// GetOffboarding 查询商户账户的单个注销流程。
// 官方文档: https://www.airwallex.com/docs/api/scale/offboardings/retrieve.md
func (s *Service) GetOffboarding(ctx context.Context, accountID, offboardingID string, opts ...sdk.RequestOption) (*Offboarding, error) {
	var resp Offboarding
	path := "/api/v1/accounts/" + accountID + "/offboardings/" + offboardingID
	err := s.doer.Do(ctx, "GET", path, nil, &resp, opts...)
	return &resp, err
}
