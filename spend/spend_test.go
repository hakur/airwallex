package spend_test

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/hakur/airwallex"
	"github.com/hakur/airwallex/sdk"
	"github.com/hakur/airwallex/spend"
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

func TestBillLifecycle(t *testing.T) {
	ctx := context.Background()
	svc := testClient.Spend()

	list, err := svc.ListBills(ctx, &spend.ListBillsRequest{})
	if err != nil {
		require.True(t, sdk.IsUnauthorized(err), "list bills failed: %v", err)
		return
	}
	t.Logf("existing bills: %d", len(list.Items))

	if len(list.Items) == 0 {
		t.Logf("no bills available, skipping lifecycle test")
		return
	}

	fetched, err := svc.GetBill(ctx, list.Items[0].ID)
	require.NoError(t, err, "get bill failed")
	assert.Equal(t, list.Items[0].ID, fetched.ID, "bill id mismatch")

	// Sync bill
	synced, err := svc.SyncBill(ctx, list.Items[0].ID, &spend.SyncBillRequest{
		SyncStatus: spend.BillSyncStatusSynced,
	})
	if err != nil {
		require.True(t, sdk.IsBadRequest(err) || sdk.IsUnauthorized(err) || sdk.IsNotFound(err), "sync bill failed: %v", err)
		t.Logf("sync bill skipped: %v", err)
	} else {
		t.Logf("synced bill: %s status=%s", synced.ID, synced.SyncStatus)
	}
}

func TestExpenseLifecycle(t *testing.T) {
	ctx := context.Background()
	svc := testClient.Spend()

	list, err := svc.ListExpenses(ctx, &spend.ListExpensesRequest{})
	if err != nil {
		require.True(t, sdk.IsUnauthorized(err), "list expenses failed: %v", err)
		return
	}
	t.Logf("existing expenses: %d", len(list.Items))

	if len(list.Items) == 0 {
		t.Logf("no expenses available, skipping lifecycle test")
		return
	}

	fetched, err := svc.GetExpense(ctx, list.Items[0].ID)
	require.NoError(t, err, "get expense failed")
	assert.Equal(t, list.Items[0].ID, fetched.ID, "expense id mismatch")

	// Sync expense
	synced, err := svc.SyncExpense(ctx, list.Items[0].ID, &spend.SyncExpenseRequest{
		SyncStatus: spend.ExpenseSyncStatusSynced,
	})
	if err != nil {
		require.True(t, sdk.IsBadRequest(err) || sdk.IsUnauthorized(err) || sdk.IsNotFound(err), "sync expense failed: %v", err)
		t.Logf("sync expense skipped: %v", err)
	} else {
		t.Logf("synced expense: %s status=%s", synced.ID, synced.SyncStatus)
	}
}

// TestExpenseUpdateAndLineItems 覆盖 2026-08-21 版新增的费用写操作：
// update、add_line_items、update_line_items、delete_line_items。
// Spend 域在沙箱常返回 401（权限未开通），对 401/400/404 的分支均按受限能力显式断言。
func TestExpenseUpdateAndLineItems(t *testing.T) {
	ctx := context.Background()
	svc := testClient.Spend()

	list, err := svc.ListExpenses(ctx, &spend.ListExpensesRequest{})
	if err != nil {
		require.True(t, sdk.IsUnauthorized(err), "list expenses failed: %v", err)
		return
	}
	if len(list.Items) == 0 {
		t.Logf("no expenses available, write endpoints unreachable in sandbox")
		return
	}
	expenseID := list.Items[0].ID

	updated, err := svc.UpdateExpense(ctx, expenseID, &spend.UpdateExpenseRequest{
		Description:   "sdk-lifecycle-description",
		InvoiceNumber: "INV-SDK-001",
	})
	if err != nil {
		require.True(t, sdk.IsBadRequest(err) || sdk.IsUnauthorized(err) || sdk.IsNotFound(err), "update expense failed: %v", err)
		t.Logf("update expense blocked: %v", err)
	} else {
		t.Logf("updated expense: %s", updated.ID)
	}

	added, err := svc.AddExpenseLineItems(ctx, expenseID, &spend.AddExpenseLineItemsRequest{
		RequestID: "req-add-expense-line-items-lifecycle",
		LineItems: []spend.ExpenseLineItemInput{
			{TransactionAmount: "10.00", Description: "sdk-lifecycle-line-item"},
		},
	})
	if err != nil {
		require.True(t, sdk.IsBadRequest(err) || sdk.IsUnauthorized(err) || sdk.IsNotFound(err), "add expense line items failed: %v", err)
		t.Logf("add expense line items blocked: %v", err)
	} else {
		t.Logf("added expense line items: %s", added.ID)
	}

	updatedItems, err := svc.UpdateExpenseLineItems(ctx, expenseID, &spend.UpdateExpenseLineItemsRequest{
		LineItems: []spend.UpdateExpenseLineItemInput{
			{ID: "invalid-line-item-id", Description: "sdk-lifecycle-update"},
		},
	})
	if err != nil {
		require.True(t, sdk.IsBadRequest(err) || sdk.IsUnauthorized(err) || sdk.IsNotFound(err), "update expense line items failed: %v", err)
		t.Logf("update expense line items blocked: %v", err)
	} else {
		t.Logf("updated expense line items: %s", updatedItems.ID)
	}

	deleted, err := svc.DeleteExpenseLineItems(ctx, expenseID, &spend.DeleteExpenseLineItemsRequest{
		LineItemIDs: []string{"invalid-line-item-id"},
	})
	if err != nil {
		require.True(t, sdk.IsBadRequest(err) || sdk.IsUnauthorized(err) || sdk.IsNotFound(err), "delete expense line items failed: %v", err)
		t.Logf("delete expense line items blocked: %v", err)
	} else {
		t.Logf("deleted expense line items: %s", deleted.ID)
	}
}

