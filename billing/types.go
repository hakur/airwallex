package billing

// Address represents a physical address.
// Address 地址。
type Address struct {
	// City 城市。可选。
	City string `json:"city,omitempty"`
	// CountryCode 国家代码。必填。
	CountryCode string `json:"country_code"`
	// Postcode 邮政编码。可选。
	Postcode string `json:"postcode,omitempty"`
	// State 州/省。可选。
	State string `json:"state,omitempty"`
	// Street 街道。可选。
	Street string `json:"street,omitempty"`
}

// Recurring represents recurring configuration.
// Recurring 周期性配置。
type Recurring struct {
	// Period 周期数。必填。
	Period int32 `json:"period"`
	// PeriodUnit 周期单位。必填。
	PeriodUnit PeriodUnit `json:"period_unit"`
}

// Duration represents a time duration.
// Duration 持续时间。
type Duration struct {
	// Period is the number of periods. Required.
	// Period 周期数。必填。
	Period int32 `json:"period"`
	// PeriodUnit 周期单位。必填。
	PeriodUnit PeriodUnit `json:"period_unit"`
}

// PaymentOptions represents payment configuration options.
// PaymentOptions 支付选项。
type PaymentOptions struct {
	// PaymentMethodTypes 支付方式类型列表。可选。
	PaymentMethodTypes []string `json:"payment_method_types,omitempty"`
	// PaymentMethodSave 支付方式保存配置。可选。
	PaymentMethodSave *PaymentMethodSaveOptions `json:"payment_method_save,omitempty"`
}

// CouponRef represents a coupon reference.
// CouponRef 优惠券引用。
type CouponRef struct {
	// ID 唯一标识符。必填。
	ID string `json:"id"`
}

// DiscountInput represents a discount input for requests.
// DiscountInput 折扣请求输入。
type DiscountInput struct {
	// Coupon 优惠券引用。必填。
	Coupon *CouponRef `json:"coupon"`
	// Type 折扣类型。必填。
	Type DiscountType `json:"type"`
}

// Discount represents a discount in responses.
// Discount 折扣（响应）。
type Discount struct {
	// AmountOff 固定金额减免。可选。
	AmountOff float64 `json:"amount_off,omitempty"`
	// AppliedTo 应用对象。必填。
	AppliedTo DiscountAppliedTo `json:"applied_to"`
	// AppliedToID 应用对象唯一标识符。必填。
	AppliedToID string `json:"applied_to_id"`
	// BillingCustomerID 账单客户唯一标识符。必填。
	BillingCustomerID string `json:"billing_customer_id"`
	// CheckoutID 结账唯一标识符。可选。
	CheckoutID string `json:"checkout_id,omitempty"`
	// CreatedAt 创建时间。必填。
	CreatedAt string `json:"created_at"`
	// Currency 货币代码。可选。
	Currency string `json:"currency,omitempty"`
	// DiscountModel 折扣模型。必填。
	DiscountModel DiscountModel `json:"discount_model"`
	// Duration 持续时间。可选。
	Duration *Duration `json:"duration,omitempty"`
	// DurationType 持续时间类型。必填。
	DurationType DiscountDurationType `json:"duration_type"`
	// EndsAt 结束时间。可选。
	EndsAt string `json:"ends_at,omitempty"`
	// ID 唯一标识符。必填。
	ID string `json:"id"`
	// Name 名称。必填。
	Name string `json:"name"`
	// PercentageOff 百分比减免。可选。
	PercentageOff float64 `json:"percentage_off,omitempty"`
	// Source 折扣来源。必填。
	Source DiscountSource `json:"source"`
	// SourceID 来源唯一标识符。可选。
	SourceID string `json:"source_id,omitempty"`
	// StartsAt 开始时间。必填。
	StartsAt string `json:"starts_at"`
	// UpdatedAt 更新时间。必填。
	UpdatedAt string `json:"updated_at"`
}

// DiscountAmount represents a discount amount.
// DiscountAmount 折扣金额。
type DiscountAmount struct {
	// Amount 金额。必填。
	Amount float64 `json:"amount"`
	// AppliedDiscountID 已应用折扣唯一标识符。必填。
	AppliedDiscountID string `json:"applied_discount_id"`
}

