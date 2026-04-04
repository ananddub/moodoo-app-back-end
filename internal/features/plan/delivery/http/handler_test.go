//go:build ignore

package plan_http_test

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	"moodo/internal/api/dto"
	plan_dto "moodo/internal/features/plan/dto"

	"github.com/stretchr/testify/assert"
)

// CreatePlan - POST /payments/plans
func CreatePlan(t *testing.T, setup *TestSetup, token string, req plan_dto.CreatePlanRequest) (*http.Response, *dto.Response[plan_dto.PlanResponse], error) {
	body, err := json.Marshal(req)
	if err != nil {
		return nil, nil, err
	}
	resp, err := setup.App.Test(createRequest("POST", "/api/v1/payments/plans", body, token))
	if err != nil {
		return nil, nil, err
	}

	var result dto.Response[plan_dto.PlanResponse]
	err = json.NewDecoder(resp.Body).Decode(&result)
	return resp, &result, err
}

// GetAllPlans - GET /payments/plans
func GetAllPlans(t *testing.T, setup *TestSetup, token string) (*http.Response, *dto.Response[[]plan_dto.PlanResponse], error) {
	resp, err := setup.App.Test(createRequest("GET", "/api/v1/payments/plans", nil, token))
	if err != nil {
		return nil, nil, err
	}

	var result dto.Response[[]plan_dto.PlanResponse]
	err = json.NewDecoder(resp.Body).Decode(&result)
	return resp, &result, err
}

// ==================== PLAN TEST CASES ====================

func TestPlanFeature(t *testing.T) {
	ctx := context.Background()
	setup := SetupTest(ctx, t)
	data := SetupCompleteWorkspace(t, ctx, setup)

	t.Logf("Admin Token: %s", data.AdminToken)

	t.Run("admin can create plan", func(t *testing.T) {
		req := plan_dto.CreatePlanRequest{
			Name:         "Pro Plan",
			AmountPaise:  19900,
			BillingCycle: "monthly",
			Currency:     "INR",
			IsActive:     true,
		}
		resp, result, err := CreatePlan(t, setup, data.AdminToken, req)
		assert.NoError(t, err)
		assert.Equal(t, http.StatusCreated, resp.StatusCode)
		assert.True(t, result.Successfully)
		assert.Equal(t, "Pro Plan", result.Data.Name)
		v, err := setup.DB.GetAllPlans(ctx)
		assert.Nil(t, err)
		assert.Equal(t, len(v), 1)
		assert.Equal(t, v[0].Name, req.Name)

	})

	t.Run("user can get all plans", func(t *testing.T) {
		resp, result, err := GetAllPlans(t, setup, data.MemberToken)
		assert.NoError(t, err)
		assert.Equal(t, http.StatusOK, resp.StatusCode)
		assert.True(t, result.Successfully)
		assert.GreaterOrEqual(t, len(*result.Data), 1)
	})
}
