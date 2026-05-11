package workspace_http_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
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

// ==================== TEST SETUP ====================

type TestSetup struct {
	App         *fiber.App
	AuthService auth_service.AuthService
	WsService   workspace_service.WorkspaceService
	Redis       *redis.Client
	DB          *sqlc.Queries
	Kafka       sarama.SyncProducer
	FgaClient   *client.OpenFgaClient
	Brokers     []string
}

// WorkspaceTestData - all data you need for testing
type WorkspaceTestData struct {
	AdminID       string
	AdminToken    string
	MemberID      string
	MemberToken   string
	WorkspaceID   string
	WorkspaceName string
	WorkspaceSlug string
}

func SetupTest(ctx context.Context, t *testing.T) *TestSetup {
	container := containers.Init(ctx, t)
	connections := containers.SetupTestConnections(ctx, container)

	fgaCfg := containers.NewTestOpenFga(ctx, container.OpenFga)
	clientCgf := &client.ClientConfiguration{
		ApiUrl: fgaCfg.ApiUrl,
	}
	fgaClient, err := client.NewSdkClient(clientCgf)
	if err != nil {
		panic(fmt.Sprintf("failed to create fga client: %v", err))
	}

	createStoreRes, err := fgaClient.CreateStore(ctx).Body(client.ClientCreateStoreRequest{
		Name: "test-store",
	}).Execute()
	if err != nil {
		panic(fmt.Sprintf("failed to create fga store: %v", err))
	}
	storeID := createStoreRes.GetId()
	fgaClient.SetStoreId(storeID)

	modelJSON, err := os.ReadFile("../../../../../fga/model.json")
	if err != nil {
		panic(fmt.Sprintf("failed to read fga model: %v", err))
	}

	var writeAuthModelReq client.ClientWriteAuthorizationModelRequest
	if err := json.Unmarshal(modelJSON, &writeAuthModelReq); err != nil {
		panic(fmt.Sprintf("failed to unmarshal fga model: %v", err))
	}

	_, err = fgaClient.WriteAuthorizationModel(ctx).Body(writeAuthModelReq).Execute()
	if err != nil {
		panic(fmt.Sprintf("failed to write fga model: %v", err))
	}

	authRepo := auth_repository.NewAuthRepository(sqlc.New(connections.DB), connections.Redis)
	wsRepo := workspace_repository.NewWorkspaceRepository(sqlc.New(connections.DB), fgaClient)

	host, _ := container.Redpanda.KafkaSeedBroker(ctx)
	scfg := sarama.NewConfig()
	scfg.Version = sarama.V3_5_0_0
	scfg.Producer.Return.Successes = true
	producer, _ := sarama.NewSyncProducer([]string{host}, scfg)

	cfg := config.LoadTest()

	authSvc := auth_service.NewAuthService(authRepo, producer, connections.Redis, cfg)
	wsSvc := workspace_service.NewWorkspaceService(wsRepo, authRepo, producer, "http://localhost:3000")

	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	authHandler := auth_http.NewAuthHandler(authSvc, logger)
	wsHandler := workspace_http.NewWorkspaceHandler(wsSvc, logger)

	app := fiber.New(fiber.Config{ErrorHandler: handler.AppErrorHandler})
	api := app.Group("/api/v1")
	cfg.Rate = config.RateConfig{Limit: config.RateLimitConfig{Requests: 100, Window: time.Minute}}

	auth_http.SetupAuthRoutes(api, authHandler, cfg)
	workspace_http.SetupWorkspaceRoutes(api, wsHandler, cfg, fgaClient, connections.Redis)

	return &TestSetup{
		App:         app,
		AuthService: *authSvc,
		WsService:   *wsSvc,
		Redis:       connections.Redis,
		DB:          sqlc.New(connections.DB),
		Kafka:       producer,
		FgaClient:   fgaClient,
		Brokers:     []string{host},
	}
}

