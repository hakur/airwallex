package billing

import (
	"context"
	"net/url"
	"strconv"

	"github.com/hakur/airwallex/sdk"
)

// RateCard 表示价目表（Rate Card，用量计价的价目定义，2026-08-21 版新业务对象）。
type RateCard struct {
	// ID 唯一标识符。必填。
	ID string `json:"id"`
	// Active 是否可购买。必填。
	Active bool `json:"active"`
	// Currency 货币代码（3 字母 ISO-4217）。必填。
	Currency sdk.Currency `json:"currency"`
	// MeterID 计量器唯一标识符。必填。
	MeterID string `json:"meter_id"`
	// Name 名称。必填。
	Name string `json:"name"`
	// ProductID 产品唯一标识符。必填。
	ProductID string `json:"product_id"`
	// Recurring 计费周期。必填。
	Recurring *Recurring `json:"recurring"`
	// TaxIncluded 价格是否含税。必填。
	TaxIncluded bool `json:"tax_included"`
	// CreatedAt 创建时间。必填。
	CreatedAt string `json:"created_at"`
	// UpdatedAt 更新时间。必填。
	UpdatedAt string `json:"updated_at"`
	// Description 描述。可选。
	Description string `json:"description,omitempty"`
	// Metadata 元数据。可选。
	Metadata map[string]string `json:"metadata,omitempty"`
}

// RateCardVersion 表示价目表版本（维度键与明细项随版本演进）。
type RateCardVersion struct {
	// ID 唯一标识符。必填。
	ID string `json:"id"`
	// RateCardID 所属价目表唯一标识符。必填。
	RateCardID string `json:"rate_card_id"`
	// Version 版本号（从 1 起）。必填。
	Version int32 `json:"version"`
	// DimensionKeys 维度键列表。必填。
	DimensionKeys []string `json:"dimension_keys"`
	// CreatedAt 创建时间。必填。
	CreatedAt string `json:"created_at"`
	// Items 该版本的明细项列表。可选。
	Items []RateCardItem `json:"items,omitempty"`
}

// RateCardItemInput 价目表明细项输入（创建/新版本共用）。
type RateCardItemInput struct {
	// DimensionValues 维度取值（键须属于 dimension_keys 子集）。可选（新版本中继承旧项时可省略）。
	DimensionValues map[string]string `json:"dimension_values,omitempty"`
	// ID 已有明细项唯一标识符（新版本中复用旧项时指定）。可选。
	ID string `json:"id,omitempty"`
	// PricingModel 定价模型（PER_UNIT/VOLUME/GRADUATED）。可选（新版本中继承时省略）。
	PricingModel PricingModel `json:"pricing_model,omitempty"`
	// Lot 批量计费分组。可选。
	Lot *Lot `json:"lot,omitempty"`
	// Tiers 价格层级列表。可选。
	Tiers []RateCardTierInput `json:"tiers,omitempty"`
	// UnitAmount 单价。可选。
	UnitAmount float64 `json:"unit_amount,omitempty"`
	// UnitDescription 计费单位描述。可选。
	UnitDescription string `json:"unit_description,omitempty"`
}

// RateCardTierInput 价目表层级输入。
type RateCardTierInput struct {
	// FlatAmount 固定金额。可选。
	FlatAmount float64 `json:"flat_amount,omitempty"`
	// UnitAmount 单价。可选。
	UnitAmount float64 `json:"unit_amount,omitempty"`
	// UnitDescription 计费单位描述。可选。
	UnitDescription string `json:"unit_description,omitempty"`
	// UpperBound 数量上限。可选。
	UpperBound float64 `json:"upper_bound,omitempty"`
}

