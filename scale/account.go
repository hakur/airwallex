package scale

import (
	"context"

	"github.com/hakur/airwallex/sdk"
)

// AccountStatus represents a connected account status.
// AccountStatus 连接账户状态枚举。
type AccountStatus = string

const (
	// AccountStatusCreated 已创建。
	AccountStatusCreated AccountStatus = "CREATED"
	// AccountStatusSubmitted 已提交审核。
	AccountStatusSubmitted AccountStatus = "SUBMITTED"
	// AccountStatusActionRequired 需要补充操作。
	AccountStatusActionRequired AccountStatus = "ACTION_REQUIRED"
	// AccountStatusActive 已激活。
	AccountStatusActive AccountStatus = "ACTIVE"
	// AccountStatusSuspended 已暂停（含注销宽限期内）。
	AccountStatusSuspended AccountStatus = "SUSPENDED"
	// AccountStatusDormant 长期未活跃休眠（2026-08-21 版新增）。
	AccountStatusDormant AccountStatus = "DORMANT"
	// AccountStatusClosed 已永久关闭（2026-08-21 版新增）。
	AccountStatusClosed AccountStatus = "CLOSED"
)

// AccountAddress represents account address information.
// AccountAddress 账户地址信息。
type AccountAddress struct {
	// City 城市。
	City string `json:"city,omitempty"`
	// CountryCode 国家代码（2位ISO 3166-2代码）。创建/更新账户时条件必填：
	// 提供地址对象（公司地址/注册地址/居住地址）时必须携带（2026-07-17 版起强制）。
	CountryCode string `json:"country_code,omitempty"`
	// Postcode 邮政编码。
	Postcode string `json:"postcode,omitempty"`
	// State 州/省。
	State string `json:"state,omitempty"`
	// Street 街道。
	Street string `json:"street,omitempty"`
}

// AccountDetailedAddress 文档 address_line1/2 格式的地址对象（账户 KYC 详情用）。
type AccountDetailedAddress struct {
	// AddressLine1 地址行 1。
	AddressLine1 string `json:"address_line1,omitempty"`
	// AddressLine2 地址行 2。
	AddressLine2 string `json:"address_line2,omitempty"`
	// CountryCode 国家代码。
	CountryCode string `json:"country_code,omitempty"`
	// Postcode 邮政编码。
	Postcode string `json:"postcode,omitempty"`
	// State 州/省。
	State string `json:"state,omitempty"`
	// Suburb 城市/郊区。
	Suburb string `json:"suburb,omitempty"`
}

// AccountDetails represents account details for a connected account.
// AccountDetails 账户详情。
type AccountDetails struct {
	// BusinessName 企业名称。
	BusinessName string `json:"business_name,omitempty"`
	// RegistrationNumber 注册号码。
	RegistrationNumber string `json:"registration_number,omitempty"`
	// TaxID 税号。
	TaxID string `json:"tax_id,omitempty"`
	// IndustryCode 行业代码。
	IndustryCode string `json:"industry_code,omitempty"`
	// Website 网站。
	Website string `json:"website,omitempty"`
	// BusinessType 企业类型。
	BusinessType string `json:"business_type,omitempty"`
	// DateOfIncorporation 成立日期。
	DateOfIncorporation string `json:"date_of_incorporation,omitempty"`
	// Address 地址。
	Address *AccountAddress `json:"address,omitempty"`
	// PhoneNumber 电话号码。
	PhoneNumber string `json:"phone_number,omitempty"`
	// Email 邮箱。
	Email string `json:"email,omitempty"`
	// LegalEntityID 法律实体唯一标识符。
	LegalEntityID string `json:"legal_entity_id,omitempty"`
	// LegalEntityIdentifier 法律实体标识（沙箱实测 2026-11-22 真实返回存在，文档未列出）。
	LegalEntityIdentifier string `json:"legal_entity_identifier,omitempty"`
	// LegalEntityType 法律实体类型（BUSINESS/INDIVIDUAL）。
	LegalEntityType string `json:"legal_entity_type,omitempty"`
	// Attachments 附件信息。
	Attachments map[string]any `json:"attachments,omitempty"`
	// BusinessDetails 企业详情。
	BusinessDetails *BusinessDetails `json:"business_details,omitempty"`
	// BusinessPersonDetails 企业相关人员详情列表。
	BusinessPersonDetails []map[string]any `json:"business_person_details,omitempty"`
	// IndividualDetails 个人详情。
	IndividualDetails *IndividualDetails `json:"individual_details,omitempty"`
	// StoreDetails 店铺详情。
	StoreDetails map[string]any `json:"store_details,omitempty"`
	// TrusteeDetails 受托人详情。
	TrusteeDetails map[string]any `json:"trustee_details,omitempty"`
}