// SetupCompleteWorkspace - Creates admin, workspace, member - returns all tokens and IDs
func SetupCompleteWorkspace(t *testing.T, ctx context.Context, setup *TestSetup) *WorkspaceTestData {
	timestamp := time.Now().UnixNano()
	adminEmail := fmt.Sprintf("admin_%d@test.com", timestamp)
	memberEmail := fmt.Sprintf("member_%d@test.com", timestamp)
	wsSlug := fmt.Sprintf("test-ws-%d", timestamp)
	wsName := "Test Workspace"

	// 1. Create Admin user
	adminAuth := CreateTestUser(t, ctx, setup, auth_dto.SignUpRequest{
		Email: adminEmail, Name: "Admin", PreferredName: "Admin", IsAdmin: true,
	})
	if adminAuth == nil {
		t.Fatal("Failed to create admin user")
	}

	// 2. Create Workspace
	resp, wsResp, err := CreateWorkspace(t, setup, adminAuth.AccessToken, workspace_dto.CreateWorkspaceRequest{
		Name: wsName, Slug: wsSlug, Description: "Test workspace",
	})
	assert.NoError(t, err)
	assert.Equal(t, http.StatusCreated, resp.StatusCode)
	if wsResp.Data == nil {
		t.Fatal("Failed to create workspace")
	}

	// 3. Create Member user
	memberAuth := CreateTestUser(t, ctx, setup, auth_dto.SignUpRequest{
		Email: memberEmail, Name: "Member", PreferredName: "Member", IsAdmin: false,
	})
	if memberAuth == nil {
		t.Fatal("Failed to create member user")
	}

	// 4. Admin invites member
	InviteMembers(t, setup, adminAuth.AccessToken, wsResp.Data.ID, []string{memberEmail})

	// 5. Member accepts invitation
	AcceptInvitation(t, setup, memberAuth.AccessToken, wsResp.Data.ID)

	return &WorkspaceTestData{
		AdminID:       adminAuth.User.ID,
		AdminToken:    adminAuth.AccessToken,
		MemberID:      memberAuth.User.ID,
		MemberToken:   memberAuth.AccessToken,
		WorkspaceID:   wsResp.Data.ID,
		WorkspaceName: wsName,
		WorkspaceSlug: wsSlug,
	}
}

// ==================== AUTH HELPERS ====================

func CreateTestUser(t *testing.T, ctx context.Context, setup *TestSetup, req auth_dto.SignUpRequest) *auth_dto.AuthResponse {
	body, _ := json.Marshal(req)
	httpReq := createRequest("POST", "/api/v1/auth/admin/signup", body, "")
	setup.App.Test(httpReq)

	otpKey := fmt.Sprintf("AUTH:OTP:%s", req.Email)
	otp, _ := setup.Redis.Get(ctx, otpKey).Result()

	verifyReq := auth_dto.VerifyRequest{Email: req.Email, OTP: otp}
	body, _ = json.Marshal(verifyReq)
	resp, _ := setup.App.Test(createRequest("POST", "/api/v1/auth/verify", body, ""))

	var result dto.Response[auth_dto.AuthResponse]
	json.NewDecoder(resp.Body).Decode(&result)
	return result.Data
}

func SigninUser(t *testing.T, ctx context.Context, setup *TestSetup, email string) (string, string, error) {
	req := auth_dto.SignInRequest{Email: email}
	body, _ := json.Marshal(req)
	resp, err := setup.App.Test(createRequest("POST", "/api/v1/auth/signin", body, ""))
	if err != nil {
		return "", "", err
	}
	if resp.StatusCode != 200 {
		respBody, _ := io.ReadAll(resp.Body)
		return "", "", fmt.Errorf("signin failed: %s", string(respBody))
	}

	otpKey := fmt.Sprintf("AUTH:OTP:%s", email)
	otp, err := setup.Redis.Get(ctx, otpKey).Result()
	if err != nil {
		return "", "", err
	}

	verifyReq := auth_dto.VerifyRequest{Email: email, OTP: otp}
	body, _ = json.Marshal(verifyReq)
	resp, _ = setup.App.Test(createRequest("POST", "/api/v1/auth/verify", body, ""))

	var response dto.Response[auth_dto.AuthResponse]
	json.NewDecoder(resp.Body).Decode(&response)
	if response.Data == nil {
		return "", "", fmt.Errorf("verify failed")
	}
	return response.Data.User.ID, response.Data.AccessToken, nil
}

// ==================== WORKSPACE API HELPERS ====================

