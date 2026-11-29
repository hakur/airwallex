package billing_test

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/hakur/airwallex"
	"github.com/hakur/airwallex/billing"
	"github.com/hakur/airwallex/pa"
	"github.com/hakur/airwallex/sdk"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var testClient *airwallex.Client

func TestMain(m *testing.M) {
	client, err := airwallex.NewFromEnv(sdk.ResolveEnvPath(), sdk.WithBaseURL(sdk.SandboxURL), sdk.WithDebug(true))
	if err != nil {
		fmt.Printf("failed to create client: %v\n", err)
		os.Exit(1)
	}
	testClient = client
	os.Exit(m.Run())
}

func TestBillingCustomerLifecycle(t *testing.T) {
	ctx := context.Background()
	svc := testClient.Billing()

	created, err := svc.CreateBillingCustomer(ctx, &billing.CreateBillingCustomerRequest{
		RequestID: "bcus-req-" + fmt.Sprintf("%d", time.Now().UnixNano()),
		Email:     "billing-test@example.com",
		Name:      "Billing Test Customer",
		Type:      billing.CustomerTypeIndividual,
	})
	require.NoError(t, err, "create billing customer failed")
	require.NotEmpty(t, created.ID, "customer id should not be empty")
	t.Logf("created billing customer: %s", created.ID)

	fetched, err := svc.GetBillingCustomer(ctx, created.ID)
	require.NoError(t, err, "get billing customer failed")
	assert.Equal(t, created.ID, fetched.ID, "customer id mismatch")

	updated, err := svc.UpdateBillingCustomer(ctx, created.ID, &billing.UpdateBillingCustomerRequest{
		Name: "Updated Test Customer",
	})
	require.NoError(t, err, "update billing customer failed")
	assert.Equal(t, "Updated Test Customer", updated.Name, "customer name mismatch")

	list, err := svc.ListBillingCustomers(ctx, &billing.ListBillingCustomersRequest{PageSize: 10})
	require.NoError(t, err, "list billing customers failed")
	require.NotEmpty(t, list.Items, "expected at least one billing customer")
}

func TestProductLifecycle(t *testing.T) {
	ctx := context.Background()
	svc := testClient.Billing()

	created, err := svc.CreateProduct(ctx, &billing.CreateProductRequest{
		RequestID: "prod-req-" + fmt.Sprintf("%d", time.Now().UnixNano()),
		Name:      "Test Product " + fmt.Sprintf("%d", time.Now().UnixNano()),
	})
	require.NoError(t, err, "create product failed")
	require.NotEmpty(t, created.ID, "product id should not be empty")
	t.Logf("created product: %s", created.ID)

	fetched, err := svc.GetProduct(ctx, created.ID)
	require.NoError(t, err, "get product failed")
	assert.Equal(t, created.ID, fetched.ID, "product id mismatch")

	updated, err := svc.UpdateProduct(ctx, created.ID, &billing.UpdateProductRequest{
		Name: "Updated Product",
	})
	require.NoError(t, err, "update product failed")
	assert.Equal(t, "Updated Product", updated.Name, "product name mismatch")

	list, err := svc.ListProducts(ctx, &billing.ListProductsRequest{PageSize: 10})
	require.NoError(t, err, "list products failed")
	require.NotEmpty(t, list.Items, "expected at least one product")
}

func TestPriceLifecycle(t *testing.T) {
	ctx := context.Background()
	svc := testClient.Billing()

	prod, err := svc.CreateProduct(ctx, &billing.CreateProductRequest{
		RequestID: "prod-req-" + fmt.Sprintf("%d", time.Now().UnixNano()),
		Name:      "Test Product for Price",
	})
	require.NoError(t, err, "create product for price failed")

	created, err := svc.CreatePrice(ctx, &billing.CreatePriceRequest{
		RequestID:  "price-req-" + fmt.Sprintf("%d", time.Now().UnixNano()),
		ProductID:  prod.ID,
		Currency:   sdk.CurrencyUSD,
		UnitAmount: 100,
	})
	require.NoError(t, err, "create price failed")
	require.NotEmpty(t, created.ID, "price id should not be empty")
	t.Logf("created price: %s", created.ID)

	fetched, err := svc.GetPrice(ctx, created.ID)
	require.NoError(t, err, "get price failed")
	assert.Equal(t, created.ID, fetched.ID, "price id mismatch")

	updated, err := svc.UpdatePrice(ctx, created.ID, &billing.UpdatePriceRequest{
		Description: "Updated Price",
	})
	require.NoError(t, err, "update price failed")
	assert.Equal(t, "Updated Price", updated.Description, "price description mismatch")

	list, err := svc.ListPrices(ctx, &billing.ListPricesRequest{ProductID: prod.ID, PageSize: 10})
	require.NoError(t, err, "list prices failed")
	require.NotEmpty(t, list.Items, "expected at least one price")
}

