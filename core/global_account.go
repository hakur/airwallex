package core

import (
	"context"
	"net/url"
	"strconv"

	"github.com/hakur/airwallex/sdk"
)

// AccountType represents the global account type.
// AccountType 全局账户类型。
type AccountType string

const (
	// AccountTypeStandard is a standard account.
	// AccountTypeStandard 标准账户
	AccountTypeStandard AccountType = "STANDARD"
	// AccountTypeVirtual is a virtual account.
	// AccountTypeVirtual 虚拟账户
	AccountTypeVirtual AccountType = "VIRTUAL"
)

// GlobalAccountStatus represents the global account status.
// GlobalAccountStatus 全局账户状态。
type GlobalAccountStatus string

const (
	// GlobalAccountStatusActive indicates the account is active.
	// GlobalAccountStatusActive 活跃状态
	GlobalAccountStatusActive GlobalAccountStatus = "ACTIVE"
	// GlobalAccountStatusPending indicates the account is pending.
	// GlobalAccountStatusPending 待处理
	GlobalAccountStatusPending GlobalAccountStatus = "PENDING"
	// GlobalAccountStatusSuspended indicates the account is suspended.
	// GlobalAccountStatusSuspended 已暂停
	GlobalAccountStatusSuspended GlobalAccountStatus = "SUSPENDED"
	// GlobalAccountStatusProcessing indicates the account is processing.
	// GlobalAccountStatusProcessing 处理中
	GlobalAccountStatusProcessing GlobalAccountStatus = "PROCESSING"
	// GlobalAccountStatusClosed indicates the account is closed.
	// GlobalAccountStatusClosed 已关闭
	GlobalAccountStatusClosed GlobalAccountStatus = "CLOSED"
	// GlobalAccountStatusFailed indicates the account failed.
	// GlobalAccountStatusFailed 失败
	GlobalAccountStatusFailed GlobalAccountStatus = "FAILED"
)

// Institution represents financial institution information.
// Institution 金融机构信息。
type Institution struct {
	// Name is the institution name. Optional.
	// Name 机构名称。可选。
	Name string `json:"name,omitempty"`
	// CountryCode is the country code. Optional.
	// CountryCode 国家代码。可选。
	CountryCode string `json:"country_code,omitempty"`
	// BankCode is the bank code. Optional.
	// BankCode 银行代码。可选。
	BankCode string `json:"bank_code,omitempty"`
	// BranchCode is the branch code. Optional.
	// BranchCode 支行代码。可选。
	BranchCode string `json:"branch_code,omitempty"`
	// Address is the institution address. Required per docs.
	// Address 机构地址。文档必填。
	Address string `json:"address"`
	// City is the institution city. Required per docs.
	// City 机构所在城市。文档必填。
	City string `json:"city"`
	// BranchName is the branch name. Optional.
	// BranchName 支行名称。可选。
	BranchName string `json:"branch_name,omitempty"`
	// ZipCode is the zip code. Optional.
	// ZipCode 邮编。可选。
	ZipCode string `json:"zip_code,omitempty"`
}

// AlternateAccountIdentifier represents an alternate account identifier.
// AlternateAccountIdentifier 备用账户标识。
type AlternateAccountIdentifier struct {
	// Type is the identifier type. Optional.
	// Type 标识类型。可选。
	Type string `json:"type,omitempty"`
	// Value is the identifier value. Optional.
	// Value 标识值。可选。
	Value string `json:"value,omitempty"`
	// Email is the email identifier for CA Global Accounts. Optional.
	// Email 加拿大全球账户的 email 标识。可选。
	Email string `json:"email,omitempty"`
}

