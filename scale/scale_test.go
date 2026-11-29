package scale_test

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"testing"
	"time"

	"github.com/hakur/airwallex"
	"github.com/hakur/airwallex/core"
	"github.com/hakur/airwallex/scale"
	"github.com/hakur/airwallex/sdk"
	"github.com/joho/godotenv"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var testClient *airwallex.Client

func TestMain(m *testing.M) {
	_ = godotenv.Load(sdk.ResolveEnvPath())
	var err error
	testClient, err = airwallex.NewFromEnv("", sdk.WithBaseURL(sdk.SandboxURL), sdk.WithDebug(true))
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to create test client: %v\n", err)
		os.Exit(1)
	}
	os.Exit(m.Run())
}

// invalidID 负例统一使用：验证请求序列化与错误解码路径真实可达。
// charge / transfer / hosted flow / invitation link / program / psp split 的完整链路
// 依赖平台商户资质（CreateAccount 在沙箱返回 "cannot onboard business accounts"），
// 已迁移至 _examples/scale*，单元测试只保留可确定性验证的部分。
const invalidID = "invalid-id-00000000"

func TestAccountLifecycle(t *testing.T) {
	ctx := context.Background()
	svc := testClient.Scale()

	list, err := svc.ListAccounts(ctx)
	require.NoError(t, err, "list accounts failed")
	t.Logf("existing accounts: %d", len(list.Items))

	created, err := svc.CreateAccount(ctx, &scale.CreateAccountRequest{
		RequestID: "acct-req-" + time.Now().Format("20060102150405"),
		Email:     "test-" + time.Now().Format("20060102150405") + "@example.com",
		AccountDetails: &scale.AccountDetails{
			BusinessName: "Test Business",
		},
		PrimaryContact: &scale.PrimaryContact{
			FirstName: "Test",
			LastName:  "User",
			Email:     "test-" + time.Now().Format("20060102150405") + "@example.com",
		},
	})
	if err != nil {
		// 沙箱未开通平台商户资质：精确断言该错误码（依赖链见 _examples/scale）
		require.True(t, sdk.IsInvalidArgument(err), "unexpected error type: %v", err)
		t.Logf("account onboarding blocked (platform capability): %v", err)
	} else {
		t.Logf("created account: %s", created.ID)
	}

	current, err := svc.GetCurrentAccount(ctx)
	if err != nil {
		require.True(t, sdk.IsUnauthorized(err), "get current account failed: %v", err)
	} else {
		assert.NotEmpty(t, current.ID)
	}

	// 负例：无效 ID 的账户管理操作必须真实执行并返回确定错误
	var apiErr *sdk.APIError

	_, err = svc.GetAccount(ctx, invalidID)
	require.ErrorAs(t, err, &apiErr, "get account with invalid id should fail")
	require.Equal(t, sdk.ErrorCodeInvalidArgument, apiErr.Code)

	_, err = svc.UpdateAccount(ctx, invalidID, &scale.UpdateAccountRequest{
		PrimaryContact: &scale.PrimaryContact{FirstName: "X", LastName: "Y", Email: "x@example.com"},
	})
	require.ErrorAs(t, err, &apiErr, "update account with invalid id should fail")
	require.Equal(t, sdk.ErrorCodeInvalidArgument, apiErr.Code)

	_, err = svc.SubmitAccount(ctx, invalidID)
	require.ErrorAs(t, err, &apiErr, "submit account with invalid id should fail")
	require.Equal(t, sdk.ErrorCodeInvalidArgument, apiErr.Code)

	_, err = svc.AgreeToTermsAndConditions(ctx, invalidID)
	require.ErrorAs(t, err, &apiErr, "agree terms with invalid id should fail")
	require.Equal(t, sdk.ErrorCodeForbidden, apiErr.Code)

	_, err = svc.SuspendAccount(ctx, invalidID)
	require.ErrorAs(t, err, &apiErr, "suspend account with invalid id should fail")
	require.Equal(t, sdk.ErrorCodeInvalidArgument, apiErr.Code)

	_, err = svc.ReactivateAccount(ctx, invalidID)
	require.ErrorAs(t, err, &apiErr, "reactivate account with invalid id should fail")
	require.Equal(t, sdk.ErrorCodeInvalidArgument, apiErr.Code)
}

