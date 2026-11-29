package simulation_test

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"strings"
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
func TestSimulateTerminalLifecycle(t *testing.T) {
	ctx := context.Background()
	svc := testClient.Simulation()

	// Get payment scenarios first
	scenarios, err := svc.SimulateTerminalPaymentScenarios(ctx)
	require.NoError(t, err, "get payment scenarios failed")
	require.NotNil(t, scenarios, "scenarios should not be nil")
	require.NotEmpty(t, scenarios.Items, "expected at least one scenario")
	t.Logf("payment scenarios count: %d", len(scenarios.Items))

	// 错误路径：确认支付缺少 payment_scenario_name / terminal_id
	_, err = svc.SimulateTerminalConfirmPaymentIntent(ctx, &simulation.SimulateTerminalConfirmPaymentIntentRequest{})
	require.Error(t, err, "expected error for missing terminal_id")
	assert.True(t, sdk.IsBadRequest(err) || sdk.IsNotFound(err), "expected bad_request or not_found error, got: %v", err)

	// 错误路径：打开终端缺少 terminal_id
	err = svc.SimulateTerminalTurnOn(ctx, &simulation.SimulateTerminalTurnOnRequest{})
	require.Error(t, err, "expected error for missing terminal_id")
	assert.True(t, sdk.IsBadRequest(err) || sdk.IsNotFound(err), "expected bad_request or not_found error, got: %v", err)

	// 错误路径：关闭终端缺少 terminal_id
	err = svc.SimulateTerminalTurnOff(ctx, &simulation.SimulateTerminalTurnOffRequest{})
	require.Error(t, err, "expected error for missing terminal_id")
	assert.True(t, sdk.IsBadRequest(err) || sdk.IsNotFound(err), "expected bad_request or not_found error, got: %v", err)

	// 正向路径：生成真实激活码 → 创建终端
	code, err := svc.SimulateTerminalGenerateActivationCode(ctx, &simulation.SimulateTerminalGenerateActivationCodeRequest{
		RequestID: "sim-term-code-" + strconv.FormatInt(time.Now().UnixNano(), 10),
	})
	require.NoError(t, err, "generate terminal activation code failed")
	require.NotEmpty(t, code.ActivationCode, "generated activation code should not be empty")
	t.Logf("generated terminal activation code (expires_at=%d)", code.ExpiresAt)

	term, err := testClient.PA().CreateTerminal(ctx, &pa.CreateTerminalRequest{
		RequestID:      "sim-term-" + strconv.FormatInt(time.Now().UnixNano(), 10),
		ActivationCode: code.ActivationCode,
		Nickname:       "Sim Terminal",
	})
	require.NoError(t, err, "create terminal failed")
	require.NotEmpty(t, term.ID, "terminal id should not be empty")

	// Turn on terminal
	err = svc.SimulateTerminalTurnOn(ctx, &simulation.SimulateTerminalTurnOnRequest{TerminalID: term.ID})
	require.NoError(t, err, "turn on terminal failed")
	t.Logf("turned on terminal %s", term.ID)

	// Create a payment intent and link it to the terminal
	// （沙箱终端支付仅支持本地币种 HKD，USD 会返回 currency_not_supported）
	pi, err := testClient.PA().CreatePaymentIntent(ctx, &pa.CreatePaymentIntentRequest{
		RequestID:       "sim-pi-" + strconv.FormatInt(time.Now().UnixNano(), 10),
		MerchantOrderID: "sim-order-" + strconv.FormatInt(time.Now().UnixNano(), 10),
		Amount:          100.0,
		Currency:        sdk.CurrencyHKD,
	})
	require.NoError(t, err, "create payment intent for terminal simulation failed")

	if _, err := testClient.PA().ProcessPaymentIntentInTerminal(ctx, term.ID, &pa.ProcessPaymentIntentInTerminalRequest{
		RequestID:       "sim-term-process-" + strconv.FormatInt(time.Now().UnixNano(), 10),
		PaymentIntentID: pi.ID,
	}); err != nil {
		require.True(t, sdk.IsValidationError(err) || sdk.IsInvalidStatusForOperation(err) || sdk.IsBadRequest(err),
			"unexpected error type: %v", err)
		t.Logf("process payment intent in terminal blocked: %v", err)
	}

	// Confirm payment intent in terminal with a real scenario name
	// （沙箱仅支持 Visa 场景，Mastercard 场景返回 card_brand_not_supported）
	scenarioName := scenarios.Items[0].Name
	for _, sc := range scenarios.Items {
		if strings.Contains(sc.Name, "visa") {
			scenarioName = sc.Name
			break
		}
	}
	confirmed, err := svc.SimulateTerminalConfirmPaymentIntent(ctx, &simulation.SimulateTerminalConfirmPaymentIntentRequest{
		PaymentScenarioName: scenarioName,
		TerminalID:          term.ID,
	})
	if err != nil {
		// 沙箱账户未开通卡受理时会返回未文档化的 card_brand_not_supported / currency_not_supported
		var apiErr *sdk.APIError
		require.ErrorAs(t, err, &apiErr, "confirm payment intent should return APIError")
		require.Contains(t,
			[]string{"bad_request", "not_found", "unauthorized", "validation_error", "card_brand_not_supported", "currency_not_supported"},
			apiErr.Code, "unexpected error code: %v", err)
		t.Logf("🔒 confirm payment intent blocked (terminal card acceptance not enabled in sandbox): %v", err)
	} else {
		require.NotEmpty(t, confirmed.TerminalID, "confirmed terminal id should not be empty")
		if confirmed.PaymentIntent != nil {
			t.Logf("confirmed payment intent in terminal: pi=%s status=%s", confirmed.PaymentIntent.ID, confirmed.PaymentIntent.Status)
		}
	}

	// Turn off terminal
	err = svc.SimulateTerminalTurnOff(ctx, &simulation.SimulateTerminalTurnOffRequest{TerminalID: term.ID})
	if err != nil {
		require.True(t, sdk.IsBadRequest(err) || sdk.IsUnauthorized(err) || sdk.IsNotFound(err), "turn off terminal failed: %v", err)
		t.Logf("turn off terminal skipped: %v", err)
	} else {
		t.Logf("turned off terminal %s", term.ID)
	}
}
func TestSimulatePaymentDisputeLifecycle(t *testing.T) {
	ctx := context.Background()
	svc := testClient.Simulation()

	// Create a payment intent first
	pi, err := testClient.PA().CreatePaymentIntent(ctx, &pa.CreatePaymentIntentRequest{
		RequestID:       "sim-pd-pi-" + strconv.FormatInt(time.Now().UnixNano(), 10),
		MerchantOrderID: "sim-pd-order-" + strconv.FormatInt(time.Now().UnixNano(), 10),
		Amount:          100.0,
		Currency:        sdk.CurrencyUSD,
	})
	require.NoError(t, err, "create payment intent for dispute simulation failed")
	require.NotEmpty(t, pi.ID, "payment intent id should not be empty")

	// SimulatePaymentDisputeCreate
	created, err := svc.SimulatePaymentDisputeCreate(ctx, &simulation.SimulatePaymentDisputeCreateRequest{
		PaymentIntentID: pi.ID,
		ReasonCode:      "10.4",
		Stage:           "DISPUTE",
		DueAt:           time.Now().AddDate(0, 0, 30).Format(time.RFC3339),
		Amount:          100.0,
	})
	if err != nil {
		require.True(t, sdk.IsBadRequest(err) || sdk.IsUnauthorized(err) || sdk.IsNotFound(err) || sdk.IsOperationFailed(err), "create payment dispute failed: %v", err)
		t.Logf("create payment dispute skipped: %v", err)
		return
	}
	require.NotEmpty(t, created.ID, "payment dispute id should not be empty")
	t.Logf("created payment dispute: %s", created.ID)

	// SimulatePaymentDisputeEscalate
	escalated, err := svc.SimulatePaymentDisputeEscalate(ctx, created.ID, &simulation.SimulatePaymentDisputeEscalateRequest{
		Amount: 100.0,
		DueAt:  time.Now().AddDate(0, 0, 30).Format(time.RFC3339),
	})
	if err != nil {
		require.True(t, sdk.IsBadRequest(err) || sdk.IsUnauthorized(err) || sdk.IsNotFound(err), "escalate payment dispute failed: %v", err)
		t.Logf("escalate payment dispute skipped: %v", err)
	} else {
		t.Logf("escalated payment dispute: %s", escalated.ID)
	}

	// SimulatePaymentDisputeResolve
	resolved, err := svc.SimulatePaymentDisputeResolve(ctx, created.ID, &simulation.SimulatePaymentDisputeResolveRequest{
		InFavorOf: "merchant",
		Amount:    100.0,
	})
	if err != nil {
		require.True(t, sdk.IsBadRequest(err) || sdk.IsUnauthorized(err) || sdk.IsNotFound(err), "resolve payment dispute failed: %v", err)
		t.Logf("resolve payment dispute skipped: %v", err)
	} else {
		t.Logf("resolved payment dispute: %s", resolved.ID)
	}
}