// GlobalAccount represents global account information.
// GlobalAccount 表示全球账户信息。
type GlobalAccount struct {
	// ID is the unique identifier. Required.
	// ID 唯一标识符。必填。
	ID string `json:"id"`
	// Currency is the currency code. Required.
	// Currency 货币代码。必填。
	Currency sdk.Currency `json:"currency"`
	// CountryCode is the country code. Required.
	// CountryCode 国家代码。必填。
	CountryCode sdk.CountryCode `json:"country_code"`
	// AccountType is the account type. Required.
	// AccountType 账户类型。必填。
	AccountType AccountType `json:"account_type"`
	// Status is the status. Required.
	// Status 状态。必填。
	Status GlobalAccountStatus `json:"status"`
	// AccountName is the account name. Required.
	// AccountName 账户名称。必填。
	AccountName string `json:"account_name"`
	// NickName is the nickname. Optional.
	// NickName 昵称。可选。
	NickName string `json:"nick_name,omitempty"`
	// AccountNumber is the account number. Required.
	// AccountNumber 账号。必填。
	AccountNumber string `json:"account_number"`
	// BankName is the bank name. Required.
	// BankName 银行名称。必填。
	BankName string `json:"bank_name"`
	// BankSwiftCode is the bank SWIFT code. Optional.
	// BankSwiftCode 银行 SWIFT 代码。可选。
	BankSwiftCode string `json:"bank_swift_code,omitempty"`
	// IBAN is the International Bank Account Number. Optional.
	// IBAN 国际银行账号。可选。
	IBAN string `json:"iban,omitempty"`
	// Institution is the financial institution information. Optional.
	// Institution 金融机构信息。可选。
	Institution *Institution `json:"institution,omitempty"`
	// SupportedFeatures is the list of supported features. Optional.
	// SupportedFeatures 支持的功能列表。可选。
	SupportedFeatures []GlobalAccountSupportedFeature `json:"supported_features,omitempty"`
	// AlternateAccountIdentifiers is the alternate account identifiers. Optional.
	// AlternateAccountIdentifiers 备用账户标识（响应为对象）。可选。
	AlternateAccountIdentifiers *AlternateAccountIdentifier `json:"alternate_account_identifiers,omitempty"`
	// CloseReason is the reason for closing. Optional.
	// CloseReason 关闭原因。可选。
	CloseReason string `json:"close_reason,omitempty"`
	// FailureReason is the reason for failure. Optional.
	// FailureReason 失败原因。可选。
	FailureReason string `json:"failure_reason,omitempty"`
	// RequiredFeatures is the list of required features. Optional.
	// RequiredFeatures 所需功能列表。可选。
	RequiredFeatures []GlobalAccountRequiredFeature `json:"required_features,omitempty"`
	// DepositConversionCurrency is the deposit conversion currency code. Optional.
	// DepositConversionCurrency 存款转换货币代码。可选。
	DepositConversionCurrency sdk.Currency `json:"deposit_conversion_currency,omitempty"`
	// CreatedAt is the creation time. Optional.
	// CreatedAt 创建时间。可选。
	CreatedAt string `json:"created_at,omitempty"`
	// UpdatedAt is the update time. Optional.
	// UpdatedAt 更新时间。可选。
	UpdatedAt string `json:"updated_at,omitempty"`
	// RequestID is the request identifier. Optional.
	// RequestID 请求标识符。可选。
	RequestID string `json:"request_id,omitempty"`
	// SwiftCode is the SWIFT code of the global account. Optional.
	// SwiftCode 全球账户 SWIFT 代码。可选。
	SwiftCode string `json:"swift_code,omitempty"`
}

// GlobalAccountRequiredFeature 表示创建全球账户时要求的入账功能（币种 + 入账方式）。
// GlobalAccountRequiredFeature represents a required deposit feature of a global account.
type GlobalAccountRequiredFeature struct {
	// Currency is the currency of the global account. Required.
	// Currency 全球账户币种。必填。
	Currency sdk.Currency `json:"currency"`
	// TransferMethod is the deposit transfer method. Optional (LOCAL or SWIFT).
	// TransferMethod 入账转账方式。可选（LOCAL 或 SWIFT）。
	TransferMethod TransferMethod `json:"transfer_method,omitempty"`
}