// CreateRateCardRequest 创建价目表请求。
type CreateRateCardRequest struct {
	// Currency 货币代码。必填。
	Currency sdk.Currency `json:"currency"`
	// DimensionKeys 维度键列表。必填。
	DimensionKeys []string `json:"dimension_keys"`
	// Items 明细项列表。必填。
	Items []RateCardItemInput `json:"items"`
	// MeterID 计量器唯一标识符。必填。
	MeterID string `json:"meter_id"`
	// Name 名称。必填。
	Name string `json:"name"`
	// ProductID 产品唯一标识符。必填。
	ProductID string `json:"product_id"`
	// Recurring 计费周期。必填。
	Recurring *Recurring `json:"recurring"`
	// RequestID 请求唯一标识符。必填。
	RequestID string `json:"request_id"`
	// Description 描述。可选。
	Description string `json:"description,omitempty"`
	// Metadata 元数据。可选。
	Metadata map[string]string `json:"metadata,omitempty"`
	// TaxIncluded 价格是否含税。可选。
	TaxIncluded bool `json:"tax_included,omitempty"`
}

// UpdateRateCardRequest 更新价目表请求。
type UpdateRateCardRequest struct {
	// Active 是否可购买。可选。
	Active *bool `json:"active,omitempty"`
	// Description 描述。可选。
	Description string `json:"description,omitempty"`
	// Metadata 元数据。可选。
	Metadata map[string]string `json:"metadata,omitempty"`
	// Name 名称。可选。
	Name string `json:"name,omitempty"`
}

// CreateRateCardVersionRequest 创建价目表新版本请求。
type CreateRateCardVersionRequest struct {
	// Items 明细项列表。必填。
	Items []RateCardItemInput `json:"items"`
	// RequestID 请求唯一标识符。必填。
	RequestID string `json:"request_id"`
	// DimensionKeys 维度键列表（对旧版本只增不减）。可选。
	DimensionKeys []string `json:"dimension_keys,omitempty"`
}

// CreateRateCard creates a rate card.
// CreateRateCard 创建价目表。
// 官方文档: https://www.airwallex.com/docs/api/billing/rate_cards/create.md
func (s *Service) CreateRateCard(ctx context.Context, req *CreateRateCardRequest, opts ...sdk.RequestOption) (*RateCard, error) {
	var resp RateCard
	err := s.doer.Do(ctx, "POST", "/api/v1/billing/rate_cards/create", req, &resp, opts...)
	return &resp, err
}

// GetRateCard retrieves a rate card by ID.
// GetRateCard 根据 ID 查询价目表。
// 官方文档: https://www.airwallex.com/docs/api/billing/rate_cards/retrieve.md
func (s *Service) GetRateCard(ctx context.Context, id string, opts ...sdk.RequestOption) (*RateCard, error) {
	var resp RateCard
	err := s.doer.Do(ctx, "GET", "/api/v1/billing/rate_cards/"+id, nil, &resp, opts...)
	return &resp, err
}

// UpdateRateCard updates a rate card.
// UpdateRateCard 更新价目表（active/description/metadata/name）。
// 官方文档: https://www.airwallex.com/docs/api/billing/rate_cards/update.md
func (s *Service) UpdateRateCard(ctx context.Context, id string, req *UpdateRateCardRequest, opts ...sdk.RequestOption) (*RateCard, error) {
	var resp RateCard
	err := s.doer.Do(ctx, "POST", "/api/v1/billing/rate_cards/"+id+"/update", req, &resp, opts...)
	return &resp, err
}

// ListRateCards lists rate cards.
// ListRateCards 列出价目表。
// 官方文档: https://www.airwallex.com/docs/api/billing/rate_cards/list.md
func (s *Service) ListRateCards(ctx context.Context, req *ListRateCardsRequest, opts ...sdk.RequestOption) (*ListResult[RateCard], error) {
	var resp ListResult[RateCard]
	err := s.doer.Do(ctx, "GET", rateCardListPath("/api/v1/billing/rate_cards", req), nil, &resp, opts...)
	return &resp, err
}