func TestPurchaseOrderLifecycle(t *testing.T) {
	ctx := context.Background()
	svc := testClient.Spend()

	// 先创建供应商
	vendor, err := svc.CreateVendor(ctx, &spend.CreateVendorRequest{
		RequestID: "vn-req-" + time.Now().Format("20060102150405"),
		Name:      "Test Vendor for PO",
	})
	if err != nil {
		require.True(t, sdk.IsUnauthorized(err), "create vendor for purchase order failed: %v", err)
		return
	}

	list, err := svc.ListPurchaseOrders(ctx, &spend.ListPurchaseOrdersRequest{})
	if err != nil {
		require.True(t, sdk.IsUnauthorized(err), "list purchase orders failed: %v", err)
		return
	}
	t.Logf("existing purchase orders: %d", len(list.Items))

	created, err := svc.CreatePurchaseOrder(ctx, &spend.CreatePurchaseOrderRequest{
		RequestID:           "po-req-" + time.Now().Format("20060102150405"),
		LegalEntityID:       "le_test",
		VendorID:            vendor.ID,
		PurchaseOrderNumber: "PO-TEST-001",
		SyncStatus:          spend.POSyncStatusNotSynced,
		BillingCurrency:     "USD",
		LineItems: []spend.CreatePOLineItem{
			{
				Quantity:  "1",
				UnitPrice: "200.0",
			},
		},
	})
	if err != nil {
		require.True(t, sdk.IsUnauthorized(err), "create purchase order failed: %v", err)
		return
	}
	t.Logf("created purchase order: %s", created.ID)

	fetched, err := svc.GetPurchaseOrder(ctx, created.ID)
	require.NoError(t, err, "get purchase order failed")
	assert.Equal(t, created.ID, fetched.ID, "purchase order id mismatch")

	// Sync purchase order
	synced, err := svc.SyncPurchaseOrder(ctx, created.ID, &spend.SyncPurchaseOrderRequest{
		SyncStatus: spend.POSyncStatusSynced,
	})
	if err != nil {
		require.True(t, sdk.IsBadRequest(err) || sdk.IsUnauthorized(err) || sdk.IsNotFound(err), "sync purchase order failed: %v", err)
		t.Logf("sync purchase order skipped: %v", err)
	} else {
		t.Logf("synced purchase order: %s status=%s", synced.ID, synced.SyncStatus)
	}
}

func TestReimbursementLifecycle(t *testing.T) {
	ctx := context.Background()
	svc := testClient.Spend()

	list, err := svc.ListReimbursementReports(ctx, &spend.ListReimbursementReportsRequest{})
	if err != nil {
		require.True(t, sdk.IsUnauthorized(err) || sdk.IsNotFound(err), "list reimbursement reports failed: %v", err)
		return
	}
	t.Logf("existing reimbursement reports: %d", len(list.Items))

	if len(list.Items) == 0 {
		t.Logf("no reimbursement reports available, skipping lifecycle test")
		return
	}

	fetched, err := svc.GetReimbursementReport(ctx, list.Items[0].ID)
	require.NoError(t, err, "get reimbursement report failed")
	assert.Equal(t, list.Items[0].ID, fetched.ID, "reimbursement report id mismatch")

	// Mark as paid
	marked, err := svc.MarkReimbursementReportAsPaid(ctx, list.Items[0].ID)
	if err != nil {
		require.True(t, sdk.IsBadRequest(err) || sdk.IsUnauthorized(err) || sdk.IsNotFound(err), "mark reimbursement report as paid failed: %v", err)
		t.Logf("mark reimbursement report as paid skipped: %v", err)
	} else {
		t.Logf("marked reimbursement report as paid: %s status=%s", marked.ID, marked.Status)
	}
}

