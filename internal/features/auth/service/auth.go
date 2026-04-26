package auth_service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math/rand"
	"time"

	"github.com/IBM/sarama"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/redis/go-redis/v9"

	"moodo/gen/sqlc"
	"moodo/internal/config"
	auth_dto "moodo/internal/features/auth/dto"
	"moodo/internal/pkg/errors/errs"
	sqlerr "moodo/internal/pkg/errors/sql"
	"moodo/internal/pkg/jwt"

	go_jwt "github.com/golang-jwt/jwt/v5"
)

type AuthRepository interface {
	GetUserByEmail(ctx context.Context, email string) (sqlc.GetUserByEmailRow, error)
	CreateUser(ctx context.Context, arg sqlc.CreateUserParams) (sqlc.CreateUserRow, error)
	CreateAdminUser(ctx context.Context, arg sqlc.CreateAdminUserParams) (sqlc.CreateAdminUserRow, error)
	CreateToken(ctx context.Context, arg sqlc.CreateTokenParams) (sqlc.Jwtoken, error)
	IsTokenBlacklisted(ctx context.Context, token string) (pgtype.Bool, error)
	BlacklistToken(ctx context.Context, token string) error
	GetUserByID(ctx context.Context, id pgtype.UUID) (sqlc.GetUserByIDRow, error)
	IsUserInAnyWorkspace(ctx context.Context, userID pgtype.UUID) (bool, error)
}

type AuthService struct {
	repo          AuthRepository
	kafkaProducer sarama.SyncProducer
	redis         *redis.Client
	cfg           *config.Config
}

func NewAuthService(repo AuthRepository, kafka sarama.SyncProducer, redis *redis.Client, cfg *config.Config) *AuthService {
	return &AuthService{
		repo:          repo,
		kafkaProducer: kafka,
		redis:         redis,
		cfg:           cfg,
	}
}

// ---- Helpers ----

func generateOTP() string {
	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	return fmt.Sprintf("%06d", r.Intn(1000000))
}

const (
	OtpTTL     = 15 * time.Minute
	PendingTTL = 10 * time.Minute
	KafkaTopic = "otp-notifications"
)

// ---- Business Logic ----

func (s *AuthService) RequestAdminSignUp(ctx context.Context, req auth_dto.SignUpRequest) error {
	existing, err := s.repo.GetUserByEmail(ctx, req.Email)
	if err == nil {
		if !existing.IsAdmin.Bool {
			return errs.NewConflictError("Email already registered as a standard user", false)
		}
		// Existing admin — resend OTP so they can sign in without a dead end.
		return s.sendOTP(ctx, req.Email, "SIGNIN")
	}

	// Force IsAdmin to true for this flow
	req.IsAdmin = true

	otp := generateOTP()

	otpKey := fmt.Sprintf("AUTH:OTP:%s", req.Email)
	if err := s.redis.Set(ctx, otpKey, otp, OtpTTL).Err(); err != nil {
		return err
	}

	pendingKey := fmt.Sprintf("AUTH:PENDING:%s", req.Email)
	pendingData, _ := json.Marshal(req)
	if err := s.redis.Set(ctx, pendingKey, pendingData, PendingTTL).Err(); err != nil {
		return err
	}

	msgPayload := map[string]string{
		"email": req.Email,
		"otp":   otp,
		"type":  "SIGNUP",
	}
	payloadBytes, _ := json.Marshal(msgPayload)

	msg := &sarama.ProducerMessage{
		Topic: KafkaTopic,
		Value: sarama.StringEncoder(payloadBytes),
	}
	_, _, err = s.kafkaProducer.SendMessage(msg)
	return err
}

func (s *AuthService) RequestSignIn(ctx context.Context, req auth_dto.SignInRequest) error {
	// 1. Check if user exists
	user, err := s.repo.GetUserByEmail(ctx, req.Email)
	if err != nil {
		return errors.New("user not found")
	}

	// 2. Check if admin
	if user.IsAdmin.Bool {
		return errors.New("admin users must use /auth/admin/signin")
	}

	// 3. Check workspace membership
	inWorkspace, err := s.repo.IsUserInAnyWorkspace(ctx, user.ID)
	if err != nil {
		return fmt.Errorf("failed to check workspace membership: %w", err)
	}
	if !inWorkspace {
		return errors.New("user not invited to any workspace")
	}

	return s.sendOTP(ctx, req.Email, "SIGNIN")
}

