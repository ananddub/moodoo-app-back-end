package auth_http_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"moodo/gen/sqlc"
	"moodo/internal/api/dto"
	"moodo/internal/config"
	auth_http "moodo/internal/features/auth/delivery/http"
	auth_dto "moodo/internal/features/auth/dto"
	auth_repository "moodo/internal/features/auth/repository"
	auth_service "moodo/internal/features/auth/service"
	"moodo/internal/testing/containers"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/IBM/sarama"
	"github.com/gofiber/fiber/v2"
	"moodo/internal/api/handler"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
)

type TestSetup struct {
	App        *fiber.App
	Service    auth_service.AuthService
	Redis      *redis.Client
	DB         *sqlc.Queries
	Kafka      sarama.SyncProducer
	Containers containers.Container
	Brokers    []string
}

func StupConnection(ctx context.Context, t *testing.T) *TestSetup {
	container := containers.Init(ctx, t)
	connections := containers.SetupTestConnections(ctx, container)
	repo := auth_repository.NewAuthRepository(
		sqlc.New(connections.DB),
		connections.Redis,
	)

	host, err := container.Redpanda.KafkaSeedBroker(ctx)
	if err != nil {
		panic(fmt.Sprintf("failed to get kafka seed broker: %v", err))
	}
	scfg := sarama.NewConfig()
	scfg.Version = sarama.V3_5_0_0
	scfg.Producer.Return.Successes = true
	brokers := []string{host}
	producer, err := sarama.NewSyncProducer(brokers, scfg)
	if err != nil {
		panic(fmt.Sprintf("failed to create kafka sync producer: %v", err))
	}
	cfg := config.LoadTest()
	service := auth_service.NewAuthService(
		repo,
		producer,
		connections.Redis,
		cfg,
	)

	// Setup Handler with Logger
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	authHandler := auth_http.NewAuthHandler(service, logger)

	// Setup Fiber App
	app := fiber.New(fiber.Config{ErrorHandler: handler.AppErrorHandler})
	api := app.Group("/api/v1")
	cfg.Rate = config.RateConfig{Limit: config.RateLimitConfig{Requests: 100, Window: time.Minute}}
	auth_http.SetupAuthRoutes(api, authHandler, cfg)

	return &TestSetup{
		App:        app,
		Service:    *service,
		Redis:      connections.Redis,
		DB:         sqlc.New(connections.DB),
		Kafka:      producer,
		Containers: container,
		Brokers:    brokers,
	}
}

