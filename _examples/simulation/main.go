package main

import (
	"context"
	"log/slog"
	"time"

	"github.com/hakur/airwallex"
	"github.com/hakur/airwallex/pa"
	"github.com/hakur/airwallex/sdk"
	"github.com/hakur/airwallex/simulation"
)

func main() {
	client, err := airwallex.NewFromEnv(sdk.ResolveEnvPath(), sdk.WithBaseURL(sdk.SandboxURL))
	if err != nil {
		slog.Error("创建客户端失败", "error", err)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	svc := client.Simulation()

	// 先创建一个 PaymentIntent 用于模拟
	slog.Info("=== 创建 PaymentIntent 用于模拟 ===")
	intent, err := client.PA().CreatePaymentIntent(ctx, &pa.CreatePaymentIntentRequest{
		RequestID:       "sim-pi-req-" + time.Now().Format("20060102150405"),
		MerchantOrderID: "sim-order-" + time.Now().Format("20060102150405"),
		Amount:          100.0,
		Currency:        sdk.CurrencyUSD,
	})
	if err != nil {
		slog.Warn("创建 PaymentIntent 失败", "error", err)
		return
	}
	slog.Info("创建 PaymentIntent", "id", intent.ID, "status", intent.Status)

	// 模拟 Shopper Action（如支付成功、3DS 验证等）
	slog.Info("=== 模拟 Shopper Action ===")
	err = svc.SimulateShopperAction(ctx, "pay", &simulation.SimulateShopperActionRequest{
		URL: "https://checkout.airwallex.com/simulate?payment_intent_id=" + intent.ID,
	})
	if err != nil {
		slog.Warn("模拟 Shopper Action 失败", "error", err)
	} else {
		slog.Info("Shopper Action 模拟成功")
	}

	// 验证 PaymentIntent 状态已变更
	slog.Info("=== 验证 PaymentIntent 状态 ===")
	updated, err := client.PA().GetPaymentIntent(ctx, intent.ID)
	if err != nil {
		slog.Warn("查询 PaymentIntent 失败", "error", err)
		return
	}
	slog.Info("PaymentIntent 当前状态", "status", updated.Status)

	// 模拟全球账户存款
	slog.Info("=== 模拟全球账户存款 ===")
	deposit, err := svc.SimulateGlobalAccountDeposit(ctx, &simulation.SimulateGlobalAccountDepositRequest{
		GlobalAccountID: "ga-" + time.Now().Format("20060102150405"),
		Amount:          1000.0,
		PayerBankName:   "Test Bank",
		PayerCountry:    "US",
		PayerName:       "Test Payer",
		Reference:       "sim-deposit-" + time.Now().Format("20060102150405"),
		StatementRef:    "stmt-" + time.Now().Format("20060102150405"),
		Status:          "COMPLETED",
	})
	if err != nil {
		slog.Warn("模拟存款失败", "error", err)
		return
	}
	slog.Info("存款模拟结果", "id", deposit.ID, "amount", deposit.Amount, "currency", deposit.Currency)

	// 模拟转账状态迁移：依赖已有转账（单元测试只覆盖列表与负例）
	slog.Info("=== 模拟转账状态迁移 ===")
	transfers, err := client.Payouts().ListTransfers(ctx)
	if err != nil {
		slog.Warn("列出转账失败", "error", err)
		return
	}
	if len(transfers.Items) == 0 {
		slog.Warn("没有转账记录（需先创建收款人与转账，见 _examples/payout），跳过状态迁移")
		return
	}
	transition, err := svc.SimulateTransferTransition(ctx, transfers.Items[0].ID, &simulation.SimulateTransferTransitionRequest{
		NextStatus: simulation.TransferStatusSent,
	})
	if err != nil {
		slog.Warn("模拟转账状态迁移失败（转账状态可能不允许迁移）", "error", err)
	} else {
		slog.Info("转账状态已迁移", "id", transition.ID, "status", transition.Status)
	}

	// 模拟直接扣款操作：依赖已有扣款记录（银行授权流产生）
	slog.Info("=== 模拟直接扣款操作 ===")
	dds, err := client.Core().ListDirectDebits(ctx)
	if err != nil || len(dds.Items) == 0 {
		slog.Warn("没有直接扣款记录（由银行授权流产生），跳过操作", "error", err)
		return
	}
	ddID := dds.Items[0].TransactionID
	if err := svc.SimulateDirectDebitSettle(ctx, ddID); err != nil {
		slog.Warn("模拟扣款结算失败（状态可能不允许）", "error", err)
	} else {
		slog.Info("直接扣款已结算", "transaction_id", ddID)
	}
	if err := svc.SimulateDirectDebitReject(ctx, ddID); err != nil {
		slog.Warn("模拟扣款拒绝失败（状态可能不允许）", "error", err)
	}
	if err := svc.SimulateDirectDebitReverse(ctx, ddID); err != nil {
		slog.Warn("模拟扣款冲正失败（状态可能不允许）", "error", err)
	}
}
