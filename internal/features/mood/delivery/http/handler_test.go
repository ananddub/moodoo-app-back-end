package mood_http_test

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
	"moodo/internal/config"
	auth_http "moodo/internal/features/auth/delivery/http"
	auth_dto "moodo/internal/features/auth/dto"
	auth_repository "moodo/internal/features/auth/repository"
	auth_service "moodo/internal/features/auth/service"
	mood_http "moodo/internal/features/mood/delivery/http"
	mood_dto "moodo/internal/features/mood/dto"
	mood_repository "moodo/internal/features/mood/repository"
	mood_service "moodo/internal/features/mood/service"
	workspace_http "moodo/internal/features/workspace/delivery/http"
	workspace_dto "moodo/internal/features/workspace/dto"
	workspace_repository "moodo/internal/features/workspace/repository"
	workspace_service "moodo/internal/features/workspace/service"
	"moodo/internal/testing/containers"

	"github.com/IBM/sarama"
	"github.com/gofiber/fiber/v2"
	"moodo/internal/api/handler"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/openfga/go-sdk/client"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type TestSetup struct {
	App         *fiber.App
	AuthService auth_service.AuthService
	WsService   workspace_service.WorkspaceService
	MoodService mood_service.MoodService
	Redis       *redis.Client
	DB          *sqlc.Queries
	Kafka       sarama.SyncProducer
	FgaClient   *client.OpenFgaClient
}

// WorkspaceTestData - all data you need for testing
type WorkspaceTestData struct {
	AdminID     string
	AdminToken  string
	MemberID    string
	MemberToken string
	WorkspaceID string
}

func SetupTest(ctx context.Context, t *testing.T) *TestSetup {
	container := containers.Init(ctx, t)
	connections := containers.SetupTestConnections(ctx, container)

	fgaCfg := containers.NewTestOpenFga(ctx, container.OpenFga)
	clientCgf := &client.ClientConfiguration{
		ApiUrl: fgaCfg.ApiUrl,
	}
	fgaClient, _ := client.NewSdkClient(clientCgf)

	createStoreRes, _ := fgaClient.CreateStore(ctx).Body(client.ClientCreateStoreRequest{
		Name: "test-store",
	}).Execute()
	storeID := createStoreRes.GetId()
	fgaClient.SetStoreId(storeID)

	modelJSON, _ := os.ReadFile("../../../../../fga/model.json")

	var writeAuthModelReq client.ClientWriteAuthorizationModelRequest
	json.Unmarshal(modelJSON, &writeAuthModelReq)
	fgaClient.WriteAuthorizationModel(ctx).Body(writeAuthModelReq).Execute()

	queries := sqlc.New(connections.DB)
	authRepo := auth_repository.NewAuthRepository(queries, connections.Redis)
	wsRepo := workspace_repository.NewWorkspaceRepository(queries, fgaClient)
	moodRepo := mood_repository.NewMoodRepository(queries)

	host, _ := container.Redpanda.KafkaSeedBroker(ctx)
	scfg := sarama.NewConfig()
	scfg.Version = sarama.V3_5_0_0
	scfg.Producer.Return.Successes = true
	producer, _ := sarama.NewSyncProducer([]string{host}, scfg)

	cfg := config.LoadTest()

	authSvc := auth_service.NewAuthService(authRepo, producer, connections.Redis, cfg)
	wsSvc := workspace_service.NewWorkspaceService(wsRepo, authRepo, producer, "http://localhost:3000")
	moodSvc := mood_service.NewMoodService(moodRepo)

	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	authHandler := auth_http.NewAuthHandler(authSvc, logger)
	wsHandler := workspace_http.NewWorkspaceHandler(wsSvc, logger)
	moodHandler := mood_http.NewMoodHandler(moodSvc, logger)

	app := fiber.New(fiber.Config{ErrorHandler: handler.AppErrorHandler})
	api := app.Group("/api/v1")
	cfg.Rate = config.RateConfig{Limit: config.RateLimitConfig{Requests: 100, Window: time.Minute}}

	auth_http.SetupAuthRoutes(api, authHandler, cfg)
	workspace_http.SetupWorkspaceRoutes(api, wsHandler, cfg, fgaClient, connections.Redis)
	mood_http.SetupMoodRoutes(api, moodHandler, cfg, fgaClient, connections.Redis, connections.DB)

	return &TestSetup{
		App:         app,
		AuthService: *authSvc,
		WsService:   *wsSvc,
		MoodService: *moodSvc,
		Redis:       connections.Redis,
		DB:          queries,
		Kafka:       producer,
		FgaClient:   fgaClient,
	}
}