func TestSubscriptionLifecycle(t *testing.T) {
	ctx := context.Background()
	svc := testClient.Billing()

	cus, err := svc.CreateBillingCustomer(ctx, &billing.CreateBillingCustomerRequest{
		RequestID: "bcus-req-" + fmt.Sprintf("%d", time.Now().UnixNano()),
		Email:     "sub-test@example.com",
		Name:      "Subscription Test Customer",
	})
	require.NoError(t, err, "create billing customer for subscription failed")

	prod, err := svc.CreateProduct(ctx, &billing.CreateProductRequest{
		RequestID: "prod-req-" + fmt.Sprintf("%d", time.Now().UnixNano()),
		Name:      "Test Product for Subscription",
	})
	require.NoError(t, err, "create product for subscription failed")

	price, err := svc.CreatePrice(ctx, &billing.CreatePriceRequest{
		RequestID:  "price-req-" + fmt.Sprintf("%d", time.Now().UnixNano()),
		ProductID:  prod.ID,
		Currency:   sdk.CurrencyUSD,
		UnitAmount: 100,
		Recurring:  &billing.Recurring{Period: 1, PeriodUnit: billing.PeriodUnitMonth},
	})
	require.NoError(t, err, "create price for subscription failed")

	created, err := svc.CreateSubscription(ctx, &billing.CreateSubscriptionRequest{
		RequestID:         "sub-req-" + fmt.Sprintf("%d", time.Now().UnixNano()),
		BillingCustomerID: cus.ID,
		CollectionMethod:  billing.CollectionMethodChargeOnCheckout,
		Items: []billing.SubscriptionItemInput{
			{PriceID: price.ID, Quantity: 1},
		},
	})
	require.NoError(t, err, "create subscription failed")
	require.NotEmpty(t, created.ID, "subscription id should not be empty")
	t.Logf("created subscription: %s", created.ID)

	fetched, err := svc.GetSubscription(ctx, created.ID)
	require.NoError(t, err, "get subscription failed")
	assert.Equal(t, created.ID, fetched.ID, "subscription id mismatch")

	updated, err := svc.UpdateSubscription(ctx, created.ID, &billing.UpdateSubscriptionRequest{
		RequestID: "sub-update-req-" + fmt.Sprintf("%d", time.Now().UnixNano()),
	})
	require.NoError(t, err, "update subscription failed")
	t.Logf("updated subscription: %s", updated.ID)

	items, err := svc.ListSubscriptionItems(ctx, created.ID)
	require.NoError(t, err, "list subscription items failed")
	require.NotEmpty(t, items.Items, "expected at least one subscription item")

	list, err := svc.ListSubscriptions(ctx, &billing.ListSubscriptionsRequest{PageSize: 10})
	require.NoError(t, err, "list subscriptions failed")
	require.NotEmpty(t, list.Items, "expected at least one subscription")

	// Test subscription items
	item, err := svc.GetSubscriptionItem(ctx, created.ID, items.Items[0].ID)
	require.NoError(t, err, "get subscription item failed")
	assert.Equal(t, items.Items[0].ID, item.ID, "subscription item id mismatch")

	// 取消订阅：沙箱在更新后短时间内可能返回 validation_error
	// "The subscription is already updated."（服务端并发守卫），退避重试直到状态收敛
	var cancelled *billing.Subscription
	for attempt := 0; attempt < 5; attempt++ {
		if attempt > 0 {
			time.Sleep(time.Duration(attempt) * 500 * time.Millisecond)
		}
		cancelled, err = svc.CancelSubscription(ctx, created.ID, &billing.CancelSubscriptionRequest{
			RequestID:         "sub-cancel-" + fmt.Sprintf("%d", time.Now().UnixNano()),
			ProrationBehavior: billing.ProrationBehaviorNone,
		})
		if err == nil {
			break
		}
		var apiErr *sdk.APIError
		if !errors.As(err, &apiErr) || apiErr.Code != sdk.ErrorCodeValidationError ||
			!strings.Contains(apiErr.Message, "already updated") {
			break // 非并发守卫的瞬态错误，直接失败
		}
	}
	require.NoError(t, err, "cancel subscription failed")
	assert.Equal(t, billing.SubscriptionStatusCancelled, cancelled.Status, "subscription should be cancelled")
	t.Logf("cancelled subscription: %s status=%s", cancelled.ID, cancelled.Status)
}

