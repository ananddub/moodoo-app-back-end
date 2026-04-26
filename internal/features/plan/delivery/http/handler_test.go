package plan_http_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"moodo/gen/sqlc"
	"moodo/internal/api/dto"
	"moodo/internal/api/handler"
	"moodo/internal/config"
	auth_http "moodo/internal/features/auth/delivery/http"
	auth_dto "moodo/internal/features/auth/dto"
	auth_repository "moodo/internal/features/auth/repository"
	auth_service "moodo/internal/features/auth/service"
	plan_http "moodo/internal/features/plan/delivery/http"
	plan_dto "moodo/internal/features/plan/dto"
	plan_repository "moodo/internal/features/plan/repository"
	plan_service "moodo/internal/features/plan/service"
	"moodo/internal/testing/containers"

	"github.com/IBM/sarama"
	"github.com/gofiber/fiber/v2"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type planTestSetup struct {
	App   *fiber.App
	DB    *sqlc.Queries
	Redis *redis.Client
}

// setupTest spins up real containers and wires auth + plan into a single Fiber app.
func setupTest(ctx context.Context, t *testing.T) *planTestSetup {
	t.Helper()
	container := containers.Init(ctx, t)
	conns := containers.SetupTestConnections(ctx, container)

	queries := sqlc.New(conns.DB)

	host, err := container.Redpanda.KafkaSeedBroker(ctx)
	require.NoError(t, err)
	scfg := sarama.NewConfig()
	scfg.Version = sarama.V3_5_0_0
	scfg.Producer.Return.Successes = true
	producer, err := sarama.NewSyncProducer([]string{host}, scfg)
	require.NoError(t, err)

	cfg := config.LoadTest()
	cfg.Rate = config.RateConfig{Limit: config.RateLimitConfig{Requests: 100, Window: time.Minute}}

	authRepo := auth_repository.NewAuthRepository(queries, conns.Redis)
	authSvc := auth_service.NewAuthService(authRepo, producer, conns.Redis, cfg)

	planRepo := plan_repository.NewPlanRepository(queries)
	planSvc := plan_service.NewPlanService(planRepo)

	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	authHandler := auth_http.NewAuthHandler(authSvc, logger)
	planHandler := plan_http.NewPlanHandler(planSvc, logger)

	app := fiber.New(fiber.Config{ErrorHandler: handler.AppErrorHandler})
	api := app.Group("/api/v1")
	auth_http.SetupAuthRoutes(api, authHandler, cfg)
	plan_http.SetupPlanRoutes(api, planHandler, cfg)

	return &planTestSetup{
		App:   app,
		DB:    queries,
		Redis: conns.Redis,
	}
}

// createAdminAndLogin creates a new admin user and returns an access token.
func createAdminAndLogin(t *testing.T, ctx context.Context, s *planTestSetup) string {
	t.Helper()

	email := fmt.Sprintf("admin_%d@test.com", time.Now().UnixNano())

	signupReq := auth_dto.SignUpRequest{
		Email:         email,
		Name:          "Admin",
		PreferredName: "Admin",
		IsAdmin:       true,
	}
	body, _ := json.Marshal(signupReq)
	req := httptest.NewRequest("POST", "/api/v1/auth/admin/signup", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := s.App.Test(req)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, resp.StatusCode)

	otpKey := fmt.Sprintf("AUTH:OTP:%s", email)
	otp, err := s.Redis.Get(ctx, otpKey).Result()
	require.NoError(t, err)
	require.NotEmpty(t, otp)

	verifyReq := auth_dto.VerifyRequest{Email: email, OTP: otp}
	body, _ = json.Marshal(verifyReq)
	req = httptest.NewRequest("POST", "/api/v1/auth/verify", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err = s.App.Test(req)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, resp.StatusCode)

	var result dto.Response[auth_dto.AuthResponse]
	err = json.NewDecoder(resp.Body).Decode(&result)
	require.NoError(t, err)
	require.NotNil(t, result.Data)
	return result.Data.AccessToken
}

// makeRequest builds an HTTP test request.
func makeRequest(method, url string, body []byte, token string) *http.Request {
	var b *bytes.Reader
	if body != nil {
		b = bytes.NewReader(body)
	} else {
		b = bytes.NewReader([]byte{})
	}
	req := httptest.NewRequest(method, url, b)
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	return req
}

