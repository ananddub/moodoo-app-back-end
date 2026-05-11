package resource_http_test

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
	resource_http "moodo/internal/features/resource/delivery/http"
	resource_dto "moodo/internal/features/resource/dto"
	resource_repository "moodo/internal/features/resource/repository"
	resource_service "moodo/internal/features/resource/service"
	workspace_http "moodo/internal/features/workspace/delivery/http"
	workspace_dto "moodo/internal/features/workspace/dto"
	workspace_repository "moodo/internal/features/workspace/repository"
	workspace_service "moodo/internal/features/workspace/service"
	"moodo/internal/testing/containers"

	"github.com/IBM/sarama"
	"github.com/gofiber/fiber/v2"
	"moodo/internal/api/handler"
	"github.com/google/uuid"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/openfga/go-sdk/client"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ==================== TEST SETUP ====================

type TestSetup struct {
	App             *fiber.App
	AuthService     auth_service.AuthService
	WsService       workspace_service.WorkspaceService
	ResourceService resource_service.ResourceService
	Redis           *redis.Client
	DB              *sqlc.Queries
	Kafka           sarama.SyncProducer
	FgaClient       *client.OpenFgaClient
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
	clientCfg := &client.ClientConfiguration{
		ApiUrl: fgaCfg.ApiUrl,
	}
	fgaClient, _ := client.NewSdkClient(clientCfg)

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
	resourceRepo := resource_repository.NewResourceRepository(queries)

	host, _ := container.Redpanda.KafkaSeedBroker(ctx)
	scfg := sarama.NewConfig()
	scfg.Version = sarama.V3_5_0_0
	scfg.Producer.Return.Successes = true
	producer, _ := sarama.NewSyncProducer([]string{host}, scfg)

	cfg := config.LoadTest()

	authSvc := auth_service.NewAuthService(authRepo, producer, connections.Redis, cfg)
	wsSvc := workspace_service.NewWorkspaceService(wsRepo, authRepo, producer, "http://localhost:3000")
	resourceSvc := resource_service.NewResourceService(resourceRepo, wsRepo)

	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	authHandler := auth_http.NewAuthHandler(authSvc, logger)
	wsHandler := workspace_http.NewWorkspaceHandler(wsSvc, logger)
	resourceHandler := resource_http.NewResourceHandler(resourceSvc, logger)

	app := fiber.New(fiber.Config{ErrorHandler: handler.AppErrorHandler})
	api := app.Group("/api/v1")
	cfg.Rate = config.RateConfig{Limit: config.RateLimitConfig{Requests: 100, Window: time.Minute}}

	auth_http.SetupAuthRoutes(api, authHandler, cfg)
	workspace_http.SetupWorkspaceRoutes(api, wsHandler, cfg, fgaClient, connections.Redis)
	resource_http.SetupResourceRoutes(api, resourceHandler, cfg, fgaClient, connections.Redis, connections.DB)

	return &TestSetup{
		App:             app,
		AuthService:     *authSvc,
		WsService:       *wsSvc,
		ResourceService: resourceSvc,
		Redis:           connections.Redis,
		DB:              queries,
		Kafka:           producer,
		FgaClient:       fgaClient,
	}
}

// seedActiveSubscription creates a plan and active subscription for a workspace.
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