// CreateWorkspace - POST /workspaces
func CreateWorkspace(t *testing.T, setup *TestSetup, token string, req workspace_dto.CreateWorkspaceRequest) (*http.Response, *dto.Response[workspace_dto.WorkspaceResponse], error) {
	body, err := json.Marshal(req)
	if err != nil {
		return nil, nil, err
	}
	resp, err := setup.App.Test(createRequest("POST", "/api/v1/workspaces", body, token))
	if err != nil {
		return nil, nil, err
	}
	var result dto.Response[workspace_dto.WorkspaceResponse]
	err = json.NewDecoder(resp.Body).Decode(&result)
	return resp, &result, err
}

// GetWorkspace - GET /workspaces/:id
func GetWorkspace(t *testing.T, setup *TestSetup, token, workspaceID string) (*http.Response, *dto.Response[workspace_dto.WorkspaceResponse], error) {
	resp, err := setup.App.Test(createRequest("GET", fmt.Sprintf("/api/v1/workspaces/%s", workspaceID), nil, token))
	if err != nil {
		return nil, nil, err
	}
	var result dto.Response[workspace_dto.WorkspaceResponse]
	err = json.NewDecoder(resp.Body).Decode(&result)
	return resp, &result, err
}

// UpdateWorkspace - PUT /workspaces/:id
func UpdateWorkspace(t *testing.T, setup *TestSetup, token, workspaceID string, req workspace_dto.UpdateWorkspaceRequest) (*http.Response, *dto.Response[workspace_dto.WorkspaceResponse], error) {
	body, err := json.Marshal(req)
	if err != nil {
		return nil, nil, err
	}
	resp, err := setup.App.Test(createRequest("PUT", fmt.Sprintf("/api/v1/workspaces/%s", workspaceID), body, token))
	if err != nil {
		return nil, nil, err
	}
	var result dto.Response[workspace_dto.WorkspaceResponse]
	err = json.NewDecoder(resp.Body).Decode(&result)
	return resp, &result, err
}

// InviteMembers - POST /workspaces/:id/members
func InviteMembers(t *testing.T, setup *TestSetup, token, workspaceID string, emails []string) (*http.Response, error) {
	req := workspace_dto.InviteMembersRequest{Emails: emails}
	body, _ := json.Marshal(req)
	resp, err := setup.App.Test(createRequest("POST", fmt.Sprintf("/api/v1/workspaces/%s/members", workspaceID), body, token))
	return resp, err
}

// AcceptInvitation - POST /workspaces/:id/invitations/accept
func AcceptInvitation(t *testing.T, setup *TestSetup, token, workspaceID string) (*http.Response, error) {
	resp, err := setup.App.Test(createRequest("POST", fmt.Sprintf("/api/v1/workspaces/%s/invitations/accept", workspaceID), nil, token))
	return resp, err
}

// RejectInvitation - POST /workspaces/:id/invitations/reject
func RejectInvitation(t *testing.T, setup *TestSetup, token, workspaceID string) (*http.Response, error) {
	resp, err := setup.App.Test(createRequest("POST", fmt.Sprintf("/api/v1/workspaces/%s/invitations/reject", workspaceID), nil, token))
	return resp, err
}

// GetPendingInvitations - GET /workspaces/invitations
func GetPendingInvitations(t *testing.T, setup *TestSetup, token string) (*http.Response, *dto.Response[[]workspace_dto.InvitationResponse], error) {
	resp, err := setup.App.Test(createRequest("GET", "/api/v1/workspaces/invitations", nil, token))
	if err != nil {
		return nil, nil, err
	}
	var result dto.Response[[]workspace_dto.InvitationResponse]
	err = json.NewDecoder(resp.Body).Decode(&result)
	return resp, &result, err
}

// RemoveMember - DELETE /workspaces/:id/members/:userId
func RemoveMember(t *testing.T, setup *TestSetup, token, workspaceID, userID string) (*http.Response, error) {
	resp, err := setup.App.Test(createRequest("DELETE", fmt.Sprintf("/api/v1/workspaces/%s/members/%s", workspaceID, userID), nil, token))
	return resp, err
}