// ==================== CREATEPLAN ====================

func TestCreatePlan_HappyPath(t *testing.T) {
	ctx := context.Background()
	s := setupTest(ctx, t)
	token := createAdminAndLogin(t, ctx, s)

	reqBody := plan_dto.CreatePlanRequest{
		Name:         "Pro Plan",
		AmountPaise:  19900,
		BillingCycle: "monthly",
		Currency:     "INR",
		IsActive:     true,
	}
	body, _ := json.Marshal(reqBody)

	resp, err := s.App.Test(makeRequest("POST", "/api/v1/plans", body, token))
	require.NoError(t, err)
	assert.Equal(t, http.StatusCreated, resp.StatusCode)

	var result dto.Response[plan_dto.PlanResponse]
	err = json.NewDecoder(resp.Body).Decode(&result)
	require.NoError(t, err)
	assert.True(t, result.Successfully)
	require.NotNil(t, result.Data)
	assert.Equal(t, "Pro Plan", result.Data.Name)
	assert.Equal(t, int32(19900), result.Data.AmountPaise)
	assert.Equal(t, "monthly", result.Data.BillingCycle)
	assert.Equal(t, "INR", result.Data.Currency)
	assert.True(t, result.Data.IsActive)
	assert.NotZero(t, result.Data.ID)
}

func TestCreatePlan_Unauthenticated(t *testing.T) {
	ctx := context.Background()
	s := setupTest(ctx, t)

	reqBody := plan_dto.CreatePlanRequest{
		Name:         "Pro Plan",
		AmountPaise:  19900,
		BillingCycle: "monthly",
		Currency:     "INR",
		IsActive:     true,
	}
	body, _ := json.Marshal(reqBody)

	resp, err := s.App.Test(makeRequest("POST", "/api/v1/plans", body, ""))
	require.NoError(t, err)
	assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)

	var result dto.Response[struct{}]
	json.NewDecoder(resp.Body).Decode(&result)
	assert.False(t, result.Successfully)
	assert.Equal(t, "error", result.Status)
}

func TestCreatePlan_ValidationFailure_MissingName(t *testing.T) {
	ctx := context.Background()
	s := setupTest(ctx, t)
	token := createAdminAndLogin(t, ctx, s)

	// Missing required "name" field
	reqBody := plan_dto.CreatePlanRequest{
		AmountPaise:  19900,
		BillingCycle: "monthly",
		Currency:     "INR",
	}
	body, _ := json.Marshal(reqBody)

	resp, err := s.App.Test(makeRequest("POST", "/api/v1/plans", body, token))
	require.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)

	var result dto.Response[struct{}]
	json.NewDecoder(resp.Body).Decode(&result)
	assert.False(t, result.Successfully)
	assert.Equal(t, "error", result.Status)
}

func TestCreatePlan_ValidationFailure_InvalidBillingCycle(t *testing.T) {
	ctx := context.Background()
	s := setupTest(ctx, t)
	token := createAdminAndLogin(t, ctx, s)

	// billing_cycle must be "monthly" or "yearly"
	reqBody := plan_dto.CreatePlanRequest{
		Name:         "Pro Plan",
		AmountPaise:  19900,
		BillingCycle: "weekly",
		Currency:     "INR",
	}
	body, _ := json.Marshal(reqBody)

	resp, err := s.App.Test(makeRequest("POST", "/api/v1/plans", body, token))
	require.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)

	var result dto.Response[struct{}]
	json.NewDecoder(resp.Body).Decode(&result)
	assert.False(t, result.Successfully)
}

// ==================== GETALLPLANS ====================

func TestGetAllPlans_HappyPath(t *testing.T) {
	ctx := context.Background()
	s := setupTest(ctx, t)
	token := createAdminAndLogin(t, ctx, s)

	// Seed a plan directly via DB
	_, err := s.DB.CreatePlan(ctx, sqlc.CreatePlanParams{
		Name:         "Starter",
		AmountPaise:  9900,
		BillingCycle: "monthly",
		Currency:     "INR",
		IsActive:     true,
	})
	require.NoError(t, err)

	resp, err := s.App.Test(makeRequest("GET", "/api/v1/plans", nil, token))
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var result dto.Response[[]plan_dto.PlanResponse]
	err = json.NewDecoder(resp.Body).Decode(&result)
	require.NoError(t, err)
	assert.True(t, result.Successfully)
	require.NotNil(t, result.Data)
	assert.GreaterOrEqual(t, len(*result.Data), 1)
}

