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

// main 演示连接账户的入驻流与项目资金操作。
// 前置依赖：至少一个连接账户（见 _examples/scale）；这些链路依赖平台商户资质，
// 沙箱普通账号无法走通，因此放在示例而非单元测试。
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

	accounts, err := svc.ListAccounts(ctx)
	if err != nil {
		slog.Error("列出连接账户失败", "error", err)
		return
	}
	if len(accounts.Items) == 0 {
		slog.Warn("没有连接账户，请先运行 _examples/scale 创建", "count", 0)
		return
	}
	accountID := accounts.Items[0].ID

	// Hosted Flow：生成 KYC 入驻链接
	slog.Info("创建 hosted flow（KYC）")
	flow, err := svc.CreateHostedFlow(ctx, &scale.CreateHostedFlowRequest{
		AccountID: accountID,
		Template:  "kyc",
		ReturnURL: "https://example.com/return",
		ErrorURL:  "https://example.com/error",
	})
	if err != nil {
		slog.Warn("创建 hosted flow 失败（账户状态限制）", "error", err)
	} else {
		slog.Info("hosted flow 已创建", "id", flow.ID, "status", flow.Status, "url", flow.URL)
		if authorized, err := svc.AuthorizeHostedFlow(ctx, flow.ID, &scale.AuthorizeHostedFlowRequest{
			Identity: "test_identity",
		}); err != nil {
			slog.Warn("授权 hosted flow 失败", "error", err)
		} else {
			slog.Info("hosted flow 已授权", "id", authorized.ID)
		}
	}

	// 邀请链接：OAuth2 模式
	slog.Info("创建邀请链接（oauth2）")
	link, err := svc.CreateInvitationLink(ctx, &scale.CreateInvitationLinkRequest{
		AccountID: accountID,
		Mode:      "oauth2",
		OAuth2: &scale.InvitationLinkOAuth2{
			RedirectURI:  "https://example.com/callback",
			ResponseType: "code",
			Scope:        []string{"r:awx_action:balances_view"},
		},
	})
	if err != nil {
		slog.Warn("创建邀请链接失败", "error", err)
	} else {
		slog.Info("邀请链接已创建", "id", link.ID, "url", link.URL)
	}

	// 项目资金：存款与提款
	slog.Info("向项目存入资金")
	deposited, err := svc.DepositFunds(ctx, accountID, &scale.DepositFundsRequest{
		RequestID: "dep-" + now,
		Amount:    100.0,
		Currency:  string(sdk.CurrencyUSD),
	})
	if err != nil {
		slog.Warn("存入资金失败（账户不是资金项目）", "error", err)
	} else {
		slog.Info("存入成功", "id", deposited.ID)
		if withdrawn, err := svc.WithdrawFunds(ctx, accountID, &scale.WithdrawFundsRequest{
			RequestID: "wd-" + now,
			Amount:    50.0,
			Currency:  string(sdk.CurrencyUSD),
		}); err != nil {
			slog.Warn("提款失败", "error", err)
		} else {
			slog.Info("提款成功", "id", withdrawn.ID)
		}
	}
}
