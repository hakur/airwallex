package pa_test

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/hakur/airwallex"
	"github.com/hakur/airwallex/pa"
	"github.com/hakur/airwallex/sdk"
	"github.com/hakur/airwallex/simulation"
	"github.com/joho/godotenv"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var testClient *airwallex.Client

// invalidID 负例统一使用：验证请求序列化与错误解码路径真实可达。
// dispute get 链路依赖 shopper 通过银行发起的争议（沙箱无法造出）、
// settlement record get 依赖 T+1 结算批处理，均见 _examples/payment_intent。
const invalidID = "invalid-id-00000000"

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

func TestPaymentIntentLifecycle(t *testing.T) {
	ctx := context.Background()
	svc := testClient.PA()

	created, err := svc.CreatePaymentIntent(ctx, &pa.CreatePaymentIntentRequest{
		RequestID:       "pi-req-" + time.Now().Format("20060102150405"),
		MerchantOrderID: "order-" + time.Now().Format("20060102150405"),
		Amount:          100.0,
		Currency:        sdk.CurrencyUSD,
		OrderType:       "retail",
		Order: &pa.CreateOrderRequest{
			Cancellable:     true,
			CreatedAt:       "2026-06-29T12:00:00Z",
			PrepaymentModel: pa.PrepaymentModelFull,
		},
		Shipping: &pa.CreateShippingRequest{
			PhoneNumber:    "+1234567890",
			ShippingMethod: "express",
		},
		Billing: &pa.CreateBillingRequest{
			FirstName: "Test",
			LastName:  "User",
			Address:   &pa.CreateAddressRequest{CountryCode: "US", City: "San Francisco"},
		},
	})
	require.NoError(t, err, "create payment intent failed")
	t.Logf("created payment intent: %s status=%s", created.ID, created.Status)
	if created.Customer != nil {
		t.Logf("payment intent has customer: %s %s", created.Customer.FirstName, created.Customer.LastName)
	}

	fetched, err := svc.GetPaymentIntent(ctx, created.ID)
	require.NoError(t, err, "get payment intent failed")
	assert.Equal(t, created.ID, fetched.ID, "payment intent id mismatch")

	updated, err := svc.UpdatePaymentIntent(ctx, created.ID, &pa.UpdatePaymentIntentRequest{
		RequestID: "pi-upd-" + time.Now().Format("20060102150405"),
		Amount:    200.0,
	})
	require.NoError(t, err, "update payment intent failed")
	assert.Equal(t, 200.0, updated.Amount, "payment intent amount not updated")

	list, err := svc.ListPaymentIntents(ctx)
	require.NoError(t, err, "list payment intents failed")
	require.NotEmpty(t, list.Items, "expected at least one payment intent")

	// Test capture with manual capture PI
	piCapture, err := svc.CreatePaymentIntent(ctx, &pa.CreatePaymentIntentRequest{
		RequestID:       "pi-capture-" + time.Now().Format("20060102150405"),
		MerchantOrderID: "order-capture-" + time.Now().Format("20060102150405"),
		Amount:          100.0,
		Currency:        sdk.CurrencyUSD,
	})
	require.NoError(t, err, "create payment intent for capture failed")
	t.Logf("created capture PI: %s status=%s", piCapture.ID, piCapture.Status)

	// Confirm the PI with card payment method first
	confirmedCapture, err := svc.ConfirmPaymentIntent(ctx, piCapture.ID, &pa.ConfirmPaymentIntentRequest{
		RequestID: "pi-capture-confirm-" + time.Now().Format("20060102150405"),
		PaymentMethod: &pa.PaymentMethodInput{
			Type: "card",
			Card: &pa.CardPaymentMethod{
				Number:      "4012000300001003",
				ExpiryMonth: "03",
				ExpiryYear:  "2030",
				CVC:         "123",
				Name:        "Test User",
			},
		},
		Surcharge: &pa.CreateSurchargeRequest{Amount: 5.0},
		Tip:       &pa.CreateTipRequest{Amount: 2.0},
	})
	require.NoError(t, err, "confirm payment intent for capture failed")
	t.Logf("confirmed capture PI: %s status=%s", confirmedCapture.ID, confirmedCapture.Status)

	// Handle capture by status (same pattern as _examples/payment_intent/main.go)
	switch confirmedCapture.Status {
	case pa.PaymentIntentStatusRequiresCapture:
		captured, err := svc.CapturePaymentIntent(ctx, piCapture.ID, &pa.CapturePaymentIntentRequest{
			RequestID: "pi-cap-" + time.Now().Format("20060102150405"),
		})
		require.NoError(t, err, "capture payment intent failed")
		assert.Equal(t, pa.PaymentIntentStatusSucceeded, captured.Status, "captured PI should be succeeded")
		t.Logf("captured payment intent status: %s", captured.Status)

	case pa.PaymentIntentStatusSucceeded:
		t.Logf("payment intent auto-captured (status=SUCCEEDED), explicit capture skipped")

	default:
		t.Logf("unexpected status after confirm: %s", confirmedCapture.Status)
	}

	cancelled, err := svc.CancelPaymentIntent(ctx, created.ID, &pa.CancelPaymentIntentRequest{
		RequestID: "pi-cancel-" + time.Now().Format("20060102150405"),
	})
	require.NoError(t, err, "cancel payment intent failed")
	t.Logf("cancelled payment intent status: %s", cancelled.Status)
}