// DefaultInvoiceTemplate represents a default invoice template.
// DefaultInvoiceTemplate 默认发票模板。
type DefaultInvoiceTemplate struct {
	// InvoiceMemo 发票备注。可选。
	InvoiceMemo string `json:"invoice_memo,omitempty"`
}

// PriceTier represents a pricing tier.
// PriceTier 价格层级。
type PriceTier struct {
	// Level 层级序号（从 1 起）。必填。
	Level int32 `json:"level"`
	// FlatAmount 固定金额。可选。
	FlatAmount float64 `json:"flat_amount,omitempty"`
	// Lot 批量计费分组。可选。
	Lot *Lot `json:"lot,omitempty"`
	// UnitAmount 单价。可选。
	UnitAmount float64 `json:"unit_amount,omitempty"`
	// UnitDescription 计费单位描述。可选。
	UnitDescription string `json:"unit_description,omitempty"`
	// UpperBound 上限。可选。
	UpperBound float64 `json:"upper_bound,omitempty"`
}

// PaymentMethodSaveOptions represents settings for saving a payment method for future use.
// PaymentMethodSaveOptions 保存支付方式供后续使用的配置。
type PaymentMethodSaveOptions struct {
	// Mode 保存模式（ENABLED/DISABLED/COLLECT_CONSENT）。可选。
	Mode string `json:"mode,omitempty"`
	// NextTriggeredBy 后续支付触发方（MERCHANT/CUSTOMER）。可选。
	NextTriggeredBy string `json:"next_triggered_by,omitempty"`
}

// PageResponse represents a pagination response.
// PageResponse 分页响应。
type PageResponse struct {
	// PageAfter 下一页游标。可选。
	PageAfter string `json:"page_after,omitempty"`
	// PageBefore 上一页游标。可选。
	PageBefore string `json:"page_before,omitempty"`
}

// ListResult is a generic list response wrapper for the Billing domain.
// Uses cursor-based pagination (page_before / page_after).
// ListResult 是 Billing 领域的泛型列表响应包装器。
// 适用于采用 cursor 分页（page_before / page_after）的 Billing API。
type ListResult[T any] struct {
	Items      []T    `json:"items"`
	PageBefore string `json:"page_before,omitempty"`
	PageAfter  string `json:"page_after,omitempty"`
	TotalCount int    `json:"total_count"`
}

// BillingCustomerSnapshot 账单客户快照（发票/结账响应内嵌）。
type BillingCustomerSnapshot struct {
	// Address 地址。可选。
	Address *Address `json:"address,omitempty"`
	// Email 电子邮箱。可选。
	Email string `json:"email,omitempty"`
	// Name 名称。可选。
	Name string `json:"name,omitempty"`
	// PhoneNumber 电话号码。可选。
	PhoneNumber string `json:"phone_number,omitempty"`
	// TaxIdentificationNumber 税务识别号。可选。
	TaxIdentificationNumber string `json:"tax_identification_number,omitempty"`
	// Type 客户类型。可选。
	Type CustomerType `json:"type,omitempty"`
}

// HostedCompletionPage 托管完成页配置。
type HostedCompletionPage struct {
	// Display 是否展示托管完成页。必填。
	Display bool `json:"display"`
}

// UIOptions UI 配置（托管页/数字发票页主题）。
type UIOptions struct {
	// ThemeID 主题唯一标识符。可选。
	ThemeID string `json:"theme_id,omitempty"`
}

// TaxBreakdownComponent 税务明细组件。
type TaxBreakdownComponent struct {
	// Name 税务组件显示名。必填。
	Name string `json:"name"`
	// TaxAmount 税额。必填。
	TaxAmount float64 `json:"tax_amount"`
	// TaxPercent 税率百分比。必填。
	TaxPercent float64 `json:"tax_percent"`
	// TaxableAmount 应税小计金额。必填。
	TaxableAmount float64 `json:"taxable_amount"`
}