func TestSimulateIssuingTransactionLifecycle(t *testing.T) {
	ctx := context.Background()
	svc := testClient.Simulation()

	// List cards first
	cards, err := testClient.Issuing().ListCards(ctx)
	require.NoError(t, err, "list cards failed")
	var cardID string
	if len(cards.Items) > 0 {
		cardID = cards.Items[0].ID
	}

	// SimulateIssuingTransactionCreate：新建交易时省略 card_transaction_lifecycle_id
	// （该字段用于延续既有交易，传入不存在的 UUID 会被拒绝；响应中返回新生成的 lifecycle_id）
	created, err := svc.SimulateIssuingTransactionCreate(ctx, &simulation.SimulateIssuingTransactionCreateRequest{
		CardID:               cardID,
		CardNumber:           "4111111111111111",
		TransactionAmount:    50.0,
		TransactionCurrency:  "USD",
		MerchantCategoryCode: "5411",
		MerchantInfo:         "Test Merchant",
	})
	if err != nil {
		require.True(t, sdk.IsBadRequest(err) || sdk.IsUnauthorized(err) || sdk.IsNotFound(err) || sdk.IsOperationFailed(err), "create issuing transaction failed: %v", err)
		t.Logf("create issuing transaction skipped: %v", err)
		return
	}
	require.NotEmpty(t, created.CardTransactionEventID, "issuing transaction card_transaction_event_id should not be empty")
	require.NotEmpty(t, created.CardTransactionLifecycleID, "issuing transaction card_transaction_lifecycle_id should not be empty")
	t.Logf("created issuing transaction: event=%s lifecycle=%s type=%s process_result=%s",
		created.CardTransactionEventID, created.CardTransactionLifecycleID, created.Type, created.ProcessResult)

	// SimulateIssuingTransactionCapture（2026-08-21 版起以生命周期编号为路径参数）
	captured, err := svc.SimulateIssuingTransactionCapture(ctx, created.CardTransactionLifecycleID, &simulation.SimulateIssuingTransactionCaptureRequest{
		TransactionAmount: 50.0,
		MerchantInfo:      "Test Merchant",
	})
	if err != nil {
		require.True(t, sdk.IsBadRequest(err) || sdk.IsUnauthorized(err) || sdk.IsNotFound(err), "capture issuing transaction failed: %v", err)
		t.Logf("capture issuing transaction skipped: %v", err)
	} else {
		t.Logf("captured issuing transaction: event=%s", captured.CardTransactionEventID)
	}

	// SimulateIssuingTransactionRefund：新建退款交易同样省略 lifecycle_id
	refunded, err := svc.SimulateIssuingTransactionRefund(ctx, &simulation.SimulateIssuingTransactionRefundRequest{
		CardID:              cardID,
		CardNumber:          "4111111111111111",
		TransactionAmount:   25.0,
		TransactionCurrency: "USD",
	})
	if err != nil {
		require.True(t, sdk.IsBadRequest(err) || sdk.IsUnauthorized(err) || sdk.IsNotFound(err), "refund issuing transaction failed: %v", err)
		t.Logf("refund issuing transaction skipped: %v", err)
	} else {
		t.Logf("refunded issuing transaction: event=%s", refunded.CardTransactionEventID)
	}

	// SimulateIssuingTransactionReverse
	reversed, err := svc.SimulateIssuingTransactionReverse(ctx, created.CardTransactionLifecycleID, &simulation.SimulateIssuingTransactionReverseRequest{
		TransactionAmount: 25.0,
	})
	if err != nil {
		require.True(t, sdk.IsBadRequest(err) || sdk.IsUnauthorized(err) || sdk.IsNotFound(err), "reverse issuing transaction failed: %v", err)
		t.Logf("reverse issuing transaction skipped: %v", err)
	} else {
		t.Logf("reversed issuing transaction: event=%s", reversed.CardTransactionEventID)
	}
}