// GlobalAccountSupportedFeature 表示全球账户已开通的功能（入账/直接借记）。
// GlobalAccountSupportedFeature represents a feature supported by a global account.
type GlobalAccountSupportedFeature struct {
	// Currency 功能币种（3 字母 ISO-4217）。必填。
	Currency sdk.Currency `json:"currency"`
	// RoutingCodes 路由信息列表。必填。
	RoutingCodes []GlobalAccountRoutingCode `json:"routing_codes"`
	// Type 功能类型（DEPOSIT/DIRECT_DEBIT）。必填。
	Type string `json:"type"`
	// AliasTypes 可注册的别名类型列表。可选。
	AliasTypes []string `json:"alias_types,omitempty"`
	// LocalClearingSystem 支持的本地清算系统。可选。
	LocalClearingSystem string `json:"local_clearing_system,omitempty"`
	// TransferMethod 入账/发起直接借记的转账方式。可选。
	TransferMethod TransferMethod `json:"transfer_method,omitempty"`
}

// GlobalAccountRoutingCode 表示账户路由代码。
type GlobalAccountRoutingCode struct {
	// Type 路由代码类型（ach/bsb/sort_code/bank_code/branch_code/fedwire/fedNow/rtp 等）。必填。
	Type string `json:"type"`
	// Value 路由代码值。必填。
	Value string `json:"value"`
}

// TransferMethod is the transfer method in which a deposit can be received (alias of string).
// TransferMethod 全球账户入账转账方式（string 别名）。
type TransferMethod = string

const (
	// TransferMethodLocal is the local clearing transfer method.
	// TransferMethodLocal 本地清算入账方式。
	TransferMethodLocal TransferMethod = "LOCAL"
	// TransferMethodSwift is the SWIFT transfer method.
	// TransferMethodSwift SWIFT 入账方式。
	TransferMethodSwift TransferMethod = "SWIFT"
)

// CreateGlobalAccountRequest represents the request to create a global account.
// CreateGlobalAccountRequest 创建全球账户请求。
type CreateGlobalAccountRequest struct {
	// RequestID is the request identifier. Required.
	// RequestID 请求标识符。必填。
	RequestID string `json:"request_id"`
	// CountryCode is the country code. Required.
	// CountryCode 国家代码。必填。
	CountryCode sdk.CountryCode `json:"country_code"`
	// RequiredFeatures is the list of required deposit features. Required.
	// RequiredFeatures 所需入账功能列表。必填。
	RequiredFeatures []GlobalAccountRequiredFeature `json:"required_features"`
	// NickName is the nickname. Optional.
	// NickName 昵称。可选。
	NickName string `json:"nick_name,omitempty"`
	// DepositConversionCurrency is the deposit conversion currency code. Optional.
	// DepositConversionCurrency 存款转换货币代码。可选。
	DepositConversionCurrency sdk.Currency `json:"deposit_conversion_currency,omitempty"`
	// AlternateAccountIdentifiers is the alternate account identifiers (email for CA accounts). Optional.
	// AlternateAccountIdentifiers 备用账户标识（CA 账户为 email）。可选。
	AlternateAccountIdentifiers *AlternateAccountIdentifiersInput `json:"alternate_account_identifiers,omitempty"`
}

// AlternateAccountIdentifiersInput represents alternate account identifiers in create/update requests.
// AlternateAccountIdentifiersInput 创建/更新请求中的备用账户标识。
type AlternateAccountIdentifiersInput struct {
	// Email is the email for CA Global Accounts. Optional.
	// Email 加拿大全球账户的 email 标识。可选。
	Email string `json:"email,omitempty"`
}

// UpdateGlobalAccountRequest represents the request to update a global account.
// UpdateGlobalAccountRequest 更新全球账户请求。
type UpdateGlobalAccountRequest struct {
	// NickName is the nickname. Optional.
	// NickName 昵称。可选。
	NickName string `json:"nick_name,omitempty"`
	// AlternateAccountIdentifiers is the alternate account identifiers (email for CA accounts). Optional.
	// AlternateAccountIdentifiers 备用账户标识（CA 账户为 email）。可选。
	AlternateAccountIdentifiers *AlternateAccountIdentifiersInput `json:"alternate_account_identifiers,omitempty"`
	// DepositConversionCurrency is the deposit conversion currency code (ID accounts only). Optional.
	// DepositConversionCurrency 存款转换货币代码（仅 ID 账户）。可选。
	DepositConversionCurrency sdk.Currency `json:"deposit_conversion_currency,omitempty"`
}