func TestChargeLifecycle(t *testing.T) {
	ctx := context.Background()
	svc := testClient.Scale()

	// 真实调用：列表端点必须 2xx（空集是沙箱终态）
	list, err := svc.ListCharges(ctx)
	require.NoError(t, err, "list charges failed")
	require.NotNil(t, list)
	t.Logf("charges count: %d", len(list.Items))

	// 负例：无效 ID / 无效来源账户必须返回确定错误
	_, err = svc.GetCharge(ctx, invalidID)
	require.True(t, sdk.IsNotFound(err), "get charge with invalid id: %v", err)

	_, err = svc.CreateCharge(ctx, &scale.CreateChargeRequest{
		RequestID: "charge-req-" + time.Now().Format("20060102150405"),
		Source:    invalidID,
		Amount:    "100.00",
		Currency:  sdk.CurrencyUSD,
		Reason:    "goods_purchased",
		Reference: "ref-" + time.Now().Format("20060102150405"),
	})
	require.True(t, sdk.IsValidationFailed(err), "create charge with invalid source: %v", err)
}

func TestConnectedAccountTransferLifecycle(t *testing.T) {
	ctx := context.Background()
	svc := testClient.Scale()

	list, err := svc.ListConnectedAccountTransfers(ctx)
	require.NoError(t, err, "list transfers failed")
	require.NotNil(t, list)
	t.Logf("transfers count: %d", len(list.Items))

	_, err = svc.GetConnectedAccountTransfer(ctx, invalidID)
	require.True(t, sdk.IsNotFound(err), "get transfer with invalid id: %v", err)

	_, err = svc.CreateConnectedAccountTransfer(ctx, &scale.CreateConnectedAccountTransferRequest{
		RequestID:   "cat-req-" + time.Now().Format("20060102150405"),
		Destination: invalidID,
		Amount:      "100.00",
		Currency:    sdk.CurrencyUSD,
		Reason:      "goods_purchased",
		Reference:   "ref-" + time.Now().Format("20060102150405"),
	})
	require.True(t, sdk.IsValidationFailed(err), "create transfer with invalid destination: %v", err)
}

func TestHostedFlowLifecycle(t *testing.T) {
	ctx := context.Background()
	svc := testClient.Scale()

	// hosted_flows 端点返回非标准错误体（无 code 字段），用 HTTPStatus 精确断言
	var apiErr *sdk.APIError

	_, err := svc.CreateHostedFlow(ctx, &scale.CreateHostedFlowRequest{
		AccountID: invalidID,
		Template:  "kyc",
		ReturnURL: "https://example.com/return",
		ErrorURL:  "https://example.com/error",
	})
	require.ErrorAs(t, err, &apiErr, "create hosted flow with invalid account should fail")
	require.Equal(t, http.StatusBadRequest, apiErr.HTTPStatus)

	_, err = svc.GetHostedFlow(ctx, invalidID)
	require.ErrorAs(t, err, &apiErr, "get hosted flow with invalid id should fail")
	require.Equal(t, http.StatusNotFound, apiErr.HTTPStatus)

	_, err = svc.AuthorizeHostedFlow(ctx, invalidID, &scale.AuthorizeHostedFlowRequest{
		Identity: "test_identity",
	})
	require.ErrorAs(t, err, &apiErr, "authorize hosted flow with invalid id should fail")
	require.Equal(t, http.StatusNotFound, apiErr.HTTPStatus)
}