func TestSimulateShopperAction(t *testing.T) {
	ctx := context.Background()
	svc := testClient.Simulation()

	pi, err := testClient.PA().CreatePaymentIntent(ctx, &pa.CreatePaymentIntentRequest{
		RequestID:       "sim-pi-req-" + strconv.FormatInt(time.Now().UnixNano(), 10),
		MerchantOrderID: "sim-order-" + strconv.FormatInt(time.Now().UnixNano(), 10),
		Amount:          100.0,
		Currency:        sdk.CurrencyUSD,
	})
	require.NoError(t, err, "create payment intent for shopper action failed")
	require.NotEmpty(t, pi.ID, "payment intent id should not be empty")

	// 官方文档要求 URL 取自 Confirm PaymentIntent / Verify PaymentConsent 的跳转地址。
	// 沙箱中无支付方式的 Confirm 不产生 next_action 时，走错误路径断言（沙箱受限分支）。
	err = svc.SimulateShopperAction(ctx, "pay", &simulation.SimulateShopperActionRequest{
		URL: "https://checkout.airwallex.com/#/standalone/redirect?intent_id=" + pi.ID,
	})
	if err != nil {
		require.True(t, sdk.IsValidationError(err) || sdk.IsBadRequest(err) || sdk.IsNotFound(err) || sdk.IsUnauthorized(err), "simulate shopper action failed: %v", err)
		t.Logf("simulate shopper action blocked (sandbox limitation): %v", err)
		return
	}
	t.Logf("simulated shopper action for payment intent %s", pi.ID)
}

