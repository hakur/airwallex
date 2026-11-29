package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"time"

	"github.com/hakur/airwallex"
	"github.com/hakur/airwallex/sdk"
	"github.com/hakur/airwallex/webhook"
)

// main 演示 Webhook 端点注册管理：创建 → 列表 → 更新 → 删除。
// 前置依赖：账号开通 Webhook 端点管理权限（沙箱未开通时返回 unauthorized），
// 因此该链路放在示例而非单元测试；签名验证示例见 _examples/webhook_server。
func main() {
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stdout, nil)))

	client, err := airwallex.NewFromEnv(sdk.ResolveEnvPath(), sdk.WithBaseURL(sdk.SandboxURL))
	if err != nil {
		slog.Error("创建客户端失败", "error", err)
		os.Exit(1)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	svc := client.Webhook()

	// 创建 Webhook 端点（request_id/version/events 均必填）
	created, err := svc.CreateWebhook(ctx, &webhook.CreateWebhookRequest{
		RequestID: "wh-req-" + fmt.Sprintf("%d", time.Now().UnixNano()),
		URL:       "https://example.com/webhooks/airwallex",
		Version:   sdk.APIVersion,
		Events:    []string{"payment_intent.succeeded", "transfer.completed"},
	})
	if err != nil {
		if sdk.IsUnauthorized(err) {
			slog.Warn("无权创建 Webhook 端点（需要 Webhook 管理权限）", "error", err)
		} else {
			slog.Error("创建 Webhook 端点失败", "error", err)
		}
		return
	}
	slog.Info("Webhook 端点已创建", "id", created.ID, "url", created.URL)

	// 详情
	if detail, err := svc.GetWebhook(ctx, created.ID); err != nil {
		slog.Warn("获取 Webhook 端点详情失败", "error", err)
	} else {
		slog.Info("Webhook 端点详情", "id", detail.ID, "events", fmt.Sprintf("%v", detail.Events))
	}

	// 列表
	list, err := svc.ListWebhooks(ctx, &webhook.ListWebhooksRequest{PageSize: 10})
	if err != nil {
		slog.Warn("列出 Webhook 端点失败", "error", err)
	} else {
		slog.Info("Webhook 端点数量", "count", len(list.Items))
	}

	// 更新（仅 URL 可修改，事件列表创建后不可变）
	if updated, err := svc.UpdateWebhook(ctx, created.ID, &webhook.UpdateWebhookRequest{
		URL: "https://example.com/webhooks/airwallex-v2",
	}); err != nil {
		slog.Warn("更新 Webhook 端点失败", "error", err)
	} else {
		slog.Info("Webhook 端点已更新", "id", updated.ID, "url", updated.URL)
	}

	// 删除（生命周期收尾）
	if deleted, err := svc.DeleteWebhook(ctx, created.ID); err != nil {
		slog.Warn("删除 Webhook 端点失败", "error", err)
	} else {
		slog.Info("Webhook 端点已删除", "id", deleted.ID)
	}
}
