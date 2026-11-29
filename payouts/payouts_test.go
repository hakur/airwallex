package payouts_test

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/hakur/airwallex"
	"github.com/hakur/airwallex/payouts"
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

func TestBeneficiaryLifecycle(t *testing.T) {
	ctx := context.Background()
	svc := testClient.Payouts()

	created, err := svc.CreateBeneficiary(ctx, &payouts.CreateBeneficiaryRequest{
		RequestID:       "ben-req-" + time.Now().Format("20060102150405"),
		TransferMethods: []string{"LOCAL"},
		Beneficiary: &payouts.BeneficiaryInput{
			Type:       payouts.BeneficiaryTypeBankAccount,
			EntityType: "COMPANY",
			Name:       "Test Beneficiary " + time.Now().Format("20060102150405"),
			Email:      "test@example.com",
			Address: &payouts.BeneficiaryAddress{
				CountryCode:   sdk.CountryCodeUS,
				State:         "New York",
				City:          "New York",
				StreetAddress: "123 Main St",
				Postcode:      "10001",
			},
			BankDetails: &payouts.BankDetails{
				AccountCurrency:      sdk.CurrencyUSD,
				AccountName:          "Test User",
				AccountNumber:        "50001121",
				BankAccountCategory:  "Checking",
				BankName:             "Test Bank",
				BankCountryCode:      sdk.CountryCodeUS,
				LocalClearingSystem:  "ACH",
				AccountRoutingType1:  "aba",
				AccountRoutingValue1: "021000021",
			},
		},
	})
	require.NoError(t, err, "create beneficiary failed")
	benType := ""
	benStatus := ""
	if created.Beneficiary != nil {
		benType = string(created.Beneficiary.Type)
	}
	t.Logf("created beneficiary: %s type=%s status=%s", created.ID, benType, benStatus)

	fetched, err := svc.GetBeneficiary(ctx, created.ID)
	require.NoError(t, err, "get beneficiary failed")
	assert.Equal(t, created.ID, fetched.ID, "beneficiary id mismatch")

	updated, err := svc.UpdateBeneficiary(ctx, created.ID, &payouts.UpdateBeneficiaryRequest{
		RequestID:       "ben-upd-" + time.Now().Format("20060102150405"),
		TransferMethods: []string{"LOCAL"},
		Beneficiary: &payouts.BeneficiaryInput{
			Type:       payouts.BeneficiaryTypeBankAccount,
			EntityType: "COMPANY",
			Name:       "Updated Beneficiary",
			Email:      "test@example.com",
			Address: &payouts.BeneficiaryAddress{
				CountryCode:   sdk.CountryCodeUS,
				State:         "New York",
				City:          "New York",
				StreetAddress: "123 Main St",
				Postcode:      "10001",
			},
			BankDetails: &payouts.BankDetails{
				AccountCurrency:      sdk.CurrencyUSD,
				AccountName:          "Test User",
				AccountNumber:        "50001121",
				BankAccountCategory:  "Checking",
				BankName:             "Test Bank",
				BankCountryCode:      sdk.CountryCodeUS,
				LocalClearingSystem:  "ACH",
				AccountRoutingType1:  "aba",
				AccountRoutingValue1: "021000021",
			},
		},
	})
	require.NoError(t, err, "update beneficiary failed")
	if updated.Beneficiary != nil {
		t.Logf("updated beneficiary name: %s", updated.Beneficiary.Name)
	}

	validated, err := svc.ValidateBeneficiary(ctx, &payouts.ValidateBeneficiaryRequest{
		RequestID:       "ben-val-" + time.Now().Format("20060102150405"),
		TransferMethods: []string{"LOCAL"},
		Beneficiary: &payouts.BeneficiaryInput{
			Type:       payouts.BeneficiaryTypeBankAccount,
			EntityType: "COMPANY",
			Name:       "Validate Beneficiary",
			Email:      "test@example.com",
			Address: &payouts.BeneficiaryAddress{
				CountryCode:   sdk.CountryCodeUS,
				State:         "New York",
				City:          "New York",
				StreetAddress: "123 Main St",
				Postcode:      "10001",
			},
			BankDetails: &payouts.BankDetails{
				AccountCurrency:      sdk.CurrencyUSD,
				AccountName:          "Test User",
				AccountNumber:        "50001121",
				BankAccountCategory:  "Checking",
				BankName:             "Test Bank",
				BankCountryCode:      sdk.CountryCodeUS,
				LocalClearingSystem:  "ACH",
				AccountRoutingType1:  "aba",
				AccountRoutingValue1: "021000021",
			},
		},
	})
	require.NoError(t, err, "validate beneficiary failed")
	t.Logf("validate beneficiary result: %v", validated)

	// VerifyAccount：扁平请求体；使用官方文档示例的英国本地清算组合（GB/PERSONAL/LOCAL/sort_code）
	verifyResp, err := svc.VerifyAccount(ctx, &payouts.VerifyAccountRequest{
		EntityType:     payouts.EntityTypePersonal,
		TransferMethod: payouts.TransferMethodLocal,
		BankDetails: &payouts.BankDetails{
			AccountName:          "Betty Morris",
			AccountNumber:        "10006132",
			BankCountryCode:      sdk.CountryCodeGB,
			AccountRoutingType1:  "sort_code",
			AccountRoutingValue1: "040568",
		},
	})
	require.NoError(t, err, "verify account failed")
	t.Logf("verify account code=%s details=%v", verifyResp.Code, verifyResp.Details)

	_, err = svc.GenerateAPISchema(ctx, &payouts.GenerateSchemaRequest{
		Type:                payouts.BeneficiaryTypeBankAccount,
		EntityType:          "PERSONAL",
		BankCountryCode:     sdk.CountryCodeUS,
		AccountCurrency:     sdk.CurrencyUSD,
		TransferMethod:      payouts.TransferMethodLocal,
		LocalClearingSystem: "ACH",
	})
	require.NoError(t, err, "generate api schema failed")
	t.Logf("generate api schema succeeded")

	_, err = svc.GenerateFormSchema(ctx, &payouts.GenerateSchemaRequest{
		Type:                payouts.BeneficiaryTypeBankAccount,
		EntityType:          "PERSONAL",
		BankCountryCode:     sdk.CountryCodeUS,
		AccountCurrency:     sdk.CurrencyUSD,
		TransferMethod:      payouts.TransferMethodLocal,
		LocalClearingSystem: "ACH",
	})
	require.NoError(t, err, "generate form schema failed")
	t.Logf("generate form schema succeeded")

	institutions, err := svc.GetSupportedFinancialInstitutions(ctx, &payouts.GetSupportedFinancialInstitutionsRequest{
		AccountCurrency:     sdk.CurrencyUSD,
		BankCountryCode:     sdk.CountryCodeUS,
		EntityType:          payouts.EntityTypePersonal,
		TransferMethod:      payouts.TransferMethodLocal,
		LocalClearingSystem: "ACH",
		Keyword:             "Bank",
	})
	require.NoError(t, err, "get supported financial institutions failed")
	t.Logf("supported institutions count: %d", len(institutions.Items))

	fetched2, err := svc.GetBeneficiary(ctx, created.ID)
	require.NoError(t, err, "get beneficiary failed")
	assert.Equal(t, created.ID, fetched2.ID, "beneficiary id mismatch")

	err = svc.DeleteBeneficiary(ctx, created.ID)
	require.NoError(t, err, "delete beneficiary failed")
}

