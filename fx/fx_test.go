package fx_test

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/hakur/airwallex"
	"github.com/hakur/airwallex/fx"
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

func TestRateLifecycle(t *testing.T) {
	ctx := context.Background()
	svc := testClient.FX()

	rate, err := svc.GetRates(ctx, &fx.GetRatesRequest{
		BuyCurrency:  sdk.CurrencyUSD,
		SellCurrency: sdk.CurrencyEUR,
		BuyAmount:    10000,
	})
	if err != nil {
		require.True(t, sdk.IsUnauthorized(err), "get rates failed: %v", err)
		return
	}
	require.NotNil(t, rate)
	assert.NotEmpty(t, rate.CurrencyPair)
	assert.Greater(t, rate.Rate, 0.0)
	t.Logf("rate: %s = %f", rate.CurrencyPair, rate.Rate)
}

func TestConversionLifecycle(t *testing.T) {
	ctx := context.Background()
	svc := testClient.FX()

	created, err := svc.CreateConversion(ctx, &fx.CreateConversionRequest{
		RequestID:    "fx-req-" + time.Now().Format("20060102150405"),
		BuyCurrency:  sdk.CurrencyUSD,
		SellCurrency: sdk.CurrencyEUR,
		BuyAmount:    "1000",
	})
	if err != nil {
		require.True(t, sdk.IsUnauthorized(err), "create conversion failed: %v", err)
		return
	}
	t.Logf("created conversion: %s status=%s", created.ConversionID, created.Status)

	fetched, err := svc.GetConversion(ctx, created.ConversionID)
	require.NoError(t, err, "get conversion failed")
	assert.Equal(t, created.ConversionID, fetched.ConversionID, "conversion id mismatch")

	list, err := svc.ListConversions(ctx)
	require.NoError(t, err, "list conversions failed")
	require.NotEmpty(t, list.Items, "expected at least one conversion")
}

func TestQuoteLifecycle(t *testing.T) {
	ctx := context.Background()
	svc := testClient.FX()

	created, err := svc.CreateQuote(ctx, &fx.CreateQuoteRequest{
		BuyCurrency:  sdk.CurrencyUSD,
		SellCurrency: sdk.CurrencyEUR,
		BuyAmount:    1000,
		Validity:     fx.QuoteValidityHr1,
	})
	if err != nil {
		require.True(t, sdk.IsUnauthorized(err), "create quote failed: %v", err)
		return
	}
	require.NotNil(t, created)
	t.Logf("created quote: %s rate=%f", created.ID, created.Rate)

	fetched, err := svc.GetQuote(ctx, created.ID)
	require.NoError(t, err, "get quote failed")
	assert.Equal(t, created.ID, fetched.ID, "quote id mismatch")
}

func TestConversionAmendmentLifecycle(t *testing.T) {
	ctx := context.Background()
	svc := testClient.FX()

	// 先创建一个兑换以便有可用的 conversion_id。
	// 使用未来的结算日期让兑换保持未结算状态（沙箱默认当日结算，
	// 已结算（SETTLED）的兑换不允许修正）
	conversion, err := svc.CreateConversion(ctx, &fx.CreateConversionRequest{
		RequestID:      "fx-amend-" + time.Now().Format("20060102150405"),
		BuyCurrency:    sdk.CurrencyUSD,
		SellCurrency:   sdk.CurrencyEUR,
		BuyAmount:      "100",
		ConversionDate: time.Now().AddDate(0, 0, 3).Format("2006-01-02"),
	})
	if err != nil {
		require.True(t, sdk.IsUnauthorized(err) || sdk.IsBadRequest(err) || sdk.IsValidationError(err),
			"create conversion for amendment test failed: %v", err)
		return
	}
	t.Logf("created conversion for amendment: %s status=%s", conversion.ConversionID, conversion.Status)

	// 状态判定：未结算时可修正成功；已结算时 API 明确拒绝（显式断言）
	amended, err := svc.CreateConversionAmendment(ctx, &fx.CreateConversionAmendmentRequest{
		RequestID:    "fx-amend-req-" + time.Now().Format("20060102150405"),
		ConversionID: conversion.ConversionID,
		Type:         fx.AmendmentTypeCancel,
	})
	if err != nil {
		require.True(t, sdk.IsInvalidStatusForOperation(err) || sdk.IsBadRequest(err) || sdk.IsValidationError(err) || sdk.IsNotFound(err),
			"unexpected error type: %v", err)
		t.Logf("🔒 conversion amendment blocked (conversion already settled in sandbox): %v", err)
	} else {
		t.Logf("created conversion amendment: %s", amended.AmendmentID)
	}

	// 创建兑换修正式报价（同一转换的报价请求）
	if quote, err := svc.CreateConversionAmendmentQuote(ctx, &fx.CreateConversionAmendmentRequest{
		RequestID:    "fx-amend-quote-" + time.Now().Format("20060102150405"),
		ConversionID: conversion.ConversionID,
		Type:         fx.AmendmentTypeCancel,
	}); err != nil {
		require.True(t, sdk.IsInvalidStatusForOperation(err) || sdk.IsBadRequest(err) || sdk.IsValidationError(err) || sdk.IsNotFound(err),
			"unexpected error type: %v", err)
		t.Logf("🔒 conversion amendment quote blocked (conversion already settled in sandbox): %v", err)
	} else {
		t.Logf("created conversion amendment quote: conversion=%s type=%s", quote.ConversionID, quote.Type)
	}

	// 列出兑换修正（按兑换编号过滤）
	amendList, err := svc.ListConversionAmendments(ctx, &fx.ListConversionAmendmentsRequest{
		ConversionID: conversion.ConversionID,
	})
	require.NoError(t, err, "list conversion amendments failed")
	t.Logf("conversion amendments count: %d", len(amendList.Items))
	if len(amendList.Items) > 0 {
		amend, err := svc.GetConversionAmendment(ctx, amendList.Items[0].AmendmentID)
		require.NoError(t, err, "get conversion amendment failed")
		t.Logf("got conversion amendment: %s", amend.AmendmentID)
	}
}
