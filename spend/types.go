package spend

// AccountingFieldType represents the type of an ERP accounting field selection.
// AccountingFieldType ERP 会计字段选择类型枚举。
type AccountingFieldType = string

const (
	// AccountingFieldTypeGeneralLedgerAccount 总账账户。
	AccountingFieldTypeGeneralLedgerAccount AccountingFieldType = "GENERAL_LEDGER_ACCOUNT"
	// AccountingFieldTypeTaxCode 税码。
	AccountingFieldTypeTaxCode AccountingFieldType = "TAX_CODE"
	// AccountingFieldTypeOther 自定义会计字段（ERP 中定义）。
	AccountingFieldTypeOther AccountingFieldType = "OTHER"
)

// AccountingFieldSelection represents an ERP accounting field selection.
// AccountingFieldSelection ERP 会计字段选择。
type AccountingFieldSelection struct {
	Type       string `json:"type"`
	Name       string `json:"name,omitempty"`
	ExternalID string `json:"external_id,omitempty"`
	Value      string `json:"value"`
	ValueLabel string `json:"value_label,omitempty"`
	// SourceID is the unique identifier of the selected GL account, tax code, or accounting field value. Optional.
	// SourceID 选中的总账账户/税码/会计字段值编号（2026-08-21 版新增）。可选。
	SourceID string `json:"source_id,omitempty"`
}

// Comment represents a comment.
// Comment 评论。
type Comment struct {
	Content   string `json:"content"`
	CreatedBy string `json:"created_by,omitempty"`
	CreatedAt string `json:"created_at"`
}

// Address represents an address.
// Address 地址。
type Address struct {
	StreetAddress string `json:"street_address,omitempty"`
	City          string `json:"city,omitempty"`
	State         string `json:"state,omitempty"`
	Postcode      string `json:"postcode,omitempty"`
	CountryCode   string `json:"country_code,omitempty"`
}