func (s *AuthService) RequestAdminSignIn(ctx context.Context, req auth_dto.SignInRequest) error {
	// 1. Check if user exists
	user, err := s.repo.GetUserByEmail(ctx, req.Email)
	if err != nil {
		return errors.New("user not found")
	}

	// 2. Check if admin
	if !user.IsAdmin.Bool {
		return errors.New("not an admin user")
	}

	return s.sendOTP(ctx, req.Email, "SIGNIN")
}

func (s *AuthService) sendOTP(ctx context.Context, email, msgType string) error {
	// Generate OTP
	otp := generateOTP()

	// Store OTP in Redis
	otpKey := fmt.Sprintf("AUTH:OTP:%s", email)
	if err := s.redis.Set(ctx, otpKey, otp, OtpTTL).Err(); err != nil {
		return err
	}

	// Send OTP via Kafka
	msgPayload := map[string]string{
		"email": email,
		"otp":   otp,
		"type":  msgType,
	}
	payloadBytes, _ := json.Marshal(msgPayload)

	msg := &sarama.ProducerMessage{
		Topic: KafkaTopic,
		Value: sarama.StringEncoder(payloadBytes),
	}
	_, _, err := s.kafkaProducer.SendMessage(msg)
	return err
}

func (s *AuthService) VerifyOTP(ctx context.Context, req auth_dto.VerifyRequest) (*auth_dto.AuthResponse, error) {
	// 1. Validate OTP
	otpKey := fmt.Sprintf("AUTH:OTP:%s", req.Email)
	storedOtp, err := s.redis.Get(ctx, otpKey).Result()
	if err != nil {
		return nil, errors.New("invalid or expired OTP")
	}
	if storedOtp != req.OTP {
		return nil, errors.New("incorrect OTP")
	}

	var user sqlc.GetUserByEmailRow
	var userID pgtype.UUID

	user, err = s.repo.GetUserByEmail(ctx, req.Email)
	if err != nil {
		pendingKey := fmt.Sprintf("AUTH:PENDING:%s", req.Email)
		pendingData, err := s.redis.Get(ctx, pendingKey).Result()
		if err != nil {
			return nil, errors.New("user not found and no pending signup")
		}

		var signUpReq auth_dto.SignUpRequest
		json.Unmarshal([]byte(pendingData), &signUpReq)

		if signUpReq.IsAdmin {
			newUser, err := s.repo.CreateAdminUser(ctx, sqlc.CreateAdminUserParams{
				Email:         signUpReq.Email,
				Name:          signUpReq.Name,
				PreferredName: pgtype.Text{String: signUpReq.PreferredName, Valid: signUpReq.PreferredName != ""},
				Bio:           pgtype.Text{String: "", Valid: false}, // Default
				AvatarUrl:     pgtype.Text{String: "", Valid: false},
			})
			if err != nil {
				return nil, fmt.Errorf("failed to create admin user: %w", err)
			}
			user = sqlc.GetUserByEmailRow{
				ID:        newUser.ID,
				Email:     newUser.Email,
				Name:      newUser.Name,
				Bio:       newUser.Bio,
				AvatarUrl: newUser.AvatarUrl,
				IsAdmin:   newUser.IsAdmin,
				CreatedAt: newUser.CreatedAt,
				UpdatedAt: newUser.UpdatedAt,
			}
			userID = newUser.ID
		} else {
			newUser, err := s.repo.CreateUser(ctx, sqlc.CreateUserParams{
				Email:         signUpReq.Email,
				Name:          signUpReq.Name,
				PreferredName: pgtype.Text{String: signUpReq.PreferredName, Valid: signUpReq.PreferredName != ""},
				Bio:           pgtype.Text{String: "", Valid: false}, // Default
				AvatarUrl:     pgtype.Text{String: "", Valid: false},
			})
			if err != nil {
				return nil, fmt.Errorf("failed to create user: %w", err)
			}
			user = sqlc.GetUserByEmailRow{
				ID:        newUser.ID,
				Email:     newUser.Email,
				Name:      newUser.Name,
				Bio:       newUser.Bio,
				AvatarUrl: newUser.AvatarUrl,
				IsAdmin:   newUser.IsAdmin,
				CreatedAt: newUser.CreatedAt,
				UpdatedAt: newUser.UpdatedAt,
			}
			userID = newUser.ID
		}

		s.redis.Del(ctx, pendingKey)
	} else {
		userID = user.ID
	}

	userIDStr := fmt.Sprintf("%x", userID.Bytes) // UUID to string
	tokens, err := jwt.GenerateToken(userIDStr, s.cfg.JWT.Access.Expiry, s.cfg.JWT.Refresh.Expiry, s.cfg.JWT.Secret)
	if err != nil {
		return nil, err
	}

	_, err = s.repo.CreateToken(ctx, sqlc.CreateTokenParams{
		UserID:    userID,
		Token:     tokens.RefreshToken,
		ExpiresAt: pgtype.Timestamp{Time: time.Unix(tokens.RtExpires, 0), Valid: true},
	})
	if err != nil {
		return nil, err
	}

	// 5. Cleanup OTP
	s.redis.Del(ctx, otpKey)

	// 6. Return Response
	return &auth_dto.AuthResponse{
		AccessToken:  tokens.AccessToken,
		RefreshToken: tokens.RefreshToken,
		User: auth_dto.UserProfile{
			ID:            userIDStr,
			Email:         user.Email,
			Name:          user.Name,
			PreferredName: user.PreferredName.String,
			AvatarURL:     user.AvatarUrl.String,
			IsAdmin:       user.IsAdmin.Bool,
			CreatedAt:     user.CreatedAt.Time,
		},
	}, nil
}

