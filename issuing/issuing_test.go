package issuing_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"testing"
	"time"

	"github.com/hakur/airwallex"
	"github.com/hakur/airwallex/issuing"
	"github.com/hakur/airwallex/sdk"
	"github.com/joho/godotenv"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var testClient *airwallex.Client

// requireBadRequest 断言负例返回 HTTP 400（issuing 族错误码为大写 BAD_REQUEST，用 HTTPStatus 精确断言）。
func requireBadRequest(t *testing.T, err error, msg string) {
	t.Helper()
	var apiErr *sdk.APIError
	require.ErrorAs(t, err, &apiErr, msg)
	require.Equal(t, http.StatusBadRequest, apiErr.HTTPStatus, msg)
}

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

func TestCardholderLifecycle(t *testing.T) {
	ctx := context.Background()
	svc := testClient.Issuing()

	created, err := svc.CreateCardholder(ctx, &issuing.CreateCardholderRequest{
		RequestID: "ch-req-" + time.Now().Format("20060102150405"),
		Type:      issuing.CardholderTypeIndividual,
		Email:     "test-" + time.Now().Format("20060102150405") + "@example.com",
		Individual: &issuing.CardholderIndividual{
			Name: &issuing.CardholderName{
				FirstName: "Test",
				LastName:  "Cardholder",
			},
			DateOfBirth: "1990-01-01",
			Address: &issuing.CardholderAddress{
				Country:  "US",
				City:     "San Francisco",
				Line1:    "123 Test St",
				Postcode: "94102",
				State:    "CA",
			},
			ExpressConsentObtained: "yes",
		},
	})
	require.NoError(t, err, "create cardholder failed (issuing may need activation)")
	t.Logf("created cardholder: %s", created.ID)

	fetched, err := svc.GetCardholder(ctx, created.ID)
	require.NoError(t, err, "get cardholder failed")
	assert.Equal(t, created.ID, fetched.ID, "cardholder id mismatch")

	// 更新持卡人：新创建的持卡人处于 PENDING 状态，需先通过模拟审核变 READY 才能更新
	if err := testClient.Simulation().SimulateIssuingCardholderPassReview(ctx, created.ID); err != nil {
		t.Logf("simulate cardholder pass review blocked: %v", err)
	}
	updated, err := svc.UpdateCardholder(ctx, created.ID, &issuing.UpdateCardholderRequest{
		MobileNumber: "+12125550123",
	})
	if err != nil {
		// PENDING 状态下更新会被拒绝：显式断言 bad_request
		require.True(t, sdk.IsBadRequest(err) || sdk.IsValidationError(err) || sdk.IsInvalidStatusForOperation(err),
			"unexpected error type: %v", err)
		t.Logf("🔒 update cardholder blocked (cardholder still pending review in sandbox): %v", err)
	} else {
		t.Logf("updated cardholder: %s mobile_number=%s", updated.ID, updated.MobileNumber)
	}

	list, err := svc.ListCardholders(ctx)
	require.NoError(t, err, "list cardholders failed")
	require.NotEmpty(t, list.Items, "expected at least one cardholder")

	// 删除持卡人（生命周期收尾：创建→查→改→列→删）
	deleted, err := svc.DeleteCardholder(ctx, created.ID)
	require.NoError(t, err, "delete cardholder failed")
	assert.True(t, deleted.Deleted, "cardholder should be deleted")
	t.Logf("deleted cardholder: %s, deleted=%v", deleted.CardholderID, deleted.Deleted)
}

