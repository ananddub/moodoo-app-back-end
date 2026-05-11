// Package e2e contains an end-to-end test that exercises the full user
// journey across every feature module: auth, workspace, plan, subscription,
// mood, resource, and users/profile. It spins up real containers (Postgres,
// Redis, Redpanda/Kafka, OpenFGA, MinIO) and wires all HTTP routes exactly
// as cmd/main.go does.
package e2e_test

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
	plan_http "moodo/internal/features/plan/delivery/http"
	plan_repository "moodo/internal/features/plan/repository"
	plan_service "moodo/internal/features/plan/service"
	resource_http "moodo/internal/features/resource/delivery/http"
	resource_dto "moodo/internal/features/resource/dto"
	resource_repository "moodo/internal/features/resource/repository"
	resource_service "moodo/internal/features/resource/service"
	payment_http "moodo/internal/features/subscription/delivery/http"
	payment_dto "moodo/internal/features/subscription/dto"
	payment_repository "moodo/internal/features/subscription/repository"
	payment_service "moodo/internal/features/subscription/service"
	users_http "moodo/internal/features/users/delivery/http"
	users_dto "moodo/internal/features/users/dto"
	users_repository "moodo/internal/features/users/repository"
	users_service "moodo/internal/features/users/service"
	workspace_http "moodo/internal/features/workspace/delivery/http"
	workspace_dto "moodo/internal/features/workspace/dto"
	workspace_repository "moodo/internal/features/workspace/repository"
	workspace_service "moodo/internal/features/workspace/service"
	"moodo/internal/pkg/storage"
	"moodo/internal/testing/containers"

	"github.com/IBM/sarama"
	"github.com/gofiber/fiber/v2"
	"moodo/internal/api/handler"
	"github.com/google/uuid"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/openfga/go-sdk/client"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ---------------- Setup ----------------

type E2ESetup struct {
	App   *fiber.App
	DB    *sqlc.Queries
	Redis *redis.Client
	Kafka sarama.SyncProducer
	FGA   *client.OpenFgaClient
	Cfg   *config.Config
}

