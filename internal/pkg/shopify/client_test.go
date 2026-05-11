package shopify

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/joho/godotenv"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func init() {
	_ = godotenv.Load("../../.env")
	_ = godotenv.Load("../../../.env")
	_ = godotenv.Load(".env")
}

func TestFetchDiscountByCode(t *testing.T) {
	storeDomain := os.Getenv("SHOPIFY_STORE_DOMAIN")
	adminToken := os.Getenv("SHOPIFY_ADMIN_API_TOKEN")

	if storeDomain == "" || adminToken == "" {
		t.Skip("SHOPIFY_STORE_DOMAIN or SHOPIFY_ADMIN_API_TOKEN not set")
	}

	client := NewClient(storeDomain, adminToken)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Test REST API - Get all price rules
	restClient := NewRESTClient(storeDomain, adminToken)
	rules, err := restClient.GetPriceRules(ctx)
	if err != nil {
		t.Logf("REST API Error: %v", err)
	} else {
		t.Logf("Found %d price rules", len(rules))
		for _, rule := range rules {
			t.Logf("Rule: ID=%d, Title=%s, ValueType=%s, Value=%s", rule.ID, rule.Title, rule.ValueType, rule.Value)
		}
	}

	// Test with a dummy code - should fail or return empty
	resp, err := client.FetchDiscountByCode(ctx, "TEST_NONEXISTENT_CODE_12345")

	// Shopify returns error for non-existent codes
	if err != nil {
		t.Logf("GraphQL Expected error for non-existent code: %v", err)
		assert.Error(t, err)
		return
	}

	require.NotNil(t, resp)
	t.Logf("GraphQL Response: %+v", resp)
}

func TestRESTCalculateDiscount(t *testing.T) {
	storeDomain := os.Getenv("SHOPIFY_STORE_DOMAIN")
	adminToken := os.Getenv("SHOPIFY_ADMIN_API_TOKEN")

	if storeDomain == "" || adminToken == "" {
		t.Skip("SHOPIFY_STORE_DOMAIN or SHOPIFY_ADMIN_API_TOKEN not set")
	}

	restClient := NewRESTClient(storeDomain, adminToken)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Test with empty code - should return original amount
	result, err := restClient.CalculateDiscountREST(ctx, "", 100000)
	require.NoError(t, err)
	assert.True(t, result.Valid)
	assert.Equal(t, int32(100000), result.FinalAmount)
	assert.Equal(t, int32(0), result.DiscountAmount)

	// Test with non-existent code
	result, err = restClient.CalculateDiscountREST(ctx, "INVALID_CODE_99999", 100000)
	require.NoError(t, err) // Should not return error, just invalid result
	assert.False(t, result.Valid)
	assert.Equal(t, int32(100000), result.FinalAmount)
}

func TestClientNotConfigured(t *testing.T) {
	client := NewClient("", "")
	ctx := context.Background()

	_, err := client.FetchDiscountByCode(ctx, "TEST")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "not configured")
}

func TestFindRealDiscount(t *testing.T) {
	storeDomain := os.Getenv("SHOPIFY_STORE_DOMAIN")
	adminToken := os.Getenv("SHOPIFY_ADMIN_API_TOKEN")

	if storeDomain == "" || adminToken == "" {
		t.Skip("SHOPIFY_STORE_DOMAIN or SHOPIFY_ADMIN_API_TOKEN not set")
	}

	restClient := NewRESTClient(storeDomain, adminToken)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// First get all price rules to see what discounts exist
	rules, err := restClient.GetPriceRules(ctx)
	require.NoError(t, err)

	t.Logf("Total price rules: %d", len(rules))

	// Get discount codes for each rule
	for _, rule := range rules {
		codes, err := restClient.GetDiscountCodes(ctx, rule.ID)
		if err != nil {
			t.Logf("Error getting codes for rule %d: %v", rule.ID, err)
			continue
		}
		t.Logf("Rule %d (%s): %d codes", rule.ID, rule.Title, len(codes))
		for _, code := range codes {
			t.Logf("  Code: %s (used %d times)", code.Code, code.UsageCount)
		}
	}
}