func TestGetAllPlans_Unauthenticated(t *testing.T) {
	ctx := context.Background()
	s := setupTest(ctx, t)

	resp, err := s.App.Test(makeRequest("GET", "/api/v1/plans", nil, ""))
	require.NoError(t, err)
	assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)

	var result dto.Response[struct{}]
	json.NewDecoder(resp.Body).Decode(&result)
	assert.False(t, result.Successfully)
}

func TestGetAllPlans_EmptyList(t *testing.T) {
	ctx := context.Background()
	s := setupTest(ctx, t)
	token := createAdminAndLogin(t, ctx, s)

	resp, err := s.App.Test(makeRequest("GET", "/api/v1/plans", nil, token))
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var result dto.Response[[]plan_dto.PlanResponse]
	err = json.NewDecoder(resp.Body).Decode(&result)
	require.NoError(t, err)
	assert.True(t, result.Successfully)
	require.NotNil(t, result.Data)
}

// ==================== GETPLANBYID ====================

func TestGetPlanByID_HappyPath(t *testing.T) {
	ctx := context.Background()
	s := setupTest(ctx, t)
	token := createAdminAndLogin(t, ctx, s)

	plan, err := s.DB.CreatePlan(ctx, sqlc.CreatePlanParams{
		Name:         "Enterprise",
		AmountPaise:  99900,
		BillingCycle: "yearly",
		Currency:     "INR",
		IsActive:     true,
	})
	require.NoError(t, err)

	resp, err := s.App.Test(makeRequest("GET", fmt.Sprintf("/api/v1/plans/%d", plan.ID), nil, token))
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var result dto.Response[plan_dto.PlanResponse]
	err = json.NewDecoder(resp.Body).Decode(&result)
	require.NoError(t, err)
	assert.True(t, result.Successfully)
	require.NotNil(t, result.Data)
	assert.Equal(t, plan.ID, result.Data.ID)
	assert.Equal(t, "Enterprise", result.Data.Name)
	assert.Equal(t, int32(99900), result.Data.AmountPaise)
}

func TestGetPlanByID_Unauthenticated(t *testing.T) {
	ctx := context.Background()
	s := setupTest(ctx, t)

	resp, err := s.App.Test(makeRequest("GET", "/api/v1/plans/1", nil, ""))
	require.NoError(t, err)
	assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)

	var result dto.Response[struct{}]
	json.NewDecoder(resp.Body).Decode(&result)
	assert.False(t, result.Successfully)
}

func TestGetPlanByID_NotFound(t *testing.T) {
	ctx := context.Background()
	s := setupTest(ctx, t)
	token := createAdminAndLogin(t, ctx, s)

	resp, err := s.App.Test(makeRequest("GET", "/api/v1/plans/999999", nil, token))
	require.NoError(t, err)
	assert.Equal(t, http.StatusNotFound, resp.StatusCode)

	var result dto.Response[struct{}]
	json.NewDecoder(resp.Body).Decode(&result)
	assert.False(t, result.Successfully)
	assert.Equal(t, "error", result.Status)
}

func TestGetPlanByID_InvalidID(t *testing.T) {
	ctx := context.Background()
	s := setupTest(ctx, t)
	token := createAdminAndLogin(t, ctx, s)

	resp, err := s.App.Test(makeRequest("GET", "/api/v1/plans/not-an-id", nil, token))
	require.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)

	var result dto.Response[struct{}]
	json.NewDecoder(resp.Body).Decode(&result)
	assert.False(t, result.Successfully)
}

// ==================== UPDATEPLAN ====================