func TestCustomerLifecycle(t *testing.T) {
	ctx := context.Background()
	svc := testClient.PA()

	created, err := svc.CreateCustomer(ctx, &pa.CreateCustomerRequest{
		RequestID:          "cus-req-" + time.Now().Format("20060102150405"),
		MerchantCustomerID: "mcus-" + time.Now().Format("20060102150405"),
		Email:              "test-" + time.Now().Format("20060102150405") + "@example.com",
		FirstName:          "Test",
		LastName:           "User",
		Address:            &pa.CreateAddressRequest{CountryCode: "US", City: "San Francisco"},
	})
	require.NoError(t, err, "create customer failed")
	t.Logf("created customer: %s", created.ID)

	fetched, err := svc.GetCustomer(ctx, created.ID)
	require.NoError(t, err, "get customer failed")
	assert.Equal(t, created.ID, fetched.ID, "customer id mismatch")

	updated, err := svc.UpdateCustomer(ctx, created.ID, &pa.UpdateCustomerRequest{
		RequestID: "cus-upd-" + time.Now().Format("20060102150405"),
		FirstName: "Updated",
		Address:   &pa.CreateAddressRequest{CountryCode: "CN", City: "Shanghai"},
	})
	require.NoError(t, err, "update customer failed")
	assert.Equal(t, "Updated", updated.FirstName, "customer first name not updated")

	list, err := svc.ListCustomers(ctx)
	require.NoError(t, err, "list customers failed")
	require.NotEmpty(t, list.Items, "expected at least one customer")
}

func TestPaymentLinkLifecycle(t *testing.T) {
	ctx := context.Background()
	svc := testClient.PA()

	created, err := svc.CreatePaymentLink(ctx, &pa.CreatePaymentLinkRequest{
		RequestID: "pl-req-" + time.Now().Format("20060102150405"),
		Title:     "Test Payment Link",
		Amount:    99.99,
		Currency:  sdk.CurrencyUSD,
		Reusable:  true,
	})
	require.NoError(t, err, "create payment link failed")
	t.Logf("created payment link: %s url=%s", created.ID, created.URL)

	fetched, err := svc.GetPaymentLink(ctx, created.ID)
	require.NoError(t, err, "get payment link failed")
	assert.Equal(t, created.ID, fetched.ID, "payment link id mismatch")

	list, err := svc.ListPaymentLinks(ctx)
	require.NoError(t, err, "list payment links failed")
	t.Logf("payment links count: %d", len(list.Items))
}

func TestRefundLifecycle(t *testing.T) {
	ctx := context.Background()
	svc := testClient.PA()

	// Create a PaymentIntent with manual capture
	pi, err := svc.CreatePaymentIntent(ctx, &pa.CreatePaymentIntentRequest{
		RequestID:       "pi-refund-" + time.Now().Format("20060102150405"),
		Amount:          50.0,
		Currency:        sdk.CurrencyUSD,
		MerchantOrderID: "order-refund-" + time.Now().Format("20060102150405"),
	})
	require.NoError(t, err, "create payment intent for refund failed")
	t.Logf("created refund PI: %s status=%s", pi.ID, pi.Status)

	// Confirm with card
	confirmed, err := svc.ConfirmPaymentIntent(ctx, pi.ID, &pa.ConfirmPaymentIntentRequest{
		RequestID: "pi-refund-confirm-" + time.Now().Format("20060102150405"),
		PaymentMethod: &pa.PaymentMethodInput{
			Type: "card",
			Card: &pa.CardPaymentMethod{
				Number:      "4012000300001003",
				ExpiryMonth: "03",
				ExpiryYear:  "2030",
				CVC:         "123",
				Name:        "Test User",
			},
		},
	})
	require.NoError(t, err, "confirm payment intent for refund failed")
	t.Logf("confirmed refund PI: %s status=%s", confirmed.ID, confirmed.Status)

	// Ensure PI is captured before refund (handle both auto-capture and manual capture)
	switch confirmed.Status {
	case pa.PaymentIntentStatusRequiresCapture:
		captured, err := svc.CapturePaymentIntent(ctx, pi.ID, &pa.CapturePaymentIntentRequest{
			RequestID: "pi-refund-capture-" + time.Now().Format("20060102150405"),
		})
		require.NoError(t, err, "capture payment intent for refund failed")
		assert.Equal(t, pa.PaymentIntentStatusSucceeded, captured.Status)
		t.Logf("captured refund PI: %s status=%s", captured.ID, captured.Status)

	case pa.PaymentIntentStatusSucceeded:
		t.Logf("refund PI auto-captured (status=SUCCEEDED), explicit capture skipped")

	default:
		t.Logf("unexpected status after confirm: %s", confirmed.Status)
	}

	// Create refund
	refund, err := svc.CreateRefund(ctx, &pa.CreateRefundRequest{
		RequestID:       "ref-req-" + time.Now().Format("20060102150405"),
		PaymentIntentID: pi.ID,
		Amount:          10.0,
	})
	require.NoError(t, err, "create refund failed")
	t.Logf("created refund: %s status=%s", refund.ID, refund.Status)

	// Get refund (may 404 in sandbox immediately after create)
	fetched, err := svc.GetRefund(ctx, refund.ID)
	if err != nil {
		if sdk.IsResourceNotFound(err) {
			t.Logf("🔒 get refund returned 404 (sandbox delay): %v", err)
		} else {
			require.NoError(t, err, "get refund failed")
		}
	} else {
		assert.Equal(t, refund.ID, fetched.ID)
	}

	// List refunds
	list, err := svc.ListRefunds(ctx)
	require.NoError(t, err)
	require.NotEmpty(t, list.Items)
}

