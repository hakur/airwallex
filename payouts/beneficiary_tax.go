package payouts

import (
	"context"
	"net/url"
	"strconv"

	"github.com/hakur/airwallex/sdk"
)

// BeneficiaryTaxProfile 表示收款人税务档案（W-8/W-9 类税务表格档案）。
// profile_details 内部为条件必填的深层结构（按税务表格类型变化），按项目策略用 map 承载。
type BeneficiaryTaxProfile struct {
	// ID 唯一标识符。必填。
	ID string `json:"id"`
	// Version 版本号。可选。
	Version int32 `json:"version,omitempty"`
	// Status 档案状态（READY/SUPERSEDED 等）。可选。
	Status string `json:"status,omitempty"`
	// Type 税务表格类型（W_9/W_8BEN 等）。可选。
	Type string `json:"type,omitempty"`
	// ExternalID 商户侧外部标识符。可选。
	ExternalID string `json:"external_id,omitempty"`
	// SignatureName 签署人姓名。可选。
	SignatureName string `json:"signature_name,omitempty"`
	// ProfileDetails 档案详情（地址/税号/税务分类等）。可选。
	ProfileDetails map[string]any `json:"profile_details,omitempty"`
	// SupportingDocuments 证明文件列表。可选。
	SupportingDocuments []map[string]any `json:"supporting_documents,omitempty"`
	// CreatedAt 创建时间。可选。
	CreatedAt string `json:"created_at,omitempty"`
	// UpdatedAt 更新时间。可选。
	UpdatedAt string `json:"updated_at,omitempty"`
}

// CreateBeneficiaryTaxProfileRequest 创建收款人税务档案请求。
type CreateBeneficiaryTaxProfileRequest struct {
	// ExternalID 商户侧外部标识符。必填。
	ExternalID string `json:"external_id"`
	// ProfileDetails 档案详情（address/tax_identifier/tax_classification 等）。必填。
	ProfileDetails map[string]any `json:"profile_details"`
	// SignatureName 签署人姓名。必填。
	SignatureName string `json:"signature_name"`
	// Type 税务表格类型。必填。
	Type string `json:"type"`
	// SupportingDocuments 证明文件列表。可选。
	SupportingDocuments []map[string]any `json:"supporting_documents,omitempty"`
}

// CreateBeneficiaryTaxProfileAmendmentRequest 创建税务档案修正案请求。
type CreateBeneficiaryTaxProfileAmendmentRequest struct {
	// ProfileDetails 修正后的档案详情。必填。
	ProfileDetails map[string]any `json:"profile_details"`
	// SignatureName 签署人姓名。必填。
	SignatureName string `json:"signature_name"`
	// Type 税务表格类型。必填。
	Type string `json:"type"`
	// SupportingDocuments 证明文件列表。可选。
	SupportingDocuments []map[string]any `json:"supporting_documents,omitempty"`
}

// DownloadLinkResponse 表示文件下载链接响应（税务档案/税务报表下载共用）。
type DownloadLinkResponse struct {
	// DownloadURL 下载地址。必填。
	DownloadURL string `json:"download_url"`
	// ExpiresAt 链接过期时间。必填。
	ExpiresAt string `json:"expires_at"`
}

// ListBeneficiaryTaxProfilesRequest 列出税务档案查询参数。
type ListBeneficiaryTaxProfilesRequest struct {
	// ExternalID 外部标识符过滤。可选。
	ExternalID string `json:"-"`
	// Status 状态过滤。可选。
	Status string `json:"-"`
	// Type 税务表格类型过滤。可选。
	Type string `json:"-"`
	// Page 分页游标。可选。
	Page string `json:"-"`
	// PageSize 每页数量。可选。
	PageSize int32 `json:"-"`
}