// GetWorkspaceMembers - GET /workspaces/:id/members
func GetWorkspaceMembers(t *testing.T, setup *TestSetup, token, workspaceID string) (*http.Response, *dto.Response[[]workspace_dto.MemberResponse], error) {
	resp, err := setup.App.Test(createRequest("GET", fmt.Sprintf("/api/v1/workspaces/%s/members", workspaceID), nil, token))
	if err != nil {
		return nil, nil, err
	}
	var result dto.Response[[]workspace_dto.MemberResponse]
	err = json.NewDecoder(resp.Body).Decode(&result)
	return resp, &result, err
}

// ==================== VERIFICATION HELPERS ====================

func VerifyWorkspaceDB(t *testing.T, ctx context.Context, setup *TestSetup, workspaceID, expectedSlug string) {
	uid, err := uuid.Parse(workspaceID)
	assert.NoError(t, err)
	dbdata, err := setup.DB.GetWorkspaceByID(ctx, pgtype.UUID{Valid: true, Bytes: uid})
	assert.NoError(t, err)
	assert.Equal(t, workspaceID, fmt.Sprintf("%x", dbdata.ID.Bytes))
	assert.Equal(t, expectedSlug, dbdata.Slug)
}

func VerifyWorkspaceFGA(t *testing.T, ctx context.Context, setup *TestSetup, userID, workspaceID, relation string, shouldAllow bool) {
	checkReq := client.ClientCheckRequest{
		User:     "user:" + userID,
		Relation: relation,
		Object:   "workspace:" + workspaceID,
	}
	fgaResp, err := setup.FgaClient.Check(ctx).Body(checkReq).Execute()
	assert.NoError(t, err)
	if shouldAllow {
		assert.True(t, *fgaResp.Allowed, fmt.Sprintf("User %s should have %s on %s", userID, relation, workspaceID))
	} else {
		assert.False(t, *fgaResp.Allowed, fmt.Sprintf("User %s should NOT have %s on %s", userID, relation, workspaceID))
	}
}

// ==================== INTERNAL HELPERS ====================