// LineItemTier 行项目价格层级（price_tier / rate_card_item_tier 共用结构）。
type LineItemTier struct {
	// Level 层级序号（从 1 起）。必填。
	Level int32 `json:"level"`
	// FlatAmount 固定金额。可选。
	FlatAmount float64 `json:"flat_amount,omitempty"`
	// LowerBound 数量下限（含）。可选。
	LowerBound float64 `json:"lower_bound,omitempty"`
	// UnitAmount 单价。可选。
	UnitAmount float64 `json:"unit_amount,omitempty"`
	// UpperBound 数量上限（不含，末层为空）。可选。
	UpperBound float64 `json:"upper_bound,omitempty"`
}

// Lot 批量计费分组定义（按 lot 计费时的数量分组）。
type Lot struct {
	// RoundingMode 取整方式，仅支持 UP。必填。
	RoundingMode string `json:"rounding_mode"`
	// Size 单个 lot 的数量。必填。
	Size int32 `json:"size"`
}

// RateCardItemTier 价目表项价格层级。
type RateCardItemTier struct {
	// Level 层级序号（从 1 起）。必填。
	Level int32 `json:"level"`
	// FlatAmount 固定金额。可选。
	FlatAmount float64 `json:"flat_amount,omitempty"`
	// Lot 批量计费分组。可选。
	Lot *Lot `json:"lot,omitempty"`
	// UnitAmount 单价。可选。
	UnitAmount float64 `json:"unit_amount,omitempty"`
	// UnitDescription 计费单位描述。可选。
	UnitDescription string `json:"unit_description,omitempty"`
	// UpperBound 数量上限（不含，末层留空）。可选。
	UpperBound float64 `json:"upper_bound,omitempty"`
}

// RateCardItem 价目表项（发票行项内嵌）。
type RateCardItem struct {
	// CreatedAt 创建时间。必填。
	CreatedAt string `json:"created_at"`
	// DimensionValues 维度取值（键须属于价目表版本的 dimension_keys 子集）。必填。
	DimensionValues map[string]string `json:"dimension_values"`
	// ID 唯一标识符。必填。
	ID string `json:"id"`
	// PricingModel 定价模型。必填。
	PricingModel PricingModel `json:"pricing_model"`
	// RateCardID 所属价目表唯一标识符。必填。
	RateCardID string `json:"rate_card_id"`
	// Lot 批量计费分组。可选。
	Lot *Lot `json:"lot,omitempty"`
	// Tiers 价格层级列表（VOLUME/GRADUATED 时存在）。可选。
	Tiers []RateCardItemTier `json:"tiers,omitempty"`
	// UnitAmount 单价（PER_UNIT 时存在）。可选。
	UnitAmount float64 `json:"unit_amount,omitempty"`
	// UnitDescription 计费单位描述。可选。
	UnitDescription string `json:"unit_description,omitempty"`
}

// RateCardSummary 价目表摘要（订阅项 rate_card_version 内嵌）。
type RateCardSummary struct {
	// Active 是否可购买。必填。
	Active bool `json:"active"`
	// CreatedAt 创建时间。必填。
	CreatedAt string `json:"created_at"`
	// Currency 货币代码（3 字母 ISO-4217）。必填。
	Currency string `json:"currency"`
	// ID 唯一标识符。必填。
	ID string `json:"id"`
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
	// UpdatedAt 更新时间。必填。
	UpdatedAt string `json:"updated_at"`
	// Description 描述。可选。
	Description string `json:"description,omitempty"`
	// Metadata 元数据。可选。
	Metadata map[string]string `json:"metadata,omitempty"`
}

// RateCardVersionRef 价目表版本（订阅项内嵌）。
type RateCardVersionRef struct {
	// CreatedAt 创建时间。必填。
	CreatedAt string `json:"created_at"`
	// DimensionKeys 维度键列表（对旧版本只增不减）。必填。
	DimensionKeys []string `json:"dimension_keys"`
	// RateCard 所属价目表。必填。
	RateCard *RateCardSummary `json:"rate_card"`
	// RateCardID 所属价目表唯一标识符。必填。
	RateCardID string `json:"rate_card_id"`
	// Version 版本号（从 1 起）。必填。
	Version int32 `json:"version"`
}