func TestVendorLifecycle(t *testing.T) {
	ctx := context.Background()
	svc := testClient.Spend()

	list, err := svc.ListVendors(ctx, &spend.ListVendorsRequest{})
	if err != nil {
		require.True(t, sdk.IsUnauthorized(err), "list vendors failed: %v", err)
		return
	}
	t.Logf("existing vendors: %d", len(list.Items))

	created, err := svc.CreateVendor(ctx, &spend.CreateVendorRequest{
		RequestID:      "vn-req-" + time.Now().Format("20060102150405"),
		ExternalID:     "ext-" + time.Now().Format("20060102150405"),
		Name:           "test vendor",
		LegalEntityIDs: []string{"le_test"},
		Status:         spend.VendorStatusDraft,
		SyncStatus:     spend.VendorSyncStatusNotSynced,
	})
	if err != nil {
		require.True(t, sdk.IsUnauthorized(err), "create vendor failed: %v", err)
		return
	}
	t.Logf("created vendor: %s", created.ID)

	fetched, err := svc.GetVendor(ctx, created.ID)
	require.NoError(t, err, "get vendor failed")
	assert.Equal(t, created.ID, fetched.ID, "vendor id mismatch")

	// Sync vendor
	synced, err := svc.SyncVendor(ctx, created.ID, &spend.SyncVendorRequest{
		SyncStatus: spend.VendorSyncStatusSynced,
	})
	if err != nil {
		require.True(t, sdk.IsBadRequest(err) || sdk.IsUnauthorized(err) || sdk.IsNotFound(err), "sync vendor failed: %v", err)
		t.Logf("sync vendor skipped: %v", err)
	} else {
		t.Logf("synced vendor: %s status=%s", synced.ID, synced.SyncStatus)
	}
}

// TestReimbursementTransferLifecycle 覆盖报销报告关联转账的查询与同步（2 个端点）。
// Spend 域常 401；列表为空时以 invalid-ID 负例验证链路。
func TestReimbursementTransferLifecycle(t *testing.T) {
	ctx := context.Background()
	svc := testClient.Spend()

	reports, err := svc.ListReimbursementReports(ctx, &spend.ListReimbursementReportsRequest{PageSize: 10})
	if err != nil {
		require.True(t, sdk.IsUnauthorized(err) || sdk.IsNotFound(err), "list reimbursement reports failed: %v", err)
		return
	}

	reportID := "invalid-report-id"
	if len(reports.Items) > 0 {
		reportID = reports.Items[0].ID
	}

	// 真实调用/负例：查询报销关联转账
	_, err = svc.GetReimbursementTransfer(ctx, reportID, "invalid-transfer-id")
	if err != nil {
		require.True(t, sdk.IsBadRequest(err) || sdk.IsUnauthorized(err) || sdk.IsNotFound(err) || sdk.IsResourceNotFound(err),
			"get reimbursement transfer unexpected error: %v", err)
		t.Logf("get reimbursement transfer blocked: %v", err)
	}

	// 同步报销关联转账
	_, err = svc.SyncReimbursementTransfer(ctx, reportID, "invalid-transfer-id", &spend.SyncReimbursementTransferRequest{
		SyncStatus: spend.ReimbursementReportSyncStatusSynced,
	})
	if err != nil {
		require.True(t, sdk.IsBadRequest(err) || sdk.IsUnauthorized(err) || sdk.IsNotFound(err) || sdk.IsResourceNotFound(err),
			"sync reimbursement transfer unexpected error: %v", err)
		t.Logf("sync reimbursement transfer blocked: %v", err)
	}

	// 报告级同步
	_, err = svc.SyncReimbursementReport(ctx, reportID, &spend.SyncReimbursementReportRequest{
		SyncStatus: spend.ReimbursementReportSyncStatusSynced,
	})
	if err != nil {
		require.True(t, sdk.IsBadRequest(err) || sdk.IsUnauthorized(err) || sdk.IsNotFound(err) || sdk.IsResourceNotFound(err),
			"sync reimbursement report unexpected error: %v", err)
		t.Logf("sync reimbursement report blocked: %v", err)
	}
}