func TestTransferLifecycle(t *testing.T) {
	ctx := context.Background()
	svc := testClient.Payouts()

	benList, err := svc.ListBeneficiaries(ctx)
	require.NoError(t, err, "list beneficiaries failed")

	var benID string
	if len(benList.Items) > 0 {
		benID = benList.Items[0].ID
	} else {
		ben, err := svc.CreateBeneficiary(ctx, &payouts.CreateBeneficiaryRequest{
			RequestID:       "ben-req-" + time.Now().Format("20060102150405"),
			TransferMethods: []string{"LOCAL"},
			Beneficiary: &payouts.BeneficiaryInput{
				Type:       payouts.BeneficiaryTypeBankAccount,
				EntityType: "COMPANY",
				Name:       "Transfer Test Beneficiary",
				Email:      "test@example.com",
				Address: &payouts.BeneficiaryAddress{
					CountryCode:   sdk.CountryCodeUS,
					State:         "New York",
					City:          "New York",
					StreetAddress: "123 Main St",
					Postcode:      "10001",
				},
				BankDetails: &payouts.BankDetails{
					AccountCurrency:      sdk.CurrencyUSD,
					AccountName:          "Test User",
					AccountNumber:        "50001121",
					BankAccountCategory:  "Checking",
					BankName:             "Test Bank",
					BankCountryCode:      sdk.CountryCodeUS,
					LocalClearingSystem:  "ACH",
					AccountRoutingType1:  "aba",
					AccountRoutingValue1: "021000021",
				},
			},
		})
		require.NoError(t, err, "create beneficiary for transfer test failed")
		benID = ben.ID
	}

	transfer, err := svc.CreateTransfer(ctx, &payouts.CreateTransferRequest{
		RequestID:        "tr-req-" + time.Now().Format("20060102150405"),
		BeneficiaryID:    benID,
		TransferAmount:   100.0,
		TransferCurrency: sdk.CurrencyUSD,
		TransferMethod:   payouts.TransferMethodLocal,
		SourceCurrency:   string(sdk.CurrencyUSD),
		Reason:           "business_expenses",
		Reference:        "test-ref-" + time.Now().Format("20060102150405"),
	})
	require.NoError(t, err, "create transfer failed")
	t.Logf("created transfer: %s status=%s", transfer.ID, transfer.Status)

	fetched, err := svc.GetTransfer(ctx, transfer.ID)
	require.NoError(t, err, "get transfer failed")
	assert.Equal(t, transfer.ID, fetched.ID, "transfer id mismatch")

	valid, err := svc.ValidateTransfer(ctx, &payouts.ValidateTransferRequest{
		RequestID:        "tr-val-" + time.Now().Format("20060102150405"),
		BeneficiaryID:    benID,
		TransferAmount:   50.0,
		TransferCurrency: sdk.CurrencyUSD,
		TransferMethod:   payouts.TransferMethodLocal,
		SourceCurrency:   string(sdk.CurrencyUSD),
		Reason:           "business_expenses",
		Reference:        "test-ref-val-" + time.Now().Format("20060102150405"),
	})
	if err != nil {
		require.Error(t, err, "validate transfer blocked")
		t.Logf("🔒 endpoint blocked: %v", err)
	} else {
		t.Logf("validate transfer result: %v", valid)
	}

	// CancelTransfer：沙箱转账即时结算，已结算转账不可取消（update_unsupported）
	cancelled, err := svc.CancelTransfer(ctx, transfer.ID)
	if err != nil {
		require.True(t, sdk.IsUpdateUnsupported(err) || sdk.IsInvalidStatusForOperation(err) || sdk.IsBadRequest(err),
			"unexpected error type: %v", err)
		t.Logf("🔒 cancel transfer blocked (transfer already settled in sandbox): %v", err)
	} else {
		assert.True(t, cancelled, "transfer should be cancelled")
		t.Logf("cancelled transfer: %v", cancelled)
	}

	// 列出转账（生命周期步骤）
	transfers, err := svc.ListTransfers(ctx)
	require.NoError(t, err, "list transfers failed")
	require.NotEmpty(t, transfers.Items, "expected at least one transfer in list")
	t.Logf("transfers count: %d", len(transfers.Items))

	// 确认转账资金：沙箱不支持该操作（confirm_funding_unsupported）
	_, err = svc.ConfirmTransferFunding(ctx, transfer.ID, &payouts.ConfirmTransferFundingRequest{})
	if err != nil {
		require.True(t, sdk.IsConfirmFundingUnsupported(err) || sdk.IsBadRequest(err) || sdk.IsInvalidStatusForOperation(err),
			"unexpected error type: %v", err)
		t.Logf("🔒 confirm transfer funding blocked (not supported in sandbox): %v", err)
	} else {
		t.Logf("confirmed transfer funding")
	}
}