// BankTransferMerchantAddress 银行转账收款方注册地址（SWIFT 汇款用）。
type BankTransferMerchantAddress struct {
	// CountryCode 国家代码（ISO 3166-1 两字母）。必填。
	CountryCode string `json:"country_code"`
	// Postcode 邮政编码。可选。
	Postcode string `json:"postcode,omitempty"`
	// State 州/省。可选。
	State string `json:"state,omitempty"`
	// StreetAddress 街道地址行。可选。
	StreetAddress []string `json:"street_address,omitempty"`
	// Suburb 城市。可选。
	Suburb string `json:"suburb,omitempty"`
}

// BankTransferInstructions 银行转账付款说明（发票响应内嵌）。
type BankTransferInstructions struct {
	// AccountName 收款账户户名。必填。
	AccountName string `json:"account_name"`
	// Currency 收款账户币种（3 字母 ISO-4217）。必填。
	Currency string `json:"currency"`
	// AccountCategory 账户类别（CHECKING/SAVINGS/BUSINESS）。可选。
	AccountCategory string `json:"account_category,omitempty"`
	// AccountNumber 银行账号。可选。
	AccountNumber string `json:"account_number,omitempty"`
	// BankCode 银行代码（新加坡/香港等市场）。可选。
	BankCode string `json:"bank_code,omitempty"`
	// BankName 金融机构名称。可选。
	BankName string `json:"bank_name,omitempty"`
	// BranchCode 支行代码。可选。
	BranchCode string `json:"branch_code,omitempty"`
	// BSBNumber 澳大利亚 BSB 号。可选。
	BSBNumber string `json:"bsb_number,omitempty"`
	// ChargeType 手续费承担方（SWIFT 时为 OUR）。可选。
	ChargeType string `json:"charge_type,omitempty"`
	// IBAN IBAN 号。可选。
	IBAN string `json:"iban,omitempty"`
	// InstitutionNumber 加拿大机构号。可选。
	InstitutionNumber string `json:"institution_number,omitempty"`
	// MerchantAddress 收款方注册地址（SWIFT 时返回）。可选。
	MerchantAddress *BankTransferMerchantAddress `json:"merchant_address,omitempty"`
	// Reference 付款附言（发票 finalized 后可用）。可选。
	Reference string `json:"reference,omitempty"`
	// RoutingNumber 美国路由号码。可选。
	RoutingNumber string `json:"routing_number,omitempty"`
	// SortCode 英国排序代码。可选。
	SortCode string `json:"sort_code,omitempty"`
	// SWIFTCode SWIFT/BIC 码。可选。
	SWIFTCode string `json:"swift_code,omitempty"`
	// TransitNumber 加拿大转账号。可选。
	TransitNumber string `json:"transit_number,omitempty"`
}

// CustomerType represents a billing customer type.
// CustomerType 客户类型。
type CustomerType = string

const (
	// CustomerTypeBusiness 企业客户。
	CustomerTypeBusiness CustomerType = "BUSINESS"
	// CustomerTypeIndividual 个人客户。
	CustomerTypeIndividual CustomerType = "INDIVIDUAL"
)

// CollectionMethod represents a collection method for payments.
// CollectionMethod 收款方式。
type CollectionMethod = string

const (
	// CollectionMethodAutoCharge 自动扣款。
	CollectionMethodAutoCharge CollectionMethod = "AUTO_CHARGE"
	// CollectionMethodChargeOnCheckout 结账时扣款。
	CollectionMethodChargeOnCheckout CollectionMethod = "CHARGE_ON_CHECKOUT"
	// CollectionMethodOutOfBand 外部扣款。
	CollectionMethodOutOfBand CollectionMethod = "OUT_OF_BAND"
)

// BillingType represents a billing type (in advance or in arrears).
// BillingType 账单类型。
type BillingType = string

const (
	// BillingTypeInAdvance 预付费。
	BillingTypeInAdvance BillingType = "IN_ADVANCE"
	// BillingTypeInArrears 后付费。
	BillingTypeInArrears BillingType = "IN_ARREARS"
)

