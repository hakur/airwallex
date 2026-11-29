package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"time"

	"github.com/hakur/airwallex"
	"github.com/hakur/airwallex/billing"
	"github.com/hakur/airwallex/sdk"
)

// main 演示贷记单（Credit Note）完整链路：创建 → 更新 → 预览 → 行项目 → 定稿 → 作废。
// 前置依赖：账号开通 Billing CreditNote 能力（沙箱未开通时返回 unauthorized），
// 因此该链路放在示例而非单元测试。
func main() {
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stdout, nil)))

	client, err := airwallex.NewFromEnv(sdk.ResolveEnvPath(), sdk.WithBaseURL(sdk.SandboxURL))
	if err != nil {
		slog.Error("创建客户端失败", "error", err)
		os.Exit(1)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	svc := client.Billing()
	nano := fmt.Sprintf("%d", time.Now().UnixNano())

	// 先建客户与发票（贷记单挂在发票上）
	cus, err := svc.CreateBillingCustomer(ctx, &billing.CreateBillingCustomerRequest{
		RequestID: "bcus-req-" + nano,
		Email:     "credit-note-demo@example.com",
		Name:      "Credit Note Demo Customer",
	})
	if err != nil {
		slog.Error("创建计费客户失败", "error", err)
		return
	}
	inv, err := svc.CreateInvoice(ctx, &billing.CreateInvoiceRequest{
		RequestID:         "inv-req-" + nano,
		BillingCustomerID: cus.ID,
		Currency:          sdk.CurrencyUSD,
	})
	if err != nil {
		slog.Error("创建发票失败", "error", err)
		return
	}
	slog.Info("发票已创建", "id", inv.ID)

	// 预览贷记单（不落库）
	preview, err := svc.PreviewCreditNote(ctx, &billing.PreviewCreditNoteRequest{
		InvoiceID: inv.ID,
		Type:      billing.CreditNoteTypeBeforePayment,
		Reason:    billing.CreditNoteReasonOther,
		LineItems: []billing.CreditNoteLineItemInput{{Amount: 10.0, Description: "Preview credit"}},
	})
	if err != nil {
		slog.Warn("预览贷记单失败", "error", err)
	} else {
		slog.Info("贷记单预览", "total_amount", preview.TotalAmount)
	}

	// 创建贷记单
	note, err := svc.CreateCreditNote(ctx, &billing.CreateCreditNoteRequest{
		RequestID: "cn-req-" + nano,
		InvoiceID: inv.ID,
		Type:      billing.CreditNoteTypeBeforePayment,
		Reason:    billing.CreditNoteReasonOther,
	})
	if err != nil {
		if sdk.IsUnauthorized(err) {
			slog.Warn("无权创建贷记单（需要 Billing CreditNote 能力）", "error", err)
		} else {
			slog.Error("创建贷记单失败", "error", err)
		}
		return
	}
	slog.Info("贷记单已创建", "id", note.ID)

	if updated, err := svc.UpdateCreditNote(ctx, note.ID, &billing.UpdateCreditNoteRequest{Memo: "Demo memo"}); err != nil {
		slog.Warn("更新贷记单失败", "error", err)
	} else {
		slog.Info("贷记单已更新", "id", updated.ID)
	}

	// 追加行项目 → 查询 → 更新 → 删除
	if _, err := svc.AddCreditNoteLineItems(ctx, note.ID, &billing.AddCreditNoteLineItemsRequest{
		RequestID: "cn-add-li-" + nano,
		LineItems: []billing.CreditNoteLineItemInput{{Amount: 5.0, Description: "Additional credit"}},
	}); err != nil {
		slog.Warn("追加行项目失败", "error", err)
	} else if items, err := svc.ListCreditNoteLineItems(ctx, note.ID); err == nil && len(items.Items) > 0 {
		liID := items.Items[0].ID
		if li, err := svc.GetCreditNoteLineItem(ctx, note.ID, liID); err == nil {
			slog.Info("行项目详情", "id", li.ID)
		}
		if _, err := svc.UpdateCreditNoteLineItems(ctx, note.ID, &billing.UpdateCreditNoteLineItemsRequest{
			RequestID: "cn-upd-li-" + nano,
			LineItems: []billing.UpdateCreditNoteLineItemInput{{ID: liID, Description: "Updated description"}},
		}); err != nil {
			slog.Warn("更新行项目失败", "error", err)
		}
		if _, err := svc.DeleteCreditNoteLineItems(ctx, note.ID, &billing.DeleteCreditNoteLineItemsRequest{
			LineItemIDs: []string{liID},
		}); err != nil {
			slog.Warn("删除行项目失败", "error", err)
		}
	}

	// 定稿 → 作废（生命周期收尾）
	if finalized, err := svc.FinalizeCreditNote(ctx, note.ID, &billing.FinalizeCreditNoteRequest{RequestID: "cn-finalize-" + nano}); err != nil {
		slog.Warn("定稿贷记单失败", "error", err)
	} else {
		slog.Info("贷记单已定稿", "id", finalized.ID, "status", finalized.Status)
	}
	if voided, err := svc.VoidCreditNote(ctx, note.ID); err != nil {
		slog.Warn("作废贷记单失败", "error", err)
	} else {
		slog.Info("贷记单已作废", "id", voided.ID, "status", voided.Status)
	}
}