func TestUpdatePlan_HappyPath(t *testing.T) {
	ctx := context.Background()
	s := setupTest(ctx, t)
	token := createAdminAndLogin(t, ctx, s)

	plan, err := s.DB.CreatePlan(ctx, sqlc.CreatePlanParams{
		Name:         "Basic",
		AmountPaise:  5000,
		BillingCycle: "monthly",
		Currency:     "INR",
		IsActive:     true,
	})
	require.NoError(t, err)

	updateReq := plan_dto.UpdatePlanRequest{
		Name:         "Basic Updated",
		AmountPaise:  6000,
		BillingCycle: "yearly",
		IsActive:     false,
	}
	body, _ := json.Marshal(updateReq)

	resp, err := s.App.Test(makeRequest("PATCH", fmt.Sprintf("/api/v1/plans/%d", plan.ID), body, token))
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var result dto.Response[plan_dto.PlanResponse]
	err = json.NewDecoder(resp.Body).Decode(&result)
	require.NoError(t, err)
	assert.True(t, result.Successfully)
	require.NotNil(t, result.Data)
	assert.Equal(t, "Basic Updated", result.Data.Name)
	assert.Equal(t, int32(6000), result.Data.AmountPaise)
	assert.Equal(t, "yearly", result.Data.BillingCycle)
	assert.False(t, result.Data.IsActive)
}

func TestUpdatePlan_Unauthenticated(t *testing.T) {
	ctx := context.Background()
	s := setupTest(ctx, t)

	updateReq := plan_dto.UpdatePlanRequest{
		Name:         "Updated",
		AmountPaise:  6000,
		BillingCycle: "monthly",
	}
	body, _ := json.Marshal(updateReq)

	resp, err := s.App.Test(makeRequest("PATCH", "/api/v1/plans/1", body, ""))
	require.NoError(t, err)
	assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)

	var result dto.Response[struct{}]
	json.NewDecoder(resp.Body).Decode(&result)
	assert.False(t, result.Successfully)
}

func TestUpdatePlan_NotFound(t *testing.T) {
	ctx := context.Background()
	s := setupTest(ctx, t)
	token := createAdminAndLogin(t, ctx, s)

	updateReq := plan_dto.UpdatePlanRequest{
		Name:         "Ghost Plan",
		AmountPaise:  9900,
		BillingCycle: "monthly",
	}
	body, _ := json.Marshal(updateReq)

	resp, err := s.App.Test(makeRequest("PATCH", "/api/v1/plans/999999", body, token))
	require.NoError(t, err)
	assert.Equal(t, http.StatusNotFound, resp.StatusCode)

	var result dto.Response[struct{}]
	json.NewDecoder(resp.Body).Decode(&result)
	assert.False(t, result.Successfully)
	assert.Equal(t, "error", result.Status)
}

func TestUpdatePlan_ValidationFailure_MissingName(t *testing.T) {
	ctx := context.Background()
	s := setupTest(ctx, t)
	token := createAdminAndLogin(t, ctx, s)

	plan, err := s.DB.CreatePlan(ctx, sqlc.CreatePlanParams{
		Name:         "ToUpdate",
		AmountPaise:  5000,
		BillingCycle: "monthly",
		Currency:     "INR",
		IsActive:     true,
	})
	require.NoError(t, err)

	// Missing required "name"
	updateReq := plan_dto.UpdatePlanRequest{
		AmountPaise:  6000,
		BillingCycle: "monthly",
	}
	body, _ := json.Marshal(updateReq)

	resp, err := s.App.Test(makeRequest("PATCH", fmt.Sprintf("/api/v1/plans/%d", plan.ID), body, token))
	require.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)

	var result dto.Response[struct{}]
	json.NewDecoder(resp.Body).Decode(&result)
	assert.False(t, result.Successfully)
}

func TestUpdatePlan_InvalidID(t *testing.T) {
	ctx := context.Background()
	s := setupTest(ctx, t)
	token := createAdminAndLogin(t, ctx, s)

	updateReq := plan_dto.UpdatePlanRequest{
		Name:         "Updated",
		AmountPaise:  6000,
		BillingCycle: "monthly",
	}
	body, _ := json.Marshal(updateReq)

	resp, err := s.App.Test(makeRequest("PATCH", "/api/v1/plans/not-an-id", body, token))
	require.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)

	var result dto.Response[struct{}]
	json.NewDecoder(resp.Body).Decode(&result)
	assert.False(t, result.Successfully)
}