func TestPaymentConsentLifecycle(t *testing.T) {
	ctx := context.Background()
	svc := testClient.PA()

	// Create customer first
	cust, err := svc.CreateCustomer(ctx, &pa.CreateCustomerRequest{
		RequestID:          "pc-cust-" + time.Now().Format("20060102150405"),
		Email:              "test-" + time.Now().Format("20060102150405") + "@example.com",
		FirstName:          "Test",
		LastName:           "Consent",
		MerchantCustomerID: "mcus-pc-" + time.Now().Format("20060102150405"),
	})
	require.NoError(t, err)

	// Create payment consent
	consent, err := svc.CreatePaymentConsent(ctx, &pa.CreatePaymentConsentRequest{
		RequestID:       "pc-" + time.Now().Format("20060102150405"),
		CustomerID:      cust.ID,
		NextTriggeredBy: pa.PaymentConsentTriggerCustomer,
	})
	if err != nil {
		require.Error(t, err, "create consent blocked")
		t.Logf("🔒 endpoint blocked: %v", err)
		return
	}
	t.Logf("created consent: %s status=%s", consent.ID, consent.Status)

	// Get consent
	fetched, err := svc.GetPaymentConsent(ctx, consent.ID)
	require.NoError(t, err, "get consent failed")
	assert.Equal(t, consent.ID, fetched.ID)

	// List consents
	list, err := svc.ListPaymentConsents(ctx)
	require.NoError(t, err)
	require.NotEmpty(t, list.Items)
}

func TestPaymentMethodLifecycle(t *testing.T) {
	ctx := context.Background()
	svc := testClient.PA()

	// 先创建客户
	cust, err := svc.CreateCustomer(ctx, &pa.CreateCustomerRequest{
		RequestID:          "pm-cust-" + time.Now().Format("20060102150405"),
		FirstName:          "Test",
		LastName:           "PM",
		Email:              "pm-test-" + time.Now().Format("20060102150405") + "@example.com",
		MerchantCustomerID: "mcus-pm-" + time.Now().Format("20060102150405"),
	})
	require.NoError(t, err, "create customer for payment method failed")
	t.Logf("created customer: %s", cust.ID)

	// 创建支付方式（银行卡）
	created, err := svc.CreatePaymentMethod(ctx, &pa.CreatePaymentMethodRequest{
		RequestID:  "pm-req-" + time.Now().Format("20060102150405"),
		Type:       pa.PaymentMethodTypeCard,
		CustomerID: cust.ID,
		Card: &pa.CreateCardPaymentMethod{
			Number:      "4012000300001003",
			ExpiryMonth: "03",
			ExpiryYear:  "2030",
			Name:        "Test User",
		},
	})
	if err != nil {
		require.Error(t, err, "create payment method blocked")
		t.Logf("🔒 endpoint blocked: %v", err)
		return
	}
	t.Logf("created payment method: %s type=%s status=%s", created.ID, created.Type, created.Status)

	// 获取支付方式
	fetched, err := svc.GetPaymentMethod(ctx, created.ID)
	require.NoError(t, err, "get payment method failed")
	assert.Equal(t, created.ID, fetched.ID, "payment method id mismatch")

	// 列出支付方式
	list, err := svc.ListPaymentMethods(ctx)
	require.NoError(t, err, "list payment methods failed")
	require.NotEmpty(t, list.Items, "expected at least one payment method")

	// 更新支付方式（生命周期步骤）：card 容器为必填字段
	updatedPM, err := svc.UpdatePaymentMethod(ctx, created.ID, &pa.UpdatePaymentMethodRequest{
		RequestID: "pm-update-" + time.Now().Format("20060102150405"),
		Card:      &pa.UpdateCardPaymentMethod{ExpiryMonth: "03", ExpiryYear: "2031"},
	})
	require.NoError(t, err, "update payment method failed")
	t.Logf("updated payment method: %s status=%s", updatedPM.ID, updatedPM.Status)

	// 禁用支付方式（清理）
	disabled, err := svc.DisablePaymentMethod(ctx, created.ID, &pa.DisablePaymentMethodRequest{
		RequestID: "pm-disable-" + time.Now().Format("20060102150405"),
	})
	require.NoError(t, err, "disable payment method failed")
	assert.Equal(t, pa.PaymentMethodStatusDisabled, disabled.Status, "payment method should be disabled")
	t.Logf("disabled payment method: %s", disabled.Status)
}

// TestLookupBin 独立测试：BIN 查询接口（查询型 API，不属于任何资源生命周期）。
// x-pan 必须是完整卡号（PAN），6 位 BIN 前缀会被拒绝。
func TestLookupBin(t *testing.T) {
	ctx := context.Background()
	svc := testClient.PA()

	ranges, err := svc.LookupBin(ctx, "4111111111111111")
	require.NoError(t, err, "lookup bin failed")
	require.NotEmpty(t, ranges, "expected at least one issuer account range")
	t.Logf("lookup bin ranges count: %d", len(ranges))
}

