package main

import (
	"context"
	"log/slog"
	"os"
	"time"

	"github.com/hakur/airwallex"
	"github.com/hakur/airwallex/scale"
	"github.com/hakur/airwallex/sdk"
)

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

	// 创建连接账户（依赖平台商户资质；沙箱普通账号会返回
	// invalid_argument "This account cannot onboard business accounts"）
	slog.Info("创建连接账户")
	created, err := svc.CreateAccount(ctx, &scale.CreateAccountRequest{
		RequestID: "acct-req-" + now,
		Email:     "sub-account-" + now + "@example.com",
		PrimaryContact: &scale.PrimaryContact{
			FirstName: "Test",
			LastName:  "User",
			Email:     "test-" + now + "@example.com",
		},
		AccountDetails: &scale.AccountDetails{BusinessName: "Test Business"},
	})
	if err != nil {
		if sdk.IsUnauthorized(err) || sdk.IsInvalidArgument(err) {
			slog.Warn("创建账户失败（需要平台商户资质）", "error", err)
		} else {
			slog.Error("创建账户失败", "error", err)
		}
		return
	}
	slog.Info("创建账户成功", "id", created.ID, "status", created.Status)

	if fetched, err := svc.GetAccount(ctx, created.ID); err != nil {
		slog.Error("获取账户详情失败", "error", err)
		return
	} else {
		slog.Info("账户详情", "id", fetched.ID, "email", fetched.Email, "status", fetched.Status)
	}

	// 向连接账户收费（charge 完整链路，单元测试只覆盖确定性负例）
	slog.Info("向连接账户收费")
	charge, err := svc.CreateCharge(ctx, &scale.CreateChargeRequest{
		RequestID: "charge-req-" + now,
		Source:    created.ID,
		Amount:    "10.00",
		Currency:  sdk.CurrencyUSD,
		Reason:    "goods_purchased",
		Reference: "ref-" + now,
	})
	if err != nil {
		slog.Warn("收费失败（账户状态/余额限制）", "error", err)
		return
	}
	slog.Info("收费成功", "id", charge.ID, "status", charge.Status)

	// 向连接账户转账（connected account transfer 完整链路）
	slog.Info("向连接账户转账")
	transfer, err := svc.CreateConnectedAccountTransfer(ctx, &scale.CreateConnectedAccountTransferRequest{
		RequestID:   "cat-req-" + now,
		Destination: created.ID,
		Amount:      "5.00",
		Currency:    sdk.CurrencyUSD,
		Reason:      "goods_purchased",
		Reference:   "ref-" + now,
	})
	if err != nil {
		slog.Warn("转账失败（账户状态/余额限制）", "error", err)
		return
	}
	slog.Info("转账成功", "id", transfer.ID, "status", transfer.Status)
}