// PricingModel represents a pricing model.
// PricingModel 定价模型。
type PricingModel = string

const (
	// PricingModelFlat 固定价格。
	PricingModelFlat PricingModel = "FLAT"
	// PricingModelPerUnit 按单位计费。
	PricingModelPerUnit PricingModel = "PER_UNIT"
	// PricingModelVolume 阶梯价格。
	PricingModelVolume PricingModel = "VOLUME"
	// PricingModelGraduated 梯度价格。
	PricingModelGraduated PricingModel = "GRADUATED"
)

// PriceType represents a price type (one-off or recurring).
// PriceType 价格类型。
type PriceType = string

const (
	// PriceTypeOneOff 一次性。
	PriceTypeOneOff PriceType = "ONE_OFF"
	// PriceTypeRecurring 周期性。
	PriceTypeRecurring PriceType = "RECURRING"
)

// PeriodUnit represents a period unit type.
// PeriodUnit 周期单位。
type PeriodUnit = string

const (
	// PeriodUnitDay represents day unit.
	// PeriodUnitDay 天。
	PeriodUnitDay PeriodUnit = "DAY"
	// PeriodUnitWeek represents week unit.
	// PeriodUnitWeek 周。
	PeriodUnitWeek PeriodUnit = "WEEK"
	// PeriodUnitMonth represents month unit.
	// PeriodUnitMonth 月。
	PeriodUnitMonth PeriodUnit = "MONTH"
	// PeriodUnitYear represents year unit.
	// PeriodUnitYear 年。
	PeriodUnitYear PeriodUnit = "YEAR"
)

// SubscriptionStatus represents a subscription status.
// SubscriptionStatus 订阅状态。
type SubscriptionStatus = string

const (
	// SubscriptionStatusPending 待处理。
	SubscriptionStatusPending SubscriptionStatus = "PENDING"
	// SubscriptionStatusInTrial 试用中。
	SubscriptionStatusInTrial SubscriptionStatus = "IN_TRIAL"
	// SubscriptionStatusActive 活跃。
	SubscriptionStatusActive SubscriptionStatus = "ACTIVE"
	// SubscriptionStatusUnpaid 未支付。
	SubscriptionStatusUnpaid SubscriptionStatus = "UNPAID"
	// SubscriptionStatusCancelled 已取消。
	SubscriptionStatusCancelled SubscriptionStatus = "CANCELLED"
)

// InvoiceStatus represents an invoice status.
// InvoiceStatus 发票状态。
type InvoiceStatus = string

const (
	// InvoiceStatusDraft 草稿。
	InvoiceStatusDraft InvoiceStatus = "DRAFT"
	// InvoiceStatusFinalized 已完成。
	InvoiceStatusFinalized InvoiceStatus = "FINALIZED"
	// InvoiceStatusVoided 已作废。
	InvoiceStatusVoided InvoiceStatus = "VOIDED"
)

// PaymentStatus represents a payment status.
// PaymentStatus 支付状态。
type PaymentStatus = string

const (
	// PaymentStatusUnpaid 未支付。
	PaymentStatusUnpaid PaymentStatus = "UNPAID"
	// PaymentStatusPaid 已支付。
	PaymentStatusPaid PaymentStatus = "PAID"
)

// DiscountModel represents a discount model type.
// DiscountModel 折扣模型。
type DiscountModel = string

const (
	// DiscountModelFlat 固定金额。
	DiscountModelFlat DiscountModel = "FLAT"
	// DiscountModelPercentage 百分比。
	DiscountModelPercentage DiscountModel = "PERCENTAGE"
)

// DiscountAppliedTo represents the target type of a discount.
// DiscountAppliedTo 折扣应用对象。
type DiscountAppliedTo = string

