package core_test

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/hakur/airwallex"
	"github.com/hakur/airwallex/core"
	"github.com/hakur/airwallex/sdk"
	"github.com/joho/godotenv"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var testClient *airwallex.Client

// linkedAccountID 保存关联账户测试创建出的真实资金来源 ID，供存款测试复用。
var linkedAccountID string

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

// TestLinkedAccountLifecycle 先于存款测试执行：创建出的关联账户作为真实资金来源。
func TestLinkedAccountLifecycle(t *testing.T) {
	ctx := context.Background()
	svc := testClient.Core()

	list, err := svc.ListLinkedAccounts(ctx)
	require.NoError(t, err, "list linked accounts failed")
	assert.NotNil(t, list, "linked accounts list should not be nil")
	t.Logf("linked accounts count: %d", len(list.Items))

	if len(list.Items) > 0 {
		la := list.Items[0]
		fetched, err := svc.GetLinkedAccount(ctx, la.ID)
		require.NoError(t, err, "get linked account failed")
		assert.Equal(t, la.ID, fetched.ID, "linked account id mismatch")
		t.Logf("got linked account: %s type=%s", fetched.ID, fetched.Type)
	}

	// 创建关联账户（生命周期起点）：entity_type 仅接受 BUSINESS / INDIVIDUAL；
	// 沙箱未开通 Linked Accounts 时会返回 ACCOUNT_NAME_NOT_MATCHED（银行户名校验），
	// 此时显式断言错误码后返回，不再静默吞掉
	createdLA, err := svc.CreateLinkedAccount(ctx, &core.CreateLinkedAccountRequest{
		RequestID: "la-req-" + fmt.Sprintf("%d", time.Now().UnixNano()),
		Type:      core.LinkedAccountTypeUSBank,
		USBank: &core.USBank{
			AccountName:   "Tester Smith",
			AccountNumber: "89098199202",
			AccountType:   "CHECKING",
			ACH:           "084106768",
			Currency:      sdk.CurrencyUSD,
			EntityType:    "INDIVIDUAL",
		},
	})
	if err != nil {
		// 沙箱未按集成清单开通 Linked Accounts 时，银行户名校验必然失败
		require.True(t, sdk.IsInvalidArgument(err), "unexpected error type: %v", err)
		t.Logf("🔒 linked account provisioning blocked (needs sandbox integration checklist): %v", err)
		return
	}
	require.NotEmpty(t, createdLA.ID, "linked account id should not be empty")
	linkedAccountID = createdLA.ID
	t.Logf("created linked account: %s status=%s", createdLA.ID, createdLA.Status)
}

// TestLinkedAccountNewFlows 覆盖关联账户 9 个新增端点：
// auth、complete_auth、confirm、suspend、verify_microdeposits、mandate、retrieve_mandate、balances、refresh。
// 无 id 的 auth 做真实调用（渠道授权在沙箱受集成清单限制）；
// 带 id 的 8 个端点用 invalid-ID 确定性负例验证请求序列化与错误解码路径真实可达。
func TestLinkedAccountNewFlows(t *testing.T) {
	ctx := context.Background()
	svc := testClient.Core()
	const invalidLinkedAccountID = "invalid-id-00000000"

	// auth：真实调用（沙箱未配置渠道时返回参数/服务类错误）
	_, err := svc.AuthLinkedAccount(ctx, &core.LinkedAccountAuthRequest{Type: "plaid"})
	if err != nil {
		require.True(t,
			sdk.IsInvalidArgument(err) || sdk.IsBadRequest(err) || sdk.IsUnauthorized(err) ||
				sdk.IsValidationError(err),
			"auth linked account unexpected error: %v", err)
		t.Logf("🔒 linked account auth blocked: %v", err)
	}

	requireLinkedAccountReject := func(err error, name string) {
		t.Helper()
		require.Error(t, err, "%s with invalid id should fail", name)
		require.True(t,
			sdk.IsNotFound(err) || sdk.IsResourceNotFound(err) || sdk.IsBadRequest(err) ||
				sdk.IsValidationError(err) || sdk.IsInvalidArgument(err),
			"%s unexpected error type: %v", name, err)
	}

	_, err = svc.CompleteLinkedAccountAuth(ctx, invalidLinkedAccountID, &core.CompleteLinkedAccountAuthRequest{Type: "plaid"})
	requireLinkedAccountReject(err, "complete linked account auth")

	_, err = svc.ConfirmLinkedAccount(ctx, invalidLinkedAccountID, &core.ConfirmLinkedAccountRequest{AccountIdentity: "00000000-0000-0000-0000-000000000000"})
	requireLinkedAccountReject(err, "confirm linked account")

	_, err = svc.SuspendLinkedAccount(ctx, invalidLinkedAccountID)
	requireLinkedAccountReject(err, "suspend linked account")

	_, err = svc.VerifyLinkedAccountMicrodeposits(ctx, invalidLinkedAccountID, &core.VerifyLinkedAccountMicrodepositsRequest{Amounts: []float64{0.01, 0.02}})
	requireLinkedAccountReject(err, "verify linked account microdeposits")

	_, err = svc.CreateLinkedAccountMandate(ctx, invalidLinkedAccountID, &core.Mandate{Type: "DIRECT_DEBIT"})
	requireLinkedAccountReject(err, "create linked account mandate")

	_, err = svc.GetLinkedAccountMandate(ctx, invalidLinkedAccountID)
	requireLinkedAccountReject(err, "get linked account mandate")

	_, err = svc.GetLinkedAccountBalances(ctx, invalidLinkedAccountID)
	requireLinkedAccountReject(err, "get linked account balances")

	_, err = svc.RefreshLinkedAccountAuth(ctx, invalidLinkedAccountID, &core.LinkedAccountAuthRequest{Type: "plaid"})
	requireLinkedAccountReject(err, "refresh linked account auth")
}