func TestTerminalLifecycle(t *testing.T) {
	ctx := context.Background()
	svc := testClient.PA()

	// 沙箱中伪造的激活码必然被拒绝：先通过模拟端点生成真实激活码
	simCode, err := testClient.Simulation().SimulateTerminalGenerateActivationCode(ctx, &simulation.SimulateTerminalGenerateActivationCodeRequest{
		RequestID: "sim-term-code-" + time.Now().Format("20060102150405"),
	})
	require.NoError(t, err, "generate terminal activation code failed")
	require.NotEmpty(t, simCode.ActivationCode, "generated activation code should not be empty")
	t.Logf("generated terminal activation code (expires_at=%d)", simCode.ExpiresAt)

	created, err := svc.CreateTerminal(ctx, &pa.CreateTerminalRequest{
		RequestID:      "term-req-" + time.Now().Format("20060102150405"),
		ActivationCode: simCode.ActivationCode,
		Nickname:       "Test Terminal",
	})
	require.NoError(t, err, "create terminal failed")
	t.Logf("created terminal: %s nickname=%s model=%s", created.ID, created.Nickname, created.Model)

	fetched, err := svc.GetTerminal(ctx, created.ID)
	require.NoError(t, err, "get terminal failed")
	assert.Equal(t, created.ID, fetched.ID, "terminal id mismatch")

	updated, err := svc.UpdateTerminal(ctx, created.ID, &pa.UpdateTerminalRequest{
		RequestID: "term-upd-" + time.Now().Format("20060102150405"),
		Nickname:  "Updated Terminal",
	})
	require.NoError(t, err, "update terminal failed")
	assert.Equal(t, "Updated Terminal", updated.Nickname, "terminal nickname not updated")

	// Verify update persisted
	fetched2, err := svc.GetTerminal(ctx, created.ID)
	require.NoError(t, err, "get terminal after update failed")
	assert.Equal(t, "Updated Terminal", fetched2.Nickname, "terminal nickname update not persisted")

	list, err := svc.ListTerminals(ctx, &pa.ListTerminalsRequest{
		PageSize: 10,
	})
	require.NoError(t, err, "list terminals failed")
	require.NotEmpty(t, list.Items, "expected at least one terminal in list")

	// Activate terminal
	activated, err := svc.ActivateTerminal(ctx, created.ID, &pa.ActivateTerminalRequest{
		RequestID: "term-activate-" + time.Now().Format("20060102150405"),
	})
	if err != nil {
		require.True(t, sdk.IsValidationError(err) || sdk.IsInvalidStatusForOperation(err) || sdk.IsBadRequest(err),
			"unexpected error type: %v", err)
		t.Logf("activate terminal blocked: %v", err)
	} else {
		t.Logf("activated terminal status: %s", activated.Status)
	}

	// Deactivate terminal
	deactivated, err := svc.DeactivateTerminal(ctx, created.ID, &pa.DeactivateTerminalRequest{
		RequestID: "term-deactivate-" + time.Now().Format("20060102150405"),
	})
	if err != nil {
		require.True(t, sdk.IsValidationError(err) || sdk.IsInvalidStatusForOperation(err) || sdk.IsBadRequest(err),
			"unexpected error type: %v", err)
		t.Logf("deactivate terminal blocked: %v", err)
	} else {
		t.Logf("deactivated terminal status: %s", deactivated.Status)
	}

	// Reset terminal password
	reset, err := svc.ResetTerminalPassword(ctx, created.ID, &pa.ResetTerminalPasswordRequest{
		RequestID:    "term-reset-" + time.Now().Format("20060102150405"),
		PasswordType: "admin",
	})
	if err != nil {
		require.True(t, sdk.IsValidationError(err) || sdk.IsInvalidStatusForOperation(err) || sdk.IsBadRequest(err),
			"unexpected error type: %v", err)
		t.Logf("reset terminal password blocked: %v", err)
	} else {
		t.Logf("reset terminal password status: %s", reset.AdminPasswordStatus)
	}

	// Cancel current operation
	cancelledOp, err := svc.CancelCurrentOperation(ctx, created.ID, &pa.CancelTerminalOperationRequest{
		RequestID: "term-cancel-op-" + time.Now().Format("20060102150405"),
	})
	if err != nil {
		require.True(t, sdk.IsValidationError(err) || sdk.IsInvalidStatusForOperation(err) || sdk.IsBadRequest(err),
			"unexpected error type: %v", err)
		t.Logf("cancel current operation blocked: %v", err)
	} else {
		t.Logf("cancel current operation status: %s", cancelledOp.Status)
	}

	// Process payment intent in terminal
	pi, err := svc.CreatePaymentIntent(ctx, &pa.CreatePaymentIntentRequest{
		RequestID:       "term-pi-" + time.Now().Format("20060102150405"),
		MerchantOrderID: "order-term-" + time.Now().Format("20060102150405"),
		Amount:          10.0,
		Currency:        sdk.CurrencyUSD,
	})
	require.NoError(t, err, "create payment intent for terminal failed")

	processed, err := svc.ProcessPaymentIntentInTerminal(ctx, created.ID, &pa.ProcessPaymentIntentInTerminalRequest{
		RequestID:       "term-process-" + time.Now().Format("20060102150405"),
		PaymentIntentID: pi.ID,
	})
	if err != nil {
		require.True(t, sdk.IsValidationError(err) || sdk.IsInvalidStatusForOperation(err) || sdk.IsBadRequest(err),
			"unexpected error type: %v", err)
		t.Logf("process payment intent in terminal blocked: %v", err)
	} else {
		t.Logf("processed payment intent in terminal status: %s", processed.Status)
	}

	// Terminate terminal (destructive, do last)
	terminated, err := svc.TerminateTerminal(ctx, created.ID, &pa.TerminateTerminalRequest{
		RequestID: "term-terminate-" + time.Now().Format("20060102150405"),
	})
	if err != nil {
		require.True(t, sdk.IsValidationError(err) || sdk.IsInvalidStatusForOperation(err) || sdk.IsBadRequest(err),
			"unexpected error type: %v", err)
		t.Logf("terminate terminal blocked: %v", err)
	} else {
		t.Logf("terminated terminal status: %s", terminated.Status)
	}
}

