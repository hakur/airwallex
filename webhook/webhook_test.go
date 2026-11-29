package webhook_test

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/hakur/airwallex"
	"github.com/hakur/airwallex/sdk"
	"github.com/hakur/airwallex/webhook"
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

// ─── Webhook 端点生命周期测试 ───

func TestWebhookLifecycle(t *testing.T) {
	ctx := context.Background()
	svc := testClient.Webhook()

	list, err := svc.ListWebhooks(ctx, &webhook.ListWebhooksRequest{PageSize: 10})
	if err != nil {
		require.True(t, sdk.IsUnauthorized(err), "list webhooks failed: %v", err)
		return
	}
	t.Logf("existing webhooks: %d", len(list.Items))

	created, err := svc.CreateWebhook(ctx, &webhook.CreateWebhookRequest{
		RequestID: "wh-req-" + time.Now().Format("20060102150405"),
		URL:       "https://example.com/webhook",
		Version:   "2022-11-11",
		Events:    []string{"payment_intent.succeeded"},
	})
	if err != nil {
		require.True(t, sdk.IsUnauthorized(err), "create webhook failed: %v", err)
		return
	}
	t.Logf("created webhook: %s", created.ID)

	fetched, err := svc.GetWebhook(ctx, created.ID)
	require.NoError(t, err, "get webhook failed")
	assert.Equal(t, created.ID, fetched.ID, "webhook id mismatch")

	updated, err := svc.UpdateWebhook(ctx, created.ID, &webhook.UpdateWebhookRequest{
		URL: "https://example.com/webhook-updated",
	})
	require.NoError(t, err, "update webhook failed")
	t.Logf("updated webhook url: %s", updated.URL)

	deleted, err := svc.DeleteWebhook(ctx, created.ID)
	require.NoError(t, err, "delete webhook failed")
	assert.True(t, deleted.Deleted, "deleted flag should be true")
	assert.Equal(t, created.ID, deleted.ID, "deleted id mismatch")
}
