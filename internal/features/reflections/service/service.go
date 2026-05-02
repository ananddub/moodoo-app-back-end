package reflections_service

import (
	"context"
	"errors"
	"fmt"

	"moodo/gen/sqlc"
	reflections_dto "moodo/internal/features/reflections/dto"
	reflections_repo "moodo/internal/features/reflections/repository"
	"moodo/internal/pkg/errors/errs"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

type ReflectionsService struct {
	repo reflections_repo.ReflectionsRepository
}

func NewReflectionsService(repo reflections_repo.ReflectionsRepository) *ReflectionsService {
	return &ReflectionsService{repo: repo}
}

func (s *ReflectionsService) CreateReflection(ctx context.Context, userID uuid.UUID, req reflections_dto.CreateReflectionRequest) (*reflections_dto.ReflectionResponse, error) {
	wsUUID, err := parseWorkspaceID(req.WorkspaceID)
	if err != nil {
		return nil, errs.NewBadRequestError("invalid workspace id", false, nil, nil, nil)
	}

	pgUserID := pgtype.UUID{Bytes: userID, Valid: true}
	pgWsID := pgtype.UUID{Bytes: wsUUID, Valid: true}

	var moodName pgtype.Text
	var moodX, moodY pgtype.Int4

	latest, err := s.repo.GetLatestUserMoodInWorkspace(ctx, pgWsID, pgUserID)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return nil, fmt.Errorf("failed to fetch mood snapshot: %w", err)
	}
	if err == nil {
		moodX = pgtype.Int4{Int32: latest.X, Valid: true}
		moodY = pgtype.Int4{Int32: latest.Y, Valid: true}
		moodName = latest.MoodName
	}

	row, err := s.repo.CreateReflection(ctx, sqlc.CreateReflectionParams{
		UserID:      pgUserID,
		WorkspaceID: pgWsID,
		Body:        req.Body,
		MoodName:    moodName,
		MoodX:       moodX,
		MoodY:       moodY,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create reflection: %w", err)
	}

	return toResponse(row), nil
}

func (s *ReflectionsService) ListReflections(ctx context.Context, userID uuid.UUID, workspaceID string, limit, offset int, search string) (*reflections_dto.ListReflectionsResponse, error) {
	wsUUID, err := parseWorkspaceID(workspaceID)
	if err != nil {
		return nil, errs.NewBadRequestError("invalid workspace id", false, nil, nil, nil)
	}

	if limit <= 0 {
		limit = 20
	}
	if limit > 50 {
		limit = 50
	}

	pgUserID := pgtype.UUID{Bytes: userID, Valid: true}
	pgWsID := pgtype.UUID{Bytes: wsUUID, Valid: true}

	rows, err := s.repo.ListUserReflections(ctx, pgUserID, pgWsID, search, int32(limit), int32(offset))
	if err != nil {
		return nil, fmt.Errorf("failed to list reflections: %w", err)
	}

	total, err := s.repo.CountUserReflections(ctx, pgUserID, pgWsID, search)
	if err != nil {
		return nil, fmt.Errorf("failed to count reflections: %w", err)
	}

	result := make([]reflections_dto.ReflectionResponse, len(rows))
	for i, r := range rows {
		result[i] = *toResponse(r)
	}

	return &reflections_dto.ListReflectionsResponse{
		Reflections: result,
		Total:       total,
		HasMore:     int64(offset+limit) < total,
	}, nil
}

func (s *ReflectionsService) DeleteReflection(ctx context.Context, userID uuid.UUID, reflectionID string) error {
	refUUID, err := uuid.Parse(reflectionID)
	if err != nil {
		return errs.NewBadRequestError("invalid reflection id", false, nil, nil, nil)
	}

	_, err = s.repo.DeleteReflection(ctx,
		pgtype.UUID{Bytes: refUUID, Valid: true},
		pgtype.UUID{Bytes: userID, Valid: true},
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return errs.NewNotFoundError("reflection not found", false, nil)
		}
		return fmt.Errorf("failed to delete reflection: %w", err)
	}
	return nil
}

func toResponse(r sqlc.UserReflection) *reflections_dto.ReflectionResponse {
	resp := &reflections_dto.ReflectionResponse{
		ID:          uuidToStr(r.ID),
		Body:        r.Body,
		WorkspaceID: uuidToStr(r.WorkspaceID),
		CreatedAt:   r.CreatedAt.Time,
	}
	if r.MoodName.Valid && r.MoodX.Valid && r.MoodY.Valid {
		resp.MoodSnapshot = &reflections_dto.MoodSnapshot{
			MoodName: r.MoodName.String,
			X:        r.MoodX.Int32,
			Y:        r.MoodY.Int32,
		}
	}
	return resp
}

func uuidToStr(u pgtype.UUID) string {
	return fmt.Sprintf("%x-%x-%x-%x-%x", u.Bytes[0:4], u.Bytes[4:6], u.Bytes[6:8], u.Bytes[8:10], u.Bytes[10:16])
}

// parseWorkspaceID accepts both canonical (dashed) and hex-no-dashes UUIDs.
// The frontend tends to carry the no-dashes form (matches OpenFGA tuple
// keys + URL paths), so the body parsers need to be tolerant.
func parseWorkspaceID(s string) (uuid.UUID, error) {
	if u, err := uuid.Parse(s); err == nil {
		return u, nil
	}
	if len(s) == 32 {
		dashed := s[0:8] + "-" + s[8:12] + "-" + s[12:16] + "-" + s[16:20] + "-" + s[20:32]
		return uuid.Parse(dashed)
	}
	return uuid.Nil, fmt.Errorf("invalid workspace id format")
}