const (
	// DiscountAppliedToSubscription 订阅。
	DiscountAppliedToSubscription DiscountAppliedTo = "SUBSCRIPTION"
	// DiscountAppliedToSubscriptionItem 订阅项。
	DiscountAppliedToSubscriptionItem DiscountAppliedTo = "SUBSCRIPTION_ITEM"
	// DiscountAppliedToInvoice 发票。
	DiscountAppliedToInvoice DiscountAppliedTo = "INVOICE"
	// DiscountAppliedToInvoiceLineItem 发票行项。
	DiscountAppliedToInvoiceLineItem DiscountAppliedTo = "INVOICE_LINE_ITEM"
)

// DiscountDurationType represents the duration type of a discount.
// DiscountDurationType 折扣持续时间类型。
type DiscountDurationType = string

const (
	// DiscountDurationTypeOnce 一次。
	DiscountDurationTypeOnce DiscountDurationType = "ONCE"
	// DiscountDurationTypeCustom 自定义。
	DiscountDurationTypeCustom DiscountDurationType = "CUSTOM"
	// DiscountDurationTypeIndefinitely 无限期。
	DiscountDurationTypeIndefinitely DiscountDurationType = "INDEFINITELY"
)

// DiscountSource represents a discount source.
// DiscountSource 折扣来源。
type DiscountSource = string

const (
	// DiscountSourceCoupon 优惠券。
	DiscountSourceCoupon DiscountSource = "COUPON"
)

// DiscountType represents the acquisition method of a discount.
// DiscountType 折扣获取方式。
type DiscountType = string

const (
	// DiscountTypeCoupon 优惠券。
	DiscountTypeCoupon DiscountType = "COUPON"
)

// ProrationBehavior represents the proration behavior for refunds.
// ProrationBehavior 按比例退款行为。
type ProrationBehavior = string

const (
	// ProrationBehaviorAll 全部。
	ProrationBehaviorAll ProrationBehavior = "ALL"
	// ProrationBehaviorProrated 按比例。
	ProrationBehaviorProrated ProrationBehavior = "PRORATED"
	// ProrationBehaviorNone 无。
	ProrationBehaviorNone ProrationBehavior = "NONE"
)

// BillingAction represents the billing action when updating a subscription.
// BillingAction 更新订阅时的账单处理方式。
type BillingAction = string

const (
	// BillingActionDeferChargeAndKeepCycle defers charge and keeps the billing cycle.
	// BillingActionDeferChargeAndKeepCycle 延期扣款并保持周期。
	BillingActionDeferChargeAndKeepCycle BillingAction = "DEFER_CHARGE_AND_KEEP_CYCLE"
	// BillingActionImmediateChargeAndKeepCycle 立即扣款并保持周期。
	BillingActionImmediateChargeAndKeepCycle BillingAction = "IMMEDIATE_CHARGE_AND_KEEP_CYCLE"
	// BillingActionImmediateChargeAndResetCycle 立即扣款并重置周期。
	BillingActionImmediateChargeAndResetCycle BillingAction = "IMMEDIATE_CHARGE_AND_RESET_CYCLE"
)

// CheckoutMode represents a checkout mode.
// CheckoutMode 结账模式。
type CheckoutMode = string

const (
	// CheckoutModePayment 支付。
	CheckoutModePayment CheckoutMode = "PAYMENT"
	// CheckoutModeSubscription 订阅。
	CheckoutModeSubscription CheckoutMode = "SUBSCRIPTION"
	// CheckoutModeSetup 设置。
	CheckoutModeSetup CheckoutMode = "SETUP"
)

// CheckoutStatus represents a checkout status.
// CheckoutStatus 结账状态。
type CheckoutStatus = string

const (
	// CheckoutStatusActive 活跃。
	CheckoutStatusActive CheckoutStatus = "ACTIVE"
	// CheckoutStatusCompleted 已完成。
	CheckoutStatusCompleted CheckoutStatus = "COMPLETED"
	// CheckoutStatusCancelled 已取消。
	CheckoutStatusCancelled CheckoutStatus = "CANCELLED"
	// CheckoutStatusExpired 已过期。
	CheckoutStatusExpired CheckoutStatus = "EXPIRED"
)

// CheckoutTaxIDCollectionMode represents how the tax ID is collected during checkout.
// CheckoutTaxIDCollectionMode 结账页税号采集方式。
type CheckoutTaxIDCollectionMode = string

