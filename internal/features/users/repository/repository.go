package users_repository

import (
	"context"

	"moodo/gen/sqlc"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

type UserRepository struct {
	db *sqlc.Queries
}

func NewUserRepository(db *sqlc.Queries) *UserRepository {
	return &UserRepository{db: db}
}

// GetUserByID retrieves a user by their ID
func (r *UserRepository) GetUserByID(ctx context.Context, userID string) (sqlc.GetUserByIDRow, error) {
	uid, err := uuid.Parse(userID)
	if err != nil {
		return sqlc.GetUserByIDRow{}, err
	}
	return r.db.GetUserByID(ctx, pgtype.UUID{Bytes: uid, Valid: true})
}

// UpdateUserProfile updates user profile fields (name, preferred_name, bio)
func (r *UserRepository) UpdateUserProfile(ctx context.Context, userID, name, preferredName, bio string) (sqlc.UpdateUserProfileRow, error) {
	uid, err := uuid.Parse(userID)
	if err != nil {
		return sqlc.UpdateUserProfileRow{}, err
	}
	return r.db.UpdateUserProfile(ctx, sqlc.UpdateUserProfileParams{
		ID:      pgtype.UUID{Bytes: uid, Valid: true},
		Column2: name,          // interface{} - COALESCE handles empty string
		Column3: preferredName, // interface{} - COALESCE handles empty string
		Column4: bio,           // interface{} - COALESCE handles empty string
	})
}

// CountSharedResources counts resources created by the user (optionally scoped to a workspace).
func (r *UserRepository) CountSharedResources(ctx context.Context, userID uuid.UUID, workspaceID pgtype.UUID) (int64, error) {
	return r.db.CountUserSharedResources(ctx, sqlc.CountUserSharedResourcesParams{
		CreatedBy: pgtype.UUID{Bytes: userID, Valid: true},
		Column2:   workspaceID,
	})
}

// CountConsumedResources counts distinct resources viewed by the user (optionally workspace-scoped).
func (r *UserRepository) CountConsumedResources(ctx context.Context, userID uuid.UUID, workspaceID pgtype.UUID) (int64, error) {
	return r.db.CountUserConsumedResources(ctx, sqlc.CountUserConsumedResourcesParams{
		UserID:  pgtype.UUID{Bytes: userID, Valid: true},
		Column2: workspaceID,
	})
}

// CountCheckins counts mood check-ins by the user (optionally workspace-scoped).
func (r *UserRepository) CountCheckins(ctx context.Context, userID uuid.UUID, workspaceID pgtype.UUID) (int64, error) {
	return r.db.CountUserCheckins(ctx, sqlc.CountUserCheckinsParams{
		UserID:  pgtype.UUID{Bytes: userID, Valid: true},
		Column2: workspaceID,
	})
}

// UpdateUserAvatarURL updates the user's avatar URL
func (r *UserRepository) UpdateUserAvatarURL(ctx context.Context, userID, avatarURL string) (sqlc.UpdateUserAvatarURLRow, error) {
	uid, err := uuid.Parse(userID)
	if err != nil {
		return sqlc.UpdateUserAvatarURLRow{}, err
	}
	return r.db.UpdateUserAvatarURL(ctx, sqlc.UpdateUserAvatarURLParams{
		ID:        pgtype.UUID{Bytes: uid, Valid: true},
		AvatarUrl: pgtype.Text{String: avatarURL, Valid: true},
	})
}