// BusinessDetails represents business details for a connected account.
// BusinessDetails 企业详情。
type BusinessDetails struct {
	// LegalName 法律名称。
	LegalName string `json:"legal_name,omitempty"`
	// BusinessName 企业名称（文档标准字段）。
	BusinessName string `json:"business_name,omitempty"`
	// TrustName 信托名称。
	TrustName string `json:"trust_name,omitempty"`
	// TradingName 经营名称。
	TradingName string `json:"trading_name,omitempty"`
	// RegistrationNumber 注册号码。
	RegistrationNumber string `json:"registration_number,omitempty"`
	// TaxID 税号。
	TaxID string `json:"tax_id,omitempty"`
	// IndustryCode 行业代码。
	IndustryCode string `json:"industry_code,omitempty"`
	// Website 网站。
	Website string `json:"website,omitempty"`
	// BusinessType 企业类型。
	BusinessType string `json:"business_type,omitempty"`
	// DateOfIncorporation 成立日期。
	DateOfIncorporation string `json:"date_of_incorporation,omitempty"`
	// Address 地址。
	Address *AccountAddress `json:"address,omitempty"`
	// PhoneNumber 电话号码。
	PhoneNumber string `json:"phone_number,omitempty"`
	// Email 邮箱。
	Email string `json:"email,omitempty"`
	// AccountUsage 账户用途（预计月收入/产品参考等）。
	AccountUsage map[string]any `json:"account_usage,omitempty"`
	// AsTrustee 是否作为受托人开户。
	AsTrustee bool `json:"as_trustee,omitempty"`
	// Attachments 附件信息。
	Attachments map[string]any `json:"attachments,omitempty"`
	// BusinessDocuments 企业文件列表。
	BusinessDocuments []map[string]any `json:"business_documents,omitempty"`
	// BusinessAddress 公司经营地址。
	BusinessAddress *AccountDetailedAddress `json:"business_address,omitempty"`
	// BusinessIdentifiers 企业证件标识列表。
	BusinessIdentifiers []map[string]any `json:"business_identifiers,omitempty"`
	// BusinessNameEnglish 企业英文名称。
	BusinessNameEnglish string `json:"business_name_english,omitempty"`
	// BusinessNameTrading 交易用企业名称。
	BusinessNameTrading string `json:"business_name_trading,omitempty"`
	// BusinessStartDate 企业开业日期。
	BusinessStartDate string `json:"business_start_date,omitempty"`
	// BusinessStructure 企业组织形式。
	BusinessStructure string `json:"business_structure,omitempty"`
	// ContactNumber 联系电话。
	ContactNumber string `json:"contact_number,omitempty"`
	// DescriptionOfGoodsOrServices 商品或服务描述。
	DescriptionOfGoodsOrServices string `json:"description_of_goods_or_services,omitempty"`
	// ExplanationForHighRiskCountriesExposure 高风险国家业务说明。
	ExplanationForHighRiskCountriesExposure string `json:"explanation_for_high_risk_countries_exposure,omitempty"`
	// ExportsGoodsOrServices 是否出口商品或服务。
	ExportsGoodsOrServices bool `json:"exports_goods_or_services,omitempty"`
	// FaxNumber 传真号。
	FaxNumber string `json:"fax_number,omitempty"`
	// HasGoverningDocument 是否有治理文件。
	HasGoverningDocument bool `json:"has_governing_document,omitempty"`
	// HasMemberHoldingPublicOffice 是否有担任公职的成员。
	HasMemberHoldingPublicOffice bool `json:"has_member_holding_public_office,omitempty"`
	// HasNomineeShareholders 是否有名义股东。
	HasNomineeShareholders bool `json:"has_nominee_shareholders,omitempty"`
	// HasPriorFinancialInstitutionRefusal 是否曾被金融机构拒绝。
	HasPriorFinancialInstitutionRefusal bool `json:"has_prior_financial_institution_refusal,omitempty"`
	// HasRinggitBorrowing 是否有林吉特借款（马来西亚场景）。
	HasRinggitBorrowing bool `json:"has_ringgit_borrowing,omitempty"`
	// IndustryCategoryCode 行业类目代码。
	IndustryCategoryCode string `json:"industry_category_code,omitempty"`
	// NoShareholdersWithOver25Percent 是否无持股超 25% 的股东。
	NoShareholdersWithOver25Percent bool `json:"no_shareholders_with_over_25percent,omitempty"`
	// OperatingCountry 经营国家代码列表。
	OperatingCountry []string `json:"operating_country,omitempty"`
	// RegistrationAddress 注册地址。
	RegistrationAddress *AccountDetailedAddress `json:"registration_address,omitempty"`
	// RegistrationAddressEnglish 英文注册地址。
	RegistrationAddressEnglish *AccountDetailedAddress `json:"registration_address_english,omitempty"`
	// StateOfIncorporation 注册州。
	StateOfIncorporation string `json:"state_of_incorporation,omitempty"`
	// URL 企业网址。
	URL string `json:"url,omitempty"`
}