func newE2EApp(ctx context.Context, t *testing.T) *E2ESetup {
	t.Helper()

	c := containers.Init(ctx, t)
	conn := containers.SetupTestConnections(ctx, c)

	// ---- OpenFGA: create store + write model from fga/model.json ----
	fgaCfg := containers.NewTestOpenFga(ctx, c.OpenFga)
	fgaClient, err := client.NewSdkClient(&client.ClientConfiguration{ApiUrl: fgaCfg.ApiUrl})
	require.NoError(t, err)
	createStoreRes, err := fgaClient.CreateStore(ctx).
		Body(client.ClientCreateStoreRequest{Name: "e2e-store"}).Execute()
	require.NoError(t, err)
	fgaClient.SetStoreId(createStoreRes.GetId())

	modelJSON, err := os.ReadFile("../../../fga/model.json")
	require.NoError(t, err)
	var modelReq client.ClientWriteAuthorizationModelRequest
	require.NoError(t, json.Unmarshal(modelJSON, &modelReq))
	_, err = fgaClient.WriteAuthorizationModel(ctx).Body(modelReq).Execute()
	require.NoError(t, err)

	// ---- Kafka producer ----
	broker, err := c.Redpanda.KafkaSeedBroker(ctx)
	require.NoError(t, err)
	scfg := sarama.NewConfig()
	scfg.Version = sarama.V3_5_0_0
	scfg.Producer.Return.Successes = true
	producer, err := sarama.NewSyncProducer([]string{broker}, scfg)
	require.NoError(t, err)

	// ---- S3 / MinIO ----
	s3Client := containers.NewTestMinio(ctx, c.Minio)
	minioEndpoint := containers.NewTestMinioEndpoint(ctx, c.Minio)
	s3Storage := storage.NewS3StorageWithClient(s3Client, "profile", minioEndpoint)
	require.NoError(t, s3Storage.CreateBucket(ctx))

	// ---- Wire services / repos exactly like cmd/main.go ----
	queries := sqlc.New(conn.DB)
	cfg := config.LoadTest()
	cfg.Rate = config.RateConfig{Limit: config.RateLimitConfig{Requests: 1000, Window: time.Minute}}

	authRepo := auth_repository.NewAuthRepository(queries, conn.Redis)
	authSvc := auth_service.NewAuthService(authRepo, producer, conn.Redis, cfg)

	wsRepo := workspace_repository.NewWorkspaceRepository(queries, fgaClient)
	wsSvc := workspace_service.NewWorkspaceService(wsRepo, authRepo, producer, "http://localhost:3000")

	moodRepo := mood_repository.NewMoodRepository(queries)
	moodSvc := mood_service.NewMoodService(moodRepo)

	userRepo := users_repository.NewUserRepository(queries)
	userSvc := users_service.NewUserService(userRepo, s3Storage)

	resRepo := resource_repository.NewResourceRepository(queries)
	resSvc := resource_service.NewResourceService(resRepo, wsRepo)

	planRepo := plan_repository.NewPlanRepository(queries)
	planSvc := plan_service.NewPlanService(planRepo)

	// nil Razorpay client -> CreateRazorpayOrder returns dummy order id,
	// VerifyPaymentSignature skips HMAC check. Matches existing test pattern.
	paymentRepo := payment_repository.NewPaymentRepository(queries, conn.DB)
	paymentSvc := payment_service.NewPaymentService(paymentRepo, nil, nil)

	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	authHandler := auth_http.NewAuthHandler(authSvc, logger)
	wsHandler := workspace_http.NewWorkspaceHandler(wsSvc, logger)
	moodHandler := mood_http.NewMoodHandler(moodSvc, logger)
	userHandler := users_http.NewUserHandler(userSvc, logger)
	resHandler := resource_http.NewResourceHandler(resSvc, logger)
	planHandler := plan_http.NewPlanHandler(planSvc, logger)
	paymentHandler := payment_http.NewPaymentHandler(paymentSvc, logger, cfg.JWT.Secret)

	app := fiber.New(fiber.Config{ErrorHandler: handler.AppErrorHandler})
	api := app.Group("/api/v1")
	auth_http.SetupAuthRoutes(api, authHandler, cfg)
	workspace_http.SetupWorkspaceRoutes(api, wsHandler, cfg, fgaClient, conn.Redis)
	mood_http.SetupMoodRoutes(api, moodHandler, cfg, fgaClient, conn.Redis, conn.DB)
	users_http.SetupUserRoutes(api, userHandler, cfg, conn.Redis)
	resource_http.SetupResourceRoutes(api, resHandler, cfg, fgaClient, conn.Redis, conn.DB)
	payment_http.SetupPaymentRoutes(api, paymentHandler, cfg, conn.Redis)
	plan_http.SetupPlanRoutes(api, planHandler, cfg)

	return &E2ESetup{
		App:   app,
		DB:    queries,
		Redis: conn.Redis,
		Kafka: producer,
		FGA:   fgaClient,
		Cfg:   cfg,
	}
}

// ---------------- HTTP helpers ----------------

