package users_service

import (
	"context"
	"fmt"
	"time"

	"moodo/gen/sqlc"
	users_dto "moodo/internal/features/users/dto"
	"moodo/internal/pkg/errors/errs"
	sqlerr "moodo/internal/pkg/errors/sql"
	"moodo/internal/pkg/storage"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

const (
	UploadURLExpiry = 15 * time.Minute
)

type UserRepository interface {
	GetUserByID(ctx context.Context, userID string) (sqlc.GetUserByIDRow, error)
	UpdateUserProfile(ctx context.Context, userID, name, preferredName, bio string) (sqlc.UpdateUserProfileRow, error)
	UpdateUserAvatarURL(ctx context.Context, userID, avatarURL string) (sqlc.UpdateUserAvatarURLRow, error)
	CountSharedResources(ctx context.Context, userID uuid.UUID, workspaceID pgtype.UUID) (int64, error)
	CountConsumedResources(ctx context.Context, userID uuid.UUID, workspaceID pgtype.UUID) (int64, error)
	CountCheckins(ctx context.Context, userID uuid.UUID, workspaceID pgtype.UUID) (int64, error)
}

type UserService struct {
	repo    UserRepository
	storage *storage.S3Storage
}

func NewUserService(repo UserRepository, s3 *storage.S3Storage) *UserService {
	return &UserService{
		repo:    repo,
		storage: s3,
	}
}

func (s *UserService) GetProfile(ctx context.Context, userID string) (*users_dto.ProfileResponse, error) {
	user, err := s.repo.GetUserByID(ctx, userID)
	if err != nil {
		return nil, sqlerr.HandleError(err)
	}

	return &users_dto.ProfileResponse{
		ID:            fmt.Sprintf("%x", user.ID.Bytes),
		Email:         user.Email,
		Name:          user.Name,
		PreferredName: user.PreferredName.String,
		Bio:           user.Bio.String,
		AvatarURL:     user.AvatarUrl.String,
		CreatedAt:     user.CreatedAt.Time,
		UpdatedAt:     user.UpdatedAt.Time,
	}, nil
}

func (s *UserService) UpdateProfile(ctx context.Context, userID string, req users_dto.UpdateProfileRequest) (*users_dto.ProfileResponse, error) {
	user, err := s.repo.UpdateUserProfile(ctx, userID, req.Name, req.PreferredName, req.Bio)
	if err != nil {
		return nil, sqlerr.HandleError(err)
	}

	return &users_dto.ProfileResponse{
		ID:            fmt.Sprintf("%x", user.ID.Bytes),
		Email:         user.Email,
		Name:          user.Name,
		PreferredName: user.PreferredName.String,
		Bio:           user.Bio.String,
		AvatarURL:     user.AvatarUrl.String,
		CreatedAt:     user.CreatedAt.Time,
		UpdatedAt:     user.UpdatedAt.Time,
	}, nil
}

func (s *UserService) GetAvatarUploadURL(ctx context.Context, userID string) (*users_dto.UploadURLResponse, error) {
	key := fmt.Sprintf("avatars/%s/%s.jpg", userID, uuid.New().String())

	uploadURL, err := s.storage.GenerateUploadURL(ctx, key, UploadURLExpiry)
	if err != nil {
		return nil, fmt.Errorf("failed to generate upload URL: %w", err)
	}

	return &users_dto.UploadURLResponse{
		UploadURL: uploadURL,
		Key:       key,
		ExpiresIn: int(UploadURLExpiry.Seconds()),
	}, nil
}

func (s *UserService) GetAvatarURL(ctx context.Context, userID string) (*users_dto.AvatarURLResponse, error) {
	user, err := s.repo.GetUserByID(ctx, userID)
	if err != nil {
		return nil, sqlerr.HandleError(err)
	}

	if user.AvatarUrl.String == "" {
		return &users_dto.AvatarURLResponse{URL: ""}, nil
	}

	return &users_dto.AvatarURLResponse{
		URL: user.AvatarUrl.String,
	}, nil
}

func (s *UserService) GetStats(ctx context.Context, userID, workspaceID string) (*users_dto.UserStatsResponse, error) {
	uid, err := uuid.Parse(userID)
	if err != nil {
		return nil, errs.NewBadRequestError("invalid user id", false, nil, nil, nil)
	}

	var pgWsID pgtype.UUID // Valid: false = NULL = no workspace filter
	if workspaceID != "" {
		wsUUID, err := uuid.Parse(workspaceID)
		if err != nil {
			return nil, errs.NewBadRequestError("invalid workspace_id", false, nil, nil, nil)
		}
		pgWsID = pgtype.UUID{Bytes: wsUUID, Valid: true}
	}

	checkins, err := s.repo.CountCheckins(ctx, uid, pgWsID)
	if err != nil {
		return nil, fmt.Errorf("failed to count checkins: %w", err)
	}

	shared, err := s.repo.CountSharedResources(ctx, uid, pgWsID)
	if err != nil {
		return nil, fmt.Errorf("failed to count shared resources: %w", err)
	}

	consumed, err := s.repo.CountConsumedResources(ctx, uid, pgWsID)
	if err != nil {
		return nil, fmt.Errorf("failed to count consumed resources: %w", err)
	}

	return &users_dto.UserStatsResponse{
		CheckinCount:          checkins,
		SharedResourceCount:   shared,
		ConsumedResourceCount: consumed,
	}, nil
}

func (s *UserService) ConfirmAvatarUpload(ctx context.Context, userID string, key string) (*users_dto.ProfileResponse, error) {
	exists, err := s.storage.ObjectExists(ctx, key)
	if err != nil {
		return nil, fmt.Errorf("failed to verify upload: %w", err)
	}
	if !exists {
		return nil, errs.NewNotFoundError("Avatar not found at the specified key", false, nil)
	}

	avatarURL := s.storage.GetPublicURL(key)

	user, err := s.repo.UpdateUserAvatarURL(ctx, userID, avatarURL)
	if err != nil {
		return nil, sqlerr.HandleError(err)
	}

	return &users_dto.ProfileResponse{
		ID:            fmt.Sprintf("%x", user.ID.Bytes),
		Email:         user.Email,
		Name:          user.Name,
		PreferredName: user.PreferredName.String,
		Bio:           user.Bio.String,
		AvatarURL:     user.AvatarUrl.String,
		CreatedAt:     user.CreatedAt.Time,
		UpdatedAt:     user.UpdatedAt.Time,
	}, nil
}