func TestSimulateGlobalAccountDeposit(t *testing.T) {
	ctx := context.Background()
	svc := testClient.Simulation()

	accounts, err := testClient.Core().ListGlobalAccounts(ctx)
	require.NoError(t, err, "list global accounts failed")
	require.NotEmpty(t, accounts.Items, "no global accounts available for deposit simulation")

	ga := accounts.Items[0]
	result, err := svc.SimulateGlobalAccountDeposit(ctx, &simulation.SimulateGlobalAccountDepositRequest{
		GlobalAccountID: ga.ID,
		Amount:          1000.0,
		PayerBankName:   "Test Bank",
		PayerCountry:    "US",
		PayerName:       "Test Payer",
		Reference:       "simulated deposit",
		Status:          "SETTLED",
	})
	require.NoError(t, err, "simulate global account deposit failed")
	require.NotNil(t, result, "deposit result should not be nil")
	assert.NotEmpty(t, result.ID, "deposit id should not be empty")
	assert.Equal(t, 1000.0, result.Amount, "deposit amount mismatch")
}

func TestSimulateDirectDebitOperations(t *testing.T) {
	ctx := context.Background()
	svc := testClient.Simulation()

	// 真实调用：直接扣款列表必须 2xx（空集是沙箱终态——扣款由银行授权流产生）
	dds, err := testClient.Core().ListDirectDebits(ctx)
	require.NoError(t, err, "list direct debits failed")
	t.Logf("direct debits count: %d", len(dds.Items))

	// 负例：无效交易 ID 的模拟操作必须返回确定错误（真实链路见 _examples/simulation）
	err = svc.SimulateDirectDebitReject(ctx, "dd-invalid-id")
	require.Error(t, err, "simulate direct debit reject with invalid id should fail")
	assert.True(t, sdk.IsBadRequest(err) || sdk.IsNotFound(err), "unexpected error type: %v", err)

	err = svc.SimulateDirectDebitReverse(ctx, "dd-invalid-id")
	require.Error(t, err, "simulate direct debit reverse with invalid id should fail")
	assert.True(t, sdk.IsBadRequest(err) || sdk.IsNotFound(err), "unexpected error type: %v", err)

	err = svc.SimulateDirectDebitSettle(ctx, "dd-invalid-id")
	require.Error(t, err, "simulate direct debit settle with invalid id should fail")
	assert.True(t, sdk.IsBadRequest(err) || sdk.IsNotFound(err), "unexpected error type: %v", err)
}

// === 类型B：预期失败（硬编码无效ID）===

func TestSimulateAccountAmendmentApprove_InvalidID(t *testing.T) {
	ctx := context.Background()
	svc := testClient.Simulation()

	err := svc.SimulateAccountAmendmentApprove(ctx, "amendment-test-id")
	require.Error(t, err, "expected error for invalid amendment id")
	assert.True(t, sdk.IsBadRequest(err), "expected bad_request error, got: %v", err)
}