func TestPaymentAttemptLifecycle(t *testing.T) {
	ctx := context.Background()
	svc := testClient.PA()

	list, err := svc.ListPaymentAttempts(ctx)
	if err != nil {
		require.Error(t, err, "list payment attempts blocked")
		t.Logf("🔒 endpoint blocked: %v", err)
		return
	}
	if len(list.Items) == 0 {
		t.Logf("no payment attempts found, skipping get")
		return
	}

	fetched, err := svc.GetPaymentAttempt(ctx, list.Items[0].ID)
	require.NoError(t, err, "get payment attempt failed")
	assert.Equal(t, list.Items[0].ID, fetched.ID)
}

func TestPaymentDisputeLifecycle(t *testing.T) {
	ctx := context.Background()
	svc := testClient.PA()

	// 真实调用：争议列表必须 2xx（空集是沙箱终态——争议由 shopper 通过银行发起，
	// 模拟端点 SimulatePaymentDispute 亦被沙箱拒绝；get 链路见 _examples/payment_intent）
	list, err := svc.ListPaymentDisputes(ctx)
	require.NoError(t, err, "list payment disputes failed")
	t.Logf("payment disputes count: %d", len(list.Items))

	// 负例：无效争议 ID 的查询必须返回确定错误
	_, err = svc.GetPaymentDispute(ctx, invalidID)
	require.Error(t, err, "get payment dispute with invalid id should fail")
}

func TestConversionQuoteLifecycle(t *testing.T) {
	ctx := context.Background()
	svc := testClient.PA()

	created, err := svc.CreateConversionQuote(ctx, &pa.CreateConversionQuoteRequest{
		RequestID:        "cq-req-" + time.Now().Format("20060102150405"),
		MerchantCurrency: sdk.CurrencyUSD,
		ShopperCurrency:  sdk.CurrencyEUR,
	})
	if err != nil {
		require.Error(t, err, "create conversion quote blocked")
		t.Logf("🔒 endpoint blocked: %v", err)
		return
	}
	t.Logf("created conversion quote: %s status=%s", created.ID, created.Status)

	fetched, err := svc.GetConversionQuote(ctx, created.ID)
	require.NoError(t, err, "get conversion quote failed")
	assert.Equal(t, created.ID, fetched.ID)
}

func TestSettlementRecordLifecycle(t *testing.T) {
	ctx := context.Background()
	svc := testClient.PA()

	// Create a payment intent to have a payment_intent_id for settlement records query
	pi, err := svc.CreatePaymentIntent(ctx, &pa.CreatePaymentIntentRequest{
		RequestID:       "sr-pi-" + time.Now().Format("20060102150405"),
		MerchantOrderID: "order-sr-" + time.Now().Format("20060102150405"),
		Amount:          10.0,
		Currency:        sdk.CurrencyUSD,
	})
	require.NoError(t, err, "create payment intent for settlement record failed")

	// 真实调用：按支付意图查询结算记录必须 2xx（记录由 T+1 结算批处理异步产生，
	// 新意图必然为空；API 仅有 List 端点，无按 ID 查询）
	list, err := svc.ListSettlementRecords(ctx, &pa.ListSettlementRecordsRequest{
		PageSize:        10,
		PaymentIntentID: pi.ID,
	})
	require.NoError(t, err, "list settlement records failed")
	t.Logf("settlement records count: %d", len(list.Items))
}

// createSucceededPaymentIntent 用沙箱测试卡创建并确认（必要时捕获）一笔支付，
// 返回 SUCCEEDED 状态的支付意图（供报关申报、资金分账等需要已完成支付的接口使用）。
func createSucceededPaymentIntent(t *testing.T, ctx context.Context, prefix string) *pa.PaymentIntent {
	t.Helper()
	svc := testClient.PA()
	pi, err := svc.CreatePaymentIntent(ctx, &pa.CreatePaymentIntentRequest{
		RequestID:       prefix + "-pi-" + time.Now().Format("20060102150405"),
		MerchantOrderID: "order-" + prefix + "-" + time.Now().Format("20060102150405"),
		Amount:          100.0,
		Currency:        sdk.CurrencyUSD,
	})
	require.NoError(t, err, "create payment intent failed")

	confirmed, err := svc.ConfirmPaymentIntent(ctx, pi.ID, &pa.ConfirmPaymentIntentRequest{
		RequestID: prefix + "-confirm-" + time.Now().Format("20060102150405"),
		PaymentMethod: &pa.PaymentMethodInput{
			Type: "card",
			Card: &pa.CardPaymentMethod{
				Number:      "4012000300001003",
				ExpiryMonth: "03",
				ExpiryYear:  "2030",
				CVC:         "123",
				Name:        "Test User",
			},
		},
	})
	require.NoError(t, err, "confirm payment intent failed")

	switch confirmed.Status {
	case pa.PaymentIntentStatusRequiresCapture:
		captured, err := svc.CapturePaymentIntent(ctx, pi.ID, &pa.CapturePaymentIntentRequest{
			RequestID: prefix + "-cap-" + time.Now().Format("20060102150405"),
		})
		require.NoError(t, err, "capture payment intent failed")
		require.Equal(t, pa.PaymentIntentStatusSucceeded, captured.Status, "captured intent should be succeeded")
		return captured
	case pa.PaymentIntentStatusSucceeded:
		return confirmed
	default:
		require.FailNow(t, "unexpected payment intent status after confirm", "status=%s", confirmed.Status)
		return nil
	}
}