// BeneficiaryTaxStatement 表示收款人税务报表（1099 等）。
type BeneficiaryTaxStatement struct {
	// ID 唯一标识符。必填。
	ID string `json:"id"`
	// ExternalID 商户侧外部标识符。可选。
	ExternalID string `json:"external_id,omitempty"`
	// TaxYear 税务年度。可选。
	TaxYear int32 `json:"tax_year,omitempty"`
	// Type 报表类型（如 1099-NEC）。可选。
	Type string `json:"type,omitempty"`
	// Status 报表状态（FILING_REQUIRED/FILING_IN_PROGRESS 等）。可选。
	Status string `json:"status,omitempty"`
	// RecipientInfo 收款人信息。可选。
	RecipientInfo map[string]any `json:"recipient_info,omitempty"`
	// PayerInfo 付款人信息。可选。
	PayerInfo map[string]any `json:"payer_info,omitempty"`
	// TotalTaxableAmount 应税总额。可选。
	TotalTaxableAmount float64 `json:"total_taxable_amount,omitempty"`
	// CreatedAt 创建时间。可选。
	CreatedAt string `json:"created_at,omitempty"`
	// UpdatedAt 更新时间。可选。
	UpdatedAt string `json:"updated_at,omitempty"`
}

// ListBeneficiaryTaxStatementsRequest 列出税务报表查询参数。
type ListBeneficiaryTaxStatementsRequest struct {
	// ExternalID 外部标识符过滤。可选。
	ExternalID string `json:"-"`
	// Status 状态过滤。可选。
	Status string `json:"-"`
	// TaxYear 税务年度。必填。
	TaxYear int32 `json:"-"`
	// Page 分页游标。可选。
	Page string `json:"-"`
	// PageSize 每页数量。可选。
	PageSize int32 `json:"-"`
}

// CreateBeneficiaryTaxProfile creates a beneficiary tax profile.
// CreateBeneficiaryTaxProfile 创建收款人税务档案。
// 官方文档: https://www.airwallex.com/docs/api/payouts/beneficiary_tax_profiles/create.md
func (s *Service) CreateBeneficiaryTaxProfile(ctx context.Context, req *CreateBeneficiaryTaxProfileRequest, opts ...sdk.RequestOption) (*BeneficiaryTaxProfile, error) {
	var resp BeneficiaryTaxProfile
	err := s.doer.Do(ctx, "POST", "/api/v1/beneficiary_tax_profiles/create", req, &resp, opts...)
	return &resp, err
}

// GetBeneficiaryTaxProfile retrieves a beneficiary tax profile by ID.
// GetBeneficiaryTaxProfile 根据 ID 查询收款人税务档案。
// 官方文档: https://www.airwallex.com/docs/api/payouts/beneficiary_tax_profiles/retrieve.md
func (s *Service) GetBeneficiaryTaxProfile(ctx context.Context, id string, opts ...sdk.RequestOption) (*BeneficiaryTaxProfile, error) {
	var resp BeneficiaryTaxProfile
	err := s.doer.Do(ctx, "GET", "/api/v1/beneficiary_tax_profiles/"+id, nil, &resp, opts...)
	return &resp, err
}

