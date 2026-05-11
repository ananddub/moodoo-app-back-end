package shopify

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// DiscountNode represents a Shopify discount code node
type DiscountNode struct {
	ID              string `json:"id"`
	Code            string `json:"code"`
	Status          string `json:"status"`
	UsageLimit      int    `json:"usageLimit,omitempty"`
	UsageCount      int    `json:"usageCount,omitempty"`
	MinimumSubtotal string `json:"minimumSubtotal,omitempty"`
}

// DiscountCodeBasic represents a basic discount code
type DiscountCodeBasic struct {
	Title                       string   `json:"title"`
	Code                        string   `json:"code"`
	Status                      string   `json:"status"`
	UsageLimit                  int      `json:"usageLimit,omitempty"`
	UsageCount                  int      `json:"usageCount,omitempty"`
	MinimumRequirementSubtotal  string   `json:"minimumRequirementSubtotal,omitempty"`
	CustomerGetsValueType       string   `json:"customerGetsValueType"` // "percentage" or "fixed_amount"
	CustomerGetsPercentage      float64  `json:"customerGetsPercentage,omitempty"`
	CustomerGetsAmount          string   `json:"customerGetsAmount,omitempty"`
}

// DiscountResponse represents the Shopify GraphQL discount response
type DiscountResponse struct {
	Data struct {
		DiscountNode struct {
			Discount struct {
				Title                      string `json:"title"`
				Status                     string `json:"status"`
				UsageLimit                 int    `json:"usageLimit"`
				TotalSales                 string `json:"totalSales"`
				MinimumRequirementSubtotal string `json:"minimumRequirementSubtotal"`
				CustomerGets               struct {
					Value struct {
						Type       string  `json:"__typename"`
						Percentage float64 `json:"percentage,omitempty"`
						Amount     string  `json:"amount,omitempty"`
					} `json:"value"`
				} `json:"customerGets"`
				CodeDiscount struct {
					Codes struct {
						Nodes []struct {
							Code string `json:"code"`
						} `json:"nodes"`
					} `json:"codes"`
				} `json:"codeDiscount"`
			} `json:"discount"`
		} `json:"discountNode"`
	} `json:"data"`
	Errors []struct {
		Message string `json:"message"`
	} `json:"errors,omitempty"`
}

// CalculatedDiscount holds the result of discount calculation
type CalculatedDiscount struct {
	Code           string  `json:"code"`
	Type           string  `json:"type"` // "percentage" or "fixed"
	Value          float64 `json:"value"`
	DiscountAmount int32   `json:"discount_amount"` // in paise
	FinalAmount    int32   `json:"final_amount"`    // in paise
	Valid          bool    `json:"valid"`
	Message        string  `json:"message,omitempty"`
}

// Client is a Shopify API client (supports both GraphQL and REST)
type Client struct {
	storeDomain   string
	adminAPIToken string
	httpClient    *http.Client
	restClient    *RESTClient
}

// NewClient creates a new Shopify API client
func NewClient(storeDomain, adminAPIToken string) *Client {
	return &Client{
		storeDomain:   storeDomain,
		adminAPIToken: adminAPIToken,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
		restClient: NewRESTClient(storeDomain, adminAPIToken),
	}
}

// FetchDiscountByCode fetches a discount by its code from Shopify
func (c *Client) FetchDiscountByCode(ctx context.Context, code string) (*DiscountResponse, error) {
	if c.storeDomain == "" || c.adminAPIToken == "" {
		return nil, fmt.Errorf("shopify client not configured")
	}

	query := `
	query discountNodeByCode($code: String!) {
		codeDiscountNodeByCode(code: $code) {
			id
			discount {
				... on DiscountCodeBasic {
					title
					status
					usageLimit
					totalSales {
						amount
					}
					minimumRequirement {
						... on DiscountMinimumSubtotal {
							greaterThanOrEqualToSubtotal {
								amount
							}
						}
					}
					customerGets {
						value {
							... on DiscountPercentage {
								percentage
							}
							... on DiscountAmount {
								amount
								appliesOnEachItem
							}
						}
					}
					codeDiscount {
						codes(first: 1) {
							nodes {
								code
							}
						}
					}
				}
			}
		}
	}
	`

	variables := map[string]any{
		"code": code,
	}

	payload := map[string]any{
		"query":     query,
		"variables": variables,
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("marshal graphql payload: %w", err)
	}

	url := fmt.Sprintf("https://%s/admin/api/2024-01/graphql.json", c.storeDomain)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Shopify-Access-Token", c.adminAPIToken)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("shopify api request: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response body: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("shopify api returned status %d: %s", resp.StatusCode, string(respBody))
	}

	var discountResp DiscountResponse
	if err := json.Unmarshal(respBody, &discountResp); err != nil {
		return nil, fmt.Errorf("unmarshal response: %w", err)
	}

	if len(discountResp.Errors) > 0 {
		return nil, fmt.Errorf("shopify graphql error: %s", discountResp.Errors[0].Message)
	}

	return &discountResp, nil
}