func TestAdminSignUp(t *testing.T) {
	ctx := context.Background()
	setup := StupConnection(ctx, t)

	// Setup Kafka Consumer
	consumer, err := sarama.NewConsumer(setup.Brokers, sarama.NewConfig())
	assert.NoError(t, err)
	defer consumer.Close()

	partitionConsumer, err := consumer.ConsumePartition("otp-notifications", 0, sarama.OffsetNewest)
	assert.NoError(t, err)
	defer partitionConsumer.Close()

	email := fmt.Sprintf("test_%d@gmail.com", time.Now().UnixNano())
	reqKey := auth_dto.SignUpRequest{
		Email:         email,
		Name:          "test",
		PreferredName: "Anand",
		IsAdmin:       true,
	}

	body, _ := json.Marshal(reqKey)
	req := httptest.NewRequest("POST", "/api/v1/auth/admin/signup", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := setup.App.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, 200, resp.StatusCode)

	var response dto.Response[struct{}]
	err = json.NewDecoder(resp.Body).Decode(&response)
	assert.NoError(t, err)
	assert.True(t, response.Successfully)
	assert.Equal(t, "OTP sent to email", response.Message)

	otpKey := fmt.Sprintf("AUTH:OTP:%s", reqKey.Email)
	otp, err := setup.Redis.Get(ctx, otpKey).Result()
	assert.NoError(t, err)
	assert.NotEmpty(t, otp)

	select {
	case msg := <-partitionConsumer.Messages():
		var kafkaMsg struct {
			Email string `json:"email"`
			Type  string `json:"type"`
			OTP   string `json:"otp"`
		}
		err := json.Unmarshal(msg.Value, &kafkaMsg)
		assert.NoError(t, err)
		assert.Equal(t, reqKey.Email, kafkaMsg.Email)
		assert.Equal(t, "SIGNUP", kafkaMsg.Type)
		assert.NotEmpty(t, kafkaMsg.OTP)
	case <-time.After(5 * time.Second):
		assert.Fail(t, "Timed out waiting for Kafka message")
	}

	t.Run("invalid email", func(t *testing.T) {
		reqKey := auth_dto.SignUpRequest{
			Email:   "invalid-email",
			Name:    "test",
			IsAdmin: true,
		}
		body, _ := json.Marshal(reqKey)
		req := httptest.NewRequest("POST", "/api/v1/auth/admin/signup", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")

		resp, err := setup.App.Test(req)
		assert.NoError(t, err)
		assert.Equal(t, 400, resp.StatusCode)

		var response dto.Response[struct{}]
		err = json.NewDecoder(resp.Body).Decode(&response)
		assert.NoError(t, err)
		assert.False(t, response.Successfully)
		assert.Equal(t, "error", response.Status)
		assert.NotNil(t, response.Error)

		errData, ok := response.Error.(map[string]interface{})
		assert.True(t, ok)
		assert.Equal(t, "Validation failed", errData["message"])
		assert.Equal(t, "BAD_REQUEST", errData["code"])
		errorsList, ok := errData["errors"].([]interface{})
		assert.True(t, ok)
		assert.Greater(t, len(errorsList), 0)
	})
}

func TestSignupVerifyOtp(t *testing.T) {
	ctx := context.Background()
	setup := StupConnection(ctx, t)

	email := fmt.Sprintf("test_%d@gmail.com", time.Now().UnixNano())
	reqKey := auth_dto.SignUpRequest{
		Email:         email,
		Name:          "test",
		PreferredName: "Anand",
		IsAdmin:       true,
	}

	// Sign Up
	body, _ := json.Marshal(reqKey)
	req := httptest.NewRequest("POST", "/api/v1/auth/admin/signup", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := setup.App.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, 200, resp.StatusCode)

	otpKey := fmt.Sprintf("AUTH:OTP:%s", reqKey.Email)
	otp, _ := setup.Redis.Get(ctx, otpKey).Result()

	t.Run("verify invalid otp", func(t *testing.T) {
		verifyReq := auth_dto.VerifyRequest{
			Email: reqKey.Email,
			OTP:   "000000",
		}
		body, _ := json.Marshal(verifyReq)
		req := httptest.NewRequest("POST", "/api/v1/auth/verify", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		resp, err := setup.App.Test(req)
		assert.NoError(t, err)
		assert.Equal(t, 401, resp.StatusCode)
	})

	t.Run("verify valid otp", func(t *testing.T) {
		verifyReq := auth_dto.VerifyRequest{
			Email: reqKey.Email,
			OTP:   otp,
		}
		body, _ := json.Marshal(verifyReq)
		req := httptest.NewRequest("POST", "/api/v1/auth/verify", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		resp, err := setup.App.Test(req)
		assert.NoError(t, err)
		assert.Equal(t, 200, resp.StatusCode)

		// Check Response Body for Tokens
		var response dto.Response[auth_dto.AuthResponse]
		err = json.NewDecoder(resp.Body).Decode(&response)
		assert.NoError(t, err)
		assert.True(t, response.Successfully)
		assert.NotNil(t, response.Data)
		assert.NotEmpty(t, response.Data.AccessToken)
		assert.NotEmpty(t, response.Data.RefreshToken)
		assert.Equal(t, reqKey.Email, response.Data.User.Email)
	})
}

func CreateAdminUser(t *testing.T, ctx context.Context, setup *TestSetup, signupReq auth_dto.SignUpRequest) *auth_dto.AuthResponse {
	// SignUp
	signupReq.IsAdmin = true
	body, _ := json.Marshal(signupReq)
	req := httptest.NewRequest("POST", "/api/v1/auth/admin/signup", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	setup.App.Test(req)

	otpKey := fmt.Sprintf("AUTH:OTP:%s", signupReq.Email)
	otp, _ := setup.Redis.Get(ctx, otpKey).Result()

	// Verify
	verifyReq := auth_dto.VerifyRequest{
		Email: signupReq.Email,
		OTP:   otp,
	}
	body, _ = json.Marshal(verifyReq)
	req = httptest.NewRequest("POST", "/api/v1/auth/verify", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, _ := setup.App.Test(req)

	// We need to extract tokens from response to return them
	var result dto.Response[auth_dto.AuthResponse]
	json.NewDecoder(resp.Body).Decode(&result)
	return result.Data
}

func TestAdminSignIn(t *testing.T) {
	ctx := context.Background()
	setup := StupConnection(ctx, t)

	// Setup Kafka Consumer
	consumer, err := sarama.NewConsumer(setup.Brokers, sarama.NewConfig())
	assert.NoError(t, err)
	defer consumer.Close()

	partitionConsumer, err := consumer.ConsumePartition("otp-notifications", 0, sarama.OffsetNewest)
	assert.NoError(t, err)
	defer partitionConsumer.Close()

	email := fmt.Sprintf("test_signin_%d@gmail.com", time.Now().UnixNano())
	reqKey := auth_dto.SignUpRequest{
		Email:         email,
		Name:          "test",
		PreferredName: "Anand",
		IsAdmin:       true,
	}
	CreateAdminUser(t, ctx, setup, reqKey)

	signInReq := auth_dto.SignInRequest{
		Email: reqKey.Email,
	}
	body, _ := json.Marshal(signInReq)
	req := httptest.NewRequest("POST", "/api/v1/auth/admin/signin", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := setup.App.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, 200, resp.StatusCode)

	var response dto.Response[struct{}]
	err = json.NewDecoder(resp.Body).Decode(&response)
	assert.NoError(t, err)
	assert.True(t, response.Successfully)
	assert.Equal(t, "OTP sent to email", response.Message)

	otpKey := fmt.Sprintf("AUTH:OTP:%s", reqKey.Email)
	otp, err := setup.Redis.Get(ctx, otpKey).Result()
	assert.NoError(t, err)
	assert.NotEmpty(t, otp)

	// Verify Kafka Messages
	// 1. First message should be SIGNUP (from CreateUser)
	select {
	case msg := <-partitionConsumer.Messages():
		var kafkaMsg struct {
			Email string `json:"email"`
			Type  string `json:"type"`
			OTP   string `json:"otp"`
		}
		err := json.Unmarshal(msg.Value, &kafkaMsg)
		assert.NoError(t, err)
		if kafkaMsg.Type == "SIGNUP" {
			assert.Equal(t, reqKey.Email, kafkaMsg.Email)
			assert.Equal(t, "SIGNUP", kafkaMsg.Type)
			assert.NotEmpty(t, kafkaMsg.OTP)
		}
	case <-time.After(5 * time.Second):
		assert.Fail(t, "Timed out waiting for SIGNUP Kafka message")
	}

	// 2. Second message should be SIGNIN
	select {
	case msg := <-partitionConsumer.Messages():
		var kafkaMsg struct {
			Email string `json:"email"`
			Type  string `json:"type"`
			OTP   string `json:"otp"`
		}
		err := json.Unmarshal(msg.Value, &kafkaMsg)
		assert.NoError(t, err)
		assert.Equal(t, reqKey.Email, kafkaMsg.Email)
		assert.Equal(t, "SIGNIN", kafkaMsg.Type)
		assert.NotEmpty(t, kafkaMsg.OTP)
	case <-time.After(5 * time.Second):
		assert.Fail(t, "Timed out waiting for SIGNIN Kafka message")
	}
}

func TestRefreshToken(t *testing.T) {
	ctx := context.Background()
	setup := StupConnection(ctx, t)

	email := fmt.Sprintf("test_refresh_%d@gmail.com", time.Now().UnixNano())
	reqKey := auth_dto.SignUpRequest{
		Email:         email,
		Name:          "test",
		PreferredName: "Anand",
	}
	authData := CreateAdminUser(t, ctx, setup, reqKey)
	assert.NotEmpty(t, authData.RefreshToken)

	refreshReq := auth_dto.RefreshRequest{
		RefreshToken: authData.RefreshToken,
	}
	body, _ := json.Marshal(refreshReq)
	req := httptest.NewRequest("POST", "/api/v1/auth/refresh", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := setup.App.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, 200, resp.StatusCode)

	var response dto.Response[auth_dto.AuthResponse]
	err = json.NewDecoder(resp.Body).Decode(&response)
	assert.NoError(t, err)
	assert.True(t, response.Successfully)
	assert.NotNil(t, response.Data)
	assert.NotEmpty(t, response.Data.AccessToken)
	assert.NotEmpty(t, response.Data.RefreshToken)
}

func TestLogout(t *testing.T) {
	ctx := context.Background()
	setup := StupConnection(ctx, t)

	reqKey := auth_dto.SignUpRequest{
		Email:         fmt.Sprintf("test_logout_%d@gmail.com", time.Now().UnixNano()),
		Name:          "test",
		PreferredName: "Anand",
	}
	authData := CreateAdminUser(t, ctx, setup, reqKey)

	logoutReq := auth_dto.LogoutRequest{
		RefreshToken: authData.RefreshToken,
	}
	body, _ := json.Marshal(logoutReq)
	req := httptest.NewRequest("POST", "/api/v1/auth/logout", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := setup.App.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, 200, resp.StatusCode)

	var response dto.Response[struct{}]
	err = json.NewDecoder(resp.Body).Decode(&response)
	assert.NoError(t, err)
	assert.True(t, response.Successfully)
	assert.Equal(t, "Logged out successfully", response.Message)
	t.Run("Logout Invalid User with same id", func(t *testing.T) {
		logoutReq := auth_dto.LogoutRequest{
			RefreshToken: authData.RefreshToken,
		}
		body, _ := json.Marshal(logoutReq)
		req := httptest.NewRequest("POST", "/api/v1/auth/logout", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")

		resp, err := setup.App.Test(req)
		assert.NoError(t, err)
		assert.Equal(t, 400, resp.StatusCode)
		var response dto.Response[struct{}]
		err = json.NewDecoder(resp.Body).Decode(&response)
		assert.NoError(t, err)
		assert.False(t, response.Successfully)
		assert.Equal(t, "error", response.Status)
		assert.NotNil(t, response.Error)
	})
}

func TestLogoutInvalidUser(t *testing.T) {
	ctx := context.Background()
	setup := StupConnection(ctx, t)

	logoutReq := auth_dto.LogoutRequest{
		RefreshToken: "invalid-refresh-token",
	}
	body, _ := json.Marshal(logoutReq)
	req := httptest.NewRequest("POST", "/api/v1/auth/logout", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := setup.App.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, 400, resp.StatusCode)

	var response dto.Response[struct{}]
	err = json.NewDecoder(resp.Body).Decode(&response)
	assert.NoError(t, err)
	assert.False(t, response.Successfully)
	assert.Equal(t, "error", response.Status)
	assert.NotNil(t, response.Error)
}

func TestWhoAmI(t *testing.T) {
	ctx := context.Background()
	setup := StupConnection(ctx, t)

	reqKey := auth_dto.SignUpRequest{
		Email:         fmt.Sprintf("test_whoami_%d@gmail.com", time.Now().UnixNano()),
		Name:          "test",
		PreferredName: "Anand",
	}
	authData := CreateAdminUser(t, ctx, setup, reqKey)
	t.Run("WhoAmI", func(t *testing.T) {

		req := httptest.NewRequest("GET", "/api/v1/auth/whoami", nil)
		req.Header.Set("Authorization", "Bearer "+authData.AccessToken)
		req.Header.Set("Content-Type", "application/json")

		resp, err := setup.App.Test(req)
		assert.NoError(t, err)
		assert.Equal(t, 200, resp.StatusCode)

		var response dto.Response[auth_dto.UserProfile]
		err = json.NewDecoder(resp.Body).Decode(&response)

		assert.NoError(t, err)
		assert.True(t, response.Successfully)
		assert.NotEmpty(t, response.Data.ID)
		assert.Equal(t, reqKey.Email, response.Data.Email)
		assert.Equal(t, reqKey.Name, response.Data.Name)
		assert.Equal(t, reqKey.PreferredName, response.Data.PreferredName)

	})
	t.Run("Invalid Token WhoAmi", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/api/v1/auth/whoami", nil)
		req.Header.Set("Authorization", "Bearer invalid-token")
		req.Header.Set("Content-Type", "application/json")

		resp, err := setup.App.Test(req)
		assert.NoError(t, err)
		assert.Equal(t, 401, resp.StatusCode)

		var response dto.Response[struct{}]
		err = json.NewDecoder(resp.Body).Decode(&response)
		assert.NoError(t, err)
		assert.False(t, response.Successfully)
		assert.Equal(t, "error", response.Status)
		assert.NotNil(t, response.Error)
	})

}

// TestAdminSignUp_StandardUserEmail verifies that a standard user (is_admin=false)
// hitting POST /auth/admin/signup gets 409 Conflict, not a silent OTP resend.
// This prevents role escalation: a workspace member should never be able to
// authenticate through the admin signup flow.
func TestAdminSignUp_StandardUserEmail(t *testing.T) {
	ctx := context.Background()
	setup := StupConnection(ctx, t)

	// Seed a standard (non-admin) user directly in the DB
	standardEmail := fmt.Sprintf("standard_%d@gmail.com", time.Now().UnixNano())
	_, err := setup.DB.CreateUser(ctx, sqlc.CreateUserParams{
		Email: standardEmail,
		Name:  "Standard User",
	})
	assert.NoError(t, err)

	// Standard user tries to sign up as admin — must be rejected
	body, _ := json.Marshal(auth_dto.SignUpRequest{
		Email:   standardEmail,
		Name:    "Standard User",
		IsAdmin: true,
	})
	req := httptest.NewRequest("POST", "/api/v1/auth/admin/signup", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := setup.App.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, 409, resp.StatusCode, "standard user email must be rejected with 409 Conflict")

	var response dto.Response[struct{}]
	json.NewDecoder(resp.Body).Decode(&response)
	assert.False(t, response.Successfully)
	assert.Equal(t, "error", response.Status)
}

// TestAdminSignUp_ExistingAdminEmail verifies that an already-registered admin
// hitting POST /auth/admin/signup gets 200 with OTP resent (sign-in upsert).
func TestAdminSignUp_ExistingAdminEmail(t *testing.T) {
	ctx := context.Background()
	setup := StupConnection(ctx, t)

	adminEmail := fmt.Sprintf("admin_%d@gmail.com", time.Now().UnixNano())
	// Create and verify admin user first
	CreateAdminUser(t, ctx, setup, auth_dto.SignUpRequest{
		Email: adminEmail,
		Name:  "Admin User",
	})

	// Same admin hits signup again — should get 200 with OTP (sign-in upsert)
	body, _ := json.Marshal(auth_dto.SignUpRequest{
		Email:   adminEmail,
		Name:    "Admin User",
		IsAdmin: true,
	})
	req := httptest.NewRequest("POST", "/api/v1/auth/admin/signup", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := setup.App.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, 200, resp.StatusCode, "existing admin email should get OTP resent (200)")

	otpKey := fmt.Sprintf("AUTH:OTP:%s", adminEmail)
	otp, _ := setup.Redis.Get(ctx, otpKey).Result()
	assert.NotEmpty(t, otp, "OTP must be stored in Redis for the existing admin")
}

// ---- SignIn (standard user flow) ----

func TestSignIn_UserNotFound(t *testing.T) {
	ctx := context.Background()
	setup := StupConnection(ctx, t)

	body, _ := json.Marshal(auth_dto.SignInRequest{
		Email: fmt.Sprintf("ghost_%d@gmail.com", time.Now().UnixNano()),
	})
	req := httptest.NewRequest("POST", "/api/v1/auth/signin", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := setup.App.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, 401, resp.StatusCode)

	var response dto.Response[struct{}]
	json.NewDecoder(resp.Body).Decode(&response)
	assert.False(t, response.Successfully)
}

func TestSignIn_AdminUserBlocked(t *testing.T) {
	ctx := context.Background()
	setup := StupConnection(ctx, t)

	adminEmail := fmt.Sprintf("admin_signin_%d@gmail.com", time.Now().UnixNano())
	CreateAdminUser(t, ctx, setup, auth_dto.SignUpRequest{Email: adminEmail, Name: "Admin"})

	body, _ := json.Marshal(auth_dto.SignInRequest{Email: adminEmail})
	req := httptest.NewRequest("POST", "/api/v1/auth/signin", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := setup.App.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, 401, resp.StatusCode, "admin user must be blocked from standard signin")

	var response dto.Response[struct{}]
	json.NewDecoder(resp.Body).Decode(&response)
	assert.False(t, response.Successfully)
}

func TestSignIn_UserNotInWorkspace(t *testing.T) {
	ctx := context.Background()
	setup := StupConnection(ctx, t)

	// Standard user with no workspace membership
	standardEmail := fmt.Sprintf("noworkspace_%d@gmail.com", time.Now().UnixNano())
	_, err := setup.DB.CreateUser(ctx, sqlc.CreateUserParams{
		Email: standardEmail,
		Name:  "No Workspace User",
	})
	assert.NoError(t, err)

	body, _ := json.Marshal(auth_dto.SignInRequest{Email: standardEmail})
	req := httptest.NewRequest("POST", "/api/v1/auth/signin", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := setup.App.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, 401, resp.StatusCode, "user without workspace must be rejected")

	var response dto.Response[struct{}]
	json.NewDecoder(resp.Body).Decode(&response)
	assert.False(t, response.Successfully)
}

func TestSignIn_HappyPath(t *testing.T) {
	ctx := context.Background()
	setup := StupConnection(ctx, t)

	// Seed standard user
	memberEmail := fmt.Sprintf("member_%d@gmail.com", time.Now().UnixNano())
	member, err := setup.DB.CreateUser(ctx, sqlc.CreateUserParams{
		Email: memberEmail,
		Name:  "Workspace Member",
	})
	assert.NoError(t, err)

	// Seed workspace
	ws, err := setup.DB.CreateWorkspace(ctx, sqlc.CreateWorkspaceParams{
		Name: "Test WS",
		Slug: fmt.Sprintf("test-ws-%d", time.Now().UnixNano()),
	})
	assert.NoError(t, err)

	// Add user as active member
	_, err = setup.DB.AddWorkspaceMember(ctx, sqlc.AddWorkspaceMemberParams{
		WorkspaceID: ws.ID,
		UserID:      member.ID,
	})
	assert.NoError(t, err)

	body, _ := json.Marshal(auth_dto.SignInRequest{Email: memberEmail})
	req := httptest.NewRequest("POST", "/api/v1/auth/signin", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := setup.App.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, 200, resp.StatusCode)

	var response dto.Response[struct{}]
	json.NewDecoder(resp.Body).Decode(&response)
	assert.True(t, response.Successfully)

	otpKey := fmt.Sprintf("AUTH:OTP:%s", memberEmail)
	otp, _ := setup.Redis.Get(ctx, otpKey).Result()
	assert.NotEmpty(t, otp, "OTP must be stored in Redis for workspace member")
}

// ---- AdminSignIn error cases ----

func TestAdminSignIn_UserNotFound(t *testing.T) {
	ctx := context.Background()
	setup := StupConnection(ctx, t)

	body, _ := json.Marshal(auth_dto.SignInRequest{
		Email: fmt.Sprintf("ghost_admin_%d@gmail.com", time.Now().UnixNano()),
	})
	req := httptest.NewRequest("POST", "/api/v1/auth/admin/signin", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := setup.App.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, 401, resp.StatusCode)

	var response dto.Response[struct{}]
	json.NewDecoder(resp.Body).Decode(&response)
	assert.False(t, response.Successfully)
}

func TestAdminSignIn_StandardUserBlocked(t *testing.T) {
	ctx := context.Background()
	setup := StupConnection(ctx, t)

	standardEmail := fmt.Sprintf("std_admin_%d@gmail.com", time.Now().UnixNano())
	_, err := setup.DB.CreateUser(ctx, sqlc.CreateUserParams{
		Email: standardEmail,
		Name:  "Standard User",
	})
	assert.NoError(t, err)

	body, _ := json.Marshal(auth_dto.SignInRequest{Email: standardEmail})
	req := httptest.NewRequest("POST", "/api/v1/auth/admin/signin", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := setup.App.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, 401, resp.StatusCode, "standard user must be blocked from admin signin")

	var response dto.Response[struct{}]
	json.NewDecoder(resp.Body).Decode(&response)
	assert.False(t, response.Successfully)
}

// ---- RefreshToken error cases ----

func TestRefreshToken_InvalidToken(t *testing.T) {
	ctx := context.Background()
	setup := StupConnection(ctx, t)

	body, _ := json.Marshal(auth_dto.RefreshRequest{RefreshToken: "not.a.valid.jwt"})
	req := httptest.NewRequest("POST", "/api/v1/auth/refresh", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := setup.App.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, 401, resp.StatusCode)

	var response dto.Response[struct{}]
	json.NewDecoder(resp.Body).Decode(&response)
	assert.False(t, response.Successfully)
}

func TestRefreshToken_OldTokenRejectedAfterRotation(t *testing.T) {
	ctx := context.Background()
	setup := StupConnection(ctx, t)

	authData := CreateAdminUser(t, ctx, setup, auth_dto.SignUpRequest{
		Email: fmt.Sprintf("refresh_rotate_%d@gmail.com", time.Now().UnixNano()),
		Name:  "Rotate User",
	})
	oldRefreshToken := authData.RefreshToken

	// First refresh — rotates the token
	body, _ := json.Marshal(auth_dto.RefreshRequest{RefreshToken: oldRefreshToken})
	req := httptest.NewRequest("POST", "/api/v1/auth/refresh", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, _ := setup.App.Test(req)
	assert.Equal(t, 200, resp.StatusCode, "first refresh must succeed")

	// Second refresh with the old token — must be rejected (blacklisted)
	body, _ = json.Marshal(auth_dto.RefreshRequest{RefreshToken: oldRefreshToken})
	req = httptest.NewRequest("POST", "/api/v1/auth/refresh", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := setup.App.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, 401, resp.StatusCode, "rotated-away token must be rejected on reuse")

	var response dto.Response[struct{}]
	json.NewDecoder(resp.Body).Decode(&response)
	assert.False(t, response.Successfully)
}