// CreateGlobalAccount creates a global account.
// 官方文档: https://www.airwallex.com/docs/api/core_resources/global_accounts/create.md
// CreateGlobalAccount 创建全球账户。
func (s *Service) CreateGlobalAccount(ctx context.Context, req *CreateGlobalAccountRequest, opts ...sdk.RequestOption) (*GlobalAccount, error) {
	var resp GlobalAccount
	err := s.doer.Do(ctx, "POST", "/api/v1/global_accounts/create", req, &resp, opts...)
	return &resp, err
}

// GetGlobalAccount retrieves a global account by ID.
// 官方文档: https://www.airwallex.com/docs/api/core_resources/global_accounts/retrieve.md
// GetGlobalAccount 根据 ID 获取全球账户。
func (s *Service) GetGlobalAccount(ctx context.Context, id string, opts ...sdk.RequestOption) (*GlobalAccount, error) {
	var resp GlobalAccount
	err := s.doer.Do(ctx, "GET", "/api/v1/global_accounts/"+id, nil, &resp, opts...)
	return &resp, err
}

// GlobalAccountAlias 表示全球账户的收款别名（如 PayID email、ACH 账号别名等）。
type GlobalAccountAlias struct {
	// ID 别名唯一标识符。必填。
	ID string `json:"id"`
	// GlobalAccountID 所属全球账户唯一标识符。必填。
	GlobalAccountID string `json:"global_account_id"`
	// Type 别名类型（EMAIL 等）。必填。
	Type string `json:"type"`
	// Value 别名取值。必填。
	Value string `json:"value"`
	// LocalClearingSystem 本地清算系统。可选。
	LocalClearingSystem string `json:"local_clearing_system,omitempty"`
	// Status 别名状态。可选。
	Status string `json:"status,omitempty"`
	// RequestID 请求唯一标识符。可选。
	RequestID string `json:"request_id,omitempty"`
	// NextAction 下一步操作（如提交验证码）。可选。
	NextAction map[string]any `json:"next_action,omitempty"`
}

// GlobalAccountMandate 表示全球账户的直接借记授权（mandate）。
type GlobalAccountMandate struct {
	// ID 授权唯一标识符。必填。
	ID string `json:"id"`
	// GlobalAccountID 所属全球账户唯一标识符。必填。
	GlobalAccountID string `json:"global_account_id"`
	// CreditorName 债权人名称。必填。
	CreditorName string `json:"creditor_name"`
	// DebtorName 债务人名称。必填。
	DebtorName string `json:"debtor_name"`
	// Currency 货币代码。必填。
	Currency sdk.Currency `json:"currency"`
	// PaymentScheme 支付方案。必填。
	PaymentScheme string `json:"payment_scheme"`
	// SetupTime 建立时间。必填。
	SetupTime string `json:"setup_time"`
	// Status 授权状态。必填。
	Status string `json:"status"`
	// CreatedAt 创建时间。可选。
	CreatedAt string `json:"created_at,omitempty"`
}

// CreateGlobalAccountAliasRequest 创建全球账户别名请求。
type CreateGlobalAccountAliasRequest struct {
	// LocalClearingSystem 本地清算系统。必填。
	LocalClearingSystem string `json:"local_clearing_system"`
	// RequestID 请求唯一标识符。必填。
	RequestID string `json:"request_id"`
	// Type 别名类型。必填。
	Type string `json:"type"`
	// Value 别名取值。必填。
	Value string `json:"value"`
}

// SubmitVerificationCodeRequest 提交别名验证码请求。
type SubmitVerificationCodeRequest struct {
	// Code 验证码。必填。
	Code string `json:"code"`
}

