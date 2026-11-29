package main

import (
	"context"
	"log/slog"
	"os"
	"time"

	"github.com/hakur/airwallex"
	"github.com/hakur/airwallex/risk"
	"github.com/hakur/airwallex/sdk"
)

// displayName 从卖家详情中获取展示名称。
func displayName(s *risk.Seller) string {
	if s != nil && s.Details != nil {
		return s.Details.TradingName
	}
	return "N/A"
}

func main() {
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stdout, nil)))

	client, err := airwallex.NewFromEnv(sdk.ResolveEnvPath(), sdk.WithBaseURL(sdk.SandboxURL))
	if err != nil {
		slog.Error("创建客户端失败", "error", err)
		os.Exit(1)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	svc := client.Risk()

	// 创建卖家
	slog.Info("创建卖家...")
	seller, err := svc.CreateSeller(ctx, &risk.CreateSellerRequest{
		RequestID:   "seller-req-" + time.Now().Format("20060102150405"),
		TradingName: "Test Seller " + time.Now().Format("20060102"),
	})
	if err != nil {
		if sdk.IsUnauthorized(err) {
			slog.Warn("无权创建卖家", "error", err)
		} else {
			slog.Error("创建卖家失败", "error", err)
		}
		os.Exit(0)
	}
	slog.Info("创建卖家成功", "id", seller.ID, "name", displayName(seller), "status", seller.Status)

	// 获取卖家详情
	slog.Info("获取卖家详情...")
	fetched, err := svc.GetSeller(ctx, seller.ID)
	if err != nil {
		slog.Error("获取卖家详情失败", "error", err)
		os.Exit(0)
	}
	slog.Info("卖家详情", "id", fetched.ID, "name", displayName(fetched), "status", fetched.Status)

	// 停用卖家（Seller 完整生命周期）
	slog.Info("停用卖家...")
	deactivated, err := svc.DeactivateSeller(ctx, seller.ID)
	if err != nil {
		slog.Warn("停用卖家失败", "error", err)
	} else {
		slog.Info("卖家已停用", "id", deactivated.ID, "status", deactivated.Status)
	}

	// 欺诈反馈：依赖发卡授权记录（真实卡交易产生；单元测试只覆盖列表与负例）
	slog.Info("欺诈反馈...")
	auths, err := client.Issuing().ListAuthorizations(ctx)
	if err != nil {
		slog.Warn("列出发卡授权失败", "error", err)
		return
	}
	if len(auths.Items) == 0 {
		slog.Warn("没有发卡授权记录（需真实卡交易），跳过欺诈反馈")
		return
	}
	feedback, err := svc.CreateFraudFeedback(ctx, &risk.CreateFraudFeedbackRequest{
		AuthorizationID:    auths.Items[0].TransactionID,
		CardholderDecision: risk.CardholderDecisionAuthorized,
	})
	if err != nil {
		slog.Warn("创建欺诈反馈失败", "error", err)
	} else {
		slog.Info("欺诈反馈已创建", "authorization_id", feedback.AuthorizationID)
	}

	// RFI：由风控流程异步发起（无法用 API 造出）
	slog.Info("查询 RFI...")
	rfis, err := svc.ListRFIs(ctx)
	if err != nil {
		slog.Warn("列出 RFI 失败", "error", err)
		return
	}
	if len(rfis.Items) == 0 {
		slog.Warn("没有 RFI（由风控流程发起），结束示例")
		return
	}
	rfi := rfis.Items[0]
	detail, err := svc.GetRFI(ctx, rfi.ID)
	if err != nil {
		slog.Warn("获取 RFI 详情失败", "error", err)
		return
	}
	slog.Info("RFI 详情", "id", detail.ID, "status", detail.Status)
	if _, err := svc.RespondRFI(ctx, rfi.ID, &risk.RespondRFIRequest{Questions: []risk.RFIQuestion{}}); err != nil {
		slog.Warn("回复 RFI 失败（需按问题填写答案）", "error", err)
	} else {
		slog.Info("RFI 已回复", "id", rfi.ID)
	}
}