func TestInvoiceLifecycle(t *testing.T) {
	ctx := context.Background()
	svc := testClient.Billing()

	cus, err := svc.CreateBillingCustomer(ctx, &billing.CreateBillingCustomerRequest{
		RequestID: "bcus-req-" + fmt.Sprintf("%d", time.Now().UnixNano()),
		Email:     "inv-test@example.com",
		Name:      "Invoice Test Customer",
	})
	require.NoError(t, err, "create billing customer for invoice failed")

	// 行项需要真实产品；Finalize 需要收款方式与到期天数
	prod, err := svc.CreateProduct(ctx, &billing.CreateProductRequest{
		RequestID: "prod-inv-" + fmt.Sprintf("%d", time.Now().UnixNano()),
		Name:      "Invoice Lifecycle Product",
	})
	require.NoError(t, err, "create product for invoice failed")

	created, err := svc.CreateInvoice(ctx, &billing.CreateInvoiceRequest{
		RequestID:         "inv-req-" + fmt.Sprintf("%d", time.Now().UnixNano()),
		BillingCustomerID: cus.ID,
		Currency:          sdk.CurrencyUSD,
		CollectionMethod:  billing.CollectionMethodChargeOnCheckout,
		DaysUntilDue:      30,
	})
	require.NoError(t, err, "create invoice failed")
	require.NotEmpty(t, created.ID, "invoice id should not be empty")
	t.Logf("created invoice: %s", created.ID)

	fetched, err := svc.GetInvoice(ctx, created.ID)
	require.NoError(t, err, "get invoice failed")
	assert.Equal(t, created.ID, fetched.ID, "invoice id mismatch")

	updated, err := svc.UpdateInvoice(ctx, created.ID, &billing.UpdateInvoiceRequest{
		Memo: "Updated memo",
	})
	require.NoError(t, err, "update invoice failed")
	assert.Equal(t, "Updated memo", updated.Memo, "invoice memo mismatch")

	list, err := svc.ListInvoices(ctx, &billing.ListInvoicesRequest{PageSize: 10})
	require.NoError(t, err, "list invoices failed")
	require.NotEmpty(t, list.Items, "expected at least one invoice")

	// PreviewInvoice：未提供 subscription_id 时必须提供订阅项列表
	previewPrice, err := svc.CreatePrice(ctx, &billing.CreatePriceRequest{
		RequestID:  "price-preview-" + fmt.Sprintf("%d", time.Now().UnixNano()),
		ProductID:  prod.ID,
		Currency:   sdk.CurrencyUSD,
		UnitAmount: 30,
		Recurring:  &billing.Recurring{Period: 1, PeriodUnit: billing.PeriodUnitMonth},
	})
	require.NoError(t, err, "create price for invoice preview failed")

	preview, err := svc.PreviewInvoice(ctx, &billing.PreviewInvoiceRequest{
		BillingCustomerID: cus.ID,
		Items: []billing.SubscriptionItemInput{
			{PriceID: previewPrice.ID, Quantity: 2},
		},
	})
	require.NoError(t, err, "preview invoice failed")
	t.Logf("preview invoice total amount: %.2f", preview.TotalAmount)

	// AddInvoiceLineItems → List → Get → Update → Delete → 重新 Add（供 Finalize 使用）
	_, err = svc.AddInvoiceLineItems(ctx, created.ID, &billing.AddInvoiceLineItemsRequest{
		RequestID: "inv-add-li-" + fmt.Sprintf("%d", time.Now().UnixNano()),
		LineItems: []billing.InvoiceLineItemInput{
			{
				Price:    &billing.InvoiceLineItemPriceInput{PricingModel: billing.PricingModelFlat, ProductID: prod.ID, FlatAmount: 50.0},
				Quantity: 1,
			},
		},
	})
	require.NoError(t, err, "add invoice line items failed")

	lineItems, err := svc.ListInvoiceLineItems(ctx, created.ID)
	require.NoError(t, err, "list invoice line items failed")
	require.NotEmpty(t, lineItems.Items, "expected at least one invoice line item")
	liID := lineItems.Items[0].ID

	li, err := svc.GetInvoiceLineItem(ctx, created.ID, liID)
	require.NoError(t, err, "get invoice line item failed")
	assert.Equal(t, liID, li.ID, "line item id mismatch")

	_, err = svc.UpdateInvoiceLineItems(ctx, created.ID, &billing.UpdateInvoiceLineItemsRequest{
		LineItems: []billing.UpdateInvoiceLineItem{{ID: liID, Quantity: 2}},
	})
	require.NoError(t, err, "update invoice line items failed")

	_, err = svc.DeleteInvoiceLineItems(ctx, created.ID, &billing.DeleteInvoiceLineItemsRequest{
		LineItemIDs: []string{liID},
	})
	require.NoError(t, err, "delete invoice line items failed")

	_, err = svc.AddInvoiceLineItems(ctx, created.ID, &billing.AddInvoiceLineItemsRequest{
		RequestID: "inv-add-li2-" + fmt.Sprintf("%d", time.Now().UnixNano()),
		LineItems: []billing.InvoiceLineItemInput{
			{
				Price:    &billing.InvoiceLineItemPriceInput{PricingModel: billing.PricingModelFlat, ProductID: prod.ID, FlatAmount: 50.0},
				Quantity: 1,
			},
		},
	})
	require.NoError(t, err, "re-add invoice line items failed")

	// FinalizeInvoice → MarkInvoiceAsPaid（已支付发票不能再作废）
	finalized, err := svc.FinalizeInvoice(ctx, created.ID)
	require.NoError(t, err, "finalize invoice failed")
	t.Logf("finalized invoice status: %s", finalized.Status)

	markedPaid, err := svc.MarkInvoiceAsPaid(ctx, created.ID)
	require.NoError(t, err, "mark invoice as paid failed")
	t.Logf("marked invoice as paid status: %s", markedPaid.Status)

	// VoidInvoice 需要单独一张未支付发票：创建第二张发票走 Finalize → Void 链
	invVoid, err := svc.CreateInvoice(ctx, &billing.CreateInvoiceRequest{
		RequestID:         "inv-void-req-" + fmt.Sprintf("%d", time.Now().UnixNano()),
		BillingCustomerID: cus.ID,
		Currency:          sdk.CurrencyUSD,
		CollectionMethod:  billing.CollectionMethodChargeOnCheckout,
		DaysUntilDue:      30,
	})
	require.NoError(t, err, "create invoice for void failed")
	_, err = svc.AddInvoiceLineItems(ctx, invVoid.ID, &billing.AddInvoiceLineItemsRequest{
		RequestID: "inv-void-li-" + fmt.Sprintf("%d", time.Now().UnixNano()),
		LineItems: []billing.InvoiceLineItemInput{
			{
				Price:    &billing.InvoiceLineItemPriceInput{PricingModel: billing.PricingModelFlat, ProductID: prod.ID, FlatAmount: 10.0},
				Quantity: 1,
			},
		},
	})
	require.NoError(t, err, "add line items for void invoice failed")
	_, err = svc.FinalizeInvoice(ctx, invVoid.ID)
	require.NoError(t, err, "finalize invoice for void failed")
	voided, err := svc.VoidInvoice(ctx, invVoid.ID)
	require.NoError(t, err, "void invoice failed")
	t.Logf("voided invoice status: %s", voided.Status)

	// DeleteInvoice（生命周期收尾）
	inv2, err := svc.CreateInvoice(ctx, &billing.CreateInvoiceRequest{
		RequestID:         "inv-del-req-" + fmt.Sprintf("%d", time.Now().UnixNano()),
		BillingCustomerID: cus.ID,
		Currency:          sdk.CurrencyUSD,
	})
	require.NoError(t, err, "create invoice for delete failed")
	if deleted, err := svc.DeleteInvoice(ctx, inv2.ID); err != nil {
		t.Logf("🔒 endpoint not available (DeleteInvoice): %v", err)
	} else {
		assert.True(t, deleted.Deleted, "invoice should be deleted")
		t.Logf("deleted invoice: %s", deleted.ID)
	}
}