// TestGlobalAccountNewFlows 覆盖全球账户别名/授权/流水证明函端点：
// aliases create/list/get/cancel/initiate_port/request_new_verification_code/submit_verification_code、
// mandates list/get/cancel、generate_statement_letter。
// 沙箱 GA 配额受限时无可操作的账户，统一以 invalid-ID 确定性负例验证链路。
func TestGlobalAccountNewFlows(t *testing.T) {
	ctx := context.Background()
	svc := testClient.Core()
	const invalidGAID = "invalid-id-00000000"
	const invalidSubID = "invalid-sub-id-00000000"

	reject := func(err error, name string) {
		t.Helper()
		require.Error(t, err, "%s with invalid id should fail", name)
		require.True(t,
			sdk.IsNotFound(err) || sdk.IsResourceNotFound(err) || sdk.IsBadRequest(err) ||
				sdk.IsValidationError(err) || sdk.IsInvalidArgument(err),
			"%s unexpected error type: %v", name, err)
	}

	// 别名/授权列表端点本身可用，但路径里的 {id} 必须是真实全球账户 id 才拿得到 2xx
	// （沙箱实测 200 {"items":[]}）；取不到真实账户时退回 invalid-ID 确定性负例。
	realGAID := ""
	if accounts, listErr := svc.ListGlobalAccounts(ctx); listErr == nil && len(accounts.Items) > 0 {
		realGAID = accounts.Items[0].ID
	}

	_, err := svc.CreateGlobalAccountAlias(ctx, invalidGAID, &core.CreateGlobalAccountAliasRequest{
		LocalClearingSystem: "NPP",
		RequestID:           "req-create-ga-alias-negative",
		Type:                "EMAIL",
		Value:               "test@example.com",
	})
	reject(err, "create global account alias")

	if realGAID != "" {
		aliases, listErr := svc.ListGlobalAccountAliases(ctx, realGAID, &core.ListGlobalAccountAliasesRequest{PageSize: 10})
		require.NoError(t, listErr, "list global account aliases with real id %s", realGAID)
		t.Logf("global account aliases: account=%s count=%d", realGAID, len(aliases.Items))
	} else {
		_, err = svc.ListGlobalAccountAliases(ctx, invalidGAID, &core.ListGlobalAccountAliasesRequest{PageSize: 10})
		reject(err, "list global account aliases")
	}

	_, err = svc.GetGlobalAccountAlias(ctx, invalidGAID, invalidSubID)
	reject(err, "get global account alias")

	_, err = svc.CancelGlobalAccountAlias(ctx, invalidGAID, invalidSubID)
	reject(err, "cancel global account alias")

	_, err = svc.InitiatePortGlobalAccountAlias(ctx, invalidGAID, invalidSubID)
	reject(err, "initiate port global account alias")

	_, err = svc.RequestNewVerificationCodeGlobalAccountAlias(ctx, invalidGAID, invalidSubID)
	reject(err, "request new verification code of global account alias")

	_, err = svc.SubmitVerificationCodeGlobalAccountAlias(ctx, invalidGAID, invalidSubID, &core.SubmitVerificationCodeRequest{Code: "123456"})
	reject(err, "submit verification code of global account alias")

	if realGAID != "" {
		mandates, listErr := svc.ListGlobalAccountMandates(ctx, realGAID)
		require.NoError(t, listErr, "list global account mandates with real id %s", realGAID)
		t.Logf("global account mandates: account=%s count=%d", realGAID, len(mandates.Items))
	} else {
		_, err = svc.ListGlobalAccountMandates(ctx, invalidGAID)
		reject(err, "list global account mandates")
	}

	_, err = svc.GetGlobalAccountMandate(ctx, invalidGAID, invalidSubID)
	reject(err, "get global account mandate")

	_, err = svc.CancelGlobalAccountMandate(ctx, invalidGAID, invalidSubID)
	reject(err, "cancel global account mandate")

	_, err = svc.GenerateGlobalAccountStatementLetter(ctx, invalidGAID, &core.GenerateStatementLetterRequest{
		AccountStatementType: "BANK_STATEMENT",
	})
	reject(err, "generate global account statement letter")
}