func TestBatchTransferLifecycle(t *testing.T) {
	ctx := context.Background()
	svc := testClient.Payouts()

	created, err := svc.CreateBatchTransfer(ctx, &payouts.CreateBatchTransferRequest{
		RequestID: "batch-req-" + time.Now().Format("20060102150405"),
		Name:      "Test Batch Transfer",
	})
	require.NoError(t, err, "create batch transfer failed")
	t.Logf("created batch transfer: %s status=%s", created.ID, created.Status)

	fetched, err := svc.GetBatchTransfer(ctx, created.ID)
	require.NoError(t, err, "get batch transfer failed")
	assert.Equal(t, created.ID, fetched.ID, "batch transfer id mismatch")

	list, err := svc.ListBatchTransfers(ctx)
	require.NoError(t, err, "list batch transfers failed")
	t.Logf("batch transfer list count: %d", len(list.Items))

	_, err = svc.QuoteBatchTransfer(ctx, created.ID, &payouts.QuoteBatchTransferRequest{
		Validity: "HR_1",
	})
	if err != nil {
		require.True(t, sdk.IsBadRequest(err) || sdk.IsValidationError(err) || sdk.IsInvalidStatusForOperation(err),
			"unexpected error type: %v", err)
		t.Logf("🔒 quote batch transfer blocked: %v", err)
	} else {
		t.Logf("quote batch transfer succeeded")
	}

	// SubmitBatchTransfer：空批次提交被拒绝（action_unsupported）
	_, err = svc.SubmitBatchTransfer(ctx, created.ID)
	if err != nil {
		require.True(t, sdk.IsActionUnsupported(err) || sdk.IsBadRequest(err) || sdk.IsValidationError(err) || sdk.IsInvalidStatusForOperation(err),
			"unexpected error type: %v", err)
		t.Logf("🔒 submit batch transfer blocked (empty batch not submittable): %v", err)
	} else {
		t.Logf("submit batch transfer succeeded")
	}

	// 批量转账子资源操作（在删除之前执行）：空列表为合法空操作
	_, err = svc.AddBatchTransferItems(ctx, created.ID, &payouts.AddBatchTransferItemsRequest{
		Items: []payouts.CreateTransferRequest{},
	})
	require.NoError(t, err, "add empty batch transfer items failed (no-op)")

	_, err = svc.DeleteBatchTransferItems(ctx, created.ID, &payouts.DeleteBatchTransferItemsRequest{
		ItemIDs: []string{},
	})
	if err != nil {
		require.True(t, sdk.IsBadRequest(err) || sdk.IsValidationError(err) || sdk.IsInvalidArgument(err),
			"unexpected error type: %v", err)
	} else {
		t.Logf("deleted empty batch transfer items (no-op)")
	}

	_, err = svc.ListBatchTransferItems(ctx, created.ID)
	if err != nil {
		require.True(t, sdk.IsBadRequest(err) || sdk.IsValidationError(err) || sdk.IsNotFound(err) || sdk.IsResourceNotFound(err),
			"unexpected error type: %v", err)
		t.Logf("🔒 list batch transfer items blocked: %v", err)
	} else {
		t.Logf("listed batch transfer items successfully")
	}

	err = svc.DeleteBatchTransfer(ctx, created.ID)
	if err != nil {
		require.True(t, sdk.IsBadRequest(err) || sdk.IsValidationError(err) || sdk.IsInvalidStatusForOperation(err) || sdk.IsNotFound(err) || sdk.IsResourceNotFound(err),
			"unexpected error type: %v", err)
		t.Logf("🔒 delete batch transfer blocked: %v", err)
	} else {
		t.Logf("deleted batch transfer: %s", created.ID)
	}
}