func SetupCompleteWorkspace(t *testing.T, ctx context.Context, setup *TestSetup) *WorkspaceTestData {
	timestamp := time.Now().UnixNano()
	adminEmail := fmt.Sprintf("admin_%d@test.com", timestamp)
	memberEmail := fmt.Sprintf("member_%d@test.com", timestamp)
	wsSlug := fmt.Sprintf("test-ws-%d", timestamp)

	// 1. Create Admin user
	adminReq := auth_dto.SignUpRequest{
		Email:         adminEmail,
		Name:          "Admin",
		PreferredName: "Admin",
		IsAdmin:       true,
	}
	adminAuth := CreateTestUser(t, ctx, setup, adminReq)
	if adminAuth == nil {
		t.Fatal("Failed to create admin user")
	}

	// 2. Create Workspace
	wsReq := workspace_dto.CreateWorkspaceRequest{
		Name:        "Test Workspace",
		Slug:        wsSlug,
		Description: "Test workspace for mood testing",
	}
	body, err := json.Marshal(wsReq)
	assert.NoError(t, err)
	resp, err := setup.App.Test(createRequest("POST", "/api/v1/workspaces", body, adminAuth.AccessToken))
	assert.NoError(t, err)
	var wsResp dto.Response[workspace_dto.WorkspaceResponse]
	json.NewDecoder(resp.Body).Decode(&wsResp)
	if wsResp.Data == nil {
		t.Fatal("Failed to create workspace")
	}
	workspaceID := wsResp.Data.ID

	seedActiveSubscription(t, ctx, setup, adminAuth.User.ID, workspaceID)

	// 3. Create Member user (signup first) - use IsAdmin: false
	memberReq := auth_dto.SignUpRequest{
		Email:         memberEmail,
		Name:          "Member",
		PreferredName: "Member",
		IsAdmin:       false,
	}
	memberAuth := CreateTestUser(t, ctx, setup, memberReq)
	if memberAuth == nil {
		t.Fatal("Failed to create member user")
	}

	// 4. Admin invites member
	inviteReq := workspace_dto.InviteMembersRequest{
		Emails: []string{memberReq.Email},
	}
	body, _ = json.Marshal(inviteReq)
	setup.App.Test(createRequest("POST", fmt.Sprintf("/api/v1/workspaces/%s/members", workspaceID), body, adminAuth.AccessToken))

	// 5. Member accepts invitation (member already has token from CreateTestUser)
	setup.App.Test(createRequest("POST", fmt.Sprintf("/api/v1/workspaces/%s/invitations/accept", workspaceID), nil, memberAuth.AccessToken))

	return &WorkspaceTestData{
		AdminID:     adminAuth.User.ID,
		AdminToken:  adminAuth.AccessToken,
		MemberID:    memberAuth.User.ID,
		MemberToken: memberAuth.AccessToken,
		WorkspaceID: workspaceID,
	}
}