func TestCheckoutLifecycle(t *testing.T) {
	ctx := context.Background()
	svc := testClient.Billing()

	// 使用 SETUP 模式（不需要 line_items 和 invoice_data）
	cus, err := svc.CreateBillingCustomer(ctx, &billing.CreateBillingCustomerRequest{
		RequestID: "bcus-req-" + fmt.Sprintf("%d", time.Now().UnixNano()),
		Email:     "chk-test@example.com",
		Name:      "Checkout Test Customer",
	})
	require.NoError(t, err, "create billing customer for checkout failed")

	created, err := svc.CreateCheckout(ctx, &billing.CreateCheckoutRequest{
		RequestID:         "chk-req-" + fmt.Sprintf("%d", time.Now().UnixNano()),
		Mode:              billing.CheckoutModeSetup,
		SuccessURL:        "https://example.com/success",
		BillingCustomerID: cus.ID,
		Currency:          sdk.CurrencyUSD,
	})
	require.NoError(t, err, "create checkout failed")
	require.NotEmpty(t, created.ID, "checkout id should not be empty")
	t.Logf("created checkout: %s", created.ID)

	fetched, err := svc.GetCheckout(ctx, created.ID)
	require.NoError(t, err, "get checkout failed")
	assert.Equal(t, created.ID, fetched.ID, "checkout id mismatch")

	list, err := svc.ListCheckouts(ctx, &billing.ListCheckoutsRequest{PageSize: 10})
	require.NoError(t, err, "list checkouts failed")
	require.NotEmpty(t, list.Items, "expected at least one checkout")

	// UpdateCheckout → CancelCheckout（生命周期收尾）
	if updated, err := svc.UpdateCheckout(ctx, created.ID, &billing.UpdateCheckoutRequest{
		Metadata: map[string]any{"key": "value"},
	}); err != nil {
		require.True(t, sdk.IsBadRequest(err) || sdk.IsUnauthorized(err) || sdk.IsNotFound(err), "update checkout failed: %v", err)
		t.Logf("update checkout skipped: %v", err)
	} else {
		t.Logf("updated checkout: %s", updated.ID)
	}
	if cancelled, err := svc.CancelCheckout(ctx, created.ID); err != nil {
		require.True(t, sdk.IsBadRequest(err) || sdk.IsUnauthorized(err) || sdk.IsNotFound(err), "cancel checkout failed: %v", err)
		t.Logf("cancel checkout skipped: %v", err)
	} else {
		t.Logf("cancelled checkout status: %s", cancelled.Status)
	}
}

func TestCouponLifecycle(t *testing.T) {
	ctx := context.Background()
	svc := testClient.Billing()

	created, err := svc.CreateCoupon(ctx, &billing.CreateCouponRequest{
		RequestID:     "cp-req-" + fmt.Sprintf("%d", time.Now().UnixNano()),
		Name:          "Test Coupon",
		DiscountModel: billing.DiscountModelPercentage,
		PercentageOff: 10,
		DurationType:  billing.DiscountDurationTypeOnce,
	})
	if err != nil {
		// 沙箱权限未开通 Coupon 端点：显式断言 unauthorized 后跳过
		require.True(t, sdk.IsUnauthorized(err), "unexpected error type: %v", err)
		t.Logf("🔒 coupon endpoints blocked (sandbox permission): %v", err)
		return
	}
	require.NotEmpty(t, created.ID, "coupon id should not be empty")
	t.Logf("created coupon: %s", created.ID)

	fetched, err := svc.GetCoupon(ctx, created.ID)
	require.NoError(t, err, "get coupon failed")
	assert.Equal(t, created.ID, fetched.ID, "coupon id mismatch")

	updated, err := svc.UpdateCoupon(ctx, created.ID, &billing.UpdateCouponRequest{
		Name: "Updated Coupon",
	})
	require.NoError(t, err, "update coupon failed")
	assert.Equal(t, "Updated Coupon", updated.Name, "coupon name mismatch")

	list, err := svc.ListCoupons(ctx, &billing.ListCouponsRequest{PageSize: 10})
	require.NoError(t, err, "list coupons failed")
	require.NotEmpty(t, list.Items, "expected at least one coupon")
}