func TestInvitationLinkLifecycle(t *testing.T) {
	ctx := context.Background()
	svc := testClient.Scale()

	_, err := svc.CreateInvitationLink(ctx, &scale.CreateInvitationLinkRequest{
		AccountID: invalidID,
		Mode:      "oauth2",
		OAuth2: &scale.InvitationLinkOAuth2{
			RedirectURI:  "https://example.com/callback",
			ResponseType: "code",
			Scope:        []string{"r:awx_action:balances_view"},
		},
	})
	require.True(t, sdk.IsInvalidArgument(err), "create invitation link with invalid account: %v", err)

	_, err = svc.GetInvitationLink(ctx, invalidID)
	require.True(t, sdk.IsInvalidArgument(err), "get invitation link with invalid id: %v", err)
}

func TestProgramLifecycle(t *testing.T) {
	ctx := context.Background()
	svc := testClient.Scale()

	// 非法 UUID 统一返回 bad_request（完整链路依赖连接账户，见 _examples/scale_hosted_flow）
	_, err := svc.GetProgram(ctx, invalidID)
	require.True(t, sdk.IsBadRequest(err), "get program with invalid id: %v", err)

	_, err = svc.ListProgramSpendingAccounts(ctx, invalidID)
	require.True(t, sdk.IsBadRequest(err), "list program spending accounts with invalid id: %v", err)

	_, err = svc.ListProgramTransactions(ctx, invalidID, &scale.ListProgramTransactionsRequest{PageSize: 10})
	require.True(t, sdk.IsBadRequest(err), "list program transactions with invalid id: %v", err)

	_, err = svc.DepositFunds(ctx, invalidID, &scale.DepositFundsRequest{
		RequestID: "dep-" + time.Now().Format("20060102150405"),
		Amount:    100.0,
		Currency:  string(sdk.CurrencyUSD),
	})
	require.True(t, sdk.IsBadRequest(err), "deposit funds with invalid id: %v", err)

	_, err = svc.WithdrawFunds(ctx, invalidID, &scale.WithdrawFundsRequest{
		RequestID: "wd-" + time.Now().Format("20060102150405"),
		Amount:    50.0,
		Currency:  string(sdk.CurrencyUSD),
	})
	require.True(t, sdk.IsBadRequest(err), "withdraw funds with invalid id: %v", err)
}

func TestPlatformReportLifecycle(t *testing.T) {
	ctx := context.Background()
	svc := testClient.Scale()

	// 平台报告类型仅接受 TRANSACTION_RECON_REPORT / PAYOUT_REPORT / BALANCE_REPORT / ACCOUNT_REPORT；
	// 需成对提供 from_created_at + to_created_at（或 updated_at 对）
	created, err := svc.CreatePlatformReport(ctx, &scale.CreatePlatformReportRequest{
		FileFormat:    "CSV",
		Type:          "TRANSACTION_RECON_REPORT",
		FromCreatedAt: time.Now().AddDate(0, -1, 0).Format("2006-01-02T15:04:05Z"),
		ToCreatedAt:   time.Now().Format("2006-01-02T15:04:05Z"),
	})
	require.NoError(t, err, "create platform report failed")
	require.NotEmpty(t, created.ID, "platform report id should not be empty")
	t.Logf("created platform report: %s", created.ID)

	fetched, err := svc.GetPlatformReport(ctx, created.ID)
	require.NoError(t, err, "get platform report failed")
	t.Logf("got platform report: %s status=%s", fetched.ID, fetched.Status)
}

func TestPSPSettlementDepositLifecycle(t *testing.T) {
	ctx := context.Background()
	svc := testClient.Scale()

	list, err := svc.ListPSPSettlementDeposits(ctx, &scale.ListPSPSettlementDepositsRequest{PageSize: 10})
	require.NoError(t, err, "list psp settlement deposits failed")
	require.NotNil(t, list)
	t.Logf("psp settlement deposits count: %d", len(list.Items))
}