// CreateRateCardVersion creates a new version of a rate card.
// CreateRateCardVersion 创建价目表新版本。
// 官方文档: https://www.airwallex.com/docs/api/billing/rate_cards/create_versions.md
func (s *Service) CreateRateCardVersion(ctx context.Context, id string, req *CreateRateCardVersionRequest, opts ...sdk.RequestOption) (*RateCardVersion, error) {
	var resp RateCardVersion
	err := s.doer.Do(ctx, "POST", "/api/v1/billing/rate_cards/"+id+"/versions/create", req, &resp, opts...)
	return &resp, err
}

// GetRateCardVersion retrieves a specific version of a rate card.
// GetRateCardVersion 查询价目表指定版本。
// 官方文档: https://www.airwallex.com/docs/api/billing/rate_cards/retrieve_versions.md
func (s *Service) GetRateCardVersion(ctx context.Context, id string, version int32, opts ...sdk.RequestOption) (*RateCardVersion, error) {
	var resp RateCardVersion
	err := s.doer.Do(ctx, "GET", "/api/v1/billing/rate_cards/"+id+"/versions/"+strconv.Itoa(int(version)), nil, &resp, opts...)
	return &resp, err
}

// ListRateCardVersions lists versions of a rate card.
// ListRateCardVersions 列出价目表版本。
// 官方文档: https://www.airwallex.com/docs/api/billing/rate_cards/versions.md
func (s *Service) ListRateCardVersions(ctx context.Context, id string, req *ListRateCardsRequest, opts ...sdk.RequestOption) (*ListResult[RateCardVersion], error) {
	var resp ListResult[RateCardVersion]
	err := s.doer.Do(ctx, "GET", rateCardListPath("/api/v1/billing/rate_cards/"+id+"/versions", req), nil, &resp, opts...)
	return &resp, err
}

// ListRateCardItems lists items of a specific rate card version.
// ListRateCardItems 列出价目表指定版本的明细项。
// 官方文档: https://www.airwallex.com/docs/api/billing/rate_cards/items.md
func (s *Service) ListRateCardItems(ctx context.Context, id string, version int32, req *ListRateCardsRequest, opts ...sdk.RequestOption) (*ListResult[RateCardItem], error) {
	var resp ListResult[RateCardItem]
	path := "/api/v1/billing/rate_cards/" + id + "/versions/" + strconv.Itoa(int(version)) + "/items"
	err := s.doer.Do(ctx, "GET", rateCardListPath(path, req), nil, &resp, opts...)
	return &resp, err
}

// GetRateCardItem retrieves a specific item of a rate card version.
// GetRateCardItem 查询价目表指定版本的单个明细项。
// 官方文档: https://www.airwallex.com/docs/api/billing/rate_cards/retrieve_items.md
func (s *Service) GetRateCardItem(ctx context.Context, id string, version int32, itemID string, opts ...sdk.RequestOption) (*RateCardItem, error) {
	var resp RateCardItem
	path := "/api/v1/billing/rate_cards/" + id + "/versions/" + strconv.Itoa(int(version)) + "/items/" + itemID
	err := s.doer.Do(ctx, "GET", path, nil, &resp, opts...)
	return &resp, err
}

// ListRateCardsRequest 价目表/版本/明细项列表查询参数。
type ListRateCardsRequest struct {
	// Page 分页游标。可选。
	Page string `json:"-"`
	// PageSize 每页数量。可选。
	PageSize int32 `json:"-"`
	// DimensionFilters 明细项维度过滤（仅明细项列表有效）。可选。
	DimensionFilters map[string]string `json:"-"`
}

// rateCardListPath 按列表查询参数拼接查询串（价目表各列表共用）。
func rateCardListPath(path string, req *ListRateCardsRequest) string {
	if req == nil {
		return path
	}
	q := url.Values{}
	if req.Page != "" {
		q.Set("page", req.Page)
	}
	if req.PageSize > 0 {
		q.Set("page_size", strconv.Itoa(int(req.PageSize)))
	}
	for k, v := range req.DimensionFilters {
		q.Set("dimension_filters["+k+"]", v)
	}
	if len(q) > 0 {
		return path + "?" + q.Encode()
	}
	return path
}