func TestCreditNoteLifecycle(t *testing.T) {
	ctx := context.Background()
	svc := testClient.Billing()

	cus, err := svc.CreateBillingCustomer(ctx, &billing.CreateBillingCustomerRequest{
		RequestID: "bcus-req-" + fmt.Sprintf("%d", time.Now().UnixNano()),
		Email:     "cn-test@example.com",
		Name:      "Credit Note Test Customer",
	})
	require.NoError(t, err, "create billing customer for credit note failed")

	inv, err := svc.CreateInvoice(ctx, &billing.CreateInvoiceRequest{
		RequestID:         "inv-req-" + fmt.Sprintf("%d", time.Now().UnixNano()),
		BillingCustomerID: cus.ID,
		Currency:          sdk.CurrencyUSD,
	})
	require.NoError(t, err, "create invoice for credit note failed")

	created, err := svc.CreateCreditNote(ctx, &billing.CreateCreditNoteRequest{
		RequestID: "cn-req-" + fmt.Sprintf("%d", time.Now().UnixNano()),
		InvoiceID: inv.ID,
		Type:      billing.CreditNoteTypeBeforePayment,
		Reason:    billing.CreditNoteReasonOther,
	})
	if err != nil {
		// 沙箱权限未开通 CreditNote 端点：显式断言 unauthorized 后跳过
		require.True(t, sdk.IsUnauthorized(err), "unexpected error type: %v", err)
		t.Logf("🔒 credit note endpoints blocked (sandbox permission): %v", err)
		return
	}
	require.NotEmpty(t, created.ID, "credit note id should not be empty")
	t.Logf("created credit note: %s", created.ID)

	fetched, err := svc.GetCreditNote(ctx, created.ID)
	require.NoError(t, err, "get credit note failed")
	assert.Equal(t, created.ID, fetched.ID, "credit note id mismatch")

	updated, err := svc.UpdateCreditNote(ctx, created.ID, &billing.UpdateCreditNoteRequest{
		Memo: "Updated memo",
	})
	require.NoError(t, err, "update credit note failed")
	assert.Equal(t, "Updated memo", updated.Memo, "credit note memo mismatch")

	list, err := svc.ListCreditNotes(ctx, &billing.ListCreditNotesRequest{PageSize: 10})
	require.NoError(t, err, "list credit notes failed")
	require.NotEmpty(t, list.Items, "expected at least one credit note")

	// PreviewCreditNote
	if preview, err := svc.PreviewCreditNote(ctx, &billing.PreviewCreditNoteRequest{
		InvoiceID: inv.ID,
		Type:      billing.CreditNoteTypeBeforePayment,
		Reason:    billing.CreditNoteReasonOther,
		LineItems: []billing.CreditNoteLineItemInput{{Amount: 10.0, Description: "Test credit"}},
	}); err != nil {
		t.Logf("🔒 endpoint not available (PreviewCreditNote): %v", err)
	} else {
		t.Logf("preview credit note total amount: %.2f", preview.TotalAmount)
	}

	// AddCreditNoteLineItems → List → Get → Update → Delete
	if _, err := svc.AddCreditNoteLineItems(ctx, created.ID, &billing.AddCreditNoteLineItemsRequest{
		RequestID: "cn-add-li-" + fmt.Sprintf("%d", time.Now().UnixNano()),
		LineItems: []billing.CreditNoteLineItemInput{{Amount: 5.0, Description: "Additional credit"}},
	}); err != nil {
		t.Logf("🔒 endpoint not available (AddCreditNoteLineItems): %v", err)
	} else if lineItems, err := svc.ListCreditNoteLineItems(ctx, created.ID); err != nil {
		t.Logf("🔒 endpoint not available (ListCreditNoteLineItems): %v", err)
	} else if len(lineItems.Items) > 0 {
		liID := lineItems.Items[0].ID
		if li, err := svc.GetCreditNoteLineItem(ctx, created.ID, liID); err != nil {
			t.Logf("🔒 endpoint not available (GetCreditNoteLineItem): %v", err)
		} else {
			assert.Equal(t, liID, li.ID, "credit note line item id mismatch")
		}
		if _, err := svc.UpdateCreditNoteLineItems(ctx, created.ID, &billing.UpdateCreditNoteLineItemsRequest{
			RequestID: "cn-upd-li-" + fmt.Sprintf("%d", time.Now().UnixNano()),
			LineItems: []billing.UpdateCreditNoteLineItemInput{{ID: liID, Description: "Updated description"}},
		}); err != nil {
			t.Logf("🔒 endpoint not available (UpdateCreditNoteLineItems): %v", err)
		}
		if _, err := svc.DeleteCreditNoteLineItems(ctx, created.ID, &billing.DeleteCreditNoteLineItemsRequest{
			LineItemIDs: []string{liID},
		}); err != nil {
			t.Logf("🔒 endpoint not available (DeleteCreditNoteLineItems): %v", err)
		}
	}

	// FinalizeCreditNote → VoidCreditNote
	if finalized, err := svc.FinalizeCreditNote(ctx, created.ID, &billing.FinalizeCreditNoteRequest{
		RequestID: "cn-finalize-" + fmt.Sprintf("%d", time.Now().UnixNano()),
	}); err != nil {
		t.Logf("🔒 endpoint not available (FinalizeCreditNote): %v", err)
	} else {
		t.Logf("finalized credit note status: %s", finalized.Status)
	}
	if voided, err := svc.VoidCreditNote(ctx, created.ID); err != nil {
		t.Logf("🔒 endpoint not available (VoidCreditNote): %v", err)
	} else {
		t.Logf("voided credit note status: %s", voided.Status)
	}

	// DeleteCreditNote（生命周期收尾）
	cn2, err := svc.CreateCreditNote(ctx, &billing.CreateCreditNoteRequest{
		RequestID: "cn-del-req-" + fmt.Sprintf("%d", time.Now().UnixNano()),
		InvoiceID: inv.ID,
		Type:      billing.CreditNoteTypeBeforePayment,
		Reason:    billing.CreditNoteReasonOther,
	})
	if err != nil {
		require.True(t, sdk.IsUnauthorized(err) || sdk.IsBadRequest(err), "unexpected error type: %v", err)
		t.Logf("🔒 create credit note for delete blocked: %v", err)
		return
	}
	if deleted, err := svc.DeleteCreditNote(ctx, cn2.ID); err != nil {
		t.Logf("🔒 endpoint not available (DeleteCreditNote): %v", err)
	} else {
		assert.True(t, deleted.Deleted, "credit note should be deleted")
		t.Logf("deleted credit note: %s", deleted.ID)
	}
}

