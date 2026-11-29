package checkout_test

import (
	"context"
	"fmt"
	"os"
	"testing"

	"github.com/hakur/airwallex"
	"github.com/hakur/airwallex/checkout"
	"github.com/hakur/airwallex/sdk"
	"github.com/joho/godotenv"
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

// TestCheckoutSessionLifecycle 覆盖收银台会话 5 个端点。
// 收银台会话是 2026-08-21 版新产品线，沙箱可能未开通（401）或需真实账户资质；
// 列表做真实 2xx 调用，写操作以 invalid-ID 确定性负例验证链路。
func TestCheckoutSessionLifecycle(t *testing.T) {
	ctx := context.Background()
	svc := testClient.Checkout()

	list, err := svc.ListCheckoutSessions(ctx, &checkout.ListCheckoutSessionsRequest{PageSize: 10})
	if err != nil {
		require.True(t, sdk.IsUnauthorized(err) || sdk.IsBadRequest(err), "list checkout sessions failed: %v", err)
		t.Logf("🔒 checkout sessions blocked in sandbox: %v", err)
	} else {
		t.Logf("checkout sessions count: %d", len(list.Items))
	}

	_, err = svc.CreateCheckoutSession(ctx, &checkout.CreateCheckoutSessionRequest{
		AccountID: invalidID,
		Mode:      "PAYMENT",
		RequestID: "req-create-checkout-session-negative",
	})
	requireDeterministicReject(t, err, "create checkout session")

	_, err = svc.GetCheckoutSession(ctx, invalidID)
	requireDeterministicReject(t, err, "get checkout session")

	_, err = svc.UpdateCheckoutSession(ctx, invalidID, &checkout.UpdateCheckoutSessionRequest{
		Metadata: map[string]any{"k": "v"},
	})
	requireDeterministicReject(t, err, "update checkout session")

	_, err = svc.CancelCheckoutSession(ctx, invalidID)
	requireDeterministicReject(t, err, "cancel checkout session")
}
