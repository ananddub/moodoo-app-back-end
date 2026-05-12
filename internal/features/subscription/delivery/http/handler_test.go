package payment_http_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"moodo/internal/infrastructure"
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
	payment_http "moodo/internal/features/subscription/delivery/http"
	payment_repository "moodo/internal/features/subscription/repository"
	payment_service "moodo/internal/features/subscription/service"
	workspace_http "moodo/internal/features/workspace/delivery/http"
	workspace_dto "moodo/internal/features/workspace/dto"
	workspace_repository "moodo/internal/features/workspace/repository"
	workspace_service "moodo/internal/features/workspace/service"
	"moodo/internal/testing/containers"

	"github.com/IBM/sarama"
	"github.com/gofiber/fiber/v2"
	"moodo/internal/api/handler"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/openfga/go-sdk/client"
	"github.com/razorpay/razorpay-go"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
)

type TestSetup struct {
	App            *fiber.App
	AuthService    auth_service.AuthService
	WsService      workspace_service.WorkspaceService
	PaymentService payment_service.PaymentService
	Redis          *redis.Client
	DB             *sqlc.Queries
	Kafka          sarama.SyncProducer
	FgaClient      *client.OpenFgaClient
	RZP            *razorpay.Client
}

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
	paymentRepo := payment_repository.NewPaymentRepository(queries, connections.DB)

	host, _ := container.Redpanda.KafkaSeedBroker(ctx)
	scfg := sarama.NewConfig()
	scfg.Version = sarama.V3_5_0_0
	scfg.Producer.Return.Successes = true
	producer, _ := sarama.NewSyncProducer([]string{host}, scfg)

	cfg := config.LoadTest()

	authSvc := auth_service.NewAuthService(authRepo, producer, connections.Redis, cfg)
	wsSvc := workspace_service.NewWorkspaceService(wsRepo, authRepo, producer, "http://localhost:3000")
	paymentSvc := payment_service.NewPaymentService(paymentRepo, nil, nil, connections.Redis)

	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	authHandler := auth_http.NewAuthHandler(authSvc, logger)
	wsHandler := workspace_http.NewWorkspaceHandler(wsSvc, logger)
	paymentHandler := payment_http.NewPaymentHandler(paymentSvc, logger, cfg.JWT.Secret)

	app := fiber.New(fiber.Config{ErrorHandler: handler.AppErrorHandler})
	api := app.Group("/api/v1")
	cfg.Rate = config.RateConfig{Limit: config.RateLimitConfig{Requests: 100, Window: time.Minute}}

	auth_http.SetupAuthRoutes(api, authHandler, cfg)
	workspace_http.SetupWorkspaceRoutes(api, wsHandler, cfg, fgaClient, connections.Redis)
	payment_http.SetupPaymentRoutes(api, paymentHandler, cfg, connections.Redis)

	rzp := infrastructure.NewRazorpay(&cfg.Razorpay)
	return &TestSetup{
		App:            app,
		AuthService:    *authSvc,
		WsService:      *wsSvc,
		PaymentService: paymentSvc,
		Redis:          connections.Redis,
		DB:             queries,
		Kafka:          producer,
		FgaClient:      fgaClient,
		RZP:            rzp,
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
		Description: "Test workspace for payment testing",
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

	// 3. Create Member user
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

	// 5. Member accepts invitation
	setup.App.Test(createRequest("POST", fmt.Sprintf("/api/v1/workspaces/%s/invitations/accept", workspaceID), nil, memberAuth.AccessToken))

	return &WorkspaceTestData{
		AdminID:     adminAuth.User.ID,
		AdminToken:  adminAuth.AccessToken,
		MemberID:    memberAuth.User.ID,
		MemberToken: memberAuth.AccessToken,
		WorkspaceID: workspaceID,
	}
}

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

func createRequest(method, url string, body []byte, token string) *http.Request {
	req := httptest.NewRequest(method, url, bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	return req
}