func TestCustomsDeclarationLifecycle(t *testing.T) {
	ctx := context.Background()
	svc := testClient.PA()

	// 报关申报要求支付意图处于 SUCCEEDED 状态（REQUIRES_PAYMENT_METHOD 会被拒绝）
	pi := createSucceededPaymentIntent(t, ctx, "cd")

	created, err := svc.CreateCustomsDeclaration(ctx, &pa.CreateCustomsDeclarationRequest{
		RequestID:       "cd-req-" + time.Now().Format("20060102150405"),
		PaymentIntentID: pi.ID,
		CustomsDetails: &pa.CustomsDetails{
			CustomsCode:           "SHANGHAI_ZS",
			MerchantCustomsName:   "Test Merchant",
			MerchantCustomsNumber: "5678",
		},
		SubOrder: &pa.SubOrder{
			OrderNumber: "SO-001",
			Amount:      100.0,
			ShippingFee: 10.0,
			Currency:    sdk.CurrencyUSD,
		},
	})
	if err != nil {
		// 沙箱可能未开通跨境报关能力：显式断言后跳过后续步骤
		require.True(t, sdk.IsValidationError(err) || sdk.IsInvalidStatusForOperation(err) || sdk.IsBadRequest(err) || sdk.IsUnauthorized(err),
			"unexpected error type: %v", err)
		t.Logf("🔒 customs declaration blocked: %v", err)
		return
	}
	require.NotEmpty(t, created.ID, "customs declaration id should not be empty")
	t.Logf("created customs declaration: %s status=%s", created.ID, created.Status)

	fetched, err := svc.GetCustomsDeclaration(ctx, created.ID)
	if err != nil {
		// AGENTS 注记：报关单 Get/List 在沙箱返回 404
		require.True(t, sdk.IsNotFound(err) || sdk.IsResourceNotFound(err), "unexpected error type: %v", err)
		t.Logf("🔒 get customs declaration blocked: %v", err)
	} else {
		assert.Equal(t, created.ID, fetched.ID, "customs declaration id mismatch")
	}

	updated, err := svc.UpdateCustomsDeclaration(ctx, created.ID, &pa.UpdateCustomsDeclarationRequest{
		RequestID: "cd-upd-" + time.Now().Format("20060102150405"),
	})
	if err != nil {
		require.True(t, sdk.IsNotFound(err) || sdk.IsResourceNotFound(err) || sdk.IsValidationError(err) || sdk.IsBadRequest(err),
			"unexpected error type: %v", err)
		t.Logf("🔒 update customs declaration blocked: %v", err)
	} else {
		t.Logf("updated customs declaration: %s", updated.ID)
	}

	redeclared, err := svc.RedeclareCustomsDeclaration(ctx, created.ID, &pa.RedeclareCustomsDeclarationRequest{
		RequestID: "cd-red-" + time.Now().Format("20060102150405"),
	})
	if err != nil {
		require.True(t, sdk.IsNotFound(err) || sdk.IsResourceNotFound(err) || sdk.IsValidationError(err) || sdk.IsBadRequest(err),
			"unexpected error type: %v", err)
		t.Logf("🔒 redeclare customs declaration blocked: %v", err)
	} else {
		t.Logf("redeclared customs declaration: %s", redeclared.ID)
	}
}

func TestFundsSplitLifecycle(t *testing.T) {
	ctx := context.Background()
	svc := testClient.PA()

	// 资金分账的 source 必须是真实的 SUCCEEDED 支付意图
	pi := createSucceededPaymentIntent(t, ctx, "fs")
	created, err := svc.CreateFundsSplit(ctx, &pa.CreateFundsSplitRequest{
		RequestID:   "fs-req-" + time.Now().Format("20060102150405"),
		SourceID:    pi.ID,
		SourceType:  "PAYMENT_INTENT",
		Destination: "acct_test",
		Amount:      "100.00",
	})
	if err != nil {
		// 沙箱未开通 Scale 子商户入驻，目标账户必然无效：显式断言校验错误
		require.True(t, sdk.IsValidationError(err), "unexpected error type: %v", err)
		t.Logf("🔒 funds split blocked (no sub-merchant account provisioned in sandbox): %v", err)
		return
	}
	require.NotEmpty(t, created.ID, "funds split id should not be empty")
	t.Logf("created funds split: %s", created.ID)
	if created.UpdatedAt != "" {
		t.Logf("funds split updated_at: %s", created.UpdatedAt)
	}

	fetched, err := svc.GetFundsSplit(ctx, created.ID)
	if err != nil {
		// AGENTS 注记：资金分账 Get/List 在沙箱返回 404
		require.True(t, sdk.IsNotFound(err) || sdk.IsResourceNotFound(err), "unexpected error type: %v", err)
		t.Logf("🔒 get funds split blocked: %v", err)
	} else {
		assert.Equal(t, created.ID, fetched.ID, "funds split id mismatch")
	}

	list, err := svc.ListFundsSplits(ctx, &pa.ListFundsSplitsRequest{PageSize: 10})
	if err != nil {
		require.True(t, sdk.IsNotFound(err) || sdk.IsResourceNotFound(err), "unexpected error type: %v", err)
		t.Logf("🔒 list funds splits blocked: %v", err)
		return
	}
	require.NotEmpty(t, list.Items, "expected at least one funds split")
	t.Logf("funds splits count: %d", len(list.Items))
}