// IndividualDetails represents individual details for a connected account.
// IndividualDetails 个人详情。
type IndividualDetails struct {
	// FirstName 名字。
	FirstName string `json:"first_name,omitempty"`
	// LastName 姓氏。
	LastName string `json:"last_name,omitempty"`
	// DateOfBirth 出生日期。
	DateOfBirth string `json:"date_of_birth,omitempty"`
	// Address 地址。
	Address *AccountAddress `json:"address,omitempty"`
	// PhoneNumber 电话号码。
	PhoneNumber string `json:"phone_number,omitempty"`
	// Email 邮箱。
	Email string `json:"email,omitempty"`
	// Nationality 国籍。
	Nationality string `json:"nationality,omitempty"`
	// AccountUsage 账户用途（发卡/收款国家等）。
	AccountUsage map[string]any `json:"account_usage,omitempty"`
	// Attachments 附件信息。
	Attachments map[string]any `json:"attachments,omitempty"`
	// Employer 雇主信息。
	Employer map[string]any `json:"employer,omitempty"`
	// EstimatedMonthlyIncome 预计月收入。
	EstimatedMonthlyIncome map[string]any `json:"estimated_monthly_income,omitempty"`
	// FirstNameEnglish 英文名。
	FirstNameEnglish string `json:"first_name_english,omitempty"`
	// HasMemberHoldingPublicOffice 是否有担任公职的成员。
	HasMemberHoldingPublicOffice bool `json:"has_member_holding_public_office,omitempty"`
	// HasPriorFinancialInstitutionRefusal 是否曾被金融机构拒绝。
	HasPriorFinancialInstitutionRefusal bool `json:"has_prior_financial_institution_refusal,omitempty"`
	// Identifications 证件信息（primary/secondary 各含护照/驾照等）。
	Identifications map[string]any `json:"identifications,omitempty"`
	// LastNameEnglish 英文姓。
	LastNameEnglish string `json:"last_name_english,omitempty"`
	// LiveSelfieFileID 活体自拍文件 ID。
	LiveSelfieFileID string `json:"live_selfie_file_id,omitempty"`
	// MiddleName 中间名。
	MiddleName string `json:"middle_name,omitempty"`
	// MiddleNameEnglish 英文中间名。
	MiddleNameEnglish string `json:"middle_name_english,omitempty"`
	// Occupation 职业。
	Occupation string `json:"occupation,omitempty"`
	// OtherNames 其他姓名列表。
	OtherNames []map[string]any `json:"other_names,omitempty"`
	// PersonID 个人编号。
	PersonID string `json:"person_id,omitempty"`
	// PhotoHoldingIdentificationFileID 手持证件照文件 ID。
	PhotoHoldingIdentificationFileID string `json:"photo_holding_identification_file_id,omitempty"`
	// ResidentialAddress 居住地址。
	ResidentialAddress *AccountDetailedAddress `json:"residential_address,omitempty"`
	// ResidentialAddressEnglish 英文居住地址。
	ResidentialAddressEnglish *AccountDetailedAddress `json:"residential_address_english,omitempty"`
}

