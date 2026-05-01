package reflections_repository

import (
	"context"

	"moodo/gen/sqlc"

	"github.com/jackc/pgx/v5/pgtype"
)

type ReflectionsRepository interface {
	GetLatestUserMoodInWorkspace(ctx context.Context, workspaceID, userID pgtype.UUID) (sqlc.GetLatestUserMoodInWorkspaceRow, error)
	CreateReflection(ctx context.Context, arg sqlc.CreateReflectionParams) (sqlc.UserReflection, error)
	ListUserReflections(ctx context.Context, userID, workspaceID pgtype.UUID, search string, limit, offset int32) ([]sqlc.UserReflection, error)
	CountUserReflections(ctx context.Context, userID, workspaceID pgtype.UUID, search string) (int64, error)
	DeleteReflection(ctx context.Context, id, userID pgtype.UUID) (pgtype.UUID, error)
}

type reflectionsRepository struct {
	queries *sqlc.Queries
}

func NewReflectionsRepository(queries *sqlc.Queries) ReflectionsRepository {
	return &reflectionsRepository{queries: queries}
}

func (r *reflectionsRepository) GetLatestUserMoodInWorkspace(ctx context.Context, workspaceID, userID pgtype.UUID) (sqlc.GetLatestUserMoodInWorkspaceRow, error) {
	return r.queries.GetLatestUserMoodInWorkspace(ctx, sqlc.GetLatestUserMoodInWorkspaceParams{
		WorkspaceID: workspaceID,
		UserID:      userID,
	})
}

func (r *reflectionsRepository) CreateReflection(ctx context.Context, arg sqlc.CreateReflectionParams) (sqlc.UserReflection, error) {
	return r.queries.CreateReflection(ctx, arg)
}

func (r *reflectionsRepository) ListUserReflections(ctx context.Context, userID, workspaceID pgtype.UUID, search string, limit, offset int32) ([]sqlc.UserReflection, error) {
	return r.queries.ListUserReflections(ctx, sqlc.ListUserReflectionsParams{
		UserID:      userID,
		WorkspaceID: workspaceID,
		Column3:     search,
		Limit:       limit,
		Offset:      offset,
	})
}

func (r *reflectionsRepository) CountUserReflections(ctx context.Context, userID, workspaceID pgtype.UUID, search string) (int64, error) {
	return r.queries.CountUserReflections(ctx, sqlc.CountUserReflectionsParams{
		UserID:      userID,
		WorkspaceID: workspaceID,
		Column3:     search,
	})
}

func (r *reflectionsRepository) DeleteReflection(ctx context.Context, id, userID pgtype.UUID) (pgtype.UUID, error) {
	return r.queries.DeleteReflection(ctx, sqlc.DeleteReflectionParams{
		ID:     id,
		UserID: userID,
	})
}
