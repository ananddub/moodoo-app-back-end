package users_http_test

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
	users_http "moodo/internal/features/users/delivery/http"
	users_dto "moodo/internal/features/users/dto"
	users_repository "moodo/internal/features/users/repository"
	users_service "moodo/internal/features/users/service"
	"moodo/internal/pkg/storage"
	"moodo/internal/testing/containers"

	"github.com/IBM/sarama"
	"github.com/gofiber/fiber/v2"
	"moodo/internal/api/handler"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type UsersTestSetup struct {
	App   *fiber.App
	Redis *redis.Client
	DB    *sqlc.Queries
}

func setupUsersTest(ctx context.Context, t *testing.T) *UsersTestSetup {
	t.Helper()
	c := containers.Init(ctx, t)
	conn := containers.SetupTestConnections(ctx, c)

	host, err := c.Redpanda.KafkaSeedBroker(ctx)
	require.NoError(t, err)
	scfg := sarama.NewConfig()
	scfg.Version = sarama.V3_5_0_0
	scfg.Producer.Return.Successes = true
	producer, err := sarama.NewSyncProducer([]string{host}, scfg)
	require.NoError(t, err)

	cfg := config.LoadTest()
	cfg.Rate = config.RateConfig{Limit: config.RateLimitConfig{Requests: 100, Window: time.Minute}}

	authRepo := auth_repository.NewAuthRepository(sqlc.New(conn.DB), conn.Redis)
	authSvc := auth_service.NewAuthService(authRepo, producer, conn.Redis, cfg)

	s3Client := containers.NewTestMinio(ctx, c.Minio)
	minioEndpoint := containers.NewTestMinioEndpoint(ctx, c.Minio)
	s3Store := storage.NewS3StorageWithClient(s3Client, "profiles-test", minioEndpoint)
	require.NoError(t, s3Store.CreateBucket(ctx))

	usersRepo := users_repository.NewUserRepository(sqlc.New(conn.DB))
	usersSvc := users_service.NewUserService(usersRepo, s3Store)

	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	authHandler := auth_http.NewAuthHandler(authSvc, logger)
	usersHandler := users_http.NewUserHandler(usersSvc, logger)

	app := fiber.New(fiber.Config{ErrorHandler: handler.AppErrorHandler})
	api := app.Group("/api/v1")
	auth_http.SetupAuthRoutes(api, authHandler, cfg)
	users_http.SetupUserRoutes(api, usersHandler, cfg, conn.Redis)

	return &UsersTestSetup{
		App:   app,
		Redis: conn.Redis,
		DB:    sqlc.New(conn.DB),
	}
}

