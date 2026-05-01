package repository

import (
	"context"

	"moodo/gen/sqlc"
	"moodo/internal/features/resource/dto"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

type ResourceRepository interface {
	CreateResource(ctx context.Context, req dto.CreateResourceRequest, userID uuid.UUID) (*sqlc.Resource, error)
	GetResource(ctx context.Context, id uuid.UUID) (*sqlc.Resource, error)
	ListResources(ctx context.Context, workspaceID uuid.UUID) ([]sqlc.Resource, error)
	UpdateResource(ctx context.Context, id uuid.UUID, req dto.UpdateResourceRequest) (*sqlc.Resource, error)
	DeleteResource(ctx context.Context, id uuid.UUID) error
	LogResourceView(ctx context.Context, resourceID, userID uuid.UUID) error
}

type resourceRepository struct {
	queries *sqlc.Queries
}

func NewResourceRepository(queries *sqlc.Queries) ResourceRepository {
	return &resourceRepository{
		queries: queries,
	}
}

func (r *resourceRepository) CreateResource(ctx context.Context, req dto.CreateResourceRequest, userID uuid.UUID) (*sqlc.Resource, error) {
	args := sqlc.CreateResourceParams{
		WorkspaceID: pgtype.UUID{Bytes: req.WorkspaceID, Valid: true},
		Name:        req.Name,
		Description: toPgText(req.Description),
		Url:         toPgText(req.URL),
		Type:        req.Type,
		CreatedBy:   pgtype.UUID{Bytes: userID, Valid: true},
	}

	resource, err := r.queries.CreateResource(ctx, args)
	if err != nil {
		return nil, err
	}

	return &resource, nil
}

func (r *resourceRepository) GetResource(ctx context.Context, id uuid.UUID) (*sqlc.Resource, error) {
	resource, err := r.queries.GetResourceById(ctx, pgtype.UUID{Bytes: [16]byte(id), Valid: true})
	if err != nil {
		return nil, err
	}
	return &resource, nil
}

func (r *resourceRepository) ListResources(ctx context.Context, workspaceID uuid.UUID) ([]sqlc.Resource, error) {
	return r.queries.GetResourceByWorkspaceId(ctx, pgtype.UUID{Bytes: [16]byte(workspaceID), Valid: true})
}

func (r *resourceRepository) UpdateResource(ctx context.Context, id uuid.UUID, req dto.UpdateResourceRequest) (*sqlc.Resource, error) {
	resource, err := r.queries.UpdateResource(ctx, sqlc.UpdateResourceParams{
		ID:          pgtype.UUID{Bytes: id, Valid: true},
		Name:        req.Name,
		Description: toPgText(req.Description),
		Url:         toPgText(req.URL),
		Type:        req.Type,
	})
	if err != nil {
		return nil, err
	}
	return &resource, nil
}

func (r *resourceRepository) DeleteResource(ctx context.Context, id uuid.UUID) error {
	_, err := r.queries.DeleteResource(ctx, pgtype.UUID{Bytes: id, Valid: true})
	return err
}

func (r *resourceRepository) LogResourceView(ctx context.Context, resourceID, userID uuid.UUID) error {
	return r.queries.LogResourceView(ctx, sqlc.LogResourceViewParams{
		ResourceID: pgtype.UUID{Bytes: resourceID, Valid: true},
		UserID:     pgtype.UUID{Bytes: userID, Valid: true},
	})
}

func toPgText(s string) pgtype.Text {
	if s == "" {
		return pgtype.Text{Valid: false}
	}
	return pgtype.Text{String: s, Valid: true}
}
