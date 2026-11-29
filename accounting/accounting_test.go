package accounting_test

import (
	"context"
	"fmt"
	"os"
	"testing"

	"github.com/hakur/airwallex"
	"github.com/hakur/airwallex/accounting"
	"github.com/hakur/airwallex/sdk"
	"github.com/joho/godotenv"
	"github.com/stretchr/testify/require"
)

var testClient *airwallex.Client

func TestMain(m *testing.M) {
	_ = godotenv.Load(sdk.ResolveEnvPath())
	var err error
	testClient, err = airwallex.NewFromEnv(sdk.ResolveEnvPath(), sdk.WithBaseURL(sdk.SandboxURL), sdk.WithDebug(true))
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to create test client: %v\n", err)
		os.Exit(1)
	}
	os.Exit(m.Run())
}

// invalidID 负例统一使用：验证请求序列化与错误解码路径真实可达。
const invalidID = "invalid-id-00000000"

// requireDeterministicReject 断言负例返回确定性业务错误。
func requireDeterministicReject(t *testing.T, err error, name string) {
	t.Helper()
	require.Error(t, err, "%s with invalid id should fail", name)
	require.True(t,
		sdk.IsNotFound(err) || sdk.IsResourceNotFound(err) || sdk.IsBadRequest(err) ||
			sdk.IsValidationError(err) || sdk.IsUnauthorized(err) || sdk.IsMethodNotAllowed(err),
		"%s unexpected error type: %v", name, err)
}

// TestAccountingFieldsLifecycle 覆盖会计字段 4 个端点。
// 会计数据依赖 Spend 管理能力，沙箱常返回 401；列表做真实调用，写操作以 invalid-ID 负例验证链路。
func TestAccountingFieldsLifecycle(t *testing.T) {
	ctx := context.Background()
	svc := testClient.Accounting()

	list, err := svc.ListAccountingFields(ctx, &accounting.ListRequest{PageSize: 10})
	if err != nil {
		require.True(t, sdk.IsUnauthorized(err) || sdk.IsBadRequest(err), "list accounting fields failed: %v", err)
		t.Logf("🔒 accounting fields blocked in sandbox: %v", err)
	} else {
		t.Logf("accounting fields count: %d", len(list.Items))
	}

	_, err = svc.CreateAccountingField(ctx, &accounting.CreateAccountingFieldRequest{
		Name:      "sdk-lifecycle-field",
		RequestID: "req-create-accounting-field-negative",
	})
	requireDeterministicReject(t, err, "create accounting field")

	_, err = svc.GetAccountingField(ctx, invalidID)
	requireDeterministicReject(t, err, "get accounting field")

	_, err = svc.UpdateAccountingField(ctx, invalidID, &accounting.UpdateAccountingFieldRequest{Name: "updated"})
	requireDeterministicReject(t, err, "update accounting field")
}

// TestAccountingFieldValuesLifecycle 覆盖会计字段值 4 个端点。
func TestAccountingFieldValuesLifecycle(t *testing.T) {
	ctx := context.Background()
	svc := testClient.Accounting()

	list, err := svc.ListAccountingFieldValues(ctx, &accounting.ListRequest{PageSize: 10})
	if err != nil {
		require.True(t, sdk.IsUnauthorized(err) || sdk.IsBadRequest(err), "list accounting field values failed: %v", err)
		t.Logf("🔒 accounting field values blocked in sandbox: %v", err)
	} else {
		t.Logf("accounting field values count: %d", len(list.Items))
	}

	_, err = svc.CreateAccountingFieldValue(ctx, &accounting.CreateAccountingFieldValueRequest{
		AccountingFieldID: invalidID,
		RequestID:         "req-create-field-value-negative",
		Value:             "sdk-lifecycle-value",
	})
	requireDeterministicReject(t, err, "create accounting field value")

	_, err = svc.GetAccountingFieldValue(ctx, invalidID)
	requireDeterministicReject(t, err, "get accounting field value")

	_, err = svc.UpdateAccountingFieldValue(ctx, invalidID, &accounting.UpdateAccountingFieldValueRequest{
		AccountingFieldID: invalidID,
		Status:            "ACTIVE",
		Value:             "updated",
	})
	requireDeterministicReject(t, err, "update accounting field value")
}

// TestGLAccountsLifecycle 覆盖总账账户 4 个端点。
func TestGLAccountsLifecycle(t *testing.T) {
	ctx := context.Background()
	svc := testClient.Accounting()

	list, err := svc.ListGLAccounts(ctx, &accounting.ListRequest{PageSize: 10})
	if err != nil {
		require.True(t, sdk.IsUnauthorized(err) || sdk.IsBadRequest(err), "list gl accounts failed: %v", err)
		t.Logf("🔒 gl accounts blocked in sandbox: %v", err)
	} else {
		t.Logf("gl accounts count: %d", len(list.Items))
	}

	_, err = svc.CreateGLAccount(ctx, &accounting.CreateGLAccountRequest{
		RequestID: "req-create-gl-account-negative",
		Value:     "sdk-lifecycle-gl",
	})
	requireDeterministicReject(t, err, "create gl account")

	_, err = svc.GetGLAccount(ctx, invalidID)
	requireDeterministicReject(t, err, "get gl account")

	_, err = svc.UpdateGLAccount(ctx, invalidID, &accounting.UpdateGLAccountRequest{
		Status: "ACTIVE",
		Value:  "updated",
	})
	requireDeterministicReject(t, err, "update gl account")
}

// TestTaxCodesLifecycle 覆盖税码 4 个端点。
func TestTaxCodesLifecycle(t *testing.T) {
	ctx := context.Background()
	svc := testClient.Accounting()

	list, err := svc.ListTaxCodes(ctx, &accounting.ListRequest{PageSize: 10})
	if err != nil {
		require.True(t, sdk.IsUnauthorized(err) || sdk.IsBadRequest(err), "list tax codes failed: %v", err)
		t.Logf("🔒 tax codes blocked in sandbox: %v", err)
	} else {
		t.Logf("tax codes count: %d", len(list.Items))
	}

	_, err = svc.CreateTaxCode(ctx, &accounting.CreateTaxCodeRequest{
		RatePercent: "10",
		RequestID:   "req-create-tax-code-negative",
		Value:       "sdk-lifecycle-tax",
	})
	requireDeterministicReject(t, err, "create tax code")

	_, err = svc.GetTaxCode(ctx, invalidID)
	requireDeterministicReject(t, err, "get tax code")

	_, err = svc.UpdateTaxCode(ctx, invalidID, &accounting.UpdateTaxCodeRequest{
		RatePercent: "10",
		Status:      "ACTIVE",
		Value:       "updated",
	})
	requireDeterministicReject(t, err, "update tax code")
}
