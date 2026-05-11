package shopify

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMockDiscounts(t *testing.T) {
	// Test with empty credentials - should use mock mode
	client := NewClient("", "")
	ctx := context.Background()

	tests := []struct {
		code           string
		baseAmount     int32
		expectValid    bool
		expectDiscount int32
		expectFinal    int32
		expectType     string
	}{
		{"", 49900, true, 0, 49900, ""},              // No code
		{"MOODO10", 49900, true, 4990, 44910, "percentage"}, // 10% off
		{"MOODO50", 49900, true, 24950, 24950, "percentage"}, // 50% off
		{"FLAT100", 49900, true, 10000, 39900, "fixed"},     // ₹100 off
		{"INVALID", 49900, false, 0, 49900, ""},             // Invalid code
	}

	for _, tt := range tests {
		t.Run(tt.code, func(t *testing.T) {
			result, err := client.CalculateDiscount(ctx, tt.code, tt.baseAmount)
			require.NoError(t, err)
			assert.Equal(t, tt.expectValid, result.Valid)
			assert.Equal(t, tt.expectDiscount, result.DiscountAmount)
			assert.Equal(t, tt.expectFinal, result.FinalAmount)
			if tt.expectType != "" {
				assert.Equal(t, tt.expectType, result.Type)
			}
		})
	}
}