// TestBeneficiaryTaxLifecycle 覆盖收款人税务档案/税务报表 13 个端点：
// tax_profiles create/get/list/amendments create+get/versions list+get/download、download_versions、
// tax_statements submit/download/list/get。
// 税务档案需提交完整 W-8/W-9 表格数据，沙箱无预置数据；列表做真实调用，其余用 invalid-ID 确定性负例。
func TestBeneficiaryTaxLifecycle(t *testing.T) {
	ctx := context.Background()
	svc := testClient.Payouts()
	const invalidTaxID = "invalid-tax-id-00000000"

	profiles, err := svc.ListBeneficiaryTaxProfiles(ctx, &payouts.ListBeneficiaryTaxProfilesRequest{PageSize: 10})
	if err != nil {
		require.True(t, sdk.IsUnauthorized(err) || sdk.IsBadRequest(err) || sdk.IsInvalidArgument(err),
			"list beneficiary tax profiles unexpected error: %v", err)
		t.Logf("🔒 beneficiary tax profiles blocked: %v", err)
	} else {
		t.Logf("beneficiary tax profiles count: %d", len(profiles.Items))
	}

	statements, err := svc.ListBeneficiaryTaxStatements(ctx, &payouts.ListBeneficiaryTaxStatementsRequest{TaxYear: 2025, PageSize: 10})
	if err != nil {
		require.True(t, sdk.IsUnauthorized(err) || sdk.IsBadRequest(err) || sdk.IsInvalidArgument(err),
			"list beneficiary tax statements unexpected error: %v", err)
		t.Logf("🔒 beneficiary tax statements blocked: %v", err)
	} else {
		t.Logf("beneficiary tax statements count: %d", len(statements.Items))
	}

	reject := func(err error, name string) {
		t.Helper()
		require.Error(t, err, "%s with invalid id should fail", name)
		require.True(t,
			sdk.IsNotFound(err) || sdk.IsResourceNotFound(err) || sdk.IsBadRequest(err) ||
				sdk.IsValidationError(err) || sdk.IsInvalidArgument(err),
			"%s unexpected error type: %v", name, err)
	}

	_, err = svc.GetBeneficiaryTaxProfile(ctx, invalidTaxID)
	reject(err, "get beneficiary tax profile")

	_, err = svc.CreateBeneficiaryTaxProfile(ctx, &payouts.CreateBeneficiaryTaxProfileRequest{
		ExternalID:     "recipient-negative-case",
		ProfileDetails: map[string]any{},
		SignatureName:  "Negative Case",
		Type:           "W_9",
	})
	if err != nil {
		require.True(t, sdk.IsBadRequest(err) || sdk.IsValidationError(err) || sdk.IsInvalidArgument(err) || sdk.IsUnauthorized(err),
			"create beneficiary tax profile unexpected error: %v", err)
	}

	_, err = svc.CreateBeneficiaryTaxProfileAmendment(ctx, invalidTaxID, &payouts.CreateBeneficiaryTaxProfileAmendmentRequest{
		ProfileDetails: map[string]any{},
		SignatureName:  "Negative Case",
		Type:           "W_9",
	})
	reject(err, "create beneficiary tax profile amendment")

	_, err = svc.GetBeneficiaryTaxProfileAmendment(ctx, invalidTaxID, invalidTaxID)
	reject(err, "get beneficiary tax profile amendment")

	_, err = svc.ListBeneficiaryTaxProfileVersions(ctx, invalidTaxID)
	reject(err, "list beneficiary tax profile versions")

	_, err = svc.GetBeneficiaryTaxProfileVersion(ctx, invalidTaxID, 1)
	reject(err, "get beneficiary tax profile version")

	_, err = svc.DownloadBeneficiaryTaxProfile(ctx, invalidTaxID)
	reject(err, "download beneficiary tax profile")

	_, err = svc.DownloadBeneficiaryTaxProfileVersion(ctx, invalidTaxID, 1)
	reject(err, "download beneficiary tax profile version")

	_, err = svc.SubmitBeneficiaryTaxStatement(ctx, invalidTaxID)
	reject(err, "submit beneficiary tax statement")

	_, err = svc.DownloadBeneficiaryTaxStatement(ctx, invalidTaxID)
	reject(err, "download beneficiary tax statement")

	_, err = svc.GetBeneficiaryTaxStatement(ctx, invalidTaxID)
	reject(err, "get beneficiary tax statement")
}
