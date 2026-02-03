package mood_repository

import (
	"context"
	"moodo/gen/sqlc"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

// MoodRepository defines the interface for mood data access
type MoodRepository interface {
	CreateUserMood(ctx context.Context, workspaceMemberID pgtype.UUID, x, y int32) (sqlc.UserMoodo, error)
	GetUserMoodHistory(ctx context.Context, workspaceMemberID pgtype.UUID, limit int32) ([]sqlc.GetUserMoodHistoryRow, error)
	GetWorkspaceMemberID(ctx context.Context, workspaceID, userID pgtype.UUID) (pgtype.UUID, error)
	GetMoodWithXandY(ctx context.Context, x, y int32) (sqlc.Mood, error)
	GetAllMoods(ctx context.Context) ([]sqlc.Mood, error)
	GetWorkspaceMoodsByDateRange(ctx context.Context, workspaceID pgtype.UUID, start, end time.Time) ([]sqlc.GetWorkspaceMoodsByDateRangeRow, error)
	GetWorkspaceMoodAggregates(ctx context.Context, workspaceID pgtype.UUID, start, end time.Time) (sqlc.GetWorkspaceMoodAggregatesRow, error)
	GetMemberMoodAggregates(ctx context.Context, workspaceID pgtype.UUID, start, end time.Time) ([]sqlc.GetMemberMoodAggregatesRow, error)
}

type moodRepository struct {
	db *sqlc.Queries
}

func NewMoodRepository(db *sqlc.Queries) MoodRepository {
	return &moodRepository{db: db}
}

func (r *moodRepository) CreateUserMood(ctx context.Context, workspaceMemberID pgtype.UUID, x, y int32) (sqlc.UserMoodo, error) {
	return r.db.CreateUserMood(ctx, sqlc.CreateUserMoodParams{
		WorkspaceMembersID: workspaceMemberID,
		X:                  x,
		Y:                  y,
	})
}

func (r *moodRepository) GetUserMoodHistory(ctx context.Context, workspaceMemberID pgtype.UUID, limit int32) ([]sqlc.GetUserMoodHistoryRow, error) {
	return r.db.GetUserMoodHistory(ctx, sqlc.GetUserMoodHistoryParams{
		WorkspaceMembersID: workspaceMemberID,
		Limit:              limit,
	})
}

func (r *moodRepository) GetWorkspaceMemberID(ctx context.Context, workspaceID, userID pgtype.UUID) (pgtype.UUID, error) {
	return r.db.GetWorkspaceMemberID(ctx, sqlc.GetWorkspaceMemberIDParams{
		WorkspaceID: workspaceID,
		UserID:      userID,
	})
}

func (r *moodRepository) GetMoodWithXandY(ctx context.Context, x, y int32) (sqlc.Mood, error) {
	return r.db.GetMoodWithXandY(ctx, sqlc.GetMoodWithXandYParams{
		Column1: x,
		Column2: y,
	})
}

func (r *moodRepository) GetAllMoods(ctx context.Context) ([]sqlc.Mood, error) {
	return r.db.GetAllMoods(ctx)
}

func (r *moodRepository) GetWorkspaceMoodsByDateRange(ctx context.Context, workspaceID pgtype.UUID, start, end time.Time) ([]sqlc.GetWorkspaceMoodsByDateRangeRow, error) {
	return r.db.GetWorkspaceMoodsByDateRange(ctx, sqlc.GetWorkspaceMoodsByDateRangeParams{
		WorkspaceID: workspaceID,
		CreatedAt:   pgtype.Timestamp{Time: start, Valid: true},
		CreatedAt_2: pgtype.Timestamp{Time: end, Valid: true},
	})
}

func (r *moodRepository) GetWorkspaceMoodAggregates(ctx context.Context, workspaceID pgtype.UUID, start, end time.Time) (sqlc.GetWorkspaceMoodAggregatesRow, error) {
	return r.db.GetWorkspaceMoodAggregates(ctx, sqlc.GetWorkspaceMoodAggregatesParams{
		WorkspaceID: workspaceID,
		CreatedAt:   pgtype.Timestamp{Time: start, Valid: true},
		CreatedAt_2: pgtype.Timestamp{Time: end, Valid: true},
	})
}

func (r *moodRepository) GetMemberMoodAggregates(ctx context.Context, workspaceID pgtype.UUID, start, end time.Time) ([]sqlc.GetMemberMoodAggregatesRow, error) {
	return r.db.GetMemberMoodAggregates(ctx, sqlc.GetMemberMoodAggregatesParams{
		WorkspaceID: workspaceID,
		CreatedAt:   pgtype.Timestamp{Time: start, Valid: true},
		CreatedAt_2: pgtype.Timestamp{Time: end, Valid: true},
	})
}
