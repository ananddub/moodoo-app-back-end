package payment_http_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"moodo/gen/sqlc"
	"moodo/internal/api/dto"
	payment_dto "moodo/internal/features/subscription/dto"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ─── HTTP helper functions ────────────────────────────────────────────────────

// CreateSubscription - POST /subscriptions
func CreateSubscription(t *testing.T, setup *TestSetup, token string, req payment_dto.CreateSubscriptionRequest) (*http.Response, *dto.Response[payment_dto.SubscriptionResponse], error) {
	body, err := json.Marshal(req)
	if err != nil {
		return nil, nil, err
	}
	resp, err := setup.App.Test(createRequest("POST", "/api/v1/subscriptions", body, token))
	if err != nil {
		return nil, nil, err
	}

	var result dto.Response[payment_dto.SubscriptionResponse]
	err = json.NewDecoder(resp.Body).Decode(&result)
	return resp, &result, err
}

// GetMySubscriptions - GET /subscriptions/me
func GetMySubscriptions(t *testing.T, setup *TestSetup, token string) (*http.Response, *dto.Response[[]payment_dto.SubscriptionResponse], error) {
	resp, err := setup.App.Test(createRequest("GET", "/api/v1/subscriptions/me", nil, token))
	if err != nil {
		return nil, nil, err
	}

	var result dto.Response[[]payment_dto.SubscriptionResponse]
	err = json.NewDecoder(resp.Body).Decode(&result)
	return resp, &result, err
}

// GetSubscriptionStatus - GET /subscriptions/:id/status
func GetSubscriptionStatus(t *testing.T, setup *TestSetup, token string, id int) (*http.Response, *dto.Response[payment_dto.SubscriptionStatusResponse], error) {
	resp, err := setup.App.Test(createRequest("GET", fmt.Sprintf("/api/v1/subscriptions/%d/status", id), nil, token))
	if err != nil {
		return nil, nil, err
	}

	var result dto.Response[payment_dto.SubscriptionStatusResponse]
	err = json.NewDecoder(resp.Body).Decode(&result)
	return resp, &result, err
}

// VerifySubscriptionPayment - POST /subscriptions/:id/verify
func VerifySubscriptionPayment(t *testing.T, setup *TestSetup, token string, id int32, req payment_dto.VerifyPaymentRequest) (*http.Response, *dto.Response[payment_dto.SubscriptionResponse], error) {
	body, err := json.Marshal(req)
	if err != nil {
		return nil, nil, err
	}
	resp, err := setup.App.Test(createRequest("POST", fmt.Sprintf("/api/v1/subscriptions/%d/verify", id), body, token))
	if err != nil {
		return nil, nil, err
	}

	var result dto.Response[payment_dto.SubscriptionResponse]
	err = json.NewDecoder(resp.Body).Decode(&result)
	return resp, &result, err
}

// GetSubscriptionByID - GET /subscriptions/:id
func GetSubscriptionByID(t *testing.T, setup *TestSetup, token string, id int) (*http.Response, *dto.Response[payment_dto.SubscriptionResponse], error) {
	resp, err := setup.App.Test(createRequest("GET", fmt.Sprintf("/api/v1/subscriptions/%d", id), nil, token))
	if err != nil {
		return nil, nil, err
	}
	var result dto.Response[payment_dto.SubscriptionResponse]
	err = json.NewDecoder(resp.Body).Decode(&result)
	return resp, &result, err
}

// GetSubscriptionWithPlan - GET /subscriptions/:id/details
func GetSubscriptionWithPlan(t *testing.T, setup *TestSetup, token string, id int) (*http.Response, *dto.Response[payment_dto.SubscriptionWithPlanResponse], error) {
	resp, err := setup.App.Test(createRequest("GET", fmt.Sprintf("/api/v1/subscriptions/%d/details", id), nil, token))
	if err != nil {
		return nil, nil, err
	}
	var result dto.Response[payment_dto.SubscriptionWithPlanResponse]
	err = json.NewDecoder(resp.Body).Decode(&result)
	return resp, &result, err
}

// GetActiveSubscriptionByWorkspaceID - GET /subscriptions/workspace/:workspace_id
func GetActiveSubscriptionByWorkspaceID(t *testing.T, setup *TestSetup, token string, workspaceID string) (*http.Response, *dto.Response[payment_dto.SubscriptionResponse], error) {
	resp, err := setup.App.Test(createRequest("GET", fmt.Sprintf("/api/v1/subscriptions/workspace/%s", workspaceID), nil, token))
	if err != nil {
		return nil, nil, err
	}
	var result dto.Response[payment_dto.SubscriptionResponse]
	err = json.NewDecoder(resp.Body).Decode(&result)
	return resp, &result, err
}

