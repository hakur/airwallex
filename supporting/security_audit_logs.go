package supporting

import (
	"context"
	"net/url"
	"strconv"

	"github.com/hakur/airwallex/sdk"
)

// SecurityAuditLog 表示安全审计日志条目。
type SecurityAuditLog struct {
	// AccountID 账户唯一标识符。可选。
	AccountID string `json:"account_id,omitempty"`
	// EventDetails 事件详情（动作、主体、结果等）。可选。
	EventDetails map[string]any `json:"event_details,omitempty"`
	// EventTime 事件发生时间。可选。
	EventTime string `json:"event_time,omitempty"`
	// ID 日志唯一标识符。可选。
	ID string `json:"id,omitempty"`
	// Type 事件类型。可选。
	Type string `json:"type,omitempty"`
}

// ListSecurityAuditLogsRequest 安全审计日志查询参数。
type ListSecurityAuditLogsRequest struct {
	// EndEventTime 事件时间区间结束。可选。
	EndEventTime string `json:"-"`
	// FromEventTime 事件时间区间起始。可选。
	FromEventTime string `json:"-"`
	// Page 分页游标。可选。
	Page string `json:"-"`
	// PageSize 每页数量。可选。
	PageSize int32 `json:"-"`
}

// ListSecurityAuditLogs lists security audit logs.
// ListSecurityAuditLogs 查询安全审计日志。
// 官方文档: https://www.airwallex.com/docs/api/security/activity_log/security_audit_logs.md
func (s *Service) ListSecurityAuditLogs(ctx context.Context, req *ListSecurityAuditLogsRequest, opts ...sdk.RequestOption) (*sdk.ListResult[SecurityAuditLog], error) {
	path := "/api/v1/audit_log/security_audit_logs"
	if req != nil {
		q := url.Values{}
		if req.EndEventTime != "" {
			q.Set("end_event_time", req.EndEventTime)
		}
		if req.FromEventTime != "" {
			q.Set("from_event_time", req.FromEventTime)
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
	var resp sdk.ListResult[SecurityAuditLog]
	err := s.doer.Do(ctx, "GET", path, nil, &resp, opts...)
	return &resp, err
}