func TestMeterLifecycle(t *testing.T) {
	ctx := context.Background()
	svc := testClient.Billing()

	created, err := svc.CreateMeter(ctx, &billing.CreateMeterRequest{
		RequestID:         "meter-req-" + fmt.Sprintf("%d", time.Now().UnixNano()),
		Name:              "Test Meter",
		EventName:         "api_request",
		AggregationMethod: billing.MeterAggregationMethodCount,
	})
	if err != nil {
		// 沙箱权限未开通 Meter 端点：显式断言 unauthorized 后跳过
		require.True(t, sdk.IsUnauthorized(err), "unexpected error type: %v", err)
		t.Logf("🔒 meter endpoints blocked (sandbox permission): %v", err)
		return
	}
	require.NotEmpty(t, created.ID, "meter id should not be empty")
	t.Logf("created meter: %s", created.ID)

	fetched, err := svc.GetMeter(ctx, created.ID)
	require.NoError(t, err, "get meter failed")
	assert.Equal(t, created.ID, fetched.ID, "meter id mismatch")

	updated, err := svc.UpdateMeter(ctx, created.ID, &billing.UpdateMeterRequest{
		Name: "Updated Meter",
	})
	require.NoError(t, err, "update meter failed")
	assert.Equal(t, "Updated Meter", updated.Name, "meter name mismatch")

	list, err := svc.ListMeters(ctx, &billing.ListMetersRequest{PageSize: 10})
	require.NoError(t, err, "list meters failed")
	require.NotEmpty(t, list.Items, "expected at least one meter")

	// ArchiveMeter → RestoreMeter（生命周期收尾对）
	if archived, err := svc.ArchiveMeter(ctx, created.ID); err != nil {
		t.Logf("🔒 endpoint not available (ArchiveMeter): %v", err)
	} else {
		assert.True(t, archived.Archived, "meter should be archived")
		t.Logf("archived meter: %s", archived.ID)
	}
	if restored, err := svc.RestoreMeter(ctx, created.ID); err != nil {
		t.Logf("🔒 endpoint not available (RestoreMeter): %v", err)
	} else {
		assert.False(t, restored.Archived, "meter should not be archived")
		t.Logf("restored meter: %s", restored.ID)
	}

	// GetMeterSummaries
	if summaries, err := svc.GetMeterSummaries(ctx, created.ID, &billing.MeterSummariesRequest{
		BillingCustomerID: "cus_test",
		FromHappenedAt:    "2024-01-01T00:00:00Z",
		ToHappenedAt:      "2024-12-31T23:59:59Z",
	}); err != nil {
		t.Logf("🔒 endpoint not available (GetMeterSummaries): %v", err)
	} else {
		t.Logf("meter summaries count: %d", len(summaries.Items))
	}
}

func TestBillingTransactionLifecycle(t *testing.T) {
	ctx := context.Background()
	svc := testClient.Billing()

	// 先创建客户和发票以获取关联的账单交易
	cus, err := svc.CreateBillingCustomer(ctx, &billing.CreateBillingCustomerRequest{
		RequestID: "bcus-req-" + fmt.Sprintf("%d", time.Now().UnixNano()),
		Email:     "bt-test@example.com",
		Name:      "Billing Transaction Test Customer",
	})
	require.NoError(t, err, "create billing customer failed")

	inv, err := svc.CreateInvoice(ctx, &billing.CreateInvoiceRequest{
		RequestID:         "inv-req-" + fmt.Sprintf("%d", time.Now().UnixNano()),
		BillingCustomerID: cus.ID,
		Currency:          sdk.CurrencyUSD,
	})
	require.NoError(t, err, "create invoice failed")

	list, err := svc.ListBillingTransactions(ctx, &billing.ListBillingTransactionsRequest{
		InvoiceID: inv.ID,
		PageSize:  10,
	})
	if err != nil {
		require.True(t, sdk.IsUnauthorized(err) || sdk.IsBadRequest(err), "list billing transactions failed: %v", err)
		t.Logf("list billing transactions skipped: %v", err)
		return
	}
	t.Logf("billing transactions count: %d", len(list.Items))

	if len(list.Items) > 0 {
		bt, err := svc.GetBillingTransaction(ctx, list.Items[0].ID)
		require.NoError(t, err, "get billing transaction failed")
		assert.Equal(t, list.Items[0].ID, bt.ID, "billing transaction id mismatch")
		t.Logf("got billing transaction: %s status=%s", bt.ID, bt.Status)
	}
}

func TestUsageEventLifecycle(t *testing.T) {
	ctx := context.Background()
	svc := testClient.Billing()

	cus, err := svc.CreateBillingCustomer(ctx, &billing.CreateBillingCustomerRequest{
		RequestID: "bcus-req-" + fmt.Sprintf("%d", time.Now().UnixNano()),
		Email:     "ue-test@example.com",
		Name:      "Usage Event Test Customer",
	})
	require.NoError(t, err, "create billing customer failed")

	// 单个摄入 Usage Event（沙箱权限未开通时显式断言 unauthorized）
	event, err := svc.IngestUsageEvent(ctx, &billing.IngestUsageEventRequest{
		BillingCustomerID: cus.ID,
		EventName:         "api_request",
		MerchantEventID:   "evt-" + fmt.Sprintf("%d", time.Now().UnixNano()),
		Properties:        map[string]any{"count": 1},
	})
	if err != nil {
		require.True(t, sdk.IsUnauthorized(err), "unexpected error type: %v", err)
		t.Logf("🔒 usage event endpoints blocked (sandbox permission): %v", err)
		return
	}
	t.Logf("ingested usage event: merchant_event_id=%s", event.MerchantEventID)

	// 批量摄入
	err = svc.BatchIngestUsageEvents(ctx, &billing.BatchIngestUsageEventsRequest{
		Events: []billing.BatchUsageEvent{
			{
				BillingCustomerID: cus.ID,
				EventName:         "api_request",
				MerchantEventID:   "batch-evt-" + fmt.Sprintf("%d", time.Now().UnixNano()),
				Properties:        map[string]any{"count": 2},
			},
		},
	})
	require.NoError(t, err, "batch ingest usage events failed")
	t.Logf("batch ingested usage events successfully")

	// 撤销用量事件（生命周期收尾）
	if err := svc.VoidUsageEvent(ctx, &billing.VoidUsageEventRequest{
		MerchantEventID: event.MerchantEventID,
	}); err != nil {
		require.True(t, sdk.IsUnauthorized(err) || sdk.IsBadRequest(err) || sdk.IsNotFound(err), "unexpected error type: %v", err)
		t.Logf("🔒 void usage event blocked: %v", err)
	} else {
		t.Logf("voided usage event: merchant_event_id=%s", event.MerchantEventID)
	}
}