func TestPSPSettlementIntentLifecycle(t *testing.T) {
	ctx := context.Background()
	svc := testClient.Scale()

	// 真实调用：列表端点必须 2xx（空集是沙箱终态）
	list, err := svc.ListPSPSettlementIntents(ctx)
	require.NoError(t, err, "list psp settlement intents failed")
	require.NotNil(t, list)
	t.Logf("psp settlement intents count: %d", len(list.Items))

	var apiErr *sdk.APIError

	// 负例：无效 ID 的读写操作必须返回确定错误
	_, err = svc.GetPSPSettlementIntent(ctx, invalidID)
	require.ErrorAs(t, err, &apiErr, "get intent with invalid id should fail")
	require.Equal(t, sdk.ErrorCodeNotFound, apiErr.Code)

	_, err = svc.UpdatePSPSettlementIntent(ctx, invalidID, &scale.UpdatePSPSettlementIntentRequest{
		RequestID:           "psi-upd-" + time.Now().Format("20060102150405"),
		SettlementReference: "ref-upd-" + time.Now().Format("20060102150405"),
	})
	require.ErrorAs(t, err, &apiErr, "update intent with invalid id should fail")
	require.Equal(t, sdk.ErrorCodeNotFound, apiErr.Code)

	_, err = svc.SubmitPSPSettlementIntent(ctx, invalidID)
	require.ErrorAs(t, err, &apiErr, "submit intent with invalid id should fail")
	require.Equal(t, sdk.ErrorCodeNotFound, apiErr.Code)

	_, err = svc.CancelPSPSettlementIntent(ctx, invalidID)
	require.ErrorAs(t, err, &apiErr, "cancel intent with invalid id should fail")
	require.Equal(t, sdk.ErrorCodeNotFound, apiErr.Code)

	// 创建依赖 PSP 持账资质（沙箱 GA 未开通：holding_account invalid_argument），
	// 完整链路见 _examples/scale_psp_settlement
	gas, err := testClient.Core().ListGlobalAccounts(ctx)
	require.NoError(t, err, "list global accounts failed")

	var ga *core.GlobalAccount
	for i := range gas.Items {
		if gas.Items[i].Status == core.GlobalAccountStatusActive && len(gas.Items[i].RequiredFeatures) > 0 {
			ga = &gas.Items[i]
			break
		}
	}
	if ga == nil {
		t.Log("no ACTIVE global accounts; skipping intent create negative")
		return
	}
	_, err = svc.CreatePSPSettlementIntent(ctx, &scale.CreatePSPSettlementIntentRequest{
		RequestID:              "psi-req-" + time.Now().Format("20060102150405"),
		Currency:               sdk.Currency(ga.RequiredFeatures[0].Currency),
		GlobalAccountID:        ga.ID,
		SettlementReference:    "ref-" + time.Now().Format("20060102150405"),
		ExpectedSettlementDate: time.Now().AddDate(0, 0, 7).Format("2006-01-02"),
	})
	require.ErrorAs(t, err, &apiErr, "create psp settlement intent should be gated")
	require.Equal(t, sdk.ErrorCodeInvalidArgument, apiErr.Code)
	require.Equal(t, "holding_account", apiErr.Source)
}

func TestPSPSettlementSplitLifecycle(t *testing.T) {
	ctx := context.Background()
	svc := testClient.Scale()

	// 真实调用：列表端点必须 2xx（空集是沙箱终态；split 链路见 _examples/scale_psp_settlement）
	list, err := svc.ListPSPSettlementSplits(ctx, &scale.ListPSPSettlementSplitsRequest{PageSize: 10})
	require.NoError(t, err, "list psp settlement splits failed")
	require.NotNil(t, list)
	t.Logf("psp settlement splits count: %d", len(list.Items))

	// 负例：无效 ID 的 split 操作必须返回确定错误
	// （settlement_type 合法值仅 CREDIT / DEBIT，STANDARD 会先触发参数校验）
	_, err = svc.GetPSPSettlementSplit(ctx, invalidID)
	require.True(t, sdk.IsNotFound(err), "get split with invalid id: %v", err)

	_, err = svc.SplitPSPSettlementIntent(ctx, invalidID, &scale.SplitSettlementIntentRequest{
		RequestID: "split-" + time.Now().Format("20060102150405"),
		Splits: []scale.SettlementSplitItem{
			{Amount: "50.00", Identifier: "split-1", SettlementType: "CREDIT", TargetAccountID: invalidID},
		},
	})
	require.Error(t, err, "split with invalid intent id should fail")

	_, err = svc.ReleasePSPSettlementSplit(ctx, invalidID, &scale.ReleasePSPSettlementSplitRequest{
		RequestID: "rel-" + time.Now().Format("20060102150405"),
	})
	require.Error(t, err, "release split with invalid id should fail")

	_, err = svc.CancelPSPSettlementSplit(ctx, invalidID)
	require.True(t, sdk.IsNotFound(err), "cancel split with invalid id: %v", err)
}