// CalculateDiscount calculates the discount amount for a given base amount
func (c *Client) CalculateDiscount(ctx context.Context, code string, baseAmountPaise int32) (*CalculatedDiscount, error) {
	result := &CalculatedDiscount{
		Code:        code,
		FinalAmount: baseAmountPaise,
		Valid:       false,
	}

	// If no code provided, return original amount
	if code == "" {
		result.Valid = true
		result.Message = "no coupon applied"
		return result, nil
	}

	// DEV MODE: If Shopify not configured, use mock discounts for testing
	if c.storeDomain == "" || c.adminAPIToken == "" {
		return c.calculateMockDiscount(code, baseAmountPaise)
	}

	// Try REST API first (works with OAuth access tokens)
	if c.restClient != nil {
		restResult, err := c.restClient.CalculateDiscountREST(ctx, code, baseAmountPaise)
		if err == nil && restResult.Valid {
			return restResult, nil
		}
	}

	// Fallback to GraphQL API (works with Admin API tokens)
	discountResp, err := c.FetchDiscountByCode(ctx, code)
	if err != nil {
		result.Message = "invalid or expired coupon"
		return result, nil // Return invalid but not error - let caller decide
	}

	discount := discountResp.Data.DiscountNode.Discount

	// Check if discount is active
	if discount.Status != "ACTIVE" {
		result.Message = "coupon is not active"
		return result, nil
	}

	// Calculate discount
	var discountAmount int32
	discountType := "percentage"

	switch discount.CustomerGets.Value.Type {
	case "DiscountPercentage":
		percentage := discount.CustomerGets.Value.Percentage
		discountAmount = int32(float64(baseAmountPaise) * (percentage / 100.0))
		result.Value = percentage
	case "DiscountAmount":
		// Parse fixed amount - Shopify returns as string like "10.00"
		var fixedAmount float64
		fmt.Sscanf(discount.CustomerGets.Value.Amount, "%f", &fixedAmount)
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

// calculateMockDiscount provides mock discounts for development/testing
func (c *Client) calculateMockDiscount(code string, baseAmountPaise int32) (*CalculatedDiscount, error) {
	result := &CalculatedDiscount{
		Code:        code,
		FinalAmount: baseAmountPaise,
		Valid:       false,
	}

	switch code {
	case "MOODO10", "moodo10":
		// 10% off
		discountAmount := int32(float64(baseAmountPaise) * 0.10)
		result.Type = "percentage"
		result.Value = 10.0
		result.DiscountAmount = discountAmount
		result.FinalAmount = baseAmountPaise - discountAmount
		result.Valid = true
		result.Message = "mock discount: 10% off applied"
	case "MOODO50", "moodo50":
		// 50% off
		discountAmount := int32(float64(baseAmountPaise) * 0.50)
		result.Type = "percentage"
		result.Value = 50.0
		result.DiscountAmount = discountAmount
		result.FinalAmount = baseAmountPaise - discountAmount
		result.Valid = true
		result.Message = "mock discount: 50% off applied"
	case "FLAT100", "flat100":
		// ₹100 off
		discountAmount := int32(100 * 100) // 100 INR in paise
		if discountAmount > baseAmountPaise {
			discountAmount = baseAmountPaise
		}
		result.Type = "fixed"
		result.Value = 100.0
		result.DiscountAmount = discountAmount
		result.FinalAmount = baseAmountPaise - discountAmount
		result.Valid = true
		result.Message = "mock discount: ₹100 off applied"
	default:
		result.Message = "invalid or expired coupon"
	}

	return result, nil
}