func newReq(method, url string, body []byte, token string) *http.Request {
	req := httptest.NewRequest(method, url, bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	return req
}

func doJSON[T any](t *testing.T, app *fiber.App, method, url string, body any, token string) (*http.Response, *dto.Response[T]) {
	t.Helper()
	var buf []byte
	if body != nil {
		var err error
		buf, err = json.Marshal(body)
		require.NoError(t, err)
	}
	resp, err := app.Test(newReq(method, url, buf, token), -1)
	require.NoError(t, err)
	var out dto.Response[T]
	_ = json.NewDecoder(resp.Body).Decode(&out)
	return resp, &out
}

// OTP signup + verify -> returns AuthResponse (tokens + user)
func signUpAndVerify(t *testing.T, ctx context.Context, s *E2ESetup, email, name string, isAdmin bool) *auth_dto.AuthResponse {
	t.Helper()
	_, _ = doJSON[struct{}](t, s.App, "POST", "/api/v1/auth/admin/signup", auth_dto.SignUpRequest{
		Email: email, Name: name, PreferredName: name, IsAdmin: isAdmin,
	}, "")

	otp, err := s.Redis.Get(ctx, fmt.Sprintf("AUTH:OTP:%s", email)).Result()
	require.NoError(t, err, "OTP should be in Redis after signup")

	_, res := doJSON[auth_dto.AuthResponse](t, s.App, "POST", "/api/v1/auth/verify", auth_dto.VerifyRequest{
		Email: email, OTP: otp,
	}, "")
	require.NotNil(t, res.Data, "verify should return auth tokens")
	return res.Data
}

// ---------------- The Journey ----------------

func TestE2E_FullJourney(t *testing.T) {
	ctx := context.Background()
	s := newE2EApp(ctx, t)

	ts := time.Now().UnixNano()
	adminEmail := fmt.Sprintf("admin_%d@e2e.test", ts)
	memberEmail := fmt.Sprintf("member_%d@e2e.test", ts)
	wsSlug := fmt.Sprintf("e2e-ws-%d", ts)

	// state shared across phases
	var (
		adminToken, memberToken string
		adminID, memberID       string
		workspaceID             string
		planID                  int32
		subID                   int32
		orderID                 string
	)

	// ---------- Phase 1: Auth ----------
	t.Run("phase-1/auth/admin signup + verify", func(t *testing.T) {
		auth := signUpAndVerify(t, ctx, s, adminEmail, "Admin", true)
		require.NotEmpty(t, auth.AccessToken)
		require.NotEmpty(t, auth.RefreshToken)
		require.Equal(t, adminEmail, auth.User.Email)
		adminToken = auth.AccessToken
		adminID = auth.User.ID
	})

	t.Run("phase-1/auth/member signup + verify", func(t *testing.T) {
		auth := signUpAndVerify(t, ctx, s, memberEmail, "Member", false)
		memberToken = auth.AccessToken
		memberID = auth.User.ID
	})

	t.Run("phase-1/auth/whoami", func(t *testing.T) {
		resp, res := doJSON[auth_dto.UserProfile](t, s.App, "GET", "/api/v1/auth/whoami", nil, adminToken)
		require.Equal(t, http.StatusOK, resp.StatusCode)
		require.True(t, res.Successfully)
		require.Equal(t, adminEmail, res.Data.Email)
	})

	t.Run("phase-1/auth/unauthenticated whoami fails", func(t *testing.T) {
		resp, _ := doJSON[auth_dto.UserProfile](t, s.App, "GET", "/api/v1/auth/whoami", nil, "")
		require.Equal(t, http.StatusUnauthorized, resp.StatusCode)
	})

	// ---------- Phase 2: Workspace ----------
	t.Run("phase-2/workspace/admin creates workspace", func(t *testing.T) {
		resp, res := doJSON[workspace_dto.WorkspaceResponse](t, s.App, "POST", "/api/v1/workspaces", workspace_dto.CreateWorkspaceRequest{
			Name:        "E2E Workspace",
			Slug:        wsSlug,
			Description: "end to end test workspace",
		}, adminToken)
		require.Equal(t, http.StatusCreated, resp.StatusCode, "workspace create should be 201")
		require.NotNil(t, res.Data)
		workspaceID = res.Data.ID
		require.NotEmpty(t, workspaceID)
	})

	t.Run("phase-2/workspace/admin invites member", func(t *testing.T) {
		resp, _ := doJSON[any](t, s.App, "POST", fmt.Sprintf("/api/v1/workspaces/%s/members", workspaceID), workspace_dto.InviteMembersRequest{
			Emails: []string{memberEmail},
		}, adminToken)
		require.True(t, resp.StatusCode >= 200 && resp.StatusCode < 300, "invite should succeed, got %d", resp.StatusCode)
	})

	t.Run("phase-2/workspace/member sees pending invitation", func(t *testing.T) {
		resp, res := doJSON[[]workspace_dto.InvitationResponse](t, s.App, "GET", "/api/v1/workspaces/invitations", nil, memberToken)
		require.Equal(t, http.StatusOK, resp.StatusCode)
		require.NotNil(t, res.Data)
		require.GreaterOrEqual(t, len(*res.Data), 1, "member should see at least one invitation")
	})

	t.Run("phase-2/workspace/member accepts invitation", func(t *testing.T) {
		resp, _ := doJSON[any](t, s.App, "POST",
			fmt.Sprintf("/api/v1/workspaces/%s/invitations/accept", workspaceID), nil, memberToken)
		require.True(t, resp.StatusCode >= 200 && resp.StatusCode < 300, "accept invitation status %d", resp.StatusCode)
	})

	t.Run("phase-2/workspace/member can view details (FGA can_view)", func(t *testing.T) {
		resp, res := doJSON[workspace_dto.WorkspaceResponse](t, s.App, "GET",
			fmt.Sprintf("/api/v1/workspaces/%s", workspaceID), nil, memberToken)
		require.Equal(t, http.StatusOK, resp.StatusCode)
		require.True(t, res.Successfully)
	})

	// ---------- Phase 3: Subscription gate — mood must be BLOCKED without active sub ----------
	t.Run("phase-3/gate/mood submit blocked without subscription", func(t *testing.T) {
		resp, _ := doJSON[mood_dto.MoodResponse](t, s.App, "POST",
			fmt.Sprintf("/api/v1/workspaces/%s/mood", workspaceID),
			mood_dto.SubmitMoodRequest{X: 4, Y: 5}, memberToken)
		require.Equal(t, http.StatusForbidden, resp.StatusCode,
			"mood submit must 403 before subscription is active")
	})

	t.Run("phase-3/gate/resource create blocked without subscription", func(t *testing.T) {
		wsUUID, _ := uuid.Parse(workspaceID)
		resp, _ := doJSON[resource_dto.ResourceResponse](t, s.App, "POST", "/api/v1/resources",
			resource_dto.CreateResourceRequest{
				WorkspaceID: wsUUID,
				Name:        "early-resource",
				Type:        "document",
			}, memberToken)
		require.Equal(t, http.StatusForbidden, resp.StatusCode,
			"resource create must 403 before subscription is active")
	})

	// ---------- Phase 4: Plan + Subscription ----------
	t.Run("phase-4/plan/create via DB", func(t *testing.T) {
		// Plan creation is an admin/ops concern; seed directly in DB like existing tests.
		plan, err := s.DB.CreatePlan(ctx, sqlc.CreatePlanParams{
			Name:         "E2E Plan",
			AmountPaise:  9900,
			BillingCycle: "monthly",
			Currency:     "INR",
			IsActive:     true,
		})
		require.NoError(t, err)
		planID = plan.ID
	})

	t.Run("phase-4/plan/list via HTTP", func(t *testing.T) {
		resp, _ := doJSON[any](t, s.App, "GET", "/api/v1/plans", nil, adminToken)
		require.Equal(t, http.StatusOK, resp.StatusCode)
	})

	t.Run("phase-4/subscription/admin creates subscription", func(t *testing.T) {
		wsUUID, _ := uuid.Parse(workspaceID)
		resp, res := doJSON[payment_dto.SubscriptionResponse](t, s.App, "POST", "/api/v1/subscriptions", payment_dto.CreateSubscriptionRequest{
			WorkspaceID: wsUUID,
			PlanID:      int64(planID),
			MaxUsers:    5,
		}, adminToken)
		require.Equal(t, http.StatusCreated, resp.StatusCode, "create sub status=%d msg=%s", resp.StatusCode, res.Message)
		require.True(t, res.Successfully, res.Message)
		require.NotNil(t, res.Data)
		assert.Equal(t, "created", res.Data.Status)
		assert.NotNil(t, res.Data.RzpOrderID)
		subID = res.Data.ID
		orderID = *res.Data.RzpOrderID
	})

	t.Run("phase-4/subscription/status is not verified yet", func(t *testing.T) {
		resp, res := doJSON[payment_dto.SubscriptionStatusResponse](t, s.App, "GET",
			fmt.Sprintf("/api/v1/subscriptions/%d/status", subID), nil, adminToken)
		require.Equal(t, http.StatusOK, resp.StatusCode)
		assert.Equal(t, "created", res.Data.Status)
		assert.False(t, res.Data.IsVerified)
	})

	t.Run("phase-4/subscription/verify payment + activate", func(t *testing.T) {
		// nil Razorpay client in setup => HMAC check skipped, dummy values accepted.
		resp, res := doJSON[payment_dto.SubscriptionResponse](t, s.App, "POST",
			fmt.Sprintf("/api/v1/subscriptions/%d/verify", subID),
			payment_dto.VerifyPaymentRequest{
				SubscriptionID: int64(subID),
				RzpOrderID:     orderID,
				RzpPaymentID:   "pay_e2e_dummy",
				RzpSignature:   "dummy_sig",
			}, adminToken)
		require.Equal(t, http.StatusOK, resp.StatusCode, "verify failed: %s", res.Message)
		require.True(t, res.Successfully)
		assert.Equal(t, "active", res.Data.Status)
		// amount_paid = plan.amount_paise (9900) * max_users (5) = 49500
		assert.Equal(t, int32(49500), res.Data.AmountPaid)
	})

	t.Run("phase-4/subscription/owner check on GetByID", func(t *testing.T) {
		// member is NOT the subscription owner -> 403
		resp, _ := doJSON[payment_dto.SubscriptionResponse](t, s.App, "GET",
			fmt.Sprintf("/api/v1/subscriptions/%d", subID), nil, memberToken)
		require.Equal(t, http.StatusForbidden, resp.StatusCode)
	})

	t.Run("phase-4/subscription/get my subscriptions (admin)", func(t *testing.T) {
		resp, res := doJSON[[]payment_dto.SubscriptionResponse](t, s.App, "GET",
			"/api/v1/subscriptions/me", nil, adminToken)
		require.Equal(t, http.StatusOK, resp.StatusCode)
		require.NotNil(t, res.Data)
		assert.GreaterOrEqual(t, len(*res.Data), 1)
	})

	// ---------- Phase 5: Mood (now allowed) ----------
	t.Run("phase-5/mood/member submits mood", func(t *testing.T) {
		resp, res := doJSON[mood_dto.MoodResponse](t, s.App, "POST",
			fmt.Sprintf("/api/v1/workspaces/%s/mood", workspaceID),
			mood_dto.SubmitMoodRequest{X: 4, Y: 5}, memberToken)
		require.Equal(t, http.StatusOK, resp.StatusCode, "mood submit must succeed with active sub")
		require.True(t, res.Successfully)
		require.NotNil(t, res.Data)
		assert.Equal(t, "pleasant high", res.Data.MoodName)
	})

	t.Run("phase-5/mood/member views own history", func(t *testing.T) {
		resp, res := doJSON[[]mood_dto.MoodResponse](t, s.App, "GET",
			fmt.Sprintf("/api/v1/workspaces/%s/mood/me", workspaceID), nil, memberToken)
		require.Equal(t, http.StatusOK, resp.StatusCode)
		require.NotNil(t, res.Data)
		assert.GreaterOrEqual(t, len(*res.Data), 1)
	})

	t.Run("phase-5/mood/member forbidden from analysis", func(t *testing.T) {
		resp, _ := doJSON[mood_dto.MoodAnalysis](t, s.App, "GET",
			fmt.Sprintf("/api/v1/workspaces/%s/mood/analysis?days=7", workspaceID), nil, memberToken)
		require.Equal(t, http.StatusForbidden, resp.StatusCode,
			"member should not see analysis (admin/can_view_analysis only)")
	})

	t.Run("phase-5/mood/admin views weekly analysis", func(t *testing.T) {
		resp, res := doJSON[mood_dto.MoodAnalysis](t, s.App, "GET",
			fmt.Sprintf("/api/v1/workspaces/%s/mood/analysis?days=7", workspaceID), nil, adminToken)
		require.Equal(t, http.StatusOK, resp.StatusCode)
		require.NotNil(t, res.Data)
		assert.GreaterOrEqual(t, res.Data.TotalEntries, int64(1))
	})

	// ---------- Phase 6: Resource ----------
	t.Run("phase-6/resource/member creates resource", func(t *testing.T) {
		wsUUID, _ := uuid.Parse(workspaceID)
		resp, res := doJSON[resource_dto.ResourceResponse](t, s.App, "POST", "/api/v1/resources",
			resource_dto.CreateResourceRequest{
				WorkspaceID: wsUUID,
				Name:        "Team Handbook",
				Description: "e2e test resource",
				URL:         "https://example.com/handbook",
				Type:        "document",
			}, memberToken)
		require.Equal(t, http.StatusCreated, resp.StatusCode, "resource create failed: %s", res.Message)
		require.NotNil(t, res.Data)
		assert.Equal(t, "Team Handbook", res.Data.Name)
	})

	t.Run("phase-6/resource/member lists workspace resources", func(t *testing.T) {
		resp, res := doJSON[[]resource_dto.ResourceResponse](t, s.App, "GET",
			fmt.Sprintf("/api/v1/resources?workspace_id=%s", workspaceID), nil, memberToken)
		require.Equal(t, http.StatusOK, resp.StatusCode)
		require.NotNil(t, res.Data)
		assert.GreaterOrEqual(t, len(*res.Data), 1)
	})

	// ---------- Phase 7: User profile ----------
	t.Run("phase-7/profile/get", func(t *testing.T) {
		resp, res := doJSON[users_dto.ProfileResponse](t, s.App, "GET", "/api/v1/profile", nil, adminToken)
		require.Equal(t, http.StatusOK, resp.StatusCode)
		require.NotNil(t, res.Data)
		assert.Equal(t, adminID, res.Data.ID)
	})

	t.Run("phase-7/profile/update bio", func(t *testing.T) {
		resp, res := doJSON[users_dto.ProfileResponse](t, s.App, "PATCH", "/api/v1/profile",
			users_dto.UpdateProfileRequest{Bio: "e2e-updated-bio"}, adminToken)
		require.Equal(t, http.StatusOK, resp.StatusCode, "profile update: %s", res.Message)
		require.NotNil(t, res.Data)
		assert.Equal(t, "e2e-updated-bio", res.Data.Bio)
	})

	t.Run("phase-7/profile/avatar get upload url", func(t *testing.T) {
		resp, res := doJSON[users_dto.UploadURLResponse](t, s.App, "POST", "/api/v1/profile/avatar/upload-url", nil, adminToken)
		require.Equal(t, http.StatusOK, resp.StatusCode)
		require.NotEmpty(t, res.Data.UploadURL)
		require.NotEmpty(t, res.Data.Key)
		require.Greater(t, res.Data.ExpiresIn, 0)
	})

	t.Run("phase-7/profile/avatar upload confirm flow", func(t *testing.T) {
		// Step 1: get presigned URL
		_, urlRes := doJSON[users_dto.UploadURLResponse](t, s.App, "POST", "/api/v1/profile/avatar/upload-url", nil, adminToken)
		require.NotEmpty(t, urlRes.Data.UploadURL, "upload URL must not be empty")
		require.NotEmpty(t, urlRes.Data.Key)

		// Step 2: PUT a fake PNG to the presigned URL (hits MinIO directly)
		fakeImage := bytes.Repeat([]byte{0x89, 0x50, 0x4E, 0x47}, 16)
		uploadReq, err := http.NewRequestWithContext(ctx, http.MethodPut, urlRes.Data.UploadURL, bytes.NewReader(fakeImage))
		require.NoError(t, err)
		uploadReq.Header.Set("Content-Type", "image/png")
		uploadResp, err := http.DefaultClient.Do(uploadReq)
		require.NoError(t, err)
		defer uploadResp.Body.Close()
		require.Equal(t, http.StatusOK, uploadResp.StatusCode, "MinIO PUT must succeed")

		// Step 3: confirm the upload
		resp, res := doJSON[users_dto.ProfileResponse](t, s.App, "POST", "/api/v1/profile/avatar/confirm",
			users_dto.ConfirmUploadRequest{Key: urlRes.Data.Key}, adminToken)
		require.Equal(t, http.StatusOK, resp.StatusCode, "confirm failed: %s", res.Message)
		require.NotEmpty(t, res.Data.AvatarURL, "avatar_url must be set after confirm")

		// Step 4: avatar URL persisted in profile
		profileResp, profileRes := doJSON[users_dto.ProfileResponse](t, s.App, "GET", "/api/v1/profile", nil, adminToken)
		require.Equal(t, http.StatusOK, profileResp.StatusCode)
		require.NotEmpty(t, profileRes.Data.AvatarURL, "avatar_url must appear in GET /profile")
	})

	// ---------- Phase 8: Cancel subscription -> mood must be blocked again ----------
	t.Run("phase-8/cancel/non-owner forbidden", func(t *testing.T) {
		resp, _ := doJSON[payment_dto.SubscriptionResponse](t, s.App, "POST",
			fmt.Sprintf("/api/v1/subscriptions/%d/cancel", subID), nil, memberToken)
		require.Equal(t, http.StatusForbidden, resp.StatusCode,
			"non-owner (member) must not cancel subscription")
	})

	t.Run("phase-8/cancel/owner cancels subscription", func(t *testing.T) {
		resp, res := doJSON[payment_dto.SubscriptionResponse](t, s.App, "POST",
			fmt.Sprintf("/api/v1/subscriptions/%d/cancel", subID), nil, adminToken)
		require.Equal(t, http.StatusOK, resp.StatusCode, "cancel failed: %s", res.Message)
		assert.Equal(t, "cancelled", res.Data.Status)
	})

	t.Run("phase-8/mood submit blocked after cancellation", func(t *testing.T) {
		resp, _ := doJSON[mood_dto.MoodResponse](t, s.App, "POST",
			fmt.Sprintf("/api/v1/workspaces/%s/mood", workspaceID),
			mood_dto.SubmitMoodRequest{X: 3, Y: 3}, memberToken)
		require.Equal(t, http.StatusForbidden, resp.StatusCode,
			"mood submit must 403 once the subscription is cancelled")
	})

	// ---------- Phase 9: Logout ----------
	t.Run("phase-9/auth/admin logout", func(t *testing.T) {
		// fresh refresh token via signin -> verify
		_, _ = doJSON[any](t, s.App, "POST", "/api/v1/auth/admin/signin",
			auth_dto.SignInRequest{Email: adminEmail}, "")
		otp, err := s.Redis.Get(ctx, fmt.Sprintf("AUTH:OTP:%s", adminEmail)).Result()
		require.NoError(t, err)
		_, verifyRes := doJSON[auth_dto.AuthResponse](t, s.App, "POST", "/api/v1/auth/verify",
			auth_dto.VerifyRequest{Email: adminEmail, OTP: otp}, "")
		require.NotNil(t, verifyRes.Data)

		resp, res := doJSON[any](t, s.App, "POST", "/api/v1/auth/logout",
			auth_dto.LogoutRequest{RefreshToken: verifyRes.Data.RefreshToken}, "")
		require.Equal(t, http.StatusOK, resp.StatusCode, "logout failed: %s", res.Message)
		require.True(t, res.Successfully)
	})

	// keep vars alive so the linter doesn't prune them if a phase is commented out
	_ = memberID
}