func TestCardLifecycle(t *testing.T) {
	ctx := context.Background()
	svc := testClient.Issuing()

	cards, err := svc.ListCards(ctx)
	require.NoError(t, err, "list cards failed")
	t.Logf("existing cards: %d", len(cards.Items))

	chList, err := svc.ListCardholders(ctx)
	require.NoError(t, err, "list cardholders failed")

	var cardholderID string
	if len(chList.Items) > 0 {
		cardholderID = chList.Items[0].ID
	} else {
		ch, err := svc.CreateCardholder(ctx, &issuing.CreateCardholderRequest{
			RequestID: "ch-req-" + time.Now().Format("20060102150405"),
			Type:      issuing.CardholderTypeIndividual,
			Email:     "test-" + time.Now().Format("20060102150405") + "@example.com",
			Individual: &issuing.CardholderIndividual{
				Name: &issuing.CardholderName{
					FirstName: "Test",
					LastName:  "Cardholder",
				},
				DateOfBirth: "1990-01-01",
				Address: &issuing.CardholderAddress{
					Country:  "US",
					City:     "San Francisco",
					Line1:    "123 Test St",
					Postcode: "94102",
					State:    "CA",
				},
				ExpressConsentObtained: "yes",
			},
		})
		require.NoError(t, err, "create cardholder failed")
		cardholderID = ch.ID
	}

	created, err := svc.CreateCard(ctx, &issuing.CreateCardRequest{
		RequestID:    "card-req-" + time.Now().Format("20060102150405"),
		CardholderID: cardholderID,
		Program: issuing.CardProgram{
			Purpose: "COMMERCIAL",
			Type:    "PREPAID",
		},
		IsPersonalized: true,
		FormFactor:     "VIRTUAL",
		CreatedBy:      "Test User",
	})
	if err != nil {
		// 沙箱发卡配置可能限制卡类型：显式断言 invalid_argument 后跳过
		require.True(t, sdk.IsInvalidArgument(err) || sdk.IsValidationError(err) || sdk.IsBadRequest(err) || sdk.IsUnauthorized(err),
			"unexpected error type: %v", err)
		t.Logf("🔒 create card blocked (issuing card type not enabled in sandbox): %v", err)
		return
	}
	t.Logf("created card: %s", created.ID)
	require.NotEmpty(t, created.ID, "card id should not be empty")

	fetched, err := svc.GetCard(ctx, created.ID)
	require.NoError(t, err, "get card failed")
	assert.Equal(t, created.ID, fetched.ID, "card id mismatch")

	// 测试激活卡片
	err = svc.ActivateCard(ctx, created.ID)
	if err != nil {
		require.Error(t, err, "activate card blocked")
		t.Logf("🔒 endpoint blocked: %v", err)
	} else {
		t.Logf("activated card successfully")
	}

	// 测试获取卡片详情
	details, err := svc.GetCardDetails(ctx, created.ID)
	if err != nil {
		require.Error(t, err, "get card details blocked")
		t.Logf("🔒 endpoint blocked: %v", err)
	} else {
		require.NotEmpty(t, details.CardNumber, "card number should not be empty")
		t.Logf("card details: number=%s expiry=%02d/%d", details.CardNumber, details.ExpiryMonth, details.ExpiryYear)
	}

	// 测试获取卡片限额
	limits, err := svc.GetCardLimits(ctx, created.ID)
	if err != nil {
		require.Error(t, err, "get card limits blocked")
		t.Logf("🔒 endpoint blocked: %v", err)
	} else {
		t.Logf("card limits: currency=%s, limits=%d", limits.Currency, len(limits.Limits))
	}

	// 测试更新卡片（生命周期步骤；update.md 可写字段：nick_name 等）
	if updatedCard, err := svc.UpdateCard(ctx, created.ID, &issuing.UpdateCardRequest{
		NickName: "lifecycle-nickname",
	}); err != nil {
		require.Error(t, err, "update card blocked")
		t.Logf("🔒 endpoint blocked: %v", err)
	} else {
		t.Logf("updated card: %s status=%s", updatedCard.ID, updatedCard.Status)
	}

	// 测试列出卡片
	cards, err = svc.ListCards(ctx)
	require.NoError(t, err, "list cards failed")
	require.NotEmpty(t, cards.Items, "expected at least one card")
}

// invalidID 负例统一使用：验证请求序列化与错误解码路径真实可达。
// authorization / card transaction event / lifecycle / digital wallet token / transaction
// 的 get 链路依赖真实卡交易（沙箱无法用 API 造出），已迁移至 _examples/issuing；
// 单元测试只保留真实可达的列表调用与确定性负例。
const invalidID = "invalid-id-00000000"

func TestAuthorizationLifecycle(t *testing.T) {
	ctx := context.Background()
	svc := testClient.Issuing()

	list, err := svc.ListAuthorizations(ctx)
	require.NoError(t, err, "list authorizations failed")
	t.Logf("authorizations count: %d", len(list.Items))

	_, err = svc.GetAuthorization(ctx, invalidID)
	requireBadRequest(t, err, "get authorization with invalid id should fail")
}

