package risk_test

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"testing"
	"time"

	"github.com/hakur/airwallex"
	"github.com/hakur/airwallex/risk"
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
// fraud feedback 完整链路依赖发卡授权记录（真实卡交易产生，沙箱无法用 API 造出），
// 见 _examples/risk；RFI 由风控流程异步发起，get/respond 同样迁至示例。
const invalidID = "invalid-id-00000000"

func TestFraudFeedbackLifecycle(t *testing.T) {
	ctx := context.Background()
	svc := testClient.Risk()

	// 真实调用：发卡授权列表必须 2xx（空集是沙箱终态——授权由真实卡交易产生）
	auths, err := testClient.Issuing().ListAuthorizations(ctx)
	require.NoError(t, err, "list authorizations failed")
	t.Logf("authorizations count: %d", len(auths.Items))

	// 负例：无效授权 ID 的欺诈反馈必须返回确定错误（404，标准码在 source 字段）
	var apiErr *sdk.APIError
	_, err = svc.CreateFraudFeedback(ctx, &risk.CreateFraudFeedbackRequest{
		AuthorizationID:    invalidID,
		CardholderDecision: risk.CardholderDecisionAuthorized,
	})
	require.ErrorAs(t, err, &apiErr, "create fraud feedback with invalid authorization id should fail")
	require.Equal(t, http.StatusNotFound, apiErr.HTTPStatus)
}

func TestWatchlistLifecycle(t *testing.T) {
	ctx := context.Background()
	svc := testClient.Risk()

	created, err := svc.CreateWatchlistEntry(ctx, &risk.CreateWatchlistEntryRequest{
		RequestID: "wl-req-" + time.Now().Format("20060102150405"),
		Action:    risk.WatchlistActionBlock,
		Type:      risk.WatchlistItemTypeCustomerEmail,
		Value:     "test-" + time.Now().Format("20060102150405") + "@example.com",
	})
	if err != nil {
		require.True(t, sdk.IsUnauthorized(err), "create watchlist failed: %v", err)
		return
	}
	require.NotNil(t, created)
	t.Logf("created watchlist entry: %s action=%s", created.ID, created.Action)

	fetched, err := svc.GetWatchlistEntry(ctx, created.ID)
	require.NoError(t, err, "get watchlist entry failed")
	assert.Equal(t, created.ID, fetched.ID, "watchlist entry id mismatch")

	updated, err := svc.UpdateWatchlistEntry(ctx, created.ID, &risk.UpdateWatchlistEntryRequest{
		RequestID: "wl-upd-" + time.Now().Format("20060102150405"),
		Status:    risk.WatchlistItemStatusInactive,
	})
	require.NoError(t, err, "update watchlist entry failed")
	assert.Equal(t, risk.WatchlistItemStatusInactive, updated.Status)

	list, err := svc.ListWatchlistEntries(ctx)
	require.NoError(t, err, "list watchlist entries failed")
	require.NotEmpty(t, list.Items, "expected at least one watchlist entry")
}

func TestSellerLifecycle(t *testing.T) {
	ctx := context.Background()
	svc := testClient.Risk()

	created, err := svc.CreateSeller(ctx, &risk.CreateSellerRequest{
		RequestID:           "seller-req-" + time.Now().Format("20060102150405"),
		LegalEntityName:     "Test Seller " + time.Now().Format("20060102150405"),
		TradingName:         "Test Trading Name",
		Email:               "seller-test@example.com",
		RegistrationCountry: "AU",
	})
	if err != nil {
		require.True(t, sdk.IsUnauthorized(err) || sdk.IsForbidden(err), "create seller failed: %v", err)
		return
	}
	require.NotNil(t, created)
	t.Logf("created seller: %s status=%s", created.ID, created.Status)

	fetched, err := svc.GetSeller(ctx, created.ID)
	require.NoError(t, err, "get seller failed")
	assert.Equal(t, created.ID, fetched.ID, "seller id mismatch")

	deactivated, err := svc.DeactivateSeller(ctx, created.ID)
	require.NoError(t, err, "deactivate seller failed")
	assert.Equal(t, created.ID, deactivated.ID)
}

func TestRFILifecycle(t *testing.T) {
	ctx := context.Background()
	svc := testClient.Risk()

	// 真实调用：RFI 列表必须 2xx（空集是沙箱终态——RFI 由风控流程发起）
	list, err := svc.ListRFIs(ctx)
	require.NoError(t, err, "list rfis failed")
	require.NotNil(t, list)
	t.Logf("rfi count: %d", len(list.Items))

	// 负例：无效 ID 的查询与回复必须返回确定错误（完整链路见 _examples/risk）
	var apiErr *sdk.APIError
	_, err = svc.GetRFI(ctx, invalidID)
	require.ErrorAs(t, err, &apiErr, "get rfi with invalid id should fail")
	require.Equal(t, sdk.ErrorCodeResourceNotFound, apiErr.Code)

	_, err = svc.RespondRFI(ctx, invalidID, &risk.RespondRFIRequest{
		Questions: []risk.RFIQuestion{},
	})
	require.ErrorAs(t, err, &apiErr, "respond rfi with invalid id should fail")
	require.Equal(t, sdk.ErrorCodeResourceNotFound, apiErr.Code)
}

// TestRiskReportLifecycle 覆盖风控报表 generate/retrieve 两个端点。
// 报表生成按日期区间聚合交易风险数据，沙箱无数据时可能返回校验/权限类错误。
func TestRiskReportLifecycle(t *testing.T) {
	ctx := context.Background()
	svc := testClient.Risk()

	report, err := svc.GenerateRiskReport(ctx, &risk.GenerateRiskReportRequest{
		StartDate: "2026-11-01",
		EndDate:   "2026-11-20",
		Type:      "PAYMENT_FRAUD_REPORT",
	})
	if err != nil {
		require.True(t,
			sdk.IsBadRequest(err) || sdk.IsValidationError(err) || sdk.IsInvalidArgument(err) ||
				sdk.IsUnauthorized(err) || sdk.IsNotFound(err),
			"generate risk report unexpected error: %v", err)
		t.Logf("🔒 risk report generation blocked: %v", err)
	} else {
		require.NotEmpty(t, report.ID, "risk report id should not be empty")
		t.Logf("generated risk report: %s status=%s", report.ID, report.Status)
	}

	// 负例：无效报表 ID 的查询必须返回确定错误（实测错误码为 report_not_found）
	var apiErr *sdk.APIError
	_, err = svc.GetRiskReport(ctx, invalidID)
	require.ErrorAs(t, err, &apiErr, "get risk report with invalid id should fail")
	require.Equal(t, string(sdk.ErrorCodeReportNotFound), apiErr.Code, "unexpected error code: %v", err)
}
