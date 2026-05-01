package mood_repository

import (
	"context"
	"moodo/gen/sqlc"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

type MoodRepository interface {
	CreateUserMood(ctx context.Context, workspaceMemberID pgtype.UUID, x, y int32, tags []string) (sqlc.CreateUserMoodRow, error)
	GetUserMoodHistory(ctx context.Context, workspaceMemberID pgtype.UUID, limit int32) ([]sqlc.GetUserMoodHistoryRow, error)
	GetWorkspaceMemberID(ctx context.Context, workspaceID, userID pgtype.UUID) (pgtype.UUID, error)
	GetMoodWithXandY(ctx context.Context, x, y int32) (sqlc.Mood, error)
	GetAllMoods(ctx context.Context) ([]sqlc.Mood, error)
	GetWorkspaceMoodDistribution(ctx context.Context, workspaceID pgtype.UUID, start, end time.Time) ([]sqlc.GetWorkspaceMoodDistributionRow, error)
	GetWorkspaceMoodAggregates(ctx context.Context, workspaceID pgtype.UUID, start, end time.Time) (sqlc.GetWorkspaceMoodAggregatesRow, error)
	GetTopMoodTags(ctx context.Context, workspaceID pgtype.UUID, start, end time.Time) ([]sqlc.GetTopMoodTagsRow, error)
	GetWorkspaceDailyMoodBreakdown(ctx context.Context, workspaceID pgtype.UUID, start, end time.Time) ([]sqlc.GetWorkspaceDailyMoodBreakdownRow, error)
	GetMemberDailyMoodBreakdown(ctx context.Context, memberID pgtype.UUID, start, end time.Time) ([]sqlc.GetMemberDailyMoodBreakdownRow, error)
	GetMemberMoodAggregates(ctx context.Context, memberID pgtype.UUID, start, end time.Time) (sqlc.GetMemberMoodAggregatesRow, error)
	GetMemberMoodDistribution(ctx context.Context, memberID pgtype.UUID, start, end time.Time) ([]sqlc.GetMemberMoodDistributionRow, error)
	GetMemberTopMoodTags(ctx context.Context, memberID pgtype.UUID, start, end time.Time) ([]sqlc.GetMemberTopMoodTagsRow, error)
}

type moodRepository struct {
	db *sqlc.Queries
}

func NewMoodRepository(db *sqlc.Queries) MoodRepository {
	return &moodRepository{db: db}
}

func (r *moodRepository) CreateUserMood(ctx context.Context, workspaceMemberID pgtype.UUID, x, y int32, tags []string) (sqlc.CreateUserMoodRow, error) {
	if tags == nil {
		tags = []string{}
	}
	return r.db.CreateUserMood(ctx, sqlc.CreateUserMoodParams{
		WorkspaceMembersID: workspaceMemberID,
		X:                  x,
		Y:                  y,
		Tags:               tags,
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

func (r *moodRepository) GetTopMoodTags(ctx context.Context, workspaceID pgtype.UUID, start, end time.Time) ([]sqlc.GetTopMoodTagsRow, error) {
	return r.db.GetTopMoodTags(ctx, sqlc.GetTopMoodTagsParams{
		WorkspaceID: workspaceID,
		CreatedAt:   pgtype.Timestamp{Time: start, Valid: true},
		CreatedAt_2: pgtype.Timestamp{Time: end, Valid: true},
	})
}

func (r *moodRepository) GetWorkspaceDailyMoodBreakdown(ctx context.Context, workspaceID pgtype.UUID, start, end time.Time) ([]sqlc.GetWorkspaceDailyMoodBreakdownRow, error) {
	return r.db.GetWorkspaceDailyMoodBreakdown(ctx, sqlc.GetWorkspaceDailyMoodBreakdownParams{
		WorkspaceID: workspaceID,
		CreatedAt:   pgtype.Timestamp{Time: start, Valid: true},
		CreatedAt_2: pgtype.Timestamp{Time: end, Valid: true},
	})
}

func (r *moodRepository) GetMemberDailyMoodBreakdown(ctx context.Context, memberID pgtype.UUID, start, end time.Time) ([]sqlc.GetMemberDailyMoodBreakdownRow, error) {
	return r.db.GetMemberDailyMoodBreakdown(ctx, sqlc.GetMemberDailyMoodBreakdownParams{
		WorkspaceMembersID: memberID,
		CreatedAt:          pgtype.Timestamp{Time: start, Valid: true},
		CreatedAt_2:        pgtype.Timestamp{Time: end, Valid: true},
	})
}

func (r *moodRepository) GetWorkspaceMoodDistribution(ctx context.Context, workspaceID pgtype.UUID, start, end time.Time) ([]sqlc.GetWorkspaceMoodDistributionRow, error) {
	return r.db.GetWorkspaceMoodDistribution(ctx, sqlc.GetWorkspaceMoodDistributionParams{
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

func (r *moodRepository) GetMemberMoodAggregates(ctx context.Context, memberID pgtype.UUID, start, end time.Time) (sqlc.GetMemberMoodAggregatesRow, error) {
	return r.db.GetMemberMoodAggregates(ctx, sqlc.GetMemberMoodAggregatesParams{
		WorkspaceMembersID: memberID,
		CreatedAt:          pgtype.Timestamp{Time: start, Valid: true},
		CreatedAt_2:        pgtype.Timestamp{Time: end, Valid: true},
	})
}

func (r *moodRepository) GetMemberMoodDistribution(ctx context.Context, memberID pgtype.UUID, start, end time.Time) ([]sqlc.GetMemberMoodDistributionRow, error) {
	return r.db.GetMemberMoodDistribution(ctx, sqlc.GetMemberMoodDistributionParams{
		WorkspaceMembersID: memberID,
		CreatedAt:          pgtype.Timestamp{Time: start, Valid: true},
		CreatedAt_2:        pgtype.Timestamp{Time: end, Valid: true},
	})
}

func (r *moodRepository) GetMemberTopMoodTags(ctx context.Context, memberID pgtype.UUID, start, end time.Time) ([]sqlc.GetMemberTopMoodTagsRow, error) {
	return r.db.GetMemberTopMoodTags(ctx, sqlc.GetMemberTopMoodTagsParams{
		WorkspaceMembersID: memberID,
		CreatedAt:          pgtype.Timestamp{Time: start, Valid: true},
		CreatedAt_2:        pgtype.Timestamp{Time: end, Valid: true},
	})
}

