package shopify

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// RESTClient uses Shopify REST API instead of GraphQL
type RESTClient struct {
	storeDomain string
	accessToken string
	httpClient  *http.Client
}

// NewRESTClient creates a new Shopify REST API client
func NewRESTClient(storeDomain, accessToken string) *RESTClient {
	return &RESTClient{
		storeDomain: storeDomain,
		accessToken: accessToken,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

// PriceRule represents a Shopify price rule (discount)
type PriceRule struct {
	ID                int64   `json:"id"`
	Title             string  `json:"title"`
	TargetType        string  `json:"target_type"`
	TargetSelection   string  `json:"target_selection"`
	AllocationMethod  string  `json:"allocation_method"`
	ValueType         string  `json:"value_type"`   // "percentage" or "fixed_amount"
	Value             string  `json:"value"`        // e.g., "-10.0" for 10% or "-5.0" for $5
	OncePerCustomer   bool    `json:"once_per_customer"`
	UsageLimit        int     `json:"usage_limit"`
	StartsAt          string  `json:"starts_at"`
	EndsAt            *string `json:"ends_at"`
	CreatedAt         string  `json:"created_at"`
	UpdatedAt         string  `json:"updated_at"`
	EntitledProductIDs []int64 `json:"entitled_product_ids"`
	EntitledVariantIDs []int64 `json:"entitled_variant_ids"`
	PrerequisiteSubtotalRange *struct {
		GreaterThanOrEqualTo string `json:"greater_than_or_equal_to,omitempty"`
		LessThanOrEqualTo    string `json:"less_than_or_equal_to,omitempty"`
	} `json:"prerequisite_subtotal_range,omitempty"`
	PrerequisiteQuantityRange *struct {
		GreaterThanOrEqualTo int `json:"greater_than_or_equal_to,omitempty"`
	} `json:"prerequisite_quantity_range,omitempty"`
}

// DiscountCode represents a Shopify discount code
type DiscountCode struct {
	ID         int64  `json:"id"`
	PriceRuleID int64 `json:"price_rule_id"`
	Code       string `json:"code"`
	UsageCount int    `json:"usage_count"`
	CreatedAt  string `json:"created_at"`
	UpdatedAt  string `json:"updated_at"`
}

// PriceRulesResponse represents the response from price_rules endpoint
type PriceRulesResponse struct {
	PriceRules []PriceRule `json:"price_rules"`
}

// DiscountCodesResponse represents the response from discount_codes endpoint
type DiscountCodesResponse struct {
	DiscountCodes []DiscountCode `json:"discount_codes"`
}

// GetPriceRules fetches all price rules (discounts)
func (c *RESTClient) GetPriceRules(ctx context.Context) ([]PriceRule, error) {
	if c.accessToken == "" {
		return nil, fmt.Errorf("access token not configured")
	}

	url := fmt.Sprintf("https://%s/admin/api/2024-01/price_rules.json", c.storeDomain)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("X-Shopify-Access-Token", c.accessToken)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("shopify api request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("shopify api returned %d: %s", resp.StatusCode, string(body))
	}

	var result PriceRulesResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("unmarshal response: %w", err)
	}

	return result.PriceRules, nil
}

// GetDiscountCodes fetches discount codes for a price rule
func (c *RESTClient) GetDiscountCodes(ctx context.Context, priceRuleID int64) ([]DiscountCode, error) {
	url := fmt.Sprintf("https://%s/admin/api/2024-01/price_rules/%d/discount_codes.json", c.storeDomain, priceRuleID)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("X-Shopify-Access-Token", c.accessToken)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("shopify api request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("shopify api returned %d: %s", resp.StatusCode, string(body))
	}

	var result DiscountCodesResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("unmarshal response: %w", err)
	}

	return result.DiscountCodes, nil
}

// FindDiscountByCode searches for a discount code across all price rules
func (c *RESTClient) FindDiscountByCode(ctx context.Context, code string) (*PriceRule, *DiscountCode, error) {
	priceRules, err := c.GetPriceRules(ctx)
	if err != nil {
		return nil, nil, err
	}

	for _, rule := range priceRules {
		codes, err := c.GetDiscountCodes(ctx, rule.ID)
		if err != nil {
			continue // Skip rules we can't access
		}

		for _, dc := range codes {
			if dc.Code == code {
				return &rule, &dc, nil
			}
		}
	}

	return nil, nil, fmt.Errorf("discount code not found: %s", code)
}

// CalculateDiscountREST calculates discount using REST API
func (c *RESTClient) CalculateDiscountREST(ctx context.Context, code string, baseAmountPaise int32) (*CalculatedDiscount, error) {
	result := &CalculatedDiscount{
		Code:        code,
		FinalAmount: baseAmountPaise,
		Valid:       false,
	}

	if code == "" {
		result.Valid = true
		result.Message = "no coupon applied"
		return result, nil
	}

	priceRule, _, err := c.FindDiscountByCode(ctx, code)
	if err != nil {
		result.Message = "invalid or expired coupon"
		return result, nil
	}

	// Check if rule is active (no end date or end date in future)
	// For simplicity, we assume it's active if we found it

	var discountAmount int32
	discountType := "percentage"

	switch priceRule.ValueType {
	case "percentage":
		// Value is like "-10.0" meaning 10% off
		var percentage float64
		fmt.Sscanf(priceRule.Value, "%f", &percentage)
		percentage = -percentage // Make positive
		discountAmount = int32(float64(baseAmountPaise) * (percentage / 100.0))
		result.Value = percentage
	case "fixed_amount":
		// Value is like "-5.0" meaning $5 off
		var fixedAmount float64
		fmt.Sscanf(priceRule.Value, "%f", &fixedAmount)
		fixedAmount = -fixedAmount // Make positive
		// Convert to paise (assuming INR)
		discountAmount = int32(fixedAmount * 100)
		discountType = "fixed"
		result.Value = fixedAmount
	}

	// Ensure discount doesn't exceed base amount
	if discountAmount > baseAmountPaise {
		discountAmount = baseAmountPaise
	}

	finalAmount := baseAmountPaise - discountAmount
	if finalAmount < 0 {
		finalAmount = 0
	}

	result.Type = discountType
	result.DiscountAmount = discountAmount
	result.FinalAmount = finalAmount
	result.Valid = true
	result.Message = "discount applied successfully"

	return result, nil
}