func TestSimulateAccountAmendmentReject_InvalidID(t *testing.T) {
	ctx := context.Background()
	svc := testClient.Simulation()

	err := svc.SimulateAccountAmendmentReject(ctx, "amendment-test-id")
	require.Error(t, err, "expected error for invalid amendment id")
	assert.True(t, sdk.IsBadRequest(err), "expected bad_request error, got: %v", err)
}

func TestSimulateLinkedAccountOperations_InvalidID(t *testing.T) {
	ctx := context.Background()
	svc := testClient.Simulation()
	testID := "linked-account-test-id"

	err := svc.SimulateLinkedAccountFailMicrodeposits(ctx, testID)
	require.Error(t, err, "expected error for invalid linked account id")
	assert.True(t, sdk.IsBadRequest(err), "expected bad_request error, got: %v", err)

	err = svc.SimulateLinkedAccountMandateAccept(ctx, testID)
	require.Error(t, err, "expected error for invalid linked account id")
	assert.True(t, sdk.IsBadRequest(err), "expected bad_request error, got: %v", err)

	err = svc.SimulateLinkedAccountMandateCancel(ctx, testID)
	require.Error(t, err, "expected error for invalid linked account id")
	assert.True(t, sdk.IsBadRequest(err), "expected bad_request error, got: %v", err)

	err = svc.SimulateLinkedAccountMandateReject(ctx, testID)
	require.Error(t, err, "expected error for invalid linked account id")
	assert.True(t, sdk.IsBadRequest(err), "expected bad_request error, got: %v", err)
}

func TestSimulateRFIOperations_InvalidRequests(t *testing.T) {
	ctx := context.Background()
	svc := testClient.Simulation()

	// 创建 RFI 缺少必填字段
	err := svc.SimulateRFICreate(ctx, &simulation.SimulateRFICreateRequest{})
	require.Error(t, err, "expected error for empty rfi create request")
	assert.True(t, sdk.IsBadRequest(err) || sdk.IsInvalidArgument(err), "expected bad_request or invalid_argument error, got: %v", err)

	// 关闭不存在的 RFI
	err = svc.SimulateRFIClose(ctx, "rfi-test-id")
	require.Error(t, err, "expected error for non-existent rfi")
	assert.True(t, sdk.IsNotFound(err) || sdk.IsBadRequest(err), "expected not_found or bad_request error, got: %v", err)

	// 跟进不存在的 RFI
	err = svc.SimulateRFIFollowUp(ctx, "rfi-test-id", &simulation.SimulateRFIFollowUpRequest{})
	require.Error(t, err, "expected error for non-existent rfi")
	assert.True(t, sdk.IsNotFound(err) || sdk.IsBadRequest(err), "expected not_found or bad_request error, got: %v", err)
}

func TestSimulateIssuingThreedsNotify(t *testing.T) {
	ctx := context.Background()
	svc := testClient.Simulation()

	err := svc.SimulateIssuingThreedsNotify(ctx, &simulation.SimulateIssuingThreedsNotifyRequest{})
	// 这个端点需要特定场景，可能返回各种错误
	if err != nil {
		require.Error(t, err)
		t.Logf("simulate issuing 3ds notify result: %v", err)
		assert.True(t, sdk.IsNotFound(err) || sdk.IsBadRequest(err) || sdk.IsUnauthorized(err) || sdk.IsInternalError(err), "unexpected error: %v", err)
	}
}

func TestSimulateIssuingCardholderPassReview(t *testing.T) {
	ctx := context.Background()
	svc := testClient.Simulation()

	cardholders, err := testClient.Issuing().ListCardholders(ctx)
	require.NoError(t, err, "list cardholders failed")
	require.NotEmpty(t, cardholders.Items, "no cardholders available")

	err = svc.SimulateIssuingCardholderPassReview(ctx, cardholders.Items[0].ID)
	// 这个端点可能返回错误，取决于 cardholder 状态
	if err != nil {
		require.Error(t, err)
		t.Logf("simulate issuing cardholder pass review result: %v", err)
		assert.True(t, sdk.IsBadRequest(err), "expected bad_request error, got: %v", err)
	}
}

