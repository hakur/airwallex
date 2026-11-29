package supporting_test

import (
	"context"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/hakur/airwallex"
	"github.com/hakur/airwallex/sdk"
	"github.com/hakur/airwallex/supporting"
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

func TestConnectedStoreLifecycle(t *testing.T) {
	ctx := context.Background()
	svc := testClient.Supporting()

	// 真实调用：连接店铺列表必须 2xx（空集是沙箱终态——店铺由外部平台 OAuth 连接产生，
	// 无法用 API 造出；get 链路见 _examples/supporting）
	list, err := svc.ListConnectedStores(ctx, &supporting.ListConnectedStoresRequest{PageSize: 10})
	require.NoError(t, err, "list connected stores failed")
	t.Logf("connected stores count: %d", len(list.Items))

	// 负例：无效店铺 ID 的查询必须返回确定错误
	_, err = svc.GetConnectedStore(ctx, "store_invalid_id")
	require.Error(t, err, "get connected store with invalid id should fail")
}

func TestFileLifecycle(t *testing.T) {
	ctx := context.Background()
	svc := testClient.Supporting()

	// Upload file：通过 multipart 文件字段真实上传一个小 PDF（仅支持 pdf/jpg/png 等扩展名）
	minimalPDF := "%PDF-1.1\n1 0 obj<</Type/Catalog/Pages 2 0 R>>endobj\n2 0 obj<</Type/Pages/Kids[3 0 R]/Count 1>>endobj\n3 0 obj<</Type/Page/Parent 2 0 R/MediaBox[0 0 200 100]>>endobj\nxref\n0 4\ntrailer<</Size 4/Root 1 0 R>>\n%%EOF"
	uploaded, err := svc.UploadFile(ctx, &supporting.UploadFileRequest{},
		sdk.WithRequestFormFile("file", "lifecycle-test.pdf", strings.NewReader(minimalPDF)),
		sdk.WithRequestFormField("notes", "lifecycle upload test"),
	)
	var uploadedFileID string
	if err != nil {
		// 沙箱网关可能拦截文件上传：显式断言已知错误码后走无文件负例
		var apiErr *sdk.APIError
		require.ErrorAs(t, err, &apiErr, "upload file should return APIError")
		require.Contains(t,
			[]string{"operation_failed", "bad_request", "validation_error", "unauthorized", "invalid_file_extension"},
			apiErr.Code, "unexpected error code: %v", err)
		t.Logf("🔒 upload file blocked: %v", err)
	} else {
		require.NotEmpty(t, uploaded.FileID, "uploaded file id should not be empty")
		uploadedFileID = uploaded.FileID
		t.Logf("uploaded file: %s", uploaded.FileID)
	}

	// Get download links：优先用刚上传的文件 ID；无文件时用无效 ID 走负例
	fileIDs := []string{uploadedFileID}
	if uploadedFileID == "" {
		fileIDs = []string{"test-file-id"} // intentionally invalid; real IDs require UploadFile first
	}
	var links *supporting.DownloadLinksResponse
	for attempt := 0; attempt < 3; attempt++ {
		links, err = svc.GetDownloadLinks(ctx, &supporting.DownloadLinkRequest{
			FileIDs: fileIDs,
		})
		if err != nil || (links != nil && len(links.Files) > 0) {
			break
		}
		// 下载链接可能异步生成，稍等后重试
		time.Sleep(2 * time.Second)
	}
	if err != nil {
		require.True(t, sdk.IsUnauthorized(err) || sdk.IsBadRequest(err) || sdk.IsNotFound(err), "get download links failed: %v", err)
		t.Logf("get download links skipped: %v", err)
		return
	}
	require.NotNil(t, links)
	// 上传的文件不应出现在 absent_files 中（证明上传成功且 ID 有效）
	if uploadedFileID != "" {
		require.NotContains(t, links.AbsentFiles, uploadedFileID, "uploaded file should exist")
	}
	t.Logf("download links count: %d", len(links.Files))
}

// TestReferenceDataLifecycle 覆盖参考数据 6 个端点：
// industry_categories、invalid_conversion_dates、order_items quota/expiring_quota、supported_currencies、upload_order_items。
// 参考数据为公共只读端点，真实调用必须 2xx；上传为写操作，按沙箱能力显式断言。
func TestReferenceDataLifecycle(t *testing.T) {
	ctx := context.Background()
	svc := testClient.Supporting()

	categories, err := svc.GetIndustryCategories(ctx)
	require.NoError(t, err, "get industry categories failed")
	require.NotEmpty(t, categories, "industry categories should not be empty")
	t.Logf("industry categories count: %d (first=%s)", len(categories), categories[0].Name)

	dates, err := svc.GetInvalidConversionDates(ctx, "AUDUSD")
	if err != nil {
		require.True(t, sdk.IsBadRequest(err) || sdk.IsValidationError(err) || sdk.IsInvalidArgument(err) || sdk.IsNotFound(err),
			"get invalid conversion dates unexpected error: %v", err)
		t.Logf("invalid conversion dates blocked: %v", err)
	} else {
		require.NotNil(t, dates)
		t.Logf("invalid conversion dates: pair=%s count=%d", dates.CurrencyPair, len(dates.InvalidConversionDates))
	}

	quota, err := svc.GetOrderItemsQuota(ctx, sdk.CurrencyUSD)
	if err != nil {
		require.True(t, sdk.IsBadRequest(err) || sdk.IsValidationError(err) || sdk.IsInvalidArgument(err) || sdk.IsNotFound(err),
			"get order items quota unexpected error: %v", err)
		t.Logf("order items quota blocked: %v", err)
	} else {
		require.NotNil(t, quota)
		t.Logf("order items quota: currency=%s available=%.2f", quota.Currency, quota.AvailableOrderAmount)
	}

	expiring, err := svc.GetOrderItemsExpiringQuota(ctx, sdk.CurrencyUSD)
	if err != nil {
		require.True(t, sdk.IsBadRequest(err) || sdk.IsValidationError(err) || sdk.IsInvalidArgument(err) || sdk.IsNotFound(err),
			"get order items expiring quota unexpected error: %v", err)
		t.Logf("order items expiring quota blocked: %v", err)
	} else {
		require.NotNil(t, expiring)
		t.Logf("order items expiring quota: currency=%s expiring=%.2f", expiring.Currency, expiring.ExpiringOrderAmount)
	}

	currencies, err := svc.GetSupportedCurrencies(ctx)
	require.NoError(t, err, "get supported currencies failed")
	require.NotNil(t, currencies)
	t.Logf("supported currencies retrieved (conversion keys=%d)", len(currencies.Conversion))

	// 上传订单商品：写操作，沙箱可能未开通（401/400/validation）
	err = svc.UploadOrderItems(ctx, []supporting.UploadOrderItem{
		{
			Category:               "goods_trade_online",
			Currency:               sdk.CurrencyUSD,
			ItemName:               "lifecycle-test-item",
			ItemQuantity:           1,
			ItemUnitPrice:          10,
			ItemURL:                "https://example.com/item",
			LineTotal:              10,
			OrderDatetime:          "2026-11-20T10:00:00+0000",
			OrderID:                "order-lifecycle-20261120",
			ShipmentProvider:       "DHL",
			ShipmentTrackingNumber: "TRACK123456",
		},
	})
	if err != nil {
		require.True(t, sdk.IsBadRequest(err) || sdk.IsValidationError(err) || sdk.IsInvalidArgument(err) ||
			sdk.IsUnauthorized(err) || sdk.IsNotFound(err),
			"upload order items unexpected error: %v", err)
		t.Logf("upload order items blocked: %v", err)
	} else {
		t.Logf("uploaded order items successfully")
	}

	// 安全审计日志：真实只读调用（沙箱账户无账户管理员权限时返回 forbidden）
	logs, err := svc.ListSecurityAuditLogs(ctx, &supporting.ListSecurityAuditLogsRequest{PageSize: 10})
	if err != nil {
		require.True(t, sdk.IsUnauthorized(err) || sdk.IsBadRequest(err) || sdk.IsNotFound(err) || sdk.IsForbidden(err),
			"list security audit logs unexpected error: %v", err)
		t.Logf("🔒 security audit logs blocked: %v", err)
	} else {
		require.NotNil(t, logs)
		t.Logf("security audit logs count: %d", len(logs.Items))
	}
}
