package main

import (
	"context"
	"log/slog"
	"os"
	"time"

	"github.com/hakur/airwallex"
	"github.com/hakur/airwallex/sdk"
	"github.com/hakur/airwallex/spend"
)

func main() {
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stdout, nil)))

	client, err := airwallex.NewFromEnv(sdk.ResolveEnvPath(), sdk.WithBaseURL(sdk.SandboxURL))
	if err != nil {
		slog.Error("创建客户端失败", "error", err)
		os.Exit(1)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	svc := client.Spend()

	// 列出账单（Bills 为只读资源，不支持创建/更新）
	slog.Info("列出账单...")
	bills, err := svc.ListBills(ctx, &spend.ListBillsRequest{})
	if err != nil {
		slog.Error("列出账单失败", "error", err)
		os.Exit(0)
	}
	slog.Info("账单数量", "count", len(bills.Items))
	for _, bill := range bills.Items {
		slog.Info("账单", "id", bill.ID, "amount", bill.BillingAmount, "currency", bill.BillingCurrency, "status", bill.Status)
	}

	// 获取账单详情
	if len(bills.Items) > 0 {
		slog.Info("获取账单详情...")
		fetched, err := svc.GetBill(ctx, bills.Items[0].ID)
		if err != nil {
			slog.Error("获取账单详情失败", "error", err)
			os.Exit(0)
		}
		slog.Info("账单详情", "id", fetched.ID, "amount", fetched.BillingAmount, "currency", fetched.BillingCurrency, "status", fetched.Status)
	}

	// 以下链路依赖 Spend 管理能力（沙箱未开通时返回 unauthorized）
	now := time.Now().Format("20060102150405")

	slog.Info("创建供应商...")
	vendor, err := svc.CreateVendor(ctx, &spend.CreateVendorRequest{
		RequestID:      "vn-req-" + now,
		ExternalID:     "ext-" + now,
		Name:           "Demo Vendor",
		LegalEntityIDs: []string{"le_demo"},
		Status:         spend.VendorStatusDraft,
		SyncStatus:     spend.VendorSyncStatusNotSynced,
	})
	if err != nil {
		if sdk.IsUnauthorized(err) {
			slog.Warn("无权创建供应商（需要 Spend 管理能力）", "error", err)
			return
		}
		slog.Error("创建供应商失败", "error", err)
		return
	}
	slog.Info("供应商已创建", "id", vendor.ID)

	if synced, err := svc.SyncVendor(ctx, vendor.ID, &spend.SyncVendorRequest{SyncStatus: spend.VendorSyncStatusSynced}); err != nil {
		slog.Warn("同步供应商失败", "error", err)
	} else {
		slog.Info("供应商已同步", "id", synced.ID, "sync_status", synced.SyncStatus)
	}

	slog.Info("创建采购订单...")
	po, err := svc.CreatePurchaseOrder(ctx, &spend.CreatePurchaseOrderRequest{
		RequestID:           "po-req-" + now,
		LegalEntityID:       "le_demo",
		VendorID:            vendor.ID,
		PurchaseOrderNumber: "PO-DEMO-001",
		SyncStatus:          spend.POSyncStatusNotSynced,
		BillingCurrency:     "USD",
		LineItems:           []spend.CreatePOLineItem{{Quantity: "1", UnitPrice: "200.0"}},
	})
	if err != nil {
		slog.Warn("创建采购订单失败", "error", err)
		return
	}
	slog.Info("采购订单已创建", "id", po.ID)

	if syncedPO, err := svc.SyncPurchaseOrder(ctx, po.ID, &spend.SyncPurchaseOrderRequest{SyncStatus: spend.POSyncStatusSynced}); err != nil {
		slog.Warn("同步采购订单失败", "error", err)
	} else {
		slog.Info("采购订单已同步", "id", syncedPO.ID, "sync_status", syncedPO.SyncStatus)
	}

	// 报销报告：标记已付（依赖已有报告）
	slog.Info("查询报销报告...")
	reports, err := svc.ListReimbursementReports(ctx, &spend.ListReimbursementReportsRequest{})
	if err != nil || len(reports.Items) == 0 {
		slog.Warn("没有报销报告，结束示例", "error", err)
		return
	}
	if marked, err := svc.MarkReimbursementReportAsPaid(ctx, reports.Items[0].ID); err != nil {
		slog.Warn("标记报销报告已付失败", "error", err)
	} else {
		slog.Info("报销报告已标记已付", "id", marked.ID, "status", marked.Status)
	}
}