const (
	// CheckoutTaxIDDisabled 不采集税号。
	CheckoutTaxIDDisabled CheckoutTaxIDCollectionMode = "DISABLED"
	// CheckoutTaxIDOptionalIfSupported 支持的国家/地区选填采集。
	CheckoutTaxIDOptionalIfSupported CheckoutTaxIDCollectionMode = "OPTIONAL_IF_SUPPORTED"
	// CheckoutTaxIDRequiredIfSupported 支持的国家/地区必填采集。
	CheckoutTaxIDRequiredIfSupported CheckoutTaxIDCollectionMode = "REQUIRED_IF_SUPPORTED"
)

// CheckoutBillingAddressMode represents how the billing address is collected during checkout.
// CheckoutBillingAddressMode 结账页账单地址采集方式。
type CheckoutBillingAddressMode = string

const (
	// CheckoutBillingAddressAuto 必要时自动采集（默认值）。
	CheckoutBillingAddressAuto CheckoutBillingAddressMode = "AUTO"
	// CheckoutBillingAddressRequired 始终采集。
	CheckoutBillingAddressRequired CheckoutBillingAddressMode = "REQUIRED"
)

// AutomaticTaxStatus 表示自动税务状态（发票/订阅/结账共用）。
type AutomaticTaxStatus = string

const (
	// AutomaticTaxStatusApplied 已应用自动税务。
	AutomaticTaxStatusApplied AutomaticTaxStatus = "APPLIED"
	// AutomaticTaxStatusLocationNotSupported 客户所在地不支持自动计税。
	AutomaticTaxStatusLocationNotSupported AutomaticTaxStatus = "LOCATION_NOT_SUPPORTED"
	// AutomaticTaxStatusLocationNotRegistered 商户未在客户所在地注册税务。
	AutomaticTaxStatusLocationNotRegistered AutomaticTaxStatus = "LOCATION_NOT_REGISTERED_BY_MERCHANT"
	// AutomaticTaxStatusAddressIncomplete 客户地址不足以判定税务辖区。
	AutomaticTaxStatusAddressIncomplete AutomaticTaxStatus = "ADDRESS_INCOMPLETE"
	// AutomaticTaxStatusDisabled 自动税务未启用。
	AutomaticTaxStatusDisabled AutomaticTaxStatus = "DISABLED"
)

// AutomaticTaxEligibility 表示账单客户的自动税务资格。
type AutomaticTaxEligibility = string

const (
	// AutomaticTaxEligibilityEligible 符合自动计税条件。
	AutomaticTaxEligibilityEligible AutomaticTaxEligibility = "ELIGIBLE"
	// AutomaticTaxEligibilityLocationNotSupported 所在地不支持自动计税。
	AutomaticTaxEligibilityLocationNotSupported AutomaticTaxEligibility = "LOCATION_NOT_SUPPORTED"
	// AutomaticTaxEligibilityAddressIncomplete 地址信息不完整。
	AutomaticTaxEligibilityAddressIncomplete AutomaticTaxEligibility = "ADDRESS_INCOMPLETE"
)

// UIMode 表示结账页 UI 模式。
type UIMode = string

const (
	// UIModeHosted 官方托管页。
	UIModeHosted UIMode = "HOSTED"
	// UIModeEmbedded 嵌入式组件。
	UIModeEmbedded UIMode = "EMBEDDED"
	// UIModeElements 自定义 Elements。
	UIModeElements UIMode = "ELEMENTS"
)

// CreditNoteType represents a credit note type.
// CreditNoteType 贷项通知单类型。
type CreditNoteType = string

const (
	// CreditNoteTypeBeforePayment 支付前。
	CreditNoteTypeBeforePayment CreditNoteType = "BEFORE_PAYMENT"
	// CreditNoteTypeAfterPayment 支付后。
	CreditNoteTypeAfterPayment CreditNoteType = "AFTER_PAYMENT"
)

// CreditNoteReason represents a reason for a credit note.
// CreditNoteReason 贷项通知单原因。
type CreditNoteReason = string