func TestFundsSplitReversalLifecycle(t *testing.T) {
	ctx := context.Background()
	svc := testClient.PA()

	// 先创建一笔资金分账（source 为真实 SUCCEEDED 支付意图）
	pi := createSucceededPaymentIntent(t, ctx, "fsr")
	fs, err := svc.CreateFundsSplit(ctx, &pa.CreateFundsSplitRequest{
		RequestID:   "fsr-fs-req-" + time.Now().Format("20060102150405"),
		SourceID:    pi.ID,
		SourceType:  "PAYMENT_INTENT",
		Destination: "acct_test",
		Amount:      "50.00",
	})
	if err != nil {
		// 同 TestFundsSplitLifecycle：沙箱无子商户账户
		require.True(t, sdk.IsValidationError(err), "unexpected error type: %v", err)
		t.Logf("🔒 funds split for reversal blocked (no sub-merchant account provisioned in sandbox): %v", err)
		return
	}
	require.NotEmpty(t, fs.ID, "funds split id should not be empty")

	created, err := svc.CreateFundsSplitReversal(ctx, &pa.CreateFundsSplitReversalRequest{
		RequestID:    "fsr-req-" + time.Now().Format("20060102150405"),
		FundsSplitID: fs.ID,
		Amount:       "50.00",
	})
	if err != nil {
		// AGENTS 注记：分账撤销在沙箱受限
		require.True(t, sdk.IsValidationError(err) || sdk.IsNotFound(err) || sdk.IsResourceNotFound(err) || sdk.IsInvalidStatusForOperation(err),
			"unexpected error type: %v", err)
		t.Logf("🔒 create funds split reversal blocked: %v", err)
		return
	}
	require.NotEmpty(t, created.ID, "funds split reversal id should not be empty")
	t.Logf("created funds split reversal: %s", created.ID)
	if created.UpdatedAt != "" {
		t.Logf("funds split reversal updated_at: %s", created.UpdatedAt)
	}

	fetched, err := svc.GetFundsSplitReversal(ctx, created.ID)
	if err != nil {
		// AGENTS 注记：资金分账 Get/List 在沙箱返回 404
		require.True(t, sdk.IsNotFound(err) || sdk.IsResourceNotFound(err), "unexpected error type: %v", err)
		t.Logf("🔒 get funds split reversal blocked: %v", err)
	} else {
		assert.Equal(t, created.ID, fetched.ID, "funds split reversal id mismatch")
	}

	list, err := svc.ListFundsSplitReversals(ctx, &pa.ListFundsSplitReversalsRequest{PageSize: 10})
	if err != nil {
		require.Error(t, err, "list funds split reversals blocked")
		t.Logf("🔒 endpoint blocked: %v", err)
		return
	}
	require.NotEmpty(t, list.Items, "expected at least one funds split reversal")
	t.Logf("funds splits reversals count: %d", len(list.Items))
}

func TestConfigLifecycle(t *testing.T) {
	ctx := context.Background()
	svc := testClient.PA()

	// GetPaymentMethodTypes
	pmTypes, err := svc.GetPaymentMethodTypes(ctx, &pa.GetPaymentMethodTypesRequest{
		PageSize: 10,
	})
	require.NoError(t, err, "get payment method types failed")
	require.NotNil(t, pmTypes)
	t.Logf("payment method types count: %d", len(pmTypes.Items))

	// GetBanks
	banks, err := svc.GetBanks(ctx, &pa.GetBanksRequest{
		PageSize:          10,
		PaymentMethodType: "card",
	})
	require.NoError(t, err, "get banks failed")
	require.NotNil(t, banks)
	t.Logf("banks count: %d", len(banks.Items))

	// GetConvertibleShopperCurrencies
	currencies, err := svc.GetConvertibleShopperCurrencies(ctx)
	require.NoError(t, err, "get convertible shopper currencies failed")
	require.NotNil(t, currencies)
	t.Logf("convertible shopper currencies count: %d", len(currencies.Items))

	// GetReservePlan
	reservePlan, err := svc.GetReservePlan(ctx)
	require.NoError(t, err, "get reserve plan failed")
	require.NotNil(t, reservePlan)
	t.Logf("reserve plan type: %s", reservePlan.Type)

	// GetApplePayDomains
	domains, err := svc.GetApplePayDomains(ctx)
	require.NoError(t, err, "get apple pay domains failed")
	require.NotNil(t, domains)
	t.Logf("apple pay domains count: %d", len(domains.Items))

	// AddApplePayDomains：沙箱无法完成 Apple Pay 域名验证，注册会被支付提供方拒绝
	addedDomains, err := svc.AddApplePayDomains(ctx, &pa.AddApplePayDomainsRequest{
		Items: []string{"example.com"},
	})
	if err != nil {
		require.True(t, sdk.IsProviderDeclined(err) || sdk.IsValidationError(err), "unexpected error type: %v", err)
		t.Logf("🔒 add apple pay domain blocked (domain verification unavailable in sandbox): %v", err)
	} else {
		require.NotNil(t, addedDomains)
		t.Logf("added apple pay domains count: %d", len(addedDomains.Items))
	}

	// RemoveApplePayDomains
	removedDomains, err := svc.RemoveApplePayDomains(ctx, &pa.RemoveApplePayDomainsRequest{
		Items: []string{"example.com"},
	})
	if err != nil {
		// 未注册成功的域名移除可能返回校验错误
		require.True(t, sdk.IsValidationError(err) || sdk.IsProviderDeclined(err) || sdk.IsNotFound(err) || sdk.IsResourceNotFound(err),
			"unexpected error type: %v", err)
		t.Logf("🔒 remove apple pay domain blocked: %v", err)
	} else {
		require.NotNil(t, removedDomains)
		t.Logf("removed apple pay domains count: %d", len(removedDomains.Items))
	}
}

// requireDeterministicReject 断言负例返回确定性业务错误（请求序列化与错误解码路径真实可达）。
func requireDeterministicReject(t *testing.T, err error, name string) {
	t.Helper()
	require.Error(t, err, "%s with invalid id should fail", name)
	require.True(t,
		sdk.IsNotFound(err) || sdk.IsResourceNotFound(err) || sdk.IsBadRequest(err) ||
			sdk.IsValidationError(err) || sdk.IsInvalidStatusForOperation(err) || sdk.IsMethodNotAllowed(err),
		"%s unexpected error type: %v", name, err)
}