// ListGlobalAccountAliasesRequest 列出全球账户别名查询参数。
type ListGlobalAccountAliasesRequest struct {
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

// GenerateStatementLetterRequest 生成全球账户流水证明函请求。
type GenerateStatementLetterRequest struct {
	// AccountStatementType 流水证明类型。必填。
	AccountStatementType string `json:"account_statement_type"`
	// RegistrationInfo 注册信息。可选。
	RegistrationInfo map[string]any `json:"registration_info,omitempty"`
}

// CreateGlobalAccountAlias creates an alias for a global account.
// CreateGlobalAccountAlias 为全球账户创建收款别名。
// 官方文档: https://www.airwallex.com/docs/api/core_resources/global_accounts/create_aliases.md
func (s *Service) CreateGlobalAccountAlias(ctx context.Context, globalAccountID string, req *CreateGlobalAccountAliasRequest, opts ...sdk.RequestOption) (*GlobalAccountAlias, error) {
	var resp GlobalAccountAlias
	path := "/api/v1/global_accounts/" + globalAccountID + "/aliases/create"
	err := s.doer.Do(ctx, "POST", path, req, &resp, opts...)
	return &resp, err
}

// ListGlobalAccountAliases lists aliases of a global account.
// ListGlobalAccountAliases 列出全球账户的收款别名。
// 官方文档: https://www.airwallex.com/docs/api/core_resources/global_accounts/aliases.md
func (s *Service) ListGlobalAccountAliases(ctx context.Context, globalAccountID string, req *ListGlobalAccountAliasesRequest, opts ...sdk.RequestOption) (*sdk.ListResult[GlobalAccountAlias], error) {
	path := "/api/v1/global_accounts/" + globalAccountID + "/aliases"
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
	var resp sdk.ListResult[GlobalAccountAlias]
	err := s.doer.Do(ctx, "GET", path, nil, &resp, opts...)
	return &resp, err
}

// GetGlobalAccountAlias retrieves an alias of a global account.
// GetGlobalAccountAlias 查询全球账户的单个收款别名。
// 官方文档: https://www.airwallex.com/docs/api/core_resources/global_accounts/retrieve_aliases.md
func (s *Service) GetGlobalAccountAlias(ctx context.Context, globalAccountID, aliasID string, opts ...sdk.RequestOption) (*GlobalAccountAlias, error) {
	var resp GlobalAccountAlias
	path := "/api/v1/global_accounts/" + globalAccountID + "/aliases/" + aliasID
	err := s.doer.Do(ctx, "GET", path, nil, &resp, opts...)
	return &resp, err
}

// CancelGlobalAccountAlias cancels an alias of a global account.
// CancelGlobalAccountAlias 注销全球账户的收款别名。
// 官方文档: https://www.airwallex.com/docs/api/core_resources/global_accounts/cancel_aliases.md
func (s *Service) CancelGlobalAccountAlias(ctx context.Context, globalAccountID, aliasID string, opts ...sdk.RequestOption) (*GlobalAccountAlias, error) {
	var resp GlobalAccountAlias
	path := "/api/v1/global_accounts/" + globalAccountID + "/aliases/" + aliasID + "/cancel"
	err := s.doer.Do(ctx, "POST", path, nil, &resp, opts...)
	return &resp, err
}

// InitiatePortGlobalAccountAlias initiates porting an alias to another account.
// InitiatePortGlobalAccountAlias 发起别名转移（port）请求。
// 官方文档: https://www.airwallex.com/docs/api/core_resources/global_accounts/initiate_port_aliases.md
func (s *Service) InitiatePortGlobalAccountAlias(ctx context.Context, globalAccountID, aliasID string, opts ...sdk.RequestOption) (*GlobalAccountAlias, error) {
	var resp GlobalAccountAlias
	path := "/api/v1/global_accounts/" + globalAccountID + "/aliases/" + aliasID + "/initiate_port"
	err := s.doer.Do(ctx, "POST", path, nil, &resp, opts...)
	return &resp, err
}

// RequestNewVerificationCodeGlobalAccountAlias requests a new verification code for an alias.
// RequestNewVerificationCodeGlobalAccountAlias 请求重新发送别名验证码。
// 官方文档: https://www.airwallex.com/docs/api/core_resources/global_accounts/request_new_verification_code_aliases.md
func (s *Service) RequestNewVerificationCodeGlobalAccountAlias(ctx context.Context, globalAccountID, aliasID string, opts ...sdk.RequestOption) (*GlobalAccountAlias, error) {
	var resp GlobalAccountAlias
	path := "/api/v1/global_accounts/" + globalAccountID + "/aliases/" + aliasID + "/request_new_verification_code"
	err := s.doer.Do(ctx, "POST", path, nil, &resp, opts...)
	return &resp, err
}

// SubmitVerificationCodeGlobalAccountAlias submits the verification code for an alias.
// SubmitVerificationCodeGlobalAccountAlias 提交别名验证码。
// 官方文档: https://www.airwallex.com/docs/api/core_resources/global_accounts/submit_verification_code_aliases.md
func (s *Service) SubmitVerificationCodeGlobalAccountAlias(ctx context.Context, globalAccountID, aliasID string, req *SubmitVerificationCodeRequest, opts ...sdk.RequestOption) (*GlobalAccountAlias, error) {
	var resp GlobalAccountAlias
	path := "/api/v1/global_accounts/" + globalAccountID + "/aliases/" + aliasID + "/submit_verification_code"
	err := s.doer.Do(ctx, "POST", path, req, &resp, opts...)
	return &resp, err
}

// ListGlobalAccountMandates lists mandates of a global account.
// ListGlobalAccountMandates 列出全球账户的直接借记授权。
// 官方文档: https://www.airwallex.com/docs/api/core_resources/global_accounts/mandates.md
func (s *Service) ListGlobalAccountMandates(ctx context.Context, globalAccountID string, opts ...sdk.RequestOption) (*sdk.ListResult[GlobalAccountMandate], error) {
	var resp sdk.ListResult[GlobalAccountMandate]
	path := "/api/v1/global_accounts/" + globalAccountID + "/mandates"
	err := s.doer.Do(ctx, "GET", path, nil, &resp, opts...)
	return &resp, err
}

// GetGlobalAccountMandate retrieves a mandate of a global account.
// GetGlobalAccountMandate 查询全球账户的单个直接借记授权。
// 官方文档: https://www.airwallex.com/docs/api/core_resources/global_accounts/retrieve_mandates.md
func (s *Service) GetGlobalAccountMandate(ctx context.Context, globalAccountID, mandateID string, opts ...sdk.RequestOption) (*GlobalAccountMandate, error) {
	var resp GlobalAccountMandate
	path := "/api/v1/global_accounts/" + globalAccountID + "/mandates/" + mandateID
	err := s.doer.Do(ctx, "GET", path, nil, &resp, opts...)
	return &resp, err
}

// CancelGlobalAccountMandate cancels a mandate of a global account.
// CancelGlobalAccountMandate 取消全球账户的直接借记授权（返回布尔结果）。
// 官方文档: https://www.airwallex.com/docs/api/core_resources/global_accounts/cancel_mandates.md
func (s *Service) CancelGlobalAccountMandate(ctx context.Context, globalAccountID, mandateID string, opts ...sdk.RequestOption) (bool, error) {
	var resp bool
	path := "/api/v1/global_accounts/" + globalAccountID + "/mandates/" + mandateID + "/cancel"
	err := s.doer.Do(ctx, "POST", path, nil, &resp, opts...)
	return resp, err
}

// GenerateGlobalAccountStatementLetter generates a statement letter for a global account.
// GenerateGlobalAccountStatementLetter 生成全球账户流水证明函（返回文件内容字符串）。
// 官方文档: https://www.airwallex.com/docs/api/core_resources/global_accounts/generate_statement_letter.md
func (s *Service) GenerateGlobalAccountStatementLetter(ctx context.Context, id string, req *GenerateStatementLetterRequest, opts ...sdk.RequestOption) (string, error) {
	var resp string
	path := "/api/v1/global_accounts/" + id + "/generate_statement_letter"
	err := s.doer.Do(ctx, "POST", path, req, &resp, opts...)
	return resp, err
}

// ListGlobalAccounts lists global accounts.
// 官方文档: https://www.airwallex.com/docs/api/core_resources/global_accounts/list.md
// ListGlobalAccounts 列出全球账户。
func (s *Service) ListGlobalAccounts(ctx context.Context, opts ...sdk.RequestOption) (*sdk.ListResult[GlobalAccount], error) {
	var resp sdk.ListResult[GlobalAccount]
	err := s.doer.Do(ctx, "GET", "/api/v1/global_accounts", nil, &resp, opts...)
	return &resp, err
}

// UpdateGlobalAccount updates a global account.
// 官方文档: https://www.airwallex.com/docs/api/core_resources/global_accounts/update.md
// UpdateGlobalAccount 更新全球账户。
func (s *Service) UpdateGlobalAccount(ctx context.Context, id string, req *UpdateGlobalAccountRequest, opts ...sdk.RequestOption) (*GlobalAccount, error) {
	var resp GlobalAccount
	err := s.doer.Do(ctx, "POST", "/api/v1/global_accounts/"+id+"/update", req, &resp, opts...)
	return &resp, err
}

// DeleteGlobalAccount closes a global account.
// 官方文档: https://www.airwallex.com/docs/api/core_resources/global_accounts/close.md
// DeleteGlobalAccount 关闭全球账户。
func (s *Service) DeleteGlobalAccount(ctx context.Context, id string, opts ...sdk.RequestOption) (*GlobalAccount, error) {
	var resp GlobalAccount
	err := s.doer.Do(ctx, "POST", "/api/v1/global_accounts/"+id+"/close", nil, &resp, opts...)
	return &resp, err
}

// GlobalAccountTransaction represents a global account transaction record.
// GlobalAccountTransaction 全球账户交易记录。
type GlobalAccountTransaction struct {
	// Amount is the transaction amount. Required.
	// Amount 交易金额。必填。
	Amount float64 `json:"amount"`
	// CreateTime is the transaction creation time. Optional.
	// CreateTime 交易创建时间。可选。
	CreateTime string `json:"create_time,omitempty"`
	// Currency is the transaction currency code. Required.
	// Currency 交易货币代码。必填。
	Currency string `json:"currency"`
	// Description is the transaction description. Optional.
	// Description 交易描述。可选。
	Description string `json:"description,omitempty"`
	// FeeAmount is the fee amount. Optional.
	// FeeAmount 手续费金额。可选。
	FeeAmount float64 `json:"fee_amount,omitempty"`
	// FeeCurrency is the fee currency code. Optional.
	// FeeCurrency 手续费货币代码。可选。
	FeeCurrency string `json:"fee_currency,omitempty"`
	// ID is the unique transaction identifier. Optional.
	// ID 交易唯一标识符。可选。
	ID string `json:"id,omitempty"`
	// PayerCountry is the payer country code. Optional.
	// PayerCountry 付款人国家代码。可选。
	PayerCountry string `json:"payer_country,omitempty"`
	// PayerName is the payer name. Optional.
	// PayerName 付款人名称。可选。
	PayerName string `json:"payer_name,omitempty"`
	// Status is the transaction status. Optional.
	// Status 交易状态。可选。
	Status string `json:"status,omitempty"`
	// Type is the transaction type. Optional.
	// Type 交易类型。可选。
	Type string `json:"type,omitempty"`
}

// GetGlobalAccountTransactionsRequest represents the request to query global account transactions.
// GetGlobalAccountTransactionsRequest 查询全球账户交易请求。
type GetGlobalAccountTransactionsRequest struct {
	// FromCreatedAt is the start creation time (ISO8601). Optional.
	// FromCreatedAt 创建时间起始（ISO8601）。可选。
	FromCreatedAt string `json:"from_created_at,omitempty"`
	// PageNum is the page number, starting from 0. Optional.
	// PageNum 页码，从0开始。可选。
	PageNum int32 `json:"page_num,omitempty"`
	// PageSize is the number of items per page. Optional.
	// PageSize 每页数量。可选。
	PageSize int32 `json:"page_size,omitempty"`
	// ToCreatedAt is the end creation time (ISO8601). Optional.
	// ToCreatedAt 创建时间截止（ISO8601）。可选。
	ToCreatedAt string `json:"to_created_at,omitempty"`
}

// GetGlobalAccountTransactions retrieves global account transaction records.
// 官方文档: https://www.airwallex.com/docs/api/core_resources/global_accounts/transactions.md
// GetGlobalAccountTransactions 获取全球账户交易记录。
func (s *Service) GetGlobalAccountTransactions(ctx context.Context, id string, req *GetGlobalAccountTransactionsRequest, opts ...sdk.RequestOption) (*sdk.ListResult[GlobalAccountTransaction], error) {
	var resp sdk.ListResult[GlobalAccountTransaction]
	err := s.doer.Do(ctx, "GET", "/api/v1/global_accounts/"+id+"/transactions", req, &resp, opts...)
	return &resp, err
}