// ListBeneficiaryTaxProfiles lists beneficiary tax profiles.
// ListBeneficiaryTaxProfiles 列出收款人税务档案。
// 官方文档: https://www.airwallex.com/docs/api/payouts/beneficiary_tax_profiles/list.md
func (s *Service) ListBeneficiaryTaxProfiles(ctx context.Context, req *ListBeneficiaryTaxProfilesRequest, opts ...sdk.RequestOption) (*sdk.ListResult[BeneficiaryTaxProfile], error) {
	path := "/api/v1/beneficiary_tax_profiles"
	if req != nil {
		q := url.Values{}
		if req.ExternalID != "" {
			q.Set("external_id", req.ExternalID)
		}
		if req.Status != "" {
			q.Set("status", req.Status)
		}
		if req.Type != "" {
			q.Set("type", req.Type)
		}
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
	var resp sdk.ListResult[BeneficiaryTaxProfile]
	err := s.doer.Do(ctx, "GET", path, nil, &resp, opts...)
	return &resp, err
}

// CreateBeneficiaryTaxProfileAmendment creates an amendment for a tax profile.
// CreateBeneficiaryTaxProfileAmendment 创建收款人税务档案修正案。
// 官方文档: https://www.airwallex.com/docs/api/payouts/beneficiary_tax_profiles/create_amendments.md
func (s *Service) CreateBeneficiaryTaxProfileAmendment(ctx context.Context, id string, req *CreateBeneficiaryTaxProfileAmendmentRequest, opts ...sdk.RequestOption) (*BeneficiaryTaxProfile, error) {
	var resp BeneficiaryTaxProfile
	path := "/api/v1/beneficiary_tax_profiles/" + id + "/amendments/create"
	err := s.doer.Do(ctx, "POST", path, req, &resp, opts...)
	return &resp, err
}

// GetBeneficiaryTaxProfileAmendment retrieves an amendment of a tax profile.
// GetBeneficiaryTaxProfileAmendment 查询税务档案修正案。
// 官方文档: https://www.airwallex.com/docs/api/payouts/beneficiary_tax_profiles/retrieve_amendments.md
func (s *Service) GetBeneficiaryTaxProfileAmendment(ctx context.Context, id, amendmentID string, opts ...sdk.RequestOption) (*BeneficiaryTaxProfile, error) {
	var resp BeneficiaryTaxProfile
	path := "/api/v1/beneficiary_tax_profiles/" + id + "/amendments/" + amendmentID
	err := s.doer.Do(ctx, "GET", path, nil, &resp, opts...)
	return &resp, err
}

// ListBeneficiaryTaxProfileVersions lists versions of a tax profile.
// ListBeneficiaryTaxProfileVersions 列出税务档案版本。
// 官方文档: https://www.airwallex.com/docs/api/payouts/beneficiary_tax_profiles/versions.md
func (s *Service) ListBeneficiaryTaxProfileVersions(ctx context.Context, id string, opts ...sdk.RequestOption) (*sdk.ListResult[BeneficiaryTaxProfile], error) {
	var resp sdk.ListResult[BeneficiaryTaxProfile]
	path := "/api/v1/beneficiary_tax_profiles/" + id + "/versions"
	err := s.doer.Do(ctx, "GET", path, nil, &resp, opts...)
	return &resp, err
}

// GetBeneficiaryTaxProfileVersion retrieves a specific version of a tax profile.
// GetBeneficiaryTaxProfileVersion 查询税务档案指定版本。
// 官方文档: https://www.airwallex.com/docs/api/payouts/beneficiary_tax_profiles/retrieve_versions.md
func (s *Service) GetBeneficiaryTaxProfileVersion(ctx context.Context, id string, version int32, opts ...sdk.RequestOption) (*BeneficiaryTaxProfile, error) {
	var resp BeneficiaryTaxProfile
	path := "/api/v1/beneficiary_tax_profiles/" + id + "/versions/" + strconv.Itoa(int(version))
	err := s.doer.Do(ctx, "GET", path, nil, &resp, opts...)
	return &resp, err
}

// DownloadBeneficiaryTaxProfile downloads a tax profile PDF.
// DownloadBeneficiaryTaxProfile 下载税务档案 PDF（返回带签名的下载链接）。
// 官方文档: https://www.airwallex.com/docs/api/payouts/beneficiary_tax_profiles/download.md
func (s *Service) DownloadBeneficiaryTaxProfile(ctx context.Context, id string, opts ...sdk.RequestOption) (*DownloadLinkResponse, error) {
	var resp DownloadLinkResponse
	path := "/api/v1/beneficiary_tax_profiles/" + id + "/download"
	err := s.doer.Do(ctx, "POST", path, nil, &resp, opts...)
	return &resp, err
}

// DownloadBeneficiaryTaxProfileVersion downloads a specific version PDF of a tax profile.
// DownloadBeneficiaryTaxProfileVersion 下载税务档案指定版本 PDF。
// 官方文档: https://www.airwallex.com/docs/api/payouts/beneficiary_tax_profiles/download_versions.md
func (s *Service) DownloadBeneficiaryTaxProfileVersion(ctx context.Context, id string, version int32, opts ...sdk.RequestOption) (*DownloadLinkResponse, error) {
	var resp DownloadLinkResponse
	path := "/api/v1/beneficiary_tax_profiles/" + id + "/versions/" + strconv.Itoa(int(version)) + "/download"
	err := s.doer.Do(ctx, "POST", path, nil, &resp, opts...)
	return &resp, err
}

// SubmitBeneficiaryTaxStatement submits a beneficiary tax statement.
// SubmitBeneficiaryTaxStatement 提交收款人税务报表（进入报税流程）。
// 官方文档: https://www.airwallex.com/docs/api/payouts/beneficiary_tax_statements/submit.md
func (s *Service) SubmitBeneficiaryTaxStatement(ctx context.Context, id string, opts ...sdk.RequestOption) (*BeneficiaryTaxStatement, error) {
	var resp BeneficiaryTaxStatement
	path := "/api/v1/beneficiary_tax_statements/" + id + "/submit"
	err := s.doer.Do(ctx, "POST", path, nil, &resp, opts...)
	return &resp, err
}

// DownloadBeneficiaryTaxStatement downloads a beneficiary tax statement PDF.
// DownloadBeneficiaryTaxStatement 下载收款人税务报表 PDF。
// 官方文档: https://www.airwallex.com/docs/api/payouts/beneficiary_tax_statements/download.md
func (s *Service) DownloadBeneficiaryTaxStatement(ctx context.Context, id string, opts ...sdk.RequestOption) (*DownloadLinkResponse, error) {
	var resp DownloadLinkResponse
	path := "/api/v1/beneficiary_tax_statements/" + id + "/download"
	err := s.doer.Do(ctx, "POST", path, nil, &resp, opts...)
	return &resp, err
}

// ListBeneficiaryTaxStatements lists beneficiary tax statements.
// ListBeneficiaryTaxStatements 列出收款人税务报表（tax_year 必填）。
// 官方文档: https://www.airwallex.com/docs/api/payouts/beneficiary_tax_statements/list.md
func (s *Service) ListBeneficiaryTaxStatements(ctx context.Context, req *ListBeneficiaryTaxStatementsRequest, opts ...sdk.RequestOption) (*sdk.ListResult[BeneficiaryTaxStatement], error) {
	path := "/api/v1/beneficiary_tax_statements"
	if req != nil {
		q := url.Values{}
		if req.ExternalID != "" {
			q.Set("external_id", req.ExternalID)
		}
		if req.Status != "" {
			q.Set("status", req.Status)
		}
		if req.TaxYear > 0 {
			q.Set("tax_year", strconv.Itoa(int(req.TaxYear)))
		}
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
	var resp sdk.ListResult[BeneficiaryTaxStatement]
	err := s.doer.Do(ctx, "GET", path, nil, &resp, opts...)
	return &resp, err
}

// GetBeneficiaryTaxStatement retrieves a beneficiary tax statement by ID.
// GetBeneficiaryTaxStatement 根据 ID 查询收款人税务报表。
// 官方文档: https://www.airwallex.com/docs/api/payouts/beneficiary_tax_statements/retrieve.md
func (s *Service) GetBeneficiaryTaxStatement(ctx context.Context, id string, opts ...sdk.RequestOption) (*BeneficiaryTaxStatement, error) {
	var resp BeneficiaryTaxStatement
	path := "/api/v1/beneficiary_tax_statements/" + id
	err := s.doer.Do(ctx, "GET", path, nil, &resp, opts...)
	return &resp, err
}