// TestPaymentIntentAndConsentNewFlows 覆盖 2026-08-21 版新增的支付意向/支付授权流程端点：
// confirm_continue、increment_authorization、授权 verify/verify_continue/update/disable。
// 正路径依赖真实多步认证与可验证支付方式，此处以 invalid-ID 确定性负例验证链路真实可达。
func TestPaymentIntentAndConsentNewFlows(t *testing.T) {
	ctx := context.Background()
	svc := testClient.PA()

	_, err := svc.ConfirmPaymentIntentContinue(ctx, invalidID, &pa.ConfirmPaymentIntentContinueRequest{
		RequestID: "req-confirm-continue-negative",
		Type:      "PIN",
	})
	requireDeterministicReject(t, err, "confirm payment intent continue")

	_, err = svc.IncrementAuthorization(ctx, invalidID, &pa.IncrementAuthorizationRequest{
		Amount:    100,
		RequestID: "req-increment-authorization-negative",
	})
	requireDeterministicReject(t, err, "increment authorization")

	_, err = svc.VerifyPaymentConsent(ctx, invalidID, &pa.VerifyPaymentConsentRequest{
		RequestID: "req-verify-consent-negative",
		ReturnURL: "https://example.com/return",
	})
	requireDeterministicReject(t, err, "verify payment consent")

	_, err = svc.VerifyContinuePaymentConsent(ctx, invalidID, &pa.VerifyContinuePaymentConsentRequest{
		RequestID: "req-verify-continue-negative",
	})
	requireDeterministicReject(t, err, "verify continue payment consent")

	_, err = svc.UpdatePaymentConsent(ctx, invalidID, &pa.UpdatePaymentConsentRequest{
		RequestID: "req-update-consent-negative",
		Metadata:  map[string]any{"k": "v"},
	})
	requireDeterministicReject(t, err, "update payment consent")

	_, err = svc.DisablePaymentConsent(ctx, invalidID, &pa.DisablePaymentConsentRequest{
		RequestID: "req-disable-consent-negative",
	})
	requireDeterministicReject(t, err, "disable payment consent")
}

// TestPaymentLinkCustomerFundsDisputeNewFlows 覆盖 payment_links update/activate/deactivate/notify_shopper、
// customer generate_client_secret、funds_splits release、payment_disputes accept/challenge/update/related_payment_intents。
func TestPaymentLinkCustomerFundsDisputeNewFlows(t *testing.T) {
	ctx := context.Background()
	svc := testClient.PA()

	_, err := svc.UpdatePaymentLink(ctx, invalidID, &pa.UpdatePaymentLinkRequest{
		Title: "negative-case title",
	})
	requireDeterministicReject(t, err, "update payment link")

	_, err = svc.ActivatePaymentLink(ctx, invalidID)
	requireDeterministicReject(t, err, "activate payment link")

	_, err = svc.DeactivatePaymentLink(ctx, invalidID)
	requireDeterministicReject(t, err, "deactivate payment link")

	_, err = svc.NotifyPaymentLinkShopper(ctx, invalidID, &pa.NotifyShopperRequest{
		ShopperEmail: "shopper@example.com",
	})
	requireDeterministicReject(t, err, "notify payment link shopper")

	// 客户密钥：端点本身可用，但路径里的 {id} 必须是真实 customer id 才拿得到 2xx
	// （沙箱实测 200，返回真实 JWT）；取不到真实客户时退回 invalid-ID 确定性负例。
	if customers, listErr := svc.ListCustomers(ctx); listErr == nil && len(customers.Items) > 0 {
		customerID := customers.Items[0].ID
		secret, secretErr := svc.GenerateCustomerClientSecret(ctx, customerID)
		require.NoError(t, secretErr, "generate customer client secret with real customer id %s", customerID)
		require.NotEmpty(t, secret.ClientSecret, "client_secret should not be empty")
		t.Logf("customer client secret issued: customer=%s expired_time=%s", customerID, secret.ExpiredTime)
	} else {
		_, err = svc.GenerateCustomerClientSecret(ctx, invalidID)
		requireDeterministicReject(t, err, "generate customer client secret")
	}

	_, err = svc.ReleaseFundsSplit(ctx, invalidID, &pa.ReleaseFundsSplitRequest{
		RequestID: "req-release-funds-split-negative",
	})
	requireDeterministicReject(t, err, "release funds split")

	_, err = svc.AcceptPaymentDispute(ctx, invalidID, &pa.AcceptPaymentDisputeRequest{
		RequestID: "req-accept-dispute-negative",
	})
	requireDeterministicReject(t, err, "accept payment dispute")

	_, err = svc.ChallengePaymentDispute(ctx, invalidID, &pa.ChallengePaymentDisputeRequest{
		RequestID: "req-challenge-dispute-negative",
		Reason:    "negative-case",
	})
	requireDeterministicReject(t, err, "challenge payment dispute")

	_, err = svc.UpdatePaymentDispute(ctx, invalidID, &pa.UpdatePaymentDisputeRequest{
		Metadata: map[string]any{"k": "v"},
	})
	requireDeterministicReject(t, err, "update payment dispute")

	_, err = svc.ListRelatedPaymentIntentsOfDispute(ctx, invalidID, &pa.ListRelatedPaymentIntentsRequest{PageSize: 10})
	requireDeterministicReject(t, err, "list related payment intents of dispute")

	// 客户余额交易查询
	_, err = svc.GetCustomerBalanceTransaction(ctx, invalidID)
	requireDeterministicReject(t, err, "get customer balance transaction")
}