func TestSimulateAccountUpdateStatus(t *testing.T) {
	ctx := context.Background()
	svc := testClient.Simulation()

	// 依赖真实连接账户（平台商户资质）；沙箱普通账号用任意 ID 均被拒，
	// 完整链路见 _examples/simulation
	err := svc.SimulateAccountUpdateStatus(ctx, "acct_invalid_id", &simulation.SimulateAccountUpdateStatusRequest{
		NextStatus: simulation.AccountStatusActive,
	})
	require.Error(t, err, "simulate account update status with invalid account should fail")
	assert.True(t, sdk.IsBadRequest(err) || sdk.IsUnauthorized(err) || sdk.IsCredentialsInvalid(err),
		"unexpected error type: %v", err)
}

func TestSimulateBillingFailNextAutocharge(t *testing.T) {
	ctx := context.Background()
	svc := testClient.Simulation()

	// 依赖真实计费支付来源（billing 域开通后创建 payment source），
	// 完整链路见 _examples/billing_metering
	err := svc.SimulateBillingFailNextAutocharge(ctx, "ps_invalid_id")
	require.Error(t, err, "simulate billing fail next autocharge with invalid id should fail")
	assert.True(t, sdk.IsBadRequest(err) || sdk.IsUnauthorized(err) || sdk.IsInvalidArgument(err),
		"unexpected error type: %v", err)
}

func TestSimulateTransferTransition(t *testing.T) {
	ctx := context.Background()
	svc := testClient.Simulation()

	// 真实调用：转账列表必须 2xx（payouts 测试会创建真实转账）
	transfers, err := testClient.Payouts().ListTransfers(ctx)
	require.NoError(t, err, "list transfers failed")
	t.Logf("transfers count: %d", len(transfers.Items))

	// 负例：无效转账 ID 的状态迁移模拟必须返回确定错误
	_, err = svc.SimulateTransferTransition(ctx, "trf_invalid_id", &simulation.SimulateTransferTransitionRequest{
		NextStatus: simulation.TransferStatusSent,
	})
	require.True(t, sdk.IsBadRequest(err), "simulate transfer transition with invalid id: %v", err)

	// 真实链：对非终态转账执行状态迁移（全部终态时以列表断言收尾）
	for _, tr := range transfers.Items {
		if tr.Status == simulation.TransferStatusSent || tr.Status == "CANCELLED" || tr.Status == "FAILED" {
			continue
		}
		result, err := svc.SimulateTransferTransition(ctx, tr.ID, &simulation.SimulateTransferTransitionRequest{
			NextStatus: simulation.TransferStatusSent,
		})
		if err != nil {
			// 状态机约束由 API 决定，但不允许未知错误类型
			require.True(t, sdk.IsBadRequest(err) || sdk.IsOperationFailed(err) || sdk.IsInvalidStatusForOperation(err),
				"unexpected error type: %v", err)
			t.Logf("transfer %s transition blocked: %v", tr.ID, err)
			continue
		}
		require.NotEmpty(t, result.ID, "simulated transfer id should not be empty")
		assert.Equal(t, simulation.TransferStatusSent, result.Status, "simulated transfer status mismatch")
		t.Logf("simulated transfer transition: %s status=%s", result.ID, result.Status)
		return
	}
	t.Log("no in-flight transfers available for transition simulation")
}

// TestOffboardingSimulation 覆盖模拟注销流程 cancel/complete 两个端点（仅沙箱环境使用）。
func TestOffboardingSimulation(t *testing.T) {
	ctx := context.Background()
	svc := testClient.Simulation()
	const invalidID = "invalid-id-00000000"

	_, err := svc.CancelOffboarding(ctx, invalidID, invalidID)
	require.Error(t, err, "cancel offboarding with invalid id should fail")
	require.True(t,
		sdk.IsNotFound(err) || sdk.IsResourceNotFound(err) || sdk.IsBadRequest(err) ||
			sdk.IsValidationError(err) || sdk.IsInvalidArgument(err),
		"cancel offboarding unexpected error: %v", err)

	_, err = svc.CompleteOffboarding(ctx, invalidID, invalidID)
	require.Error(t, err, "complete offboarding with invalid id should fail")
	require.True(t,
		sdk.IsNotFound(err) || sdk.IsResourceNotFound(err) || sdk.IsBadRequest(err) ||
			sdk.IsValidationError(err) || sdk.IsInvalidArgument(err),
		"complete offboarding unexpected error: %v", err)
}
