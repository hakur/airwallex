package risk

import (
	"context"

	"github.com/hakur/airwallex/sdk"
)

// RiskReport 表示风控报表（按日期区间生成的交易风险分析文件）。
type RiskReport struct {
	// ID 唯一标识符。必填。
	ID string `json:"id"`
	// Status 报表生成状态。必填。
	Status string `json:"status"`
	// StartDate 报表起始日期。可选。
	StartDate string `json:"start_date,omitempty"`
	// EndDate 报表截止日期。可选。
	EndDate string `json:"end_date,omitempty"`
	// Type 报表类型。可选。
	Type string `json:"type,omitempty"`
	// FailureReason 生成失败原因。可选。
	FailureReason string `json:"failure_reason,omitempty"`
	// File 报表文件信息（下载地址等）。可选。
	File map[string]any `json:"file,omitempty"`
}

// GenerateRiskReportRequest 生成风控报表请求。
type GenerateRiskReportRequest struct {
	// EndDate 报表截止日期（date 格式）。必填。
	EndDate string `json:"end_date"`
	// StartDate 报表起始日期（date 格式）。必填。
	StartDate string `json:"start_date"`
	// Type 报表类型。必填。
	// 实测取值（2026-11-22 沙箱）：`PAYMENT_FRAUD_REPORT`（文档未列出枚举，其他值返回 invalid_request）。
	Type string `json:"type"`
}

// GenerateRiskReport generates a risk report.
// GenerateRiskReport 生成风控报表。
// 官方文档: https://www.airwallex.com/docs/api/risk/risk_reports/generate.md
func (s *Service) GenerateRiskReport(ctx context.Context, req *GenerateRiskReportRequest, opts ...sdk.RequestOption) (*RiskReport, error) {
	var resp RiskReport
	err := s.doer.Do(ctx, "POST", "/api/v1/risk/risk_reports/generate", req, &resp, opts...)
	return &resp, err
}

// GetRiskReport retrieves a risk report by ID.
// GetRiskReport 根据 ID 查询风控报表。
// 官方文档: https://www.airwallex.com/docs/api/risk/risk_reports/retrieve.md
func (s *Service) GetRiskReport(ctx context.Context, id string, opts ...sdk.RequestOption) (*RiskReport, error) {
	var resp RiskReport
	err := s.doer.Do(ctx, "GET", "/api/v1/risk/risk_reports/"+id, nil, &resp, opts...)
	return &resp, err
}