// PrimaryContact represents a primary contact for a connected account.
// PrimaryContact 主要联系人。
type PrimaryContact struct {
	// FirstName 名字。
	FirstName string `json:"first_name,omitempty"`
	// LastName 姓氏。
	LastName string `json:"last_name,omitempty"`
	// Email 邮箱。
	Email string `json:"email,omitempty"`
	// Mobile 手机号码。
	Mobile string `json:"mobile,omitempty"`
	// PhoneNumber 电话号码。
	PhoneNumber string `json:"phone_number,omitempty"`
	// JobTitle 职位。
	JobTitle string `json:"job_title,omitempty"`
}

// Account represents a connected account.
// Account 表示连接账户信息。
// 结构层级实测备注（2026-11-22 沙箱采样，探针 temp/_scripts/response_probe）：
// 官方文档把 email/kyc_status/legal_entity_*/business_details 等字段放在 `account_details` 嵌套对象内，
// 沙箱实测顶层仅返回 account_details/created_at/customer_agreements/id/nickname/primary_contact/status/view_type；
// 下列顶层平铺字段为历史版本按真实返回建模的兼容字段（Documented=false 者新代码勿依赖），
// 新代码应优先读取 AccountDetails 内的同名字段。
type Account struct {
	// ID 账户唯一标识符。
	ID string `json:"id,omitempty"`
	// Email 账户邮箱。
	Email string `json:"email,omitempty"`
	// Status 账户状态（2026-08-21 版起新增 DORMANT 休眠与 CLOSED 永久关闭两个取值）。
	Status AccountStatus `json:"status,omitempty"`
	// LegalEntityID 法律实体ID。
	LegalEntityID string `json:"legal_entity_id,omitempty"`
	// LegalEntityType 法律实体类型（BUSINESS/INDIVIDUAL）。
	LegalEntityType string `json:"legal_entity_type,omitempty"`
	// AccountType 账户类型。
	AccountType string `json:"account_type,omitempty"`
	// AccountDetails 账户详情。
	AccountDetails *AccountDetails `json:"account_details,omitempty"`
	// BusinessDetails 企业详情。
	BusinessDetails *BusinessDetails `json:"business_details,omitempty"`
	// IndividualDetails 个人详情。
	IndividualDetails *IndividualDetails `json:"individual_details,omitempty"`
	// PrimaryContact 主要联系人。
	PrimaryContact *PrimaryContact `json:"primary_contact,omitempty"`
	// CreatedAt 创建时间。
	CreatedAt string `json:"created_at,omitempty"`
	// UpdatedAt 更新时间。
	UpdatedAt string `json:"updated_at,omitempty"`
	// KYCStatus KYC状态。
	KYCStatus string `json:"kyc_status,omitempty"`
	// KYCDocuments KYC文档列表。
	KYCDocuments []map[string]any `json:"kyc_documents,omitempty"`
	// BankAccounts 银行账户列表。
	BankAccounts []map[string]any `json:"bank_accounts,omitempty"`
	// Settings 账户设置。
	Settings map[string]any `json:"settings,omitempty"`
	// Metadata 元数据。
	Metadata map[string]any `json:"metadata,omitempty"`
	// BusinessPersonDetails 企业相关人员详情。
	BusinessPersonDetails []map[string]any `json:"business_person_details,omitempty"`
	// TrusteeDetails 受托人详情。
	TrusteeDetails map[string]any `json:"trustee_details,omitempty"`
	// StoreDetails 店铺详情。
	StoreDetails map[string]any `json:"store_details,omitempty"`
	// CustomerAgreements 客户协议信息。
	CustomerAgreements map[string]any `json:"customer_agreements,omitempty"`
	// Identifier 账户标识符。
	Identifier string `json:"identifier,omitempty"`
	// NextAction 账户下一步操作。
	NextAction map[string]any `json:"next_action,omitempty"`
	// Nickname 账户昵称。
	Nickname string `json:"nickname,omitempty"`
	// ReactivateDetails 账户重新激活详情。
	ReactivateDetails map[string]any `json:"reactivate_details,omitempty"`
	// Requirements 账户要求信息。
	Requirements map[string]any `json:"requirements,omitempty"`
	// SuspendDetails 账户暂停详情列表。
	SuspendDetails []map[string]any `json:"suspend_details,omitempty"`
	// ViewType 账户视图类型。
	ViewType string `json:"view_type,omitempty"`
}