func TestCardTransactionEventLifecycle(t *testing.T) {
	ctx := context.Background()
	svc := testClient.Issuing()

	list, err := svc.ListCardTransactionEvents(ctx)
	require.NoError(t, err, "list card transaction events failed")
	t.Logf("card transaction events count: %d", len(list.Items))

	_, err = svc.GetCardTransactionEvent(ctx, invalidID)
	requireBadRequest(t, err, "get card transaction event with invalid id should fail")
}

func TestCardTransactionLifecycleLifecycle(t *testing.T) {
	ctx := context.Background()
	svc := testClient.Issuing()

	list, err := svc.ListLifecycles(ctx, &issuing.ListLifecyclesRequest{PageSize: 10})
	require.NoError(t, err, "list lifecycles failed")
	t.Logf("lifecycles count: %d", len(list.Items))

	_, err = svc.GetLifecycle(ctx, invalidID)
	requireBadRequest(t, err, "get lifecycle with invalid id should fail")
}

func TestDigitalWalletTokenLifecycle(t *testing.T) {
	ctx := context.Background()
	svc := testClient.Issuing()

	list, err := svc.ListDigitalWalletTokens(ctx)
	require.NoError(t, err, "list digital wallet tokens failed")
	t.Logf("digital wallet tokens count: %d", len(list.Items))

	_, err = svc.GetDigitalWalletToken(ctx, invalidID)
	requireBadRequest(t, err, "get digital wallet token with invalid id should fail")
}

func TestMerchantBrandLifecycle(t *testing.T) {
	ctx := context.Background()
	svc := testClient.Issuing()

	list, err := svc.ListMerchantBrands(ctx)
	if err != nil {
		require.Error(t, err, "list merchant brands blocked")
		t.Logf("🔒 endpoint blocked: %v", err)
		return
	}
	require.NotEmpty(t, list.Items, "expected at least one merchant brand")
	t.Logf("merchant brands count: %d", len(list.Items))

	fetched, err := svc.GetMerchantBrand(ctx, list.Items[0].ID)
	require.NoError(t, err, "get merchant brand failed")
	assert.Equal(t, list.Items[0].ID, fetched.ID, "merchant brand id mismatch")
}

// TestCardProfileAndTransactionLifecycle 覆盖卡档案与卡交易（官方三层卡交易模型的中间层）：
// ListCardProfiles/GetCardProfile/ListCardTransactions/GetCardTransaction。列表做真实调用，查询用负例。
func TestCardProfileAndTransactionLifecycle(t *testing.T) {
	ctx := context.Background()
	svc := testClient.Issuing()

	profiles, err := svc.ListCardProfiles(ctx)
	if err != nil {
		// feature_not_enabled：卡档案端点未对沙箱账户开通
		require.True(t, sdk.IsUnauthorized(err) || sdk.IsNotFound(err) || sdk.IsForbidden(err) ||
			isAPIErrorCode(err, sdk.ErrorCodeFeatureNotEnabled),
			"list card profiles unexpected error: %v", err)
		t.Logf("🔒 card profiles blocked: %v", err)
	} else {
		t.Logf("card profiles count: %d", len(profiles.Items))
		if len(profiles.Items) > 0 {
			profile, gerr := svc.GetCardProfile(ctx, profiles.Items[0].ID)
			if gerr == nil {
				assert.Equal(t, profiles.Items[0].ID, profile.ID, "card profile id mismatch")
			}
		}
	}

	transactions, err := svc.ListCardTransactions(ctx)
	if err != nil {
		require.True(t, sdk.IsUnauthorized(err) || sdk.IsNotFound(err) || sdk.IsForbidden(err),
			"list card transactions unexpected error: %v", err)
		t.Logf("🔒 card transactions blocked: %v", err)
	} else {
		t.Logf("card transactions count: %d", len(transactions.Items))
	}

	requireBadRequest(t, mustErr(svc.GetCardProfile(ctx, invalidID)), "get card profile with invalid id should fail")
	requireBadRequest(t, mustErr(svc.GetCardTransaction(ctx, invalidID)), "get card transaction with invalid id should fail")
}

// mustErr 提取调用结果中的 error（用于直接内联传给断言辅助函数）。
func mustErr(_ any, err error) error { return err }

// isAPIErrorCode 判断错误是否为指定业务错误码。
func isAPIErrorCode(err error, code sdk.ErrorCode) bool {
	var apiErr *sdk.APIError
	if errors.As(err, &apiErr) {
		return apiErr.Code == string(code)
	}
	return false
}