// CreateTestUser - creates user via admin signup and returns auth response
func CreateTestUser(t *testing.T, ctx context.Context, setup *TestSetup, req auth_dto.SignUpRequest) *auth_dto.AuthResponse {
	body, _ := json.Marshal(req)
	setup.App.Test(createRequest("POST", "/api/v1/auth/admin/signup", body, ""))

	otpKey := fmt.Sprintf("AUTH:OTP:%s", req.Email)
	otp, _ := setup.Redis.Get(ctx, otpKey).Result()

	verifyReq := auth_dto.VerifyRequest{Email: req.Email, OTP: otp}
	body, _ = json.Marshal(verifyReq)
	resp, _ := setup.App.Test(createRequest("POST", "/api/v1/auth/verify", body, ""))

	var result dto.Response[auth_dto.AuthResponse]
	json.NewDecoder(resp.Body).Decode(&result)
	return result.Data
}

// SigninUser - signs in existing user and returns userID and accessToken
func SigninUser(t *testing.T, ctx context.Context, setup *TestSetup, email string) (string, string) {
	req := auth_dto.SignInRequest{Email: email}
	body, _ := json.Marshal(req)
	setup.App.Test(createRequest("POST", "/api/v1/auth/signin", body, ""))

	otpKey := fmt.Sprintf("AUTH:OTP:%s", email)
	otp, _ := setup.Redis.Get(ctx, otpKey).Result()

	verifyReq := auth_dto.VerifyRequest{Email: email, OTP: otp}
	body, _ = json.Marshal(verifyReq)
	resp, _ := setup.App.Test(createRequest("POST", "/api/v1/auth/verify", body, ""))

	var response dto.Response[auth_dto.AuthResponse]
	json.NewDecoder(resp.Body).Decode(&response)
	return response.Data.User.ID, response.Data.AccessToken
}

