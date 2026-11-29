package accounting

import "github.com/hakur/airwallex/sdk"

// Service provides access to the Accounting API (ERP 会计数据：会计字段、字段值、总账账户、税码).
// Service 提供会计数据 API 的访问。
type Service struct {
	doer sdk.Doer
}

// New creates a new Accounting service instance.
// New 创建 Accounting 服务实例。
func New(doer sdk.Doer) *Service {
	return &Service{doer: doer}
}

// ListRequest 会计数据通用列表查询参数（page/page_size/status/legal_entity_id）。
type ListRequest struct {
	// Page 分页游标。可选。
	Page string `json:"-"`
	// PageSize 每页数量。可选。
	PageSize int32 `json:"-"`
	// Status 状态过滤。可选。
	Status string `json:"-"`
	// LegalEntityID 法律实体过滤。可选。
	LegalEntityID string `json:"-"`
}