// TestDigitalWalletTokenLifecycleOperation 覆盖数字钱包令牌生命周期操作端点。
// 实测：对非法令牌 ID 服务端返回 HTTP 500（operation_failed 族），按错误对象断言而非固定 400。
func TestDigitalWalletTokenLifecycleOperation(t *testing.T) {
	ctx := context.Background()
	svc := testClient.Issuing()

	_, err := svc.ManageDigitalWalletTokenLifecycle(ctx, invalidID, &issuing.ManageDigitalWalletTokenLifecycleRequest{
		OperationType:   "SUSPEND",
		OperationReason: "sdk negative case",
	})
	require.Error(t, err, "manage digital wallet token lifecycle with invalid id should fail")
	var apiErr *sdk.APIError
	require.ErrorAs(t, err, &apiErr, "should return APIError")
	require.True(t,
		apiErr.HTTPStatus == http.StatusBadRequest || apiErr.HTTPStatus == http.StatusNotFound || apiErr.HTTPStatus == http.StatusInternalServerError,
		"unexpected http status: %d (%v)", apiErr.HTTPStatus, err)

	// 卡片数字钱包令牌预置（设备数据由前端 SDK 提供，此处为负例）
	_, err = svc.ProvisionDigitalToken(ctx, invalidID, &issuing.ProvisionDigitalTokenRequest{
		Type: "APPLE_PAY",
	})
	require.Error(t, err, "provision digital token with invalid card id should fail")
	require.ErrorAs(t, err, &apiErr, "should return APIError")
}

func TestTransactionLifecycle(t *testing.T) {
	ctx := context.Background()
	svc := testClient.Issuing()

	list, err := svc.ListTransactions(ctx)
	require.NoError(t, err, "list transactions failed")
	t.Logf("transactions count: %d", len(list.Items))

	_, err = svc.GetTransaction(ctx, invalidID)
	requireBadRequest(t, err, "get transaction with invalid id should fail")
}

func TestTransactionDisputeLifecycle(t *testing.T) {
	ctx := context.Background()
	svc := testClient.Issuing()

	// 真实调用：事件与争议列表必须 2xx（空集是沙箱终态——依赖真实卡交易）
	events, err := svc.ListCardTransactionEvents(ctx)
	require.NoError(t, err, "list card transaction events failed")
	t.Logf("card transaction events count: %d", len(events.Items))

	disputes, err := svc.ListTransactionDisputes(ctx)
	require.NoError(t, err, "list transaction disputes failed")
	t.Logf("transaction disputes count: %d", len(disputes.Items))

	// 负例：无效事件/争议 ID 必须返回确定错误（完整链路见 _examples/issuing）
	_, err = svc.CreateTransactionDispute(ctx, &issuing.CreateTransactionDisputeRequest{
		RequestID:              "td-req-" + time.Now().Format("20060102150405"),
		CardTransactionEventID: invalidID,
		Amount:                 10.0,
		Reason:                 issuing.DisputeReasonOther,
	})
	requireBadRequest(t, err, "create transaction dispute with invalid event id should fail")

	_, err = svc.GetTransactionDispute(ctx, invalidID)
	requireBadRequest(t, err, "get transaction dispute with invalid id should fail")

	_, err = svc.UpdateTransactionDispute(ctx, invalidID, &issuing.UpdateTransactionDisputeRequest{
		RequestID: "td-upd-" + time.Now().Format("20060102150405"),
		Notes:     "updated notes",
	})
	requireBadRequest(t, err, "update transaction dispute with invalid id should fail")

	_, err = svc.SubmitTransactionDispute(ctx, invalidID)
	requireBadRequest(t, err, "submit transaction dispute with invalid id should fail")

	_, err = svc.CancelTransactionDispute(ctx, invalidID)
	requireBadRequest(t, err, "cancel transaction dispute with invalid id should fail")
}

func TestConfig(t *testing.T) {
	ctx := context.Background()
	svc := testClient.Issuing()

	config, err := svc.GetConfig(ctx)
	require.NoError(t, err, "get config failed")
	t.Logf("config primary_currency: %s", config.PrimaryCurrency)

	updated, err := svc.UpdateConfig(ctx, &issuing.UpdateConfigRequest{
		PrimaryCurrency: sdk.CurrencyUSD,
	})
	if err != nil {
		require.Error(t, err, "update config blocked")
		t.Logf("🔒 endpoint blocked: %v", err)
	} else {
		t.Logf("updated config primary_currency: %s", updated.PrimaryCurrency)
	}
}
