package service

import (
	"context"
	"errors"

	"moodo/gen/sqlc"
	"moodo/internal/features/resource/dto"
	"moodo/internal/features/resource/repository"
	workspace_repository "moodo/internal/features/workspace/repository"
	"moodo/internal/pkg/errors/errs"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

type ResourceService interface {
	CreateResource(ctx context.Context, req dto.CreateResourceRequest, userID uuid.UUID) (*dto.ResourceResponse, error)
	GetResource(ctx context.Context, id uuid.UUID, userID uuid.UUID) (*dto.ResourceResponse, error)
	ListResources(ctx context.Context, workspaceID uuid.UUID) ([]dto.ResourceResponse, error)
	UpdateResource(ctx context.Context, id uuid.UUID, req dto.UpdateResourceRequest, userID uuid.UUID) (*dto.ResourceResponse, error)
	DeleteResource(ctx context.Context, id uuid.UUID, userID uuid.UUID) error
	LogView(ctx context.Context, resourceID, userID uuid.UUID) error
}

type resourceService struct {
	repo   repository.ResourceRepository
	wsRepo workspace_repository.WorkspaceRepository
}

func NewResourceService(repo repository.ResourceRepository, wsRepo workspace_repository.WorkspaceRepository) ResourceService {
	return &resourceService{
		repo:   repo,
		wsRepo: wsRepo,
	}
}

func (s *resourceService) CreateResource(ctx context.Context, req dto.CreateResourceRequest, userID uuid.UUID) (*dto.ResourceResponse, error) {
	resource, err := s.repo.CreateResource(ctx, req, userID)
	if err != nil {
		return nil, err
	}
	return toResourceResponse(resource), nil
}

func (s *resourceService) GetResource(ctx context.Context, id uuid.UUID, userID uuid.UUID) (*dto.ResourceResponse, error) {
	resource, err := s.repo.GetResource(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errs.NewNotFoundError("Resource not found", false, nil)
		}
		return nil, err
	}

	// Verify the caller is an accepted member of this workspace via DB.
	workspaceID := uuid.UUID(resource.WorkspaceID.Bytes)
	_, memberErr := s.wsRepo.GetWorkspaceMemberID(ctx,
		pgtype.UUID{Bytes: workspaceID, Valid: true},
		pgtype.UUID{Bytes: userID, Valid: true},
	)
	if memberErr != nil {
		return nil, errs.NewForbiddenError("Only workspace members can view resources", false)
	}

	return toResourceResponse(resource), nil
}

func (s *resourceService) ListResources(ctx context.Context, workspaceID uuid.UUID) ([]dto.ResourceResponse, error) {
	resources, err := s.repo.ListResources(ctx, workspaceID)
	if err != nil {
		return nil, err
	}

	responses := make([]dto.ResourceResponse, len(resources))
	for i, r := range resources {
		responses[i] = *toResourceResponse(&r)
	}

	return responses, nil
}

func (s *resourceService) UpdateResource(ctx context.Context, id uuid.UUID, req dto.UpdateResourceRequest, userID uuid.UUID) (*dto.ResourceResponse, error) {

	existing, err := s.repo.GetResource(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errs.NewNotFoundError("Resource not found", false, nil)
		}
		return nil, err
	}

	if uuid.UUID(existing.CreatedBy.Bytes) != userID {
		return nil, errs.NewForbiddenError("Only the creator can update this resource", false)
	}

	updatedResource, err := s.repo.UpdateResource(ctx, id, req)
	if err != nil {
		return nil, err
	}

	return toResourceResponse(updatedResource), nil
}

func (s *resourceService) DeleteResource(ctx context.Context, id uuid.UUID, userID uuid.UUID) error {

	existing, err := s.repo.GetResource(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return errs.NewNotFoundError("Resource not found", false, nil)
		}
		return err
	}

	if uuid.UUID(existing.CreatedBy.Bytes) != userID {
		return errs.NewForbiddenError("Only the creator can delete this resource", false)
	}

	return s.repo.DeleteResource(ctx, id)
}

func (s *resourceService) LogView(ctx context.Context, resourceID, userID uuid.UUID) error {
	return s.repo.LogResourceView(ctx, resourceID, userID)
}

func toResourceResponse(r *sqlc.Resource) *dto.ResourceResponse {
	var description, url *string
	if r.Description.Valid {
		description = &r.Description.String
	}
	if r.Url.Valid {
		url = &r.Url.String
	}

	createdBy := uuid.UUID(r.CreatedBy.Bytes)

	return &dto.ResourceResponse{
		ID:          uuid.UUID(r.ID.Bytes),
		WorkspaceID: uuid.UUID(r.WorkspaceID.Bytes),
		Name:        r.Name,
		Description: description,
		URL:         url,
		Type:        r.Type,
		CreatedBy:   createdBy,
		CreatedAt:   r.CreatedAt.Time,
		UpdatedAt:   r.UpdatedAt.Time,
	}
}
