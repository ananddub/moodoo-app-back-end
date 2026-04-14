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

func TestSubscriptionFeature(t *testing.T) {
	ctx := context.Background()
	setup := SetupTest(ctx, t)
	data := SetupCompleteWorkspace(t, ctx, setup)

	var planID int32
	var subscriptionID int32
	var orderID string
	create_plan := func(t *testing.T) {
		plan, err := setup.DB.CreatePlan(ctx, sqlc.CreatePlanParams{
			Name:         "Enterprise",
			AmountPaise:  99900,
			BillingCycle: "yearly",
			Currency:     "INR",
			IsActive:     true,
		})
		require.NoError(t, err)
		planID = plan.ID
	}
	create_admin_create := func(t *testing.T) {
		// create_plan(t)
		workspaceUUID, _ := uuid.Parse(data.WorkspaceID)

		req := payment_dto.CreateSubscriptionRequest{
			WorkspaceID: workspaceUUID,
			PlanID:      int64(planID),
			MaxUsers:    10,
		}

		resp, result, err := CreateSubscription(t, setup, data.AdminToken, req)

		require.NoError(t, err)
		require.Equal(t, http.StatusCreated, resp.StatusCode)
		require.True(t, result.Successfully, "failed to create subscription: %s", result.Message)
		require.NotNil(t, result.Data)
		assert.Equal(t, "created", result.Data.Status)

		subscriptionID = result.Data.ID
		orderID = *result.Data.RzpOrderID

	}
	t.Run("setup test plan", create_plan)

	t.Run("admin can create subscription for workspace", create_admin_create)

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

		// Check if workspace max_users was synced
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
		v := *result.Data
		assert.GreaterOrEqual(t, len(v), 1)
	})
}