const (
	// CreditNoteReasonProductReturn 产品退货。
	CreditNoteReasonProductReturn CreditNoteReason = "PRODUCT_RETURN"
	// CreditNoteReasonOrderChange 订单变更。
	CreditNoteReasonOrderChange CreditNoteReason = "ORDER_CHANGE"
	// CreditNoteReasonProductOrServiceUnsatisfactory 产品或服务不满意。
	CreditNoteReasonProductOrServiceUnsatisfactory CreditNoteReason = "PRODUCT_OR_SERVICE_UNSATISFACTORY"
	// CreditNoteReasonBillingError 账单错误。
	CreditNoteReasonBillingError CreditNoteReason = "BILLING_ERROR"
	// CreditNoteReasonGoodwillGesture 善意姿态。
	CreditNoteReasonGoodwillGesture CreditNoteReason = "GOODWILL_GESTURE"
	// CreditNoteReasonOther 其他。
	CreditNoteReasonOther CreditNoteReason = "OTHER"
)

// CreditNoteStatus represents a credit note status.
// CreditNoteStatus 贷项通知单状态。
type CreditNoteStatus = string

const (
	// CreditNoteStatusDraft 草稿。
	CreditNoteStatusDraft CreditNoteStatus = "DRAFT"
	// CreditNoteStatusFinalized 已完成。
	CreditNoteStatusFinalized CreditNoteStatus = "FINALIZED"
	// CreditNoteStatusVoided 已作废。
	CreditNoteStatusVoided CreditNoteStatus = "VOIDED"
)

// CreditNoteRefundStatus represents a credit note refund status.
// CreditNoteRefundStatus 贷项通知单退款状态。
type CreditNoteRefundStatus = string

const (
	// CreditNoteRefundStatusCreated 已创建。
	CreditNoteRefundStatusCreated CreditNoteRefundStatus = "CREATED"
	// CreditNoteRefundStatusSucceeded 已成功。
	CreditNoteRefundStatusSucceeded CreditNoteRefundStatus = "SUCCEEDED"
	// CreditNoteRefundStatusFailed 失败。
	CreditNoteRefundStatusFailed CreditNoteRefundStatus = "FAILED"
)

// MeterAggregationMethod represents a meter aggregation method.
// MeterAggregationMethod 计量器聚合方法。
type MeterAggregationMethod = string

const (
	// MeterAggregationMethodCount 计数。
	MeterAggregationMethodCount MeterAggregationMethod = "COUNT"
	// MeterAggregationMethodLast 最新值。
	MeterAggregationMethodLast MeterAggregationMethod = "LAST"
	// MeterAggregationMethodMax 最大值。
	MeterAggregationMethodMax MeterAggregationMethod = "MAX"
	// MeterAggregationMethodSum 求和。
	MeterAggregationMethodSum MeterAggregationMethod = "SUM"
	// MeterAggregationMethodUnique 唯一值。
	MeterAggregationMethodUnique MeterAggregationMethod = "UNIQUE"
)

// BillingTransactionStatus represents a billing transaction status.
// BillingTransactionStatus 交易状态。
type BillingTransactionStatus = string

const (
	// BillingTransactionStatusCreated 已创建。
	BillingTransactionStatusCreated BillingTransactionStatus = "CREATED"
	// BillingTransactionStatusSucceeded 已成功。
	BillingTransactionStatusSucceeded BillingTransactionStatus = "SUCCEEDED"
	// BillingTransactionStatusCancelled 已取消。
	BillingTransactionStatusCancelled BillingTransactionStatus = "CANCELLED"
	// BillingTransactionStatusFailed 失败。
	BillingTransactionStatusFailed BillingTransactionStatus = "FAILED"
)

// BillingTransactionType represents a billing transaction type.
// BillingTransactionType 交易类型。
type BillingTransactionType = string

const (
	// BillingTransactionTypePayment 支付。
	BillingTransactionTypePayment BillingTransactionType = "PAYMENT"
	// BillingTransactionTypeRefund 退款。
	BillingTransactionTypeRefund BillingTransactionType = "REFUND"
)

// listParams 用于构建 query string 的通用接口。
