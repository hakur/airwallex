package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"time"

	"github.com/hakur/airwallex"
	"github.com/hakur/airwallex/billing"
	"github.com/hakur/airwallex/sdk"
)

// main 演示计量计费完整链路：计量器 → 用量事件 → 汇总查询。
// 前置依赖：账号开通 Billing Meter/UsageEvent 能力（沙箱未开通时返回 unauthorized），
// 因此该链路放在示例而非单元测试。
func main() {
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stdout, nil)))

	client, err := airwallex.NewFromEnv(sdk.ResolveEnvPath(), sdk.WithBaseURL(sdk.SandboxURL))
	if err != nil {
		slog.Error("创建客户端失败", "error", err)
		os.Exit(1)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	svc := client.Billing()

	// 创建计量器
	meter, err := svc.CreateMeter(ctx, &billing.CreateMeterRequest{
		RequestID:         "meter-req-" + fmt.Sprintf("%d", time.Now().UnixNano()),
		Name:              "Demo Meter",
		EventName:         "api_request",
		AggregationMethod: billing.MeterAggregationMethodCount,
	})
	if err != nil {
		if sdk.IsUnauthorized(err) {
			slog.Warn("无权创建计量器（需要 Billing Meter 能力）", "error", err)
		} else {
			slog.Error("创建计量器失败", "error", err)
		}
		return
	}
	slog.Info("计量器已创建", "id", meter.ID, "event_name", meter.EventName)

	if updated, err := svc.UpdateMeter(ctx, meter.ID, &billing.UpdateMeterRequest{Name: "Demo Meter v2"}); err != nil {
		slog.Warn("更新计量器失败", "error", err)
	} else {
		slog.Info("计量器已更新", "id", updated.ID, "name", updated.Name)
	}

	// 创建计费客户并摄入用量事件
	cus, err := svc.CreateBillingCustomer(ctx, &billing.CreateBillingCustomerRequest{
		RequestID: "bcus-req-" + fmt.Sprintf("%d", time.Now().UnixNano()),
		Email:     "metering-demo@example.com",
		Name:      "Metering Demo Customer",
	})
	if err != nil {
		slog.Error("创建计费客户失败", "error", err)
		return
	}
	event, err := svc.IngestUsageEvent(ctx, &billing.IngestUsageEventRequest{
		BillingCustomerID: cus.ID,
		EventName:         "api_request",
		MerchantEventID:   "evt-" + fmt.Sprintf("%d", time.Now().UnixNano()),
		Properties:        map[string]any{"count": 1},
	})
	if err != nil {
		slog.Error("摄入用量事件失败", "error", err)
		return
	}
	slog.Info("用量事件已摄入", "merchant_event_id", event.MerchantEventID)

	if err := svc.BatchIngestUsageEvents(ctx, &billing.BatchIngestUsageEventsRequest{
		Events: []billing.BatchUsageEvent{{
			BillingCustomerID: cus.ID,
			EventName:         "api_request",
			MerchantEventID:   "batch-evt-" + fmt.Sprintf("%d", time.Now().UnixNano()),
			Properties:        map[string]any{"count": 2},
		}},
	}); err != nil {
		slog.Warn("批量摄入用量事件失败", "error", err)
	}

	// 汇总查询
	summaries, err := svc.GetMeterSummaries(ctx, meter.ID, &billing.MeterSummariesRequest{
		BillingCustomerID: cus.ID,
		FromHappenedAt:    "2026-01-01T00:00:00Z",
		ToHappenedAt:      time.Now().Format("2006-01-02T15:04:05Z"),
	})
	if err != nil {
		slog.Warn("查询计量汇总失败", "error", err)
	} else {
		slog.Info("计量汇总数量", "count", len(summaries.Items))
	}

	// 归档计量器（生命周期收尾）
	if archived, err := svc.ArchiveMeter(ctx, meter.ID); err != nil {
		slog.Warn("归档计量器失败", "error", err)
	} else {
		slog.Info("计量器已归档", "id", archived.ID, "archived", archived.Archived)
	}
	if voided := svc.VoidUsageEvent(ctx, &billing.VoidUsageEventRequest{MerchantEventID: event.MerchantEventID}); voided != nil {
		slog.Warn("撤销用量事件失败（忽略）", "error", voided)
	}
}