// CancelSubscription - POST /subscriptions/:id/cancel
func CancelSubscription(t *testing.T, setup *TestSetup, token string, id int) (*http.Response, *dto.Response[payment_dto.SubscriptionResponse], error) {
	resp, err := setup.App.Test(createRequest("POST", fmt.Sprintf("/api/v1/subscriptions/%d/cancel", id), nil, token))
	if err != nil {
		return nil, nil, err
	}
	var result dto.Response[payment_dto.SubscriptionResponse]
	err = json.NewDecoder(resp.Body).Decode(&result)
	return resp, &result, err
}

// seedPlan creates a test plan in the DB.
func seedPlan(t *testing.T, ctx context.Context, setup *TestSetup, name string, amountPaise int32, billingCycle string) sqlc.Plan {
	t.Helper()
	plan, err := setup.DB.CreatePlan(ctx, sqlc.CreatePlanParams{
		Name:         name,
		AmountPaise:  amountPaise,
		BillingCycle: billingCycle,
		Currency:     "INR",
		IsActive:     true,
	})
	require.NoError(t, err)
	return plan
}

// seedFreeSub creates a free (amount=0) subscription and returns the SubscriptionResponse.
func seedFreeSub(t *testing.T, ctx context.Context, setup *TestSetup, data *WorkspaceTestData, planName string) *payment_dto.SubscriptionResponse {
	t.Helper()
	plan := seedPlan(t, ctx, setup, planName, 0, "monthly")
	wsUUID, _ := uuid.Parse(data.WorkspaceID)
	_, result, err := CreateSubscription(t, setup, data.AdminToken, payment_dto.CreateSubscriptionRequest{
		WorkspaceID: wsUUID,
		PlanID:      int64(plan.ID),
		MaxUsers:    1,
	})
	require.NoError(t, err)
	require.NotNil(t, result.Data, "seed subscription failed: %s", result.Message)
	return result.Data
}

// ─── TestSubscriptionFeature ──────────────────────────────────────────────────
// Single top-level function; all subtests share one setup to avoid container
// teardown/reuse races between multiple TestXxx functions.