func (s *AuthService) verifyToken(tokenString string) (go_jwt.MapClaims, error) {
	return jwt.ValidateToken(tokenString, s.cfg.JWT.Secret)
}

func (s *AuthService) RefreshToken(ctx context.Context, req auth_dto.RefreshRequest) (*auth_dto.AuthResponse, error) {
	// 1. Parse Token
	claims, err := s.verifyToken(req.RefreshToken)
	if err != nil {
		return nil, err
	}

	// 2. Check Blacklist/DB
	isBlacklisted, err := s.repo.IsTokenBlacklisted(ctx, req.RefreshToken)
	if err == nil && isBlacklisted.Bool {
		return nil, errors.New("token is blacklisted")
	}

	// 3. Rotate (Generate New)
	userIDStr := claims["user_id"].(string)

	// Validate User ID format
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		return nil, errors.New("invalid user id format in token")
	}

	tokens, err := jwt.GenerateToken(userIDStr, s.cfg.JWT.Access.Expiry, s.cfg.JWT.Refresh.Expiry, s.cfg.JWT.Secret)
	if err != nil {
		return nil, err
	}

	if err := s.repo.BlacklistToken(ctx, req.RefreshToken); err != nil {
		return nil, fmt.Errorf("failed to revoke old token: %w", err)
	}

	// Store new token
	pgUserID := pgtype.UUID{Bytes: userID, Valid: true}
	_, err = s.repo.CreateToken(ctx, sqlc.CreateTokenParams{
		UserID:    pgUserID,
		Token:     tokens.RefreshToken,
		ExpiresAt: pgtype.Timestamp{Time: time.Unix(tokens.RtExpires, 0), Valid: true},
	})
	if err != nil {
		return nil, err
	}

	return &auth_dto.AuthResponse{
		AccessToken:  tokens.AccessToken,
		RefreshToken: tokens.RefreshToken,
	}, nil
}

func (s *AuthService) Logout(ctx context.Context, req auth_dto.LogoutRequest) error {
	if _, err := s.verifyToken(req.RefreshToken); err != nil {
		return errs.NewBadRequestError(err.Error(), false, nil, nil, nil)
	}

	isBlacklisted, err := s.repo.IsTokenBlacklisted(ctx, req.RefreshToken)
	if err == nil && isBlacklisted.Bool {
		return errs.NewBadRequestError("token is blacklisted", false, nil, nil, nil)
	}

	return s.repo.BlacklistToken(ctx, req.RefreshToken)
}

func (s *AuthService) WhoAmI(ctx context.Context, userID string) (*auth_dto.UserProfile, error) {
	// Validate User ID format
	parsedUUID, err := uuid.Parse(userID)
	if err != nil {
		return nil, errors.New("invalid user id format")
	}

	user, err := s.repo.GetUserByID(ctx, pgtype.UUID{Bytes: parsedUUID, Valid: true})
	if err != nil {
		return nil, sqlerr.HandleError(err)
	}

	return &auth_dto.UserProfile{
		ID:            userID,
		Email:         user.Email,
		Name:          user.Name,
		PreferredName: user.PreferredName.String,
		AvatarURL:     user.AvatarUrl.String,
		IsAdmin:       user.IsAdmin.Bool,
		CreatedAt:     user.CreatedAt.Time,
	}, nil
}