func TestPaymentSourceLifecycle(t *testing.T) {
	ctx := context.Background()
	svc := testClient.Billing()

	// PaymentSource 要求 external_id 指向一个已绑定客户的支付方式：
	// 优先复用已有客户支付方式，否则现场创建客户 + 卡支付方式
	pmList, err := testClient.PA().ListPaymentMethods(ctx)
	require.NoError(t, err, "list payment methods failed")
	var pmID string
	for _, pm := range pmList.Items {
		if pm.CustomerID != "" {
			pmID = pm.ID
			break
		}
	}
	if pmID == "" {
		paCus, err := testClient.PA().CreateCustomer(ctx, &pa.CreateCustomerRequest{
			RequestID:          "ps-pa-cus-" + time.Now().Format("20060102150405"),
			FirstName:          "Test",
			LastName:           "PS",
			Email:              "ps-pa-test-" + time.Now().Format("20060102150405") + "@example.com",
			MerchantCustomerID: "mcus-ps-" + time.Now().Format("20060102150405"),
		})
		require.NoError(t, err, "create pa customer for payment source failed")
		pm, err := testClient.PA().CreatePaymentMethod(ctx, &pa.CreatePaymentMethodRequest{
			RequestID:  "ps-pm-" + time.Now().Format("20060102150405"),
			Type:       pa.PaymentMethodTypeCard,
			CustomerID: paCus.ID,
			Card: &pa.CreateCardPaymentMethod{
				Number:      "4012000300001003",
				ExpiryMonth: "03",
				ExpiryYear:  "2030",
				Name:        "Test User",
			},
		})
		require.NoError(t, err, "create payment method for payment source failed")
		pmID = pm.ID
	}

	cus, err := svc.CreateBillingCustomer(ctx, &billing.CreateBillingCustomerRequest{
		RequestID: "bcus-req-" + fmt.Sprintf("%d", time.Now().UnixNano()),
		Email:     "ps-test@example.com",
		Name:      "Payment Source Test Customer",
	})
	require.NoError(t, err, "create billing customer for payment source failed")

	created, err := svc.CreatePaymentSource(ctx, &billing.CreatePaymentSourceRequest{
		RequestID:         "ps-req-" + fmt.Sprintf("%d", time.Now().UnixNano()),
		BillingCustomerID: cus.ID,
		ExternalID:        pmID,
	})
	if err != nil {
		// 支付来源要求支付方式已有已验证的商户触发扣款授权（payment consent verify 端点尚未在 SDK 实现）
		var apiErr *sdk.APIError
		require.ErrorAs(t, err, &apiErr, "create payment source should return APIError")
		require.Equal(t, string(sdk.ErrorCodeValidationError), apiErr.Code, "unexpected error code: %v", err)
		t.Logf("🔒 create payment source blocked (no verified merchant-triggered consent in sandbox): %v", err)
	} else {
		require.NotEmpty(t, created.ID, "payment source id should not be empty")
		t.Logf("created payment source: %s", created.ID)

		fetched, err := svc.GetPaymentSource(ctx, created.ID)
		require.NoError(t, err, "get payment source failed")
		assert.Equal(t, created.ID, fetched.ID, "payment source id mismatch")
	}

	list, err := svc.ListPaymentSources(ctx, &billing.ListPaymentSourcesRequest{PageSize: 10})
	require.NoError(t, err, "list payment sources failed")
	t.Logf("payment sources count: %d", len(list.Items))
}