func TestSubscriptionFeature(t *testing.T) {
	ctx := context.Background()
	setup := SetupTest(ctx, t)
	data := SetupCompleteWorkspace(t, ctx, setup)

	// ── Original happy-path suite ─────────────────────────────────────────────

	var paidPlanID int32
	var subscriptionID int32
	var orderID string

	t.Run("setup paid plan", func(t *testing.T) {
		plan, err := setup.DB.CreatePlan(ctx, sqlc.CreatePlanParams{
			Name:         "Enterprise",
			AmountPaise:  99900,
			BillingCycle: "yearly",
			Currency:     "INR",
			IsActive:     true,
		})
		require.NoError(t, err)
		paidPlanID = plan.ID
	})

	t.Run("admin can create subscription for workspace", func(t *testing.T) {
		workspaceUUID, _ := uuid.Parse(data.WorkspaceID)
		resp, result, err := CreateSubscription(t, setup, data.AdminToken, payment_dto.CreateSubscriptionRequest{
			WorkspaceID: workspaceUUID,
			PlanID:      int64(paidPlanID),
			MaxUsers:    10,
		})
		require.NoError(t, err)
		require.Equal(t, http.StatusCreated, resp.StatusCode)
		require.True(t, result.Successfully, "failed to create subscription: %s", result.Message)
		require.NotNil(t, result.Data)
		assert.Equal(t, "created", result.Data.Status)
		subscriptionID = result.Data.ID
		orderID = *result.Data.RzpOrderID
	})

	t.Run("admin can verify payment and sync max users", func(t *testing.T) {
		req := payment_dto.VerifyPaymentRequest{
			SubscriptionID: int64(subscriptionID),
			RzpOrderID:     orderID,
			RzpPaymentID:   "pay_dummy_123",
			RzpSignature:   "dummy_sig",
		}
		resp, result, err := VerifySubscriptionPayment(t, setup, data.AdminToken, subscriptionID, req)
		require.NoError(t, err)
		require.Equal(t, http.StatusOK, resp.StatusCode)
		require.True(t, result.Successfully, "failed to verify payment: %s", result.Message)
		require.NotNil(t, result.Data)
		assert.Equal(t, "active", result.Data.Status)
		assert.Equal(t, int32(999000), result.Data.AmountPaid) // 99900 paise * 10 users

		wsUUID, _ := uuid.Parse(data.WorkspaceID)
		ws, err := setup.DB.GetWorkspaceByID(ctx, pgtype.UUID{Bytes: wsUUID, Valid: true})
		require.NoError(t, err)
		assert.True(t, ws.MaxUsers.Valid)
		assert.Equal(t, int32(10), ws.MaxUsers.Int32)
	})

	t.Run("admin can get own subscriptions", func(t *testing.T) {
		resp, result, err := GetMySubscriptions(t, setup, data.AdminToken)
		require.NoError(t, err)
		require.Equal(t, http.StatusOK, resp.StatusCode)
		require.True(t, result.Successfully, "failed to get subscriptions: %s", result.Message)
		require.NotNil(t, result.Data)
		assert.GreaterOrEqual(t, len(*result.Data), 1)
	})

	// ── CreateSubscription coverage ───────────────────────────────────────────

	t.Run("CreateSubscription/unauthenticated returns 401", func(t *testing.T) {
		plan := seedPlan(t, ctx, setup, "Auth Plan", 99900, "monthly")
		wsUUID, _ := uuid.Parse(data.WorkspaceID)
		resp, _, err := CreateSubscription(t, setup, "", payment_dto.CreateSubscriptionRequest{
			WorkspaceID: wsUUID,
			PlanID:      int64(plan.ID),
			MaxUsers:    5,
		})
		require.NoError(t, err)
		assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
	})

	t.Run("CreateSubscription/missing fields returns 400", func(t *testing.T) {
		resp, _, err := CreateSubscription(t, setup, data.AdminToken, payment_dto.CreateSubscriptionRequest{})
		require.NoError(t, err)
		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})

	t.Run("CreateSubscription/plan not found returns 404", func(t *testing.T) {
		wsUUID, _ := uuid.Parse(data.WorkspaceID)
		resp, result, err := CreateSubscription(t, setup, data.AdminToken, payment_dto.CreateSubscriptionRequest{
			WorkspaceID: wsUUID,
			PlanID:      99999,
			MaxUsers:    5,
		})
		require.NoError(t, err)
		assert.Equal(t, http.StatusNotFound, resp.StatusCode)
		assert.False(t, result.Successfully)
	})

	t.Run("CreateSubscription/free plan activates immediately", func(t *testing.T) {
		plan := seedPlan(t, ctx, setup, "Free Plan", 0, "monthly")
		wsUUID, _ := uuid.Parse(data.WorkspaceID)
		resp, result, err := CreateSubscription(t, setup, data.AdminToken, payment_dto.CreateSubscriptionRequest{
			WorkspaceID: wsUUID,
			PlanID:      int64(plan.ID),
			MaxUsers:    3,
		})
		require.NoError(t, err)
		require.Equal(t, http.StatusCreated, resp.StatusCode)
		require.True(t, result.Successfully)
		require.NotNil(t, result.Data)
		assert.Equal(t, "active", result.Data.Status)
		assert.Nil(t, result.Data.RzpOrderID)
	})

	// ── GetSubscriptionByID coverage ──────────────────────────────────────────

	t.Run("GetSubscriptionByID/happy path returns subscription", func(t *testing.T) {
		sub := seedFreeSub(t, ctx, setup, data, "Get Plan")
		resp, result, err := GetSubscriptionByID(t, setup, data.AdminToken, int(sub.ID))
		require.NoError(t, err)
		require.Equal(t, http.StatusOK, resp.StatusCode)
		require.True(t, result.Successfully)
		require.NotNil(t, result.Data)
		assert.Equal(t, sub.ID, result.Data.ID)
	})

	t.Run("GetSubscriptionByID/unauthenticated returns 401", func(t *testing.T) {
		resp, _, err := GetSubscriptionByID(t, setup, "", 1)
		require.NoError(t, err)
		assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
	})

	t.Run("GetSubscriptionByID/non-numeric id returns 400", func(t *testing.T) {
		resp, err := setup.App.Test(createRequest("GET", "/api/v1/subscriptions/not-a-number", nil, data.AdminToken))
		require.NoError(t, err)
		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})

	t.Run("GetSubscriptionByID/not found returns 404", func(t *testing.T) {
		resp, result, err := GetSubscriptionByID(t, setup, data.AdminToken, 999999)
		require.NoError(t, err)
		assert.Equal(t, http.StatusNotFound, resp.StatusCode)
		assert.False(t, result.Successfully)
	})

	t.Run("GetSubscriptionByID/different user returns 403", func(t *testing.T) {
		sub := seedFreeSub(t, ctx, setup, data, "Forbidden Plan")
		resp, result, err := GetSubscriptionByID(t, setup, data.MemberToken, int(sub.ID))
		require.NoError(t, err)
		assert.Equal(t, http.StatusForbidden, resp.StatusCode)
		assert.False(t, result.Successfully)
	})

	// ── GetMySubscriptions coverage ───────────────────────────────────────────

	t.Run("GetMySubscriptions/unauthenticated returns 401", func(t *testing.T) {
		resp, _, err := GetMySubscriptions(t, setup, "")
		require.NoError(t, err)
		assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
	})

	t.Run("GetMySubscriptions/member with no subscriptions returns empty list", func(t *testing.T) {
		resp, result, err := GetMySubscriptions(t, setup, data.MemberToken)
		require.NoError(t, err)
		require.Equal(t, http.StatusOK, resp.StatusCode)
		require.True(t, result.Successfully)
		require.NotNil(t, result.Data)
		assert.Equal(t, 0, len(*result.Data))
	})

	// ── GetSubscriptionStatus coverage ────────────────────────────────────────

	t.Run("GetSubscriptionStatus/active subscription is verified", func(t *testing.T) {
		sub := seedFreeSub(t, ctx, setup, data, "Status Plan")
		resp, result, err := GetSubscriptionStatus(t, setup, data.AdminToken, int(sub.ID))
		require.NoError(t, err)
		require.Equal(t, http.StatusOK, resp.StatusCode)
		require.True(t, result.Successfully)
		require.NotNil(t, result.Data)
		assert.Equal(t, "active", result.Data.Status)
		assert.True(t, result.Data.IsVerified)
	})

	t.Run("GetSubscriptionStatus/unauthenticated returns 401", func(t *testing.T) {
		resp, _, err := GetSubscriptionStatus(t, setup, "", 1)
		require.NoError(t, err)
		assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
	})

	t.Run("GetSubscriptionStatus/not found returns 404", func(t *testing.T) {
		resp, result, err := GetSubscriptionStatus(t, setup, data.AdminToken, 999999)
		require.NoError(t, err)
		assert.Equal(t, http.StatusNotFound, resp.StatusCode)
		assert.False(t, result.Successfully)
	})

	t.Run("GetSubscriptionStatus/different user returns 403", func(t *testing.T) {
		sub := seedFreeSub(t, ctx, setup, data, "Status Forbidden Plan")
		resp, result, err := GetSubscriptionStatus(t, setup, data.MemberToken, int(sub.ID))
		require.NoError(t, err)
		assert.Equal(t, http.StatusForbidden, resp.StatusCode)
		assert.False(t, result.Successfully)
	})

	// ── GetActiveSubscriptionByWorkspaceID coverage ───────────────────────────

	t.Run("GetActiveSubscriptionByWorkspaceID/returns active subscription", func(t *testing.T) {
		sub := seedFreeSub(t, ctx, setup, data, "Active WS Plan")
		require.Equal(t, "active", sub.Status)

		resp, result, err := GetActiveSubscriptionByWorkspaceID(t, setup, data.AdminToken, data.WorkspaceID)
		require.NoError(t, err)
		require.Equal(t, http.StatusOK, resp.StatusCode)
		require.True(t, result.Successfully)
		require.NotNil(t, result.Data)
		assert.Equal(t, "active", result.Data.Status)
	})

	t.Run("GetActiveSubscriptionByWorkspaceID/invalid uuid returns 400", func(t *testing.T) {
		resp, _, err := GetActiveSubscriptionByWorkspaceID(t, setup, data.AdminToken, "not-a-valid-uuid")
		require.NoError(t, err)
		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})

	t.Run("GetActiveSubscriptionByWorkspaceID/unknown workspace returns 404", func(t *testing.T) {
		resp, result, err := GetActiveSubscriptionByWorkspaceID(t, setup, data.AdminToken, uuid.New().String())
		require.NoError(t, err)
		assert.Equal(t, http.StatusNotFound, resp.StatusCode)
		assert.False(t, result.Successfully)
	})

	// ── GetSubscriptionWithPlan coverage ──────────────────────────────────────

	t.Run("GetSubscriptionWithPlan/returns plan details", func(t *testing.T) {
		sub := seedFreeSub(t, ctx, setup, data, "Details Plan")
		resp, result, err := GetSubscriptionWithPlan(t, setup, data.AdminToken, int(sub.ID))
		require.NoError(t, err)
		require.Equal(t, http.StatusOK, resp.StatusCode)
		require.True(t, result.Successfully)
		require.NotNil(t, result.Data)
		assert.Equal(t, "Details Plan", result.Data.PlanName)
		assert.Equal(t, "monthly", result.Data.BillingCycle)
		assert.Equal(t, "INR", result.Data.Currency)
	})

	t.Run("GetSubscriptionWithPlan/unauthenticated returns 401", func(t *testing.T) {
		resp, _, err := GetSubscriptionWithPlan(t, setup, "", 1)
		require.NoError(t, err)
		assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
	})

	t.Run("GetSubscriptionWithPlan/not found returns 404", func(t *testing.T) {
		resp, result, err := GetSubscriptionWithPlan(t, setup, data.AdminToken, 999999)
		require.NoError(t, err)
		assert.Equal(t, http.StatusNotFound, resp.StatusCode)
		assert.False(t, result.Successfully)
	})

	t.Run("GetSubscriptionWithPlan/different user returns 403", func(t *testing.T) {
		sub := seedFreeSub(t, ctx, setup, data, "Details Forbidden Plan")
		resp, result, err := GetSubscriptionWithPlan(t, setup, data.MemberToken, int(sub.ID))
		require.NoError(t, err)
		assert.Equal(t, http.StatusForbidden, resp.StatusCode)
		assert.False(t, result.Successfully)
	})

	// ── CancelSubscription coverage ───────────────────────────────────────────

	t.Run("CancelSubscription/owner can cancel subscription", func(t *testing.T) {
		sub := seedFreeSub(t, ctx, setup, data, "Cancel Plan")
		resp, result, err := CancelSubscription(t, setup, data.AdminToken, int(sub.ID))
		require.NoError(t, err)
		require.Equal(t, http.StatusOK, resp.StatusCode)
		require.True(t, result.Successfully)
		require.NotNil(t, result.Data)
		assert.Equal(t, "cancelled", result.Data.Status)
	})

	t.Run("CancelSubscription/unauthenticated returns 401", func(t *testing.T) {
		resp, _, err := CancelSubscription(t, setup, "", 1)
		require.NoError(t, err)
		assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
	})

	t.Run("CancelSubscription/not found returns 404", func(t *testing.T) {
		resp, result, err := CancelSubscription(t, setup, data.AdminToken, 999999)
		require.NoError(t, err)
		assert.Equal(t, http.StatusNotFound, resp.StatusCode)
		assert.False(t, result.Successfully)
	})

	t.Run("CancelSubscription/non-owner returns 403", func(t *testing.T) {
		sub := seedFreeSub(t, ctx, setup, data, "Cancel Forbidden Plan")
		resp, result, err := CancelSubscription(t, setup, data.MemberToken, int(sub.ID))
		require.NoError(t, err)
		assert.Equal(t, http.StatusForbidden, resp.StatusCode)
		assert.False(t, result.Successfully)
	})

	t.Run("CancelSubscription/already cancelled returns 400", func(t *testing.T) {
		sub := seedFreeSub(t, ctx, setup, data, "Double Cancel Plan")

		// First cancel succeeds
		resp, result, err := CancelSubscription(t, setup, data.AdminToken, int(sub.ID))
		require.NoError(t, err)
		require.Equal(t, http.StatusOK, resp.StatusCode)
		require.Equal(t, "cancelled", result.Data.Status)

		// Second cancel must fail
		resp2, result2, err := CancelSubscription(t, setup, data.AdminToken, int(sub.ID))
		require.NoError(t, err)
		assert.Equal(t, http.StatusBadRequest, resp2.StatusCode)
		assert.False(t, result2.Successfully)
	})

	// ── VerifySubscriptionPayment coverage ────────────────────────────────────

	t.Run("VerifySubscriptionPayment/non-numeric id returns 400", func(t *testing.T) {
		body, _ := json.Marshal(payment_dto.VerifyPaymentRequest{
			SubscriptionID: 1,
			RzpOrderID:     "order_abc",
			RzpPaymentID:   "pay_abc",
			RzpSignature:   "sig_abc",
		})
		resp, err := setup.App.Test(createRequest("POST", "/api/v1/subscriptions/not-a-number/verify", body, data.AdminToken))
		require.NoError(t, err)
		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})

	t.Run("VerifySubscriptionPayment/empty body returns 400", func(t *testing.T) {
		resp, _, err := VerifySubscriptionPayment(t, setup, data.AdminToken, 1, payment_dto.VerifyPaymentRequest{})
		require.NoError(t, err)
		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})
}