func createRequest(method, url string, body []byte, token string) *http.Request {
	req := httptest.NewRequest(method, url, bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	return req
}

// ==================== TEST CASES ====================

func TestWorkspaceFeature(t *testing.T) {
	ctx := context.Background()
	setup := SetupTest(ctx, t)

	// Get everything in one call
	data := SetupCompleteWorkspace(t, ctx, setup)

	t.Logf("Admin ID: %s", data.AdminID)
	t.Logf("Member ID: %s", data.MemberID)
	t.Logf("Workspace ID: %s", data.WorkspaceID)

	t.Run("admin can get workspace", func(t *testing.T) {
		resp, result, err := GetWorkspace(t, setup, data.AdminToken, data.WorkspaceID)
		assert.NoError(t, err)
		assert.Equal(t, http.StatusOK, resp.StatusCode)
		assert.True(t, result.Successfully)
		assert.Equal(t, data.WorkspaceSlug, result.Data.Slug)
	})

	t.Run("member can get workspace", func(t *testing.T) {
		resp, result, err := GetWorkspace(t, setup, data.MemberToken, data.WorkspaceID)
		assert.NoError(t, err)
		assert.Equal(t, http.StatusOK, resp.StatusCode)
		assert.True(t, result.Successfully)
	})

	t.Run("admin can remove member", func(t *testing.T) {
		resp, err := RemoveMember(t, setup, data.AdminToken, data.WorkspaceID, data.MemberID)
		assert.NoError(t, err)
		assert.Equal(t, http.StatusOK, resp.StatusCode)

		// Verify member no longer has access
		VerifyWorkspaceFGA(t, ctx, setup, data.MemberID, data.WorkspaceID, "member", false)
	})
}

func TestCrossWorkspaceIsolation(t *testing.T) {
	ctx := context.Background()
	setup := SetupTest(ctx, t)

	// Create two separate workspaces
	data1 := SetupCompleteWorkspace(t, ctx, setup)
	data2 := SetupCompleteWorkspace(t, ctx, setup)

	t.Run("admin1 cannot access ws2", func(t *testing.T) {
		resp, _, _ := GetWorkspace(t, setup, data1.AdminToken, data2.WorkspaceID)
		assert.Equal(t, http.StatusForbidden, resp.StatusCode)
	})

	t.Run("admin2 cannot access ws1", func(t *testing.T) {
		resp, _, _ := GetWorkspace(t, setup, data2.AdminToken, data1.WorkspaceID)
		assert.Equal(t, http.StatusForbidden, resp.StatusCode)
	})

	t.Run("member1 cannot access ws2", func(t *testing.T) {
		resp, _, _ := GetWorkspace(t, setup, data1.MemberToken, data2.WorkspaceID)
		assert.Equal(t, http.StatusForbidden, resp.StatusCode)
	})

	t.Run("admin1 cannot invite to ws2", func(t *testing.T) {
		resp, _ := InviteMembers(t, setup, data1.AdminToken, data2.WorkspaceID, []string{"hacker@test.com"})
		assert.Equal(t, http.StatusForbidden, resp.StatusCode)
	})
}

func TestWorkspaceSeatCapacity(t *testing.T) {
	ctx := context.Background()
	setup := SetupTest(ctx, t)

	timestamp := time.Now().UnixNano()
	adminEmail := fmt.Sprintf("admin_%d@test.com", timestamp)
	wsSlug := fmt.Sprintf("test-ws-%d", timestamp)

	// 1. Create Admin
	adminAuth := CreateTestUser(t, ctx, setup, auth_dto.SignUpRequest{
		Email: adminEmail, Name: "Admin", PreferredName: "Admin", IsAdmin: true,
	})
	require.NotNil(t, adminAuth)

	// 2. Create Workspace
	resp, wsResp, err := CreateWorkspace(t, setup, adminAuth.AccessToken, workspace_dto.CreateWorkspaceRequest{
		Name: "Test Workspace", Slug: wsSlug, Description: "Test workspace",
	})
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, resp.StatusCode)
	wsID := wsResp.Data.ID

	// 3. Initial state: 1 member (admin) -> 9 seats available
	_, getResp, _ := GetWorkspace(t, setup, adminAuth.AccessToken, wsID)
	assert.Equal(t, int64(9), getResp.Data.Stats.AvailableSeats)
	assert.Equal(t, int64(1), getResp.Data.Stats.TotalMembers)

	// 4. Invite member 1 (Pending)
	member1Email := fmt.Sprintf("member1_%d@test.com", timestamp)
	respInvite1, err := InviteMembers(t, setup, adminAuth.AccessToken, wsID, []string{member1Email})
	require.NoError(t, err)
	if respInvite1.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(respInvite1.Body)
		t.Fatalf("Invite member 1 failed: %d - %s", respInvite1.StatusCode, string(b))
	}

	_, getResp, _ = GetWorkspace(t, setup, adminAuth.AccessToken, wsID)
	assert.Equal(t, int64(8), getResp.Data.Stats.AvailableSeats)
	assert.Equal(t, int64(1), getResp.Data.Stats.PendingMembers)

	_, m1Token, err := SigninUser(t, ctx, setup, member1Email)
	require.NoError(t, err)
	AcceptInvitation(t, setup, m1Token, wsID)

	_, getResp, _ = GetWorkspace(t, setup, adminAuth.AccessToken, wsID)
	assert.Equal(t, int64(8), getResp.Data.Stats.AvailableSeats)
	assert.Equal(t, int64(2), getResp.Data.Stats.AcceptedMembers)

	// 6. Invite member 2
	member2Email := fmt.Sprintf("member2_%d@test.com", timestamp)
	respInvite2, err := InviteMembers(t, setup, adminAuth.AccessToken, wsID, []string{member2Email})
	require.NoError(t, err)
	if respInvite2.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(respInvite2.Body)
		t.Fatalf("Invite member 2 failed: %d - %s", respInvite2.StatusCode, string(b))
	}

	_, getResp, _ = GetWorkspace(t, setup, adminAuth.AccessToken, wsID)
	assert.Equal(t, int64(7), getResp.Data.Stats.AvailableSeats)
	assert.Equal(t, int64(1), getResp.Data.Stats.PendingMembers)

	// 7. Member 2 rejects -> seats freed
	_, m2Token, err := SigninUser(t, ctx, setup, member2Email)
	require.NoError(t, err)
	RejectInvitation(t, setup, m2Token, wsID)

	_, getResp, _ = GetWorkspace(t, setup, adminAuth.AccessToken, wsID)
	assert.Equal(t, int64(8), getResp.Data.Stats.AvailableSeats)
	assert.Equal(t, int64(1), getResp.Data.Stats.RejectedMembers)
}