func TestDepositLifecycle(t *testing.T) {
	ctx := context.Background()
	svc := testClient.Core()

	// 分页参数成对提供（API 要求 page_num 与 page_size 同时填写）
	list, err := svc.ListDeposits(ctx, &core.ListDepositsRequest{PageNum: 0, PageSize: 10})
	require.NoError(t, err, "list deposits failed")
	t.Logf("deposits count: %d", len(list.Items))

	if len(list.Items) > 0 {
		dep, err := svc.GetDeposit(ctx, list.Items[0].ID)
		require.NoError(t, err, "get deposit failed")
		assert.Equal(t, list.Items[0].ID, dep.ID, "deposit id mismatch")
		t.Logf("got deposit: %s status=%s", dep.ID, dep.Status)
	}

	// 创建存款：funding_source_id 必须是真实关联账户 UUID。
	// 沙箱未开通 Linked Accounts 时无真实资金来源，退化为确定性负例：
	// 用格式合法但未知的 UUID，显式断言参数/资源错误（reference 限 10 字符）
	fundingSourceID := linkedAccountID
	if fundingSourceID == "" {
		fundingSourceID = "1b2c3d4e-5f60-4a7b-8c9d-0e1f2a3b4c5d"
	}
	created, err := svc.CreateDeposit(ctx, &core.CreateDepositRequest{
		RequestID:       "dep-req-" + fmt.Sprintf("%d", time.Now().UnixNano()),
		Amount:          10.0,
		Currency:        sdk.CurrencyUSD,
		FundingSourceID: fundingSourceID,
		Reference:       "dep",
	})
	if err != nil {
		require.True(t, sdk.IsInvalidArgument(err) || sdk.IsResourceNotFound(err) || sdk.IsValidationError(err),
			"unexpected error type: %v", err)
		t.Logf("🔒 create deposit blocked (funding source not provisioned in sandbox): %v", err)
	} else {
		t.Logf("created deposit: %s status=%s", created.ID, created.Status)
	}
}