// TestScaleNewFlows 覆盖注销流程（offboardings 3）、账户修正案（2）、钱包信息（1）、
// 平台流动性计划支出账户（3）共 9 个新增端点。
// 这些接口依赖平台商户资质与计划配置，沙箱多为受限；统一用 invalid-ID 确定性负例验证链路。
func TestScaleNewFlows(t *testing.T) {
	ctx := context.Background()
	svc := testClient.Scale()

	reject := func(err error, name string) {
		t.Helper()
		require.Error(t, err, "%s with invalid id should fail", name)
		require.True(t,
			sdk.IsNotFound(err) || sdk.IsResourceNotFound(err) || sdk.IsBadRequest(err) ||
				sdk.IsValidationError(err) || sdk.IsInvalidArgument(err) || sdk.IsUnauthorized(err),
			"%s unexpected error type: %v", name, err)
	}

	_, err := svc.CreateOffboarding(ctx, invalidID, &scale.CreateOffboardingRequest{
		ReasonCode: "OTHER",
		Comment:    "sdk negative case",
	})
	reject(err, "create offboarding")

	_, err = svc.ListOffboardings(ctx, invalidID, &scale.ListOffboardingsRequest{PageSize: 10})
	reject(err, "list offboardings")

	_, err = svc.GetOffboarding(ctx, invalidID, invalidID)
	reject(err, "get offboarding")

	amendment, err := svc.CreateAccountAmendment(ctx, &scale.CreateAccountAmendmentRequest{
		Target:         "primary_contact",
		PrimaryContact: map[string]any{"email": "negative@example.com"},
	})
	if err != nil {
		require.True(t, sdk.IsBadRequest(err) || sdk.IsValidationError(err) || sdk.IsInvalidArgument(err) ||
			sdk.IsUnauthorized(err) || sdk.IsNotFound(err),
			"create account amendment unexpected error: %v", err)
		t.Logf("🔒 create account amendment blocked: %v", err)
	} else {
		require.NotEmpty(t, amendment.ID, "account amendment id should not be empty")
		t.Logf("created account amendment: %s status=%s", amendment.ID, amendment.Status)
	}

	_, err = svc.GetAccountAmendment(ctx, invalidID)
	reject(err, "get account amendment")

	_, err = svc.GetWalletInfo(ctx)
	if err != nil {
		require.True(t, sdk.IsUnauthorized(err) || sdk.IsNotFound(err) || sdk.IsInvalidArgument(err),
			"get wallet info unexpected error: %v", err)
		t.Logf("🔒 wallet info blocked: %v", err)
	} else {
		t.Logf("wallet info retrieved")
	}

	_, err = svc.CreateProgramSpendingAccount(ctx, invalidID, &scale.CreateProgramSpendingAccountRequest{
		ConnectedAccountID: invalidID,
	})
	reject(err, "create program spending account")

	_, err = svc.GetProgramSpendingAccount(ctx, invalidID, invalidID)
	reject(err, "get program spending account")

	_, err = svc.AdjustProgramSpendingAccountLimits(ctx, invalidID, invalidID, &scale.AdjustProgramSpendingAccountLimitsRequest{
		LimitPolicy: "LIMITED",
		RequestID:   "req-adjust-limits-negative",
	})
	reject(err, "adjust program spending account limits")
}