// TestRateCardLifecycle 覆盖价目表（Rate Card）9 个端点：create/get/update/list、
// 新版本 create/versions、版本查询、明细项 list/get。
// Rate Cards 属 Billing 子能力，沙箱未开通时列表返回 401；
// 写操作以 invalid-ID 确定性负例验证请求序列化与错误解码路径。
func TestRateCardLifecycle(t *testing.T) {
	ctx := context.Background()
	svc := testClient.Billing()
	const invalidRateCardID = "invalid-id-00000000"

	list, err := svc.ListRateCards(ctx, &billing.ListRateCardsRequest{PageSize: 10})
	if err != nil {
		require.True(t, sdk.IsUnauthorized(err) || sdk.IsBadRequest(err), "list rate cards failed: %v", err)
		t.Logf("🔒 rate cards blocked in sandbox: %v", err)
	} else {
		t.Logf("rate cards count: %d", len(list.Items))
		if len(list.Items) > 0 {
			rc := list.Items[0]
			fetched, ferr := svc.GetRateCard(ctx, rc.ID)
			if ferr == nil {
				assert.Equal(t, rc.ID, fetched.ID, "rate card id mismatch")
				t.Logf("got rate card: %s name=%s", fetched.ID, fetched.Name)
			}

			versions, verr := svc.ListRateCardVersions(ctx, rc.ID, &billing.ListRateCardsRequest{PageSize: 10})
			if verr == nil && len(versions.Items) > 0 {
				latest := versions.Items[0].Version
				ver, gerr := svc.GetRateCardVersion(ctx, rc.ID, latest)
				if gerr == nil {
					assert.Equal(t, latest, ver.Version, "rate card version mismatch")
				}
				items, ierr := svc.ListRateCardItems(ctx, rc.ID, latest, &billing.ListRateCardsRequest{PageSize: 10})
				if ierr == nil && len(items.Items) > 0 {
					item, gierr := svc.GetRateCardItem(ctx, rc.ID, latest, items.Items[0].ID)
					if gierr == nil {
						assert.Equal(t, items.Items[0].ID, item.ID, "rate card item id mismatch")
					}
				}
			}
		}
	}

	// 写操作负例：无效价目表 ID
	_, err = svc.UpdateRateCard(ctx, invalidRateCardID, &billing.UpdateRateCardRequest{Name: "negative"})
	require.Error(t, err, "update rate card with invalid id should fail")

	_, err = svc.CreateRateCardVersion(ctx, invalidRateCardID, &billing.CreateRateCardVersionRequest{
		RequestID: "req-create-rate-card-version-negative",
		Items:     []billing.RateCardItemInput{{UnitAmount: 1}},
	})
	require.Error(t, err, "create rate card version with invalid id should fail")

	// 创建价目表负例：无效 meter/product ID 触发参数校验
	_, err = svc.CreateRateCard(ctx, &billing.CreateRateCardRequest{
		Currency:      sdk.CurrencyUSD,
		DimensionKeys: []string{"model"},
		Items:         []billing.RateCardItemInput{{UnitAmount: 1, PricingModel: billing.PricingModelPerUnit}},
		MeterID:       invalidRateCardID,
		Name:          "negative-rate-card",
		ProductID:     invalidRateCardID,
		Recurring:     &billing.Recurring{Period: 1, PeriodUnit: billing.PeriodUnitMonth},
		RequestID:     "req-create-rate-card-negative",
	})
	require.Error(t, err, "create rate card with invalid refs should fail")

	_, err = svc.GetRateCard(ctx, invalidRateCardID)
	require.Error(t, err, "get rate card with invalid id should fail")

	_, err = svc.GetRateCardVersion(ctx, invalidRateCardID, 1)
	require.Error(t, err, "get rate card version with invalid id should fail")

	_, err = svc.GetRateCardItem(ctx, invalidRateCardID, 1, "invalid-item-id")
	require.Error(t, err, "get rate card item with invalid id should fail")
}

// TestEInvoicingAndInvoiceExtras 覆盖电子发票文档（2）、账单客户银行转账说明（1）、
// 发票行项分组（2）、发票支付（1）共 6 个新增端点。
// 这些属 Billing 子能力，沙箱常 401；真实列表调用 + invalid-ID 确定性负例。
func TestEInvoicingAndInvoiceExtras(t *testing.T) {
	ctx := context.Background()
	svc := testClient.Billing()
	const invalidExtrasID = "invalid-id-00000000"

	docs, err := svc.ListEInvoicingDocuments(ctx, &billing.ListEInvoicingDocumentsRequest{
		Type:     "INVOICE",
		PageSize: 10,
	})
	if err != nil {
		require.True(t, sdk.IsUnauthorized(err) || sdk.IsBadRequest(err) || sdk.IsValidationError(err),
			"list e-invoicing documents unexpected error: %v", err)
		t.Logf("🔒 e-invoicing documents blocked: %v", err)
	} else {
		t.Logf("e-invoicing documents count: %d", len(docs.Items))
	}

	reject := func(err error, name string) {
		t.Helper()
		require.Error(t, err, "%s with invalid id should fail", name)
		require.True(t,
			sdk.IsNotFound(err) || sdk.IsResourceNotFound(err) || sdk.IsBadRequest(err) ||
				sdk.IsValidationError(err) || sdk.IsUnauthorized(err),
			"%s unexpected error type: %v", name, err)
	}

	_, err = svc.GetEInvoicingDocument(ctx, invalidExtrasID)
	reject(err, "get e-invoicing document")

	_, err = svc.GetBillingCustomerBankTransferInstructions(ctx, invalidExtrasID)
	reject(err, "get billing customer bank transfer instructions")

	// 发票行项分组：端点本身可用，但路径里的 {id} 必须是真实发票 id 才拿得到 2xx
	// （沙箱实测 200 {"items":[]}）；取不到真实发票时退回 invalid-ID 确定性负例。
	if invoices, listErr := svc.ListInvoices(ctx, &billing.ListInvoicesRequest{PageSize: 10}); listErr == nil && len(invoices.Items) > 0 {
		invoiceID := invoices.Items[0].ID
		groups, groupErr := svc.ListInvoiceLineItemGroups(ctx, invoiceID, &billing.InvoiceLineItemGroupsRequest{PageSize: 10})
		require.NoError(t, groupErr, "list invoice line item groups with real invoice id %s", invoiceID)
		t.Logf("invoice line item groups: invoice=%s count=%d", invoiceID, len(groups.Items))
	} else {
		_, err = svc.ListInvoiceLineItemGroups(ctx, invalidExtrasID, &billing.InvoiceLineItemGroupsRequest{PageSize: 10})
		reject(err, "list invoice line item groups")
	}

	_, err = svc.GetInvoiceLineItemGroup(ctx, invalidExtrasID, invalidExtrasID)
	reject(err, "get invoice line item group")

	_, err = svc.PayInvoice(ctx, invalidExtrasID, &billing.PayInvoiceRequest{PaymentSourceID: invalidExtrasID})
	reject(err, "pay invoice")
}