// CreateAccountRequest represents a request to create a connected account.
// CreateAccountRequest 创建连接账户请求。
type CreateAccountRequest struct {
	// RequestID 请求唯一标识符。
	RequestID string `json:"request_id,omitempty"`
	// Email 账户邮箱。必填。
	Email string `json:"email"`
	// AccountType 账户类型。
	AccountType string `json:"account_type,omitempty"`
	// AccountDetails 账户详情。
	AccountDetails *AccountDetails `json:"account_details,omitempty"`
	// BusinessDetails 企业详情。
	BusinessDetails *BusinessDetails `json:"business_details,omitempty"`
	// IndividualDetails 个人详情。
	IndividualDetails *IndividualDetails `json:"individual_details,omitempty"`
	// PrimaryContact 主要联系人。
	PrimaryContact *PrimaryContact `json:"primary_contact,omitempty"`
	// Metadata 元数据。
	Metadata map[string]any `json:"metadata,omitempty"`
	// StoreDetails 店铺详情。
	StoreDetails map[string]any `json:"store_details,omitempty"`
	// CustomerAgreements 客户协议信息。
	CustomerAgreements map[string]any `json:"customer_agreements,omitempty"`
	// Identifier 账户标识符。
	Identifier string `json:"identifier,omitempty"`
	// Nickname 账户昵称。
	Nickname string `json:"nickname,omitempty"`
}

// UpdateAccountRequest represents a request to update a connected account.
// UpdateAccountRequest 更新连接账户请求。
type UpdateAccountRequest struct {
	// AccountDetails 账户详情。
	AccountDetails *AccountDetails `json:"account_details,omitempty"`
	// BusinessDetails 企业详情。
	BusinessDetails *BusinessDetails `json:"business_details,omitempty"`
	// IndividualDetails 个人详情。
	IndividualDetails *IndividualDetails `json:"individual_details,omitempty"`
	// PrimaryContact 主要联系人。
	PrimaryContact *PrimaryContact `json:"primary_contact,omitempty"`
	// BusinessPersonDetails 企业相关人员详情。
	BusinessPersonDetails []map[string]any `json:"business_person_details,omitempty"`
	// StoreDetails 店铺详情。
	StoreDetails map[string]any `json:"store_details,omitempty"`
	// Metadata 元数据。
	Metadata map[string]any `json:"metadata,omitempty"`
	// Nickname 账户昵称。
	Nickname string `json:"nickname,omitempty"`
}

// CreateAccount creates a new connected account.
// CreateAccount 创建连接账户。
// 官方文档: https://www.airwallex.com/docs/api/scale/accounts/create.md
func (s *Service) CreateAccount(ctx context.Context, req *CreateAccountRequest, opts ...sdk.RequestOption) (*Account, error) {
	var resp Account
	err := s.doer.Do(ctx, "POST", "/api/v1/accounts/create", req, &resp, opts...)
	return &resp, err
}

