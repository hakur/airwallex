package main

import (
	"context"
	"log/slog"
	"os"
	"time"

	"github.com/hakur/airwallex"
	"github.com/hakur/airwallex/core"
	"github.com/hakur/airwallex/scale"
	"github.com/hakur/airwallex/sdk"
)

// main 演示 PSP 结算完整链路：结算意图 → 更新 → 提交 → 拆分 → 释放 → 取消。
// 前置依赖：全球账户须具备 PSP 持账资质（holding_account）；
// 沙箱普通账户创建意图会返回 "This account is not allowed to hold funds from PSPs"，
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
	svc := client.Scale()
	now := time.Now().Format("20060102150405")

	// 取 ACTIVE 全球账户；币种从 required_features 推导（GA 响应无顶层 currency）
	gas, err := client.Core().ListGlobalAccounts(ctx)
	if err != nil {
		slog.Error("列出全球账户失败", "error", err)
		return
	}
	var ga *core.GlobalAccount
	for i := range gas.Items {
		if gas.Items[i].Status == core.GlobalAccountStatusActive && len(gas.Items[i].RequiredFeatures) > 0 {
			ga = &gas.Items[i]
			break
		}
	}
	if ga == nil {
		slog.Warn("没有 ACTIVE 全球账户，请先运行 _examples/global_account")
		return
	}
	slog.Info("使用全球账户", "id", ga.ID, "currency", ga.RequiredFeatures[0].Currency)

	// 创建结算意图
	intent, err := svc.CreatePSPSettlementIntent(ctx, &scale.CreatePSPSettlementIntentRequest{
		RequestID:              "psi-req-" + now,
		Currency:               sdk.Currency(ga.RequiredFeatures[0].Currency),
		GlobalAccountID:        ga.ID,
		SettlementReference:    "ref-" + now,
		ExpectedSettlementDate: time.Now().AddDate(0, 0, 7).Format("2006-01-02"),
	})
	if err != nil {
		slog.Error("创建结算意图失败（需要 PSP 持账资质）", "error", err)
		return
	}
	slog.Info("结算意图已创建", "id", intent.ID, "status", intent.Status)

	// 更新（request_id 必填）→ 提交
	if updated, err := svc.UpdatePSPSettlementIntent(ctx, intent.ID, &scale.UpdatePSPSettlementIntentRequest{
		RequestID:           "psi-upd-" + now,
		SettlementReference: "ref-upd-" + now,
	}); err != nil {
		slog.Warn("更新结算意图失败", "error", err)
	} else {
		slog.Info("结算意图已更新", "id", updated.ID)
	}
	if submitted, err := svc.SubmitPSPSettlementIntent(ctx, intent.ID); err != nil {
		slog.Warn("提交结算意图失败", "error", err)
	} else {
		slog.Info("结算意图已提交", "id", submitted.ID, "status", submitted.Status)
	}

	// 拆分给目标连接账户（settlement_type 仅支持 CREDIT / DEBIT）
	accounts, err := svc.ListAccounts(ctx)
	if err != nil || len(accounts.Items) == 0 {
		slog.Warn("没有连接账户，跳过拆分（请先运行 _examples/scale）", "error", err)
		return
	}
	splitResult, err := svc.SplitPSPSettlementIntent(ctx, intent.ID, &scale.SplitSettlementIntentRequest{
		RequestID: "split-" + now,
		Splits: []scale.SettlementSplitItem{
			{Amount: "50.00", Identifier: "split-1", SettlementType: "CREDIT", TargetAccountID: accounts.Items[0].ID},
		},
	})
	if err != nil {
		slog.Warn("拆分结算意图失败", "error", err)
		return
	}
	slog.Info("拆分成功", "intent_id", splitResult.PSPSettlementIntentID)

	splits, err := svc.ListPSPSettlementSplits(ctx, &scale.ListPSPSettlementSplitsRequest{PageSize: 10})
	if err != nil || len(splits.Items) == 0 {
		slog.Warn("没有可用的拆分记录", "error", err)
		return
	}
	splitID := splits.Items[0].ID

	// 释放（request_id 必填）→ 取消
	if released, err := svc.ReleasePSPSettlementSplit(ctx, splitID, &scale.ReleasePSPSettlementSplitRequest{
		RequestID: "rel-" + now,
	}); err != nil {
		slog.Warn("释放拆分失败", "error", err)
	} else {
		slog.Info("拆分已释放", "id", released.ID, "status", released.Status)
	}
	if cancelled, err := svc.CancelPSPSettlementSplit(ctx, splitID); err != nil {
		slog.Warn("取消拆分失败", "error", err)
	} else {
		slog.Info("拆分已取消", "id", cancelled.ID, "status", cancelled.Status)
	}
}