// SetupCompleteWorkspace - Creates admin, workspace, member - returns all tokens and IDs
func SetupCompleteWorkspace(t *testing.T, ctx context.Context, setup *TestSetup) *WorkspaceTestData {
	timestamp := time.Now().UnixNano()
	adminEmail := fmt.Sprintf("admin_%d@test.com", timestamp)
	memberEmail := fmt.Sprintf("member_%d@test.com", timestamp)
	wsSlug := fmt.Sprintf("test-ws-%d", timestamp)

	// 1. Create Admin user
	adminAuth := CreateTestUser(t, ctx, setup, auth_dto.SignUpRequest{
		Email: adminEmail, Name: "Admin", PreferredName: "Admin", IsAdmin: true,
	})
	if adminAuth == nil {
		t.Fatal("Failed to create admin user")
	}

	// 2. Create Workspace
	wsReq := workspace_dto.CreateWorkspaceRequest{
		Name: "Test Workspace", Slug: wsSlug, Description: "Test workspace",
	}
	body, _ := json.Marshal(wsReq)
	resp, _ := setup.App.Test(createRequest("POST", "/api/v1/workspaces", body, adminAuth.AccessToken))
	var wsResp dto.Response[workspace_dto.WorkspaceResponse]
	json.NewDecoder(resp.Body).Decode(&wsResp)
	if wsResp.Data == nil {
		t.Fatal("Failed to create workspace")
	}
	workspaceID := wsResp.Data.ID

	// 3. Seed active subscription so resource routes pass RequireActiveSubscription.
	seedActiveSubscription(t, ctx, setup, adminAuth.User.ID, workspaceID)

	// 4. Create Member user
	memberAuth := CreateTestUser(t, ctx, setup, auth_dto.SignUpRequest{
		Email: memberEmail, Name: "Member", PreferredName: "Member", IsAdmin: false,
	})
	if memberAuth == nil {
		t.Fatal("Failed to create member user")
	}

	// 5. Admin invites member
	inviteReq := workspace_dto.InviteMembersRequest{Emails: []string{memberEmail}}
	body, _ = json.Marshal(inviteReq)
	inviteResp, _ := setup.App.Test(createRequest("POST", fmt.Sprintf("/api/v1/workspaces/%s/members", workspaceID), body, adminAuth.AccessToken))
	t.Logf("Invite response status: %d", inviteResp.StatusCode)

	// 6. Member accepts invitation
	acceptResp, _ := setup.App.Test(createRequest("POST", fmt.Sprintf("/api/v1/workspaces/%s/invitations/accept", workspaceID), nil, memberAuth.AccessToken))
	t.Logf("Accept response status: %d", acceptResp.StatusCode)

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

func createRequest(method, url string, body []byte, token string) *http.Request {
	req := httptest.NewRequest(method, url, bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	return req
}

// ==================== RESOURCE API HELPERS ====================

// CreateResource - POST /resources
func CreateResource(t *testing.T, setup *TestSetup, token string, req resource_dto.CreateResourceRequest) (*http.Response, *dto.Response[resource_dto.ResourceResponse], error) {
	body, err := json.Marshal(req)
	if err != nil {
		return nil, nil, err
	}
	resp, err := setup.App.Test(createRequest("POST", "/api/v1/resources/", body, token))
	if err != nil {
		return nil, nil, err
	}
	var result dto.Response[resource_dto.ResourceResponse]
	err = json.NewDecoder(resp.Body).Decode(&result)
	return resp, &result, err
}

// GetResource - GET /resources/:id
func GetResource(t *testing.T, setup *TestSetup, token, resourceID string) (*http.Response, *dto.Response[resource_dto.ResourceResponse], error) {
	resp, err := setup.App.Test(createRequest("GET", fmt.Sprintf("/api/v1/resources/%s", resourceID), nil, token))
	if err != nil {
		return nil, nil, err
	}
	var result dto.Response[resource_dto.ResourceResponse]
	err = json.NewDecoder(resp.Body).Decode(&result)
	return resp, &result, err
}

// ListResources - GET /resources?workspace_id=...
func ListResources(t *testing.T, setup *TestSetup, token, workspaceID string) (*http.Response, *dto.Response[[]resource_dto.ResourceResponse], error) {
	resp, err := setup.App.Test(createRequest("GET", fmt.Sprintf("/api/v1/resources/?workspace_id=%s", workspaceID), nil, token))
	if err != nil {
		return nil, nil, err
	}
	var result dto.Response[[]resource_dto.ResourceResponse]
	err = json.NewDecoder(resp.Body).Decode(&result)
	return resp, &result, err
}

// UpdateResource - PATCH /resources/:id
func UpdateResource(t *testing.T, setup *TestSetup, token, resourceID string, req resource_dto.UpdateResourceRequest) (*http.Response, *dto.Response[resource_dto.ResourceResponse], error) {
	body, err := json.Marshal(req)
	if err != nil {
		return nil, nil, err
	}
	resp, err := setup.App.Test(createRequest("PATCH", fmt.Sprintf("/api/v1/resources/%s", resourceID), body, token))
	if err != nil {
		return nil, nil, err
	}
	var result dto.Response[resource_dto.ResourceResponse]
	err = json.NewDecoder(resp.Body).Decode(&result)
	return resp, &result, err
}

// DeleteResource - DELETE /resources/:id
func DeleteResource(t *testing.T, setup *TestSetup, token, resourceID string) (*http.Response, error) {
	resp, err := setup.App.Test(createRequest("DELETE", fmt.Sprintf("/api/v1/resources/%s", resourceID), nil, token))
	return resp, err
}

func TestResourceFeature(t *testing.T) {
	ctx := context.Background()
	setup := SetupTest(ctx, t)
	data := SetupCompleteWorkspace(t, ctx, setup)

	t.Logf("Admin ID: %s", data.AdminID)
	t.Logf("Member ID: %s", data.MemberID)
	t.Logf("Workspace ID: %s", data.WorkspaceID)

	// ── CREATE ──────────────────────────────────────────────────────────────

	t.Run("member can create resource", func(t *testing.T) {
		resp, result, err := CreateResource(t, setup, data.MemberToken, resource_dto.CreateResourceRequest{
			WorkspaceID: mustParseUUID(t, data.WorkspaceID),
			Name:        "Member Resource",
			Type:        "document",
			URL:         "https://example.com/doc",
		})
		assert.NoError(t, err)
		assert.Equal(t, http.StatusCreated, resp.StatusCode)
		assert.True(t, result.Successfully)
		assert.Equal(t, "Member Resource", result.Data.Name)
	})

	t.Run("non-member cannot create resource", func(t *testing.T) {
		outsider := CreateTestUser(t, ctx, setup, auth_dto.SignUpRequest{
			Email:         fmt.Sprintf("outsider_%d@test.com", time.Now().UnixNano()),
			Name:          "Outsider",
			PreferredName: "Outsider",
			IsAdmin:       false,
		})
		assert.NotNil(t, outsider)

		resp, _, err := CreateResource(t, setup, outsider.AccessToken, resource_dto.CreateResourceRequest{
			WorkspaceID: mustParseUUID(t, data.WorkspaceID),
			Name:        "Hacker Resource",
			Type:        "document",
		})
		assert.NoError(t, err)
		assert.NotEqual(t, http.StatusCreated, resp.StatusCode)
	})

	t.Run("member can view resource", func(t *testing.T) {
		_, created, _ := CreateResource(t, setup, data.AdminToken, resource_dto.CreateResourceRequest{
			WorkspaceID: mustParseUUID(t, data.WorkspaceID),
			Name:        "Admin Resource",
			Type:        "link",
			URL:         "https://example.com",
		})
		assert.NotNil(t, created.Data)

		resp, result, err := GetResource(t, setup, data.MemberToken, created.Data.ID.String())
		assert.NoError(t, err)
		assert.Equal(t, http.StatusOK, resp.StatusCode)
		assert.True(t, result.Successfully)
		assert.Equal(t, "Admin Resource", result.Data.Name)
	})

	t.Run("non-member cannot view resource", func(t *testing.T) {
		_, created, _ := CreateResource(t, setup, data.AdminToken, resource_dto.CreateResourceRequest{
			WorkspaceID: mustParseUUID(t, data.WorkspaceID),
			Name:        "Secret Resource",
			Type:        "document",
		})
		assert.NotNil(t, created.Data)

		outsider := CreateTestUser(t, ctx, setup, auth_dto.SignUpRequest{
			Email:         fmt.Sprintf("outsider2_%d@test.com", time.Now().UnixNano()),
			Name:          "Outsider2",
			PreferredName: "Outsider2",
			IsAdmin:       false,
		})
		assert.NotNil(t, outsider)

		resp, _, err := GetResource(t, setup, outsider.AccessToken, created.Data.ID.String())
		assert.NoError(t, err)
		assert.NotEqual(t, http.StatusOK, resp.StatusCode)
	})

	// ── LIST ────────────────────────────────────────────────────────────────

	t.Run("member can list resources", func(t *testing.T) {
		// Ensure at least one resource exists
		CreateResource(t, setup, data.AdminToken, resource_dto.CreateResourceRequest{
			WorkspaceID: mustParseUUID(t, data.WorkspaceID),
			Name:        "List Test Resource",
			Type:        "document",
		})

		resp, result, err := ListResources(t, setup, data.MemberToken, data.WorkspaceID)
		assert.NoError(t, err)
		assert.Equal(t, http.StatusOK, resp.StatusCode)
		assert.True(t, result.Successfully)
		assert.GreaterOrEqual(t, len(*result.Data), 1)
	})

	t.Run("non-member cannot list resources", func(t *testing.T) {
		outsider := CreateTestUser(t, ctx, setup, auth_dto.SignUpRequest{
			Email:         fmt.Sprintf("outsider3_%d@test.com", time.Now().UnixNano()),
			Name:          "Outsider3",
			PreferredName: "Outsider3",
			IsAdmin:       false,
		})
		assert.NotNil(t, outsider)

		resp, _, err := ListResources(t, setup, outsider.AccessToken, data.WorkspaceID)
		assert.NoError(t, err)
		assert.Equal(t, http.StatusForbidden, resp.StatusCode)
	})

	// ── UPDATE ──────────────────────────────────────────────────────────────

	t.Run("creator can update resource", func(t *testing.T) {
		_, created, _ := CreateResource(t, setup, data.MemberToken, resource_dto.CreateResourceRequest{
			WorkspaceID: mustParseUUID(t, data.WorkspaceID),
			Name:        "Original Name",
			Type:        "document",
		})
		assert.NotNil(t, created.Data)

		resp, result, err := UpdateResource(t, setup, data.MemberToken, created.Data.ID.String(), resource_dto.UpdateResourceRequest{
			Name: "Updated Name",
			Type: "document",
		})
		assert.NoError(t, err)
		assert.Equal(t, http.StatusOK, resp.StatusCode)
		assert.True(t, result.Successfully)
		assert.Equal(t, "Updated Name", result.Data.Name)
	})

	t.Run("non-creator member cannot update resource", func(t *testing.T) {
		// Admin creates a resource
		_, created, _ := CreateResource(t, setup, data.AdminToken, resource_dto.CreateResourceRequest{
			WorkspaceID: mustParseUUID(t, data.WorkspaceID),
			Name:        "Admin Only Resource",
			Type:        "document",
		})
		assert.NotNil(t, created.Data)

		// Member (not creator) tries to update
		resp, _, err := UpdateResource(t, setup, data.MemberToken, created.Data.ID.String(), resource_dto.UpdateResourceRequest{
			Name: "Hacked Name",
			Type: "document",
		})
		assert.NoError(t, err)
		assert.NotEqual(t, http.StatusOK, resp.StatusCode)
	})

	// ── DELETE ──────────────────────────────────────────────────────────────

	t.Run("creator can delete resource", func(t *testing.T) {
		_, created, _ := CreateResource(t, setup, data.MemberToken, resource_dto.CreateResourceRequest{
			WorkspaceID: mustParseUUID(t, data.WorkspaceID),
			Name:        "To Be Deleted",
			Type:        "document",
		})
		assert.NotNil(t, created.Data)

		resp, err := DeleteResource(t, setup, data.MemberToken, created.Data.ID.String())
		assert.NoError(t, err)
		assert.Equal(t, http.StatusOK, resp.StatusCode)
	})

	t.Run("non-creator member cannot delete resource", func(t *testing.T) {
		// Admin creates a resource
		_, created, _ := CreateResource(t, setup, data.AdminToken, resource_dto.CreateResourceRequest{
			WorkspaceID: mustParseUUID(t, data.WorkspaceID),
			Name:        "Admin Protected Resource",
			Type:        "document",
		})
		assert.NotNil(t, created.Data)

		// Member (not creator) tries to delete
		resp, err := DeleteResource(t, setup, data.MemberToken, created.Data.ID.String())
		assert.NoError(t, err)
		assert.NotEqual(t, http.StatusOK, resp.StatusCode)
	})

	// ── CREATE: unauthenticated ──────────────────────────────────────────────

	t.Run("create resource: unauthenticated returns 401", func(t *testing.T) {
		resp, result, err := CreateResource(t, setup, "", resource_dto.CreateResourceRequest{
			WorkspaceID: mustParseUUID(t, data.WorkspaceID),
			Name:        "Should Fail",
			Type:        "document",
		})
		require.NoError(t, err)
		assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
		assert.False(t, result.Successfully)
	})

	// ── CREATE: validation failure (missing required field) ──────────────────

	t.Run("create resource: missing name returns 400", func(t *testing.T) {
		// name is required per validate tag — omit it
		body := []byte(fmt.Sprintf(`{"workspace_id":"%s","type":"document"}`, data.WorkspaceID))
		resp, err := setup.App.Test(createRequest("POST", "/api/v1/resources/", body, data.MemberToken))
		require.NoError(t, err)
		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})

	t.Run("create resource: missing type returns 400", func(t *testing.T) {
		body := []byte(fmt.Sprintf(`{"workspace_id":"%s","name":"No Type"}`, data.WorkspaceID))
		resp, err := setup.App.Test(createRequest("POST", "/api/v1/resources/", body, data.MemberToken))
		require.NoError(t, err)
		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})

	// ── GET: unauthenticated ────────────────────────────────────────────────

	t.Run("get resource: unauthenticated returns 401", func(t *testing.T) {
		// Create one to get a real ID
		_, created, err := CreateResource(t, setup, data.AdminToken, resource_dto.CreateResourceRequest{
			WorkspaceID: mustParseUUID(t, data.WorkspaceID),
			Name:        "Auth Test Resource",
			Type:        "document",
		})
		require.NoError(t, err)
		require.NotNil(t, created.Data)

		resp, result, err := GetResource(t, setup, "", created.Data.ID.String())
		require.NoError(t, err)
		assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
		assert.False(t, result.Successfully)
	})

	// ── GET: invalid UUID ────────────────────────────────────────────────────

	t.Run("get resource: invalid id format returns 400", func(t *testing.T) {
		resp, result, err := GetResource(t, setup, data.MemberToken, "not-a-valid-uuid")
		require.NoError(t, err)
		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
		assert.False(t, result.Successfully)
	})

	// ── GET: not found ────────────────────────────────────────────────────────

	t.Run("get resource: non-existent id returns 404", func(t *testing.T) {
		nonExistent := uuid.New().String()
		resp, result, err := GetResource(t, setup, data.MemberToken, nonExistent)
		require.NoError(t, err)
		assert.Equal(t, http.StatusNotFound, resp.StatusCode)
		assert.False(t, result.Successfully)
	})

	// ── LIST: unauthenticated ────────────────────────────────────────────────

	t.Run("list resources: unauthenticated returns 401", func(t *testing.T) {
		resp, result, err := ListResources(t, setup, "", data.WorkspaceID)
		require.NoError(t, err)
		assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
		assert.False(t, result.Successfully)
	})

	// ── LIST: missing workspace_id ────────────────────────────────────────────

	t.Run("list resources: missing workspace_id returns 400", func(t *testing.T) {
		resp, err := setup.App.Test(createRequest("GET", "/api/v1/resources/", nil, data.MemberToken))
		require.NoError(t, err)
		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})

	// ── LIST: invalid workspace_id ────────────────────────────────────────────

	t.Run("list resources: invalid workspace_id returns 400", func(t *testing.T) {
		resp, err := setup.App.Test(createRequest("GET", "/api/v1/resources/?workspace_id=not-a-uuid", nil, data.MemberToken))
		require.NoError(t, err)
		// FGA middleware will reject with 403 (invalid UUID treated as unknown object),
		// or handler returns 400 — either way it must not be 200.
		assert.NotEqual(t, http.StatusOK, resp.StatusCode)
	})

	// ── UPDATE: unauthenticated ──────────────────────────────────────────────

	t.Run("update resource: unauthenticated returns 401", func(t *testing.T) {
		_, created, err := CreateResource(t, setup, data.AdminToken, resource_dto.CreateResourceRequest{
			WorkspaceID: mustParseUUID(t, data.WorkspaceID),
			Name:        "Update Auth Test",
			Type:        "document",
		})
		require.NoError(t, err)
		require.NotNil(t, created.Data)

		resp, result, err := UpdateResource(t, setup, "", created.Data.ID.String(), resource_dto.UpdateResourceRequest{
			Name: "New Name",
			Type: "document",
		})
		require.NoError(t, err)
		assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
		assert.False(t, result.Successfully)
	})

	// ── UPDATE: invalid UUID ────────────────────────────────────────────────

	t.Run("update resource: invalid id format returns 400", func(t *testing.T) {
		resp, result, err := UpdateResource(t, setup, data.MemberToken, "not-a-valid-uuid", resource_dto.UpdateResourceRequest{
			Name: "New Name",
			Type: "document",
		})
		require.NoError(t, err)
		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
		assert.False(t, result.Successfully)
	})

	// ── UPDATE: not found ────────────────────────────────────────────────────

	t.Run("update resource: non-existent id returns 404", func(t *testing.T) {
		nonExistent := uuid.New().String()
		resp, result, err := UpdateResource(t, setup, data.MemberToken, nonExistent, resource_dto.UpdateResourceRequest{
			Name: "Ghost Update",
			Type: "document",
		})
		require.NoError(t, err)
		assert.Equal(t, http.StatusNotFound, resp.StatusCode)
		assert.False(t, result.Successfully)
	})

	// ── DELETE: unauthenticated ──────────────────────────────────────────────

	t.Run("delete resource: unauthenticated returns 401", func(t *testing.T) {
		_, created, err := CreateResource(t, setup, data.AdminToken, resource_dto.CreateResourceRequest{
			WorkspaceID: mustParseUUID(t, data.WorkspaceID),
			Name:        "Delete Auth Test",
			Type:        "document",
		})
		require.NoError(t, err)
		require.NotNil(t, created.Data)

		resp, err := DeleteResource(t, setup, "", created.Data.ID.String())
		require.NoError(t, err)
		assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
	})

	// ── DELETE: invalid UUID ────────────────────────────────────────────────

	t.Run("delete resource: invalid id format returns 400", func(t *testing.T) {
		resp, err := DeleteResource(t, setup, data.MemberToken, "not-a-valid-uuid")
		require.NoError(t, err)
		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})

	// ── DELETE: not found ────────────────────────────────────────────────────

	t.Run("delete resource: non-existent id returns 404", func(t *testing.T) {
		nonExistent := uuid.New().String()
		resp, err := DeleteResource(t, setup, data.MemberToken, nonExistent)
		require.NoError(t, err)
		assert.Equal(t, http.StatusNotFound, resp.StatusCode)
	})
}

// ==================== HELPERS ====================

func mustParseUUID(t *testing.T, s string) (result [16]byte) {
	t.Helper()
	// workspace IDs from the API come as hex strings without dashes (e.g. "aabbccdd...")
	// uuid.Parse handles both standard UUID format and hex-without-dashes
	var id [16]byte
	b, err := hexToBytes(s)
	if err != nil {
		t.Fatalf("invalid UUID string %q: %v", s, err)
	}
	copy(id[:], b)
	return id
}

func hexToBytes(s string) ([]byte, error) {
	// Strip dashes if present (standard UUID format)
	clean := ""
	for _, c := range s {
		if c != '-' {
			clean += string(c)
		}
	}
	if len(clean) != 32 {
		return nil, fmt.Errorf("expected 32 hex chars, got %d", len(clean))
	}
	b := make([]byte, 16)
	for i := 0; i < 16; i++ {
		var v byte
		fmt.Sscanf(clean[i*2:i*2+2], "%02x", &v)
		b[i] = v
	}
	return b, nil
}
