package mood_service

import (
	"context"
	"errors"
	"fmt"
	"time"

	mood_dto "moodo/internal/features/mood/dto"
	mood_repository "moodo/internal/features/mood/repository"
	"moodo/internal/pkg/errors/errs"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

type MoodService struct {
	repo mood_repository.MoodRepository
}

func NewMoodService(repo mood_repository.MoodRepository) *MoodService {
	return &MoodService{repo: repo}
}

func (s *MoodService) SubmitMood(ctx context.Context, userID, workspaceID string, x, y int) (*mood_dto.MoodResponse, error) {
	wsUUID, err := uuid.Parse(workspaceID)
	if err != nil {
		return nil, errors.New("invalid workspace id")
	}
	userUUID, err := uuid.Parse(userID)
	if err != nil {
		return nil, errors.New("invalid user id")
	}

	memberID, err := s.repo.GetWorkspaceMemberID(ctx,
		pgtype.UUID{Bytes: wsUUID, Valid: true},
		pgtype.UUID{Bytes: userUUID, Valid: true},
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errs.NewForbiddenError("you are not a member of this workspace", false)
		}
		return nil, errs.NewInternalServerError()
	}

	moodEntry, err := s.repo.CreateUserMood(ctx, memberID, int32(x), int32(y))
	if err != nil {
		return nil, fmt.Errorf("failed to create mood entry: %w", err)
	}

	moodName := s.getMoodName(ctx, int32(x), int32(y))

	return &mood_dto.MoodResponse{
		ID:        moodEntry.ID,
		X:         moodEntry.X,
		Y:         moodEntry.Y,
		MoodName:  moodName,
		CreatedAt: moodEntry.CreatedAt.Time,
	}, nil
}

// GetMyMoodHistory returns the mood history for the current user
func (s *MoodService) GetMyMoodHistory(ctx context.Context, userID, workspaceID string, limit int) ([]mood_dto.MoodResponse, error) {
	wsUUID, err := uuid.Parse(workspaceID)
	if err != nil {
		return nil, errors.New("invalid workspace id")
	}
	userUUID, err := uuid.Parse(userID)
	if err != nil {
		return nil, errors.New("invalid user id")
	}

	memberID, err := s.repo.GetWorkspaceMemberID(ctx,
		pgtype.UUID{Bytes: wsUUID, Valid: true},
		pgtype.UUID{Bytes: userUUID, Valid: true},
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errs.NewForbiddenError("you are not a member of this workspace", false)
		}
		return nil, errs.NewInternalServerError()
	}

	if limit <= 0 {
		limit = 50
	}
	history, err := s.repo.GetUserMoodHistory(ctx, memberID, int32(limit))
	if err != nil {
		return nil, fmt.Errorf("failed to get mood history: %w", err)
	}

	result := make([]mood_dto.MoodResponse, len(history))
	for i, h := range history {
		result[i] = mood_dto.MoodResponse{
			ID:        h.ID,
			X:         h.X,
			Y:         h.Y,
			MoodName:  h.MoodName.String,
			CreatedAt: h.CreatedAt.Time,
		}
	}

	return result, nil
}

func (s *MoodService) GetWeeklyAnalysis(ctx context.Context, workspaceID string) (*mood_dto.MoodAnalysis, error) {
	end := time.Now()
	start := end.AddDate(0, 0, -7)
	return s.getAnalysis(ctx, workspaceID, "weekly", start, end)
}

func (s *MoodService) GetMonthlyAnalysis(ctx context.Context, workspaceID string) (*mood_dto.MoodAnalysis, error) {
	end := time.Now()
	start := end.AddDate(0, -1, 0)
	return s.getAnalysis(ctx, workspaceID, "monthly", start, end)
}

func (s *MoodService) getAnalysis(ctx context.Context, workspaceID, period string, start, end time.Time) (*mood_dto.MoodAnalysis, error) {
	wsUUID, err := uuid.Parse(workspaceID)
	if err != nil {
		return nil, errors.New("invalid workspace id")
	}
	wsID := pgtype.UUID{Bytes: wsUUID, Valid: true}

	aggregates, err := s.repo.GetWorkspaceMoodAggregates(ctx, wsID, start, end)
	if err != nil {
		return nil, fmt.Errorf("failed to get mood aggregates: %w", err)
	}

	memberAggregates, err := s.repo.GetMemberMoodAggregates(ctx, wsID, start, end)
	if err != nil {
		return nil, fmt.Errorf("failed to get member mood aggregates: %w", err)
	}

	moods, err := s.repo.GetWorkspaceMoodsByDateRange(ctx, wsID, start, end)
	if err != nil {
		return nil, fmt.Errorf("failed to get mood data: %w", err)
	}

	distribution := make(map[string]int)
	for _, m := range moods {
		if m.MoodName.Valid {
			distribution[m.MoodName.String]++
		}
	}

	avgX := toFloat64(aggregates.AvgX)
	avgY := toFloat64(aggregates.AvgY)

	avgMoodName := s.getMoodName(ctx, int32(avgX), int32(avgY))

	memberMoods := make([]mood_dto.MemberMoodSummary, len(memberAggregates))
	for i, ma := range memberAggregates {
		maAvgX := toFloat64(ma.AvgX)
		maAvgY := toFloat64(ma.AvgY)
		memberMoods[i] = mood_dto.MemberMoodSummary{
			UserID:     fmt.Sprintf("%x", ma.UserID.Bytes),
			UserName:   ma.UserName,
			AverageX:   maAvgX,
			AverageY:   maAvgY,
			MoodName:   s.getMoodName(ctx, int32(maAvgX), int32(maAvgY)),
			EntryCount: ma.EntryCount,
		}
	}

	return &mood_dto.MoodAnalysis{
		Period:       period,
		StartDate:    start,
		EndDate:      end,
		TotalEntries: aggregates.TotalEntries,
		AverageX:     avgX,
		AverageY:     avgY,
		MoodName:     avgMoodName,
		Distribution: distribution,
		MemberMoods:  memberMoods,
	}, nil

}

func (s *MoodService) getMoodName(ctx context.Context, x, y int32) string {
	mood, err := s.repo.GetMoodWithXandY(ctx, x, y)
	if err != nil {
		return "unknown"
	}
	return mood.Name
}

func toFloat64(v interface{}) float64 {
	switch val := v.(type) {
	case float64:
		return val
	case float32:
		return float64(val)
	case int64:
		return float64(val)
	case int32:
		return float64(val)
	case int:
		return float64(val)
	case string:
		var f float64
		fmt.Sscanf(val, "%f", &f)
		return f
	case pgtype.Numeric:
		f, _ := val.Float64Value()
		return f.Float64
	default:
		return 0
	}
}