// Helper to create http request
func createRequest(method, url string, body []byte, token string) *http.Request {
	req := httptest.NewRequest(method, url, bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	return req
}

func seedActiveSubscription(t *testing.T, ctx context.Context, setup *TestSetup, adminID, workspaceID string) {
	t.Helper()
	adminUUID, err := uuid.Parse(adminID)
	require.NoError(t, err)
	wsUUID, err := uuid.Parse(workspaceID)
	require.NoError(t, err)

	plan, err := setup.DB.CreatePlan(ctx, sqlc.CreatePlanParams{
		Name:         "Test Plan",
		AmountPaise:  0,
		BillingCycle: "monthly",
		Currency:     "INR",
		IsActive:     true,
	})
	require.NoError(t, err)

	_, err = setup.DB.CreateSubscription(ctx, sqlc.CreateSubscriptionParams{
		UserID:      pgtype.UUID{Bytes: adminUUID, Valid: true},
		WorkspaceID: pgtype.UUID{Bytes: wsUUID, Valid: true},
		PlanID:      int64(plan.ID),
		MaxUsers:    100,
		Amount:      0,
		AmountPaid:  0,
		Discount:    0,
		Status:      "active",
		RzpOrderID:  pgtype.Text{Valid: false},
		StartDate:   pgtype.Timestamp{Time: time.Now(), Valid: true},
		ExpireDate:  pgtype.Timestamp{Time: time.Now().Add(365 * 24 * time.Hour), Valid: true},
	})
	require.NoError(t, err)
}

// ==================== MOOD API HELPERS ====================

// SubmitMood - POST /workspaces/:id/mood
func SubmitMood(t *testing.T, setup *TestSetup, token, workspaceID string, x, y int) (*http.Response, *dto.Response[mood_dto.MoodResponse], error) {
	reqBody := mood_dto.SubmitMoodRequest{X: x, Y: y}
	body, err := json.Marshal(reqBody)
	if err != nil {
		return nil, nil, err
	}
	resp, err := setup.App.Test(createRequest("POST", fmt.Sprintf("/api/v1/workspaces/%s/mood", workspaceID), body, token))
	if err != nil {
		return nil, nil, err
	}

	var result dto.Response[mood_dto.MoodResponse]
	err = json.NewDecoder(resp.Body).Decode(&result)
	return resp, &result, err
}

// GetMyMoodHistory - GET /workspaces/:id/mood/me
func GetMyMoodHistory(t *testing.T, setup *TestSetup, token, workspaceID string, limit int) (*http.Response, *dto.Response[[]mood_dto.MoodResponse], error) {
	url := fmt.Sprintf("/api/v1/workspaces/%s/mood/me", workspaceID)
	if limit > 0 {
		url = fmt.Sprintf("%s?limit=%d", url, limit)
	}
	resp, err := setup.App.Test(createRequest("GET", url, nil, token))
	if err != nil {
		return nil, nil, err
	}

	var result dto.Response[[]mood_dto.MoodResponse]
	err = json.NewDecoder(resp.Body).Decode(&result)
	return resp, &result, err
}

// GetWeeklyAnalysis - GET /workspaces/:id/mood/analysis/weekly
func GetWeeklyAnalysis(t *testing.T, setup *TestSetup, token, workspaceID string) (*http.Response, *dto.Response[mood_dto.MoodAnalysis], error) {
	resp, err := setup.App.Test(createRequest("GET", fmt.Sprintf("/api/v1/workspaces/%s/mood/analysis/weekly", workspaceID), nil, token))
	if err != nil {
		return nil, nil, err
	}

	var result dto.Response[mood_dto.MoodAnalysis]
	err = json.NewDecoder(resp.Body).Decode(&result)
	return resp, &result, err
}

// GetMonthlyAnalysis - GET /workspaces/:id/mood/analysis/monthly
func GetMonthlyAnalysis(t *testing.T, setup *TestSetup, token, workspaceID string) (*http.Response, *dto.Response[mood_dto.MoodAnalysis], error) {
	resp, err := setup.App.Test(createRequest("GET", fmt.Sprintf("/api/v1/workspaces/%s/mood/analysis/monthly", workspaceID), nil, token))
	if err != nil {
		return nil, nil, err
	}

	var result dto.Response[mood_dto.MoodAnalysis]
	err = json.NewDecoder(resp.Body).Decode(&result)
	return resp, &result, err
}

// ==================== TEST CASES ====================

// TestMoodBlockedWithoutSubscription reproduces the 403 a user gets when they
// create a workspace but have not yet subscribed to any plan (e.g. they are
// still on the plan-selection screen).
func TestMoodBlockedWithoutSubscription(t *testing.T) {
	ctx := context.Background()
	setup := SetupTest(ctx, t)

	// Create a workspace WITHOUT seeding any subscription.
	timestamp := time.Now().UnixNano()
	adminAuth := CreateTestUser(t, ctx, setup, auth_dto.SignUpRequest{
		Email:         fmt.Sprintf("admin_nosub_%d@test.com", timestamp),
		Name:          "Admin",
		PreferredName: "Admin",
		IsAdmin:       true,
	})
	require.NotNil(t, adminAuth)

	wsReq := workspace_dto.CreateWorkspaceRequest{
		Name:        "No-Sub Workspace",
		Slug:        fmt.Sprintf("no-sub-%d", timestamp),
		Description: "workspace with no subscription",
	}
	body, _ := json.Marshal(wsReq)
	resp, err := setup.App.Test(createRequest("POST", "/api/v1/workspaces", body, adminAuth.AccessToken))
	require.NoError(t, err)
	var wsResp dto.Response[workspace_dto.WorkspaceResponse]
	json.NewDecoder(resp.Body).Decode(&wsResp)
	require.NotNil(t, wsResp.Data)
	workspaceID := wsResp.Data.ID

	t.Run("GET mood/me is blocked before subscribing", func(t *testing.T) {
		resp, _, err := GetMyMoodHistory(t, setup, adminAuth.AccessToken, workspaceID, 10)
		require.NoError(t, err)
		assert.Equal(t, http.StatusForbidden, resp.StatusCode)
	})

	t.Run("POST mood is blocked before subscribing", func(t *testing.T) {
		resp, _, err := SubmitMood(t, setup, adminAuth.AccessToken, workspaceID, 4, 5)
		require.NoError(t, err)
		assert.Equal(t, http.StatusForbidden, resp.StatusCode)
	})

	t.Run("GET weekly analysis is blocked before subscribing", func(t *testing.T) {
		resp, _, err := GetWeeklyAnalysis(t, setup, adminAuth.AccessToken, workspaceID)
		require.NoError(t, err)
		assert.Equal(t, http.StatusForbidden, resp.StatusCode)
	})

	// After subscribing to free plan, all mood endpoints should be accessible.
	seedActiveSubscription(t, ctx, setup, adminAuth.User.ID, workspaceID)

	t.Run("GET mood/me is accessible after free plan subscription", func(t *testing.T) {
		resp, _, err := GetMyMoodHistory(t, setup, adminAuth.AccessToken, workspaceID, 10)
		require.NoError(t, err)
		assert.Equal(t, http.StatusOK, resp.StatusCode)
	})

	t.Run("POST mood is accessible after free plan subscription", func(t *testing.T) {
		resp, result, err := SubmitMood(t, setup, adminAuth.AccessToken, workspaceID, 4, 5)
		require.NoError(t, err)
		assert.Equal(t, http.StatusOK, resp.StatusCode)
		require.NotNil(t, result.Data)
	})
}

func TestMoodFeature(t *testing.T) {
	ctx := context.Background()
	setup := SetupTest(ctx, t)

	data := SetupCompleteWorkspace(t, ctx, setup)

	t.Logf("Admin ID: %s", data.AdminID)
	t.Logf("Admin Token: %s", data.AdminToken)
	t.Logf("Member ID: %s", data.MemberID)
	t.Logf("Member Token: %s", data.MemberToken)
	t.Logf("Workspace ID: %s", data.WorkspaceID)

	memberCanSubmitMood := func(t *testing.T) {
		resp, result, err := SubmitMood(t, setup, data.MemberToken, data.WorkspaceID, 4, 5)
		assert.NoError(t, err)
		assert.Equal(t, http.StatusOK, resp.StatusCode)
		assert.True(t, result.Successfully)
		workspaceUUID, _ := uuid.Parse(data.WorkspaceID)
		memberUUID, _ := uuid.Parse(data.MemberID)
		wsMemberID, err := setup.DB.GetWorkspaceMemberID(ctx, sqlc.GetWorkspaceMemberIDParams{
			WorkspaceID: pgtype.UUID{Bytes: workspaceUUID, Valid: true},
			UserID:      pgtype.UUID{Bytes: memberUUID, Valid: true},
		})
		assert.NoError(t, err)
		moods, err := setup.DB.GetRawUserMoodByWorkSpaceMember(ctx, wsMemberID)
		assert.NoError(t, err)
		assert.GreaterOrEqual(t, len(moods), 1)
	}

	t.Run("member can submit mood", memberCanSubmitMood)

	t.Run("member can view own history", func(t *testing.T) {
		memberCanSubmitMood(t)
		resp, result, err := GetMyMoodHistory(t, setup, data.MemberToken, data.WorkspaceID, 10)
		assert.NoError(t, err)
		assert.Equal(t, http.StatusOK, resp.StatusCode)
		assert.True(t, result.Successfully)
	})

	t.Run("member cannot view analysis (admin only)", func(t *testing.T) {
		memberCanSubmitMood(t)
		resp, _, err := GetWeeklyAnalysis(t, setup, data.MemberToken, data.WorkspaceID)
		assert.NoError(t, err)
		assert.Equal(t, http.StatusForbidden, resp.StatusCode)
	})

	t.Run("admin can view weekly analysis", func(t *testing.T) {
		memberCanSubmitMood(t)
		resp, result, err := GetWeeklyAnalysis(t, setup, data.AdminToken, data.WorkspaceID)
		require.NoError(t, err)
		require.Equal(t, http.StatusOK, resp.StatusCode)
		require.NotNil(t, result.Data)
		assert.True(t, result.Successfully)
		assert.Equal(t, "pleasant high", result.Data.MoodName)
	})

}