func TestGlobalAccountLifecycle(t *testing.T) {
	ctx := context.Background()
	svc := testClient.Core()

	// 创建全球账户（生命周期起点）：required_features 为必填字段。
	// 沙箱账户的虚拟账户配额有限（NO_MORE_VBA_ALLOWED），配额用尽属能力受限而非缺陷。
	createdGA, err := svc.CreateGlobalAccount(ctx, &core.CreateGlobalAccountRequest{
		RequestID:   "ga-req-" + fmt.Sprintf("%d", time.Now().UnixNano()),
		CountryCode: sdk.CountryCodeUS,
		RequiredFeatures: []core.GlobalAccountRequiredFeature{
			{Currency: sdk.CurrencyUSD, TransferMethod: core.TransferMethodLocal},
		},
		NickName: "Lifecycle Test Account",
	})
	if sdk.IsNoMoreVBAAllowed(err) {
		t.Logf("ga creation blocked: sandbox virtual account quota exhausted (%v)", err)
		return
	}
	require.NoError(t, err, "create global account failed")
	require.NotEmpty(t, createdGA.ID, "global account id should not be empty")
	t.Logf("created global account: %s currency=%s", createdGA.ID, createdGA.Currency)

	// 更新全球账户
	updatedGA, err := svc.UpdateGlobalAccount(ctx, createdGA.ID, &core.UpdateGlobalAccountRequest{
		NickName: "Updated Lifecycle Account",
	})
	require.NoError(t, err, "update global account failed")
	assert.Equal(t, "Updated Lifecycle Account", updatedGA.NickName, "nickname mismatch after update")

	// List global accounts
	list, err := svc.ListGlobalAccounts(ctx)
	require.NoError(t, err, "list global accounts failed")
	assert.NotNil(t, list, "global accounts list should not be nil")
	t.Logf("global accounts count: %d", len(list.Items))

	fetched, err := svc.GetGlobalAccount(ctx, createdGA.ID)
	require.NoError(t, err, "get global account failed")
	assert.Equal(t, createdGA.ID, fetched.ID, "global account id mismatch")
	t.Logf("got global account: %s currency=%s", fetched.ID, fetched.Currency)

	// 全球账户交易查询：新建 GA 的账号分配是异步的，沙箱偶发竞态报
	// "account number of GA: ... can not be null"，对该瞬态错误做有界退避重试
	var txErr error
	for attempt := 0; attempt < 5; attempt++ {
		if attempt > 0 {
			time.Sleep(time.Duration(attempt) * 500 * time.Millisecond)
		}
		_, txErr = svc.GetGlobalAccountTransactions(ctx, createdGA.ID, &core.GetGlobalAccountTransactionsRequest{PageSize: 10})
		if txErr == nil {
			break
		}
		var apiErr *sdk.APIError
		if !errors.As(txErr, &apiErr) || !strings.Contains(apiErr.Message, "can not be null") {
			break // 非账号分配竞态的瞬态错误，直接失败
		}
	}
	require.NoError(t, txErr, "get global account transactions failed")

	// 删除（关闭）全球账户（生命周期收尾）
	deletedGA, err := svc.DeleteGlobalAccount(ctx, createdGA.ID)
	require.NoError(t, err, "delete global account failed")
	t.Logf("deleted global account: %s status=%s", deletedGA.ID, deletedGA.Status)
}

func TestGetCurrentBalances(t *testing.T) {
	ctx := context.Background()

	balances, err := testClient.Core().GetCurrentBalances(ctx)
	require.NoError(t, err, "get current balances failed")
	t.Logf("got %d currency balances", len(balances))
	for _, b := range balances {
		if b.AvailableAmount > 0 {
			t.Logf("  %s: available=%.2f total=%.2f", b.Currency, b.AvailableAmount, b.TotalAmount)
		}
	}
}

func TestDirectDebitsListAndGet(t *testing.T) {
	ctx := context.Background()
	svc := testClient.Core()

	list, err := svc.ListDirectDebits(ctx)
	require.NoError(t, err, "list direct debits failed")
	t.Logf("direct debits count: %d", len(list.Items))

	if len(list.Items) > 0 {
		dd, err := svc.GetDirectDebit(ctx, list.Items[0].TransactionID)
		require.NoError(t, err, "get direct debit failed")
		assert.Equal(t, list.Items[0].TransactionID, dd.TransactionID, "direct debit id mismatch")
		t.Logf("got direct debit: %s status=%s", dd.TransactionID, dd.Status)

		// 已扣款记录不可取消：显式断言非法状态错误，而不是静默吞掉
		err = svc.CancelDirectDebit(ctx, dd.TransactionID)
		if err != nil {
			require.True(t, sdk.IsBadRequest(err) || sdk.IsNotFound(err) || sdk.IsValidationError(err),
				"unexpected error type: %v", err)
		}
	}
}

func TestBalanceHistory(t *testing.T) {
	ctx := context.Background()
	svc := testClient.Core()

	resp, err := svc.GetBalanceHistory(ctx, &core.GetBalanceHistoryRequest{PageSize: 10})
	require.NoError(t, err, "get balance history failed")
	assert.NotNil(t, resp, "balance history response should not be nil")
	t.Logf("balance history items: %d", len(resp.Items))
}