// GetAccount retrieves a connected account by ID.
// GetAccount 根据ID获取连接账户。
// 官方文档: https://www.airwallex.com/docs/api/scale/accounts/retrieve.md
func (s *Service) GetAccount(ctx context.Context, id string, opts ...sdk.RequestOption) (*Account, error) {
	var resp Account
	err := s.doer.Do(ctx, "GET", "/api/v1/accounts/"+id, nil, &resp, opts...)
	return &resp, err
}

// GetCurrentAccount retrieves the current account details.
// GetCurrentAccount 获取当前账户详情。
// 官方文档: https://www.airwallex.com/docs/api/scale/accounts/detail.md
func (s *Service) GetCurrentAccount(ctx context.Context, opts ...sdk.RequestOption) (*Account, error) {
	var resp Account
	err := s.doer.Do(ctx, "GET", "/api/v1/account", nil, &resp, opts...)
	return &resp, err
}

// ListAccounts lists connected accounts.
// ListAccounts 列出连接账户。
// 官方文档: https://www.airwallex.com/docs/api/scale/accounts/list.md
func (s *Service) ListAccounts(ctx context.Context, opts ...sdk.RequestOption) (*sdk.ListResult[Account], error) {
	var resp sdk.ListResult[Account]
	err := s.doer.Do(ctx, "GET", "/api/v1/accounts", nil, &resp, opts...)
	return &resp, err
}

// UpdateAccount updates a connected account.
// UpdateAccount 更新连接账户。
// 官方文档: https://www.airwallex.com/docs/api/scale/accounts/update.md
func (s *Service) UpdateAccount(ctx context.Context, id string, req *UpdateAccountRequest, opts ...sdk.RequestOption) (*Account, error) {
	var resp Account
	err := s.doer.Do(ctx, "POST", "/api/v1/accounts/"+id+"/update", req, &resp, opts...)
	return &resp, err
}

// ReactivateAccount reactivates a suspended connected account.
// ReactivateAccount 重新激活连接账户。
// 官方文档: https://www.airwallex.com/docs/api/scale/accounts/reactivate.md
func (s *Service) ReactivateAccount(ctx context.Context, id string, opts ...sdk.RequestOption) (*Account, error) {
	var resp Account
	err := s.doer.Do(ctx, "POST", "/api/v1/accounts/"+id+"/reactivate", nil, &resp, opts...)
	return &resp, err
}

// SubmitAccount submits a connected account for activation.
// SubmitAccount 提交连接账户以激活。
// 官方文档: https://www.airwallex.com/docs/api/scale/accounts/submit.md
func (s *Service) SubmitAccount(ctx context.Context, id string, opts ...sdk.RequestOption) (*Account, error) {
	var resp Account
	err := s.doer.Do(ctx, "POST", "/api/v1/accounts/"+id+"/submit", nil, &resp, opts...)
	return &resp, err
}

// SuspendAccount suspends a connected account.
// SuspendAccount 暂停连接账户。
// 官方文档: https://www.airwallex.com/docs/api/scale/accounts/suspend.md
func (s *Service) SuspendAccount(ctx context.Context, id string, opts ...sdk.RequestOption) (*Account, error) {
	var resp Account
	err := s.doer.Do(ctx, "POST", "/api/v1/accounts/"+id+"/suspend", nil, &resp, opts...)
	return &resp, err
}

// AgreeToTermsAndConditions agrees to terms and conditions for a connected account.
// AgreeToTermsAndConditions 同意连接账户的条款和条件。
// 官方文档: https://www.airwallex.com/docs/api/scale/accounts/agree_terms_and_conditions.md
func (s *Service) AgreeToTermsAndConditions(ctx context.Context, id string, opts ...sdk.RequestOption) (*Account, error) {
	var resp Account
	err := s.doer.Do(ctx, "POST", "/api/v1/accounts/"+id+"/terms_and_conditions/agree", nil, &resp, opts...)
	return &resp, err
}