// createAndLoginUser creates an admin user and returns their access token.
func createAndLoginUser(t *testing.T, ctx context.Context, s *UsersTestSetup) (accessToken string) {
	t.Helper()
	email := fmt.Sprintf("user_%d@gmail.com", time.Now().UnixNano())

	body, _ := json.Marshal(auth_dto.SignUpRequest{Email: email, Name: "Test User", IsAdmin: true})
	req := httptest.NewRequest("POST", "/api/v1/auth/admin/signup", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	s.App.Test(req)

	otp, _ := s.Redis.Get(ctx, fmt.Sprintf("AUTH:OTP:%s", email)).Result()

	body, _ = json.Marshal(auth_dto.VerifyRequest{Email: email, OTP: otp})
	req = httptest.NewRequest("POST", "/api/v1/auth/verify", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, _ := s.App.Test(req)

	var result dto.Response[auth_dto.AuthResponse]
	json.NewDecoder(resp.Body).Decode(&result)
	return result.Data.AccessToken
}

// ---- GET /profile ----

func TestGetProfile_HappyPath(t *testing.T) {
	ctx := context.Background()
	s := setupUsersTest(ctx, t)
	token := createAndLoginUser(t, ctx, s)

	req := httptest.NewRequest("GET", "/api/v1/profile", nil)
	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := s.App.Test(req)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var response dto.Response[users_dto.ProfileResponse]
	json.NewDecoder(resp.Body).Decode(&response)
	assert.True(t, response.Successfully)
	assert.NotEmpty(t, response.Data.ID)
	assert.NotEmpty(t, response.Data.Email)
	assert.NotEmpty(t, response.Data.Name)
}

func TestGetProfile_Unauthenticated(t *testing.T) {
	ctx := context.Background()
	s := setupUsersTest(ctx, t)

	req := httptest.NewRequest("GET", "/api/v1/profile", nil)

	resp, err := s.App.Test(req)
	require.NoError(t, err)
	assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
}

// ---- PATCH /profile ----

func TestUpdateProfile_HappyPath(t *testing.T) {
	ctx := context.Background()
	s := setupUsersTest(ctx, t)
	token := createAndLoginUser(t, ctx, s)

	body, _ := json.Marshal(users_dto.UpdateProfileRequest{
		Name:          "Updated Name",
		PreferredName: "Upd",
		Bio:           "New bio here",
	})
	req := httptest.NewRequest("PATCH", "/api/v1/profile", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := s.App.Test(req)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var response dto.Response[users_dto.ProfileResponse]
	json.NewDecoder(resp.Body).Decode(&response)
	assert.True(t, response.Successfully)
	assert.Equal(t, "Updated Name", response.Data.Name)
	assert.Equal(t, "New bio here", response.Data.Bio)
}

func TestUpdateProfile_NameTooShort(t *testing.T) {
	ctx := context.Background()
	s := setupUsersTest(ctx, t)
	token := createAndLoginUser(t, ctx, s)

	body, _ := json.Marshal(users_dto.UpdateProfileRequest{Name: "X"})
	req := httptest.NewRequest("PATCH", "/api/v1/profile", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := s.App.Test(req)
	require.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

func TestUpdateProfile_Unauthenticated(t *testing.T) {
	ctx := context.Background()
	s := setupUsersTest(ctx, t)

	body, _ := json.Marshal(users_dto.UpdateProfileRequest{Name: "Valid Name"})
	req := httptest.NewRequest("PATCH", "/api/v1/profile", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := s.App.Test(req)
	require.NoError(t, err)
	assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
}

// ---- POST /profile/avatar/upload-url ----

func TestGetAvatarUploadURL_HappyPath(t *testing.T) {
	ctx := context.Background()
	s := setupUsersTest(ctx, t)
	token := createAndLoginUser(t, ctx, s)

	req := httptest.NewRequest("POST", "/api/v1/profile/avatar/upload-url", nil)
	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := s.App.Test(req)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var response dto.Response[users_dto.UploadURLResponse]
	json.NewDecoder(resp.Body).Decode(&response)
	assert.True(t, response.Successfully)
	assert.NotEmpty(t, response.Data.UploadURL)
	assert.NotEmpty(t, response.Data.Key)
	assert.Greater(t, response.Data.ExpiresIn, 0)
}

func TestGetAvatarUploadURL_Unauthenticated(t *testing.T) {
	ctx := context.Background()
	s := setupUsersTest(ctx, t)

	req := httptest.NewRequest("POST", "/api/v1/profile/avatar/upload-url", nil)

	resp, err := s.App.Test(req)
	require.NoError(t, err)
	assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
}

// ---- GET /profile/avatar ----

func TestGetAvatarURL_NoAvatarSet(t *testing.T) {
	ctx := context.Background()
	s := setupUsersTest(ctx, t)
	token := createAndLoginUser(t, ctx, s)

	req := httptest.NewRequest("GET", "/api/v1/profile/avatar", nil)
	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := s.App.Test(req)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var response dto.Response[users_dto.AvatarURLResponse]
	json.NewDecoder(resp.Body).Decode(&response)
	assert.True(t, response.Successfully)
	assert.Empty(t, response.Data.URL, "new user should have no avatar URL")
}

// ---- POST /profile/avatar/confirm ----

func TestConfirmAvatarUpload_KeyNotFound(t *testing.T) {
	ctx := context.Background()
	s := setupUsersTest(ctx, t)
	token := createAndLoginUser(t, ctx, s)

	body, _ := json.Marshal(users_dto.ConfirmUploadRequest{Key: "avatars/nonexistent/fake.jpg"})
	req := httptest.NewRequest("POST", "/api/v1/profile/avatar/confirm", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := s.App.Test(req)
	require.NoError(t, err)
	assert.Equal(t, http.StatusNotFound, resp.StatusCode, "confirming a key that was never uploaded must be 404")
}

func TestConfirmAvatarUpload_MissingKey(t *testing.T) {
	ctx := context.Background()
	s := setupUsersTest(ctx, t)
	token := createAndLoginUser(t, ctx, s)

	body, _ := json.Marshal(users_dto.ConfirmUploadRequest{})
	req := httptest.NewRequest("POST", "/api/v1/profile/avatar/confirm", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := s.App.Test(req)
	require.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode, "empty key must fail validation")
}

func TestConfirmAvatarUpload_HappyPath(t *testing.T) {
	ctx := context.Background()
	s := setupUsersTest(ctx, t)
	token := createAndLoginUser(t, ctx, s)

	// Get presigned upload URL
	req := httptest.NewRequest("POST", "/api/v1/profile/avatar/upload-url", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	resp, _ := s.App.Test(req)
	require.Equal(t, http.StatusOK, resp.StatusCode)

	var urlResp dto.Response[users_dto.UploadURLResponse]
	json.NewDecoder(resp.Body).Decode(&urlResp)
	require.NotEmpty(t, urlResp.Data.UploadURL)

	// PUT directly to MinIO via the presigned URL
	fakeImage := bytes.Repeat([]byte{0x89, 0x50, 0x4E, 0x47}, 16)
	uploadReq, err := http.NewRequestWithContext(ctx, http.MethodPut, urlResp.Data.UploadURL, bytes.NewReader(fakeImage))
	require.NoError(t, err)
	uploadReq.Header.Set("Content-Type", "image/png")
	uploadResp, err := http.DefaultClient.Do(uploadReq)
	require.NoError(t, err)
	defer uploadResp.Body.Close()
	require.Equal(t, http.StatusOK, uploadResp.StatusCode, "presigned PUT must succeed")

	// Confirm the upload
	body, _ := json.Marshal(users_dto.ConfirmUploadRequest{Key: urlResp.Data.Key})
	req = httptest.NewRequest("POST", "/api/v1/profile/avatar/confirm", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)

	resp, err = s.App.Test(req)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var profileResp dto.Response[users_dto.ProfileResponse]
	json.NewDecoder(resp.Body).Decode(&profileResp)
	assert.True(t, profileResp.Successfully)
	assert.NotEmpty(t, profileResp.Data.AvatarURL, "avatar URL must be set after confirm")

	// Verify it's persisted on the profile
	req = httptest.NewRequest("GET", "/api/v1/profile", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	resp, _ = s.App.Test(req)
	var getResp dto.Response[users_dto.ProfileResponse]
	json.NewDecoder(resp.Body).Decode(&getResp)
	assert.NotEmpty(t, getResp.Data.AvatarURL, "avatar URL must persist on GET /profile")
}
