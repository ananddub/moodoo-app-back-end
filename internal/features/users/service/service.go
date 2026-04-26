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
)

const (
	UploadURLExpiry = 15 * time.Minute
)

type UserRepository interface {
	GetUserByID(ctx context.Context, userID string) (sqlc.GetUserByIDRow, error)
	UpdateUserProfile(ctx context.Context, userID, name, preferredName, bio string) (sqlc.UpdateUserProfileRow, error)
	UpdateUserAvatarURL(ctx context.Context, userID, avatarURL string) (sqlc.UpdateUserAvatarURLRow, error)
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

	uploadURL, err := s.storage.GenerateUploadURL(ctx, key, "image/jpeg", UploadURLExpiry)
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
