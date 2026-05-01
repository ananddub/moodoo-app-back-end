package mood_service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"moodo/gen/sqlc"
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

func (s *MoodService) SubmitMood(ctx context.Context, userID, workspaceID string, x, y int, tags []string) (*mood_dto.MoodResponse, error) {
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

	moodEntry, err := s.repo.CreateUserMood(ctx, memberID, int32(x), int32(y), tags)
	if err != nil {
		return nil, fmt.Errorf("failed to create mood entry: %w", err)
	}

	moodName := s.getMoodName(ctx, int32(x), int32(y))

	return &mood_dto.MoodResponse{
		ID:        moodEntry.ID,
		X:         moodEntry.X,
		Y:         moodEntry.Y,
		MoodName:  moodName,
		Tags:      moodEntry.Tags,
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
		tags := h.Tags
		if tags == nil {
			tags = []string{}
		}
		result[i] = mood_dto.MoodResponse{
			ID:        h.ID,
			X:         h.X,
			Y:         h.Y,
			MoodName:  h.MoodName.String,
			Tags:      tags,
			CreatedAt: h.CreatedAt.Time,
		}
	}

	return result, nil
}

func (s *MoodService) GetAnalysis(ctx context.Context, workspaceID string, days int) (*mood_dto.MoodAnalysis, error) {
	end := time.Now()
	var start time.Time
	var period string
	if days <= 0 {
		start = time.Unix(0, 0).UTC()
		period = "all"
	} else {
		start = end.AddDate(0, 0, -days)
		period = fmt.Sprintf("%dd", days)
	}
	return s.getAnalysis(ctx, workspaceID, period, start, end)
}

func (s *MoodService) GetMyAnalysis(ctx context.Context, userID, workspaceID string, days int) (*mood_dto.MoodAnalysis, error) {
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

	end := time.Now()
	var start time.Time
	var period string
	if days <= 0 {
		start = time.Unix(0, 0).UTC()
		period = "all"
	} else {
		start = end.AddDate(0, 0, -days)
		period = fmt.Sprintf("%dd", days)
	}

	return s.getMemberAnalysis(ctx, memberID, period, start, end)
}

func (s *MoodService) GetMyMoodDailyBreakdown(ctx context.Context, userID, workspaceID string) ([]mood_dto.DailyBreakdownEntry, error) {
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

	monday, friday, days := currentWeekMonToFri()
	rows, err := s.repo.GetMemberDailyMoodBreakdown(ctx, memberID, monday, friday)
	if err != nil {
		return nil, fmt.Errorf("failed to get daily breakdown: %w", err)
	}

	return fillDailySlots(days, rows), nil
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

	distRows, err := s.repo.GetWorkspaceMoodDistribution(ctx, wsID, start, end)
	if err != nil {
		return nil, fmt.Errorf("failed to get mood distribution: %w", err)
	}

	distribution := make(map[string]int, len(distRows))
	for _, d := range distRows {
		if d.MoodName.Valid {
			distribution[d.MoodName.String] = int(d.EntryCount)
		}
	}

	tagRows, err := s.repo.GetTopMoodTags(ctx, wsID, start, end)
	if err != nil {
		return nil, fmt.Errorf("failed to get top mood tags: %w", err)
	}

	topTags := make([]string, 0, len(tagRows))
	for _, t := range tagRows {
		if tag, ok := t.Tag.(string); ok && tag != "" {
			topTags = append(topTags, tag)
		}
	}

	avgX := toFloat64(aggregates.AvgX)
	avgY := toFloat64(aggregates.AvgY)
	avgMoodName := s.getMoodName(ctx, int32(avgX), int32(avgY))

	wsRows, err := s.repo.GetWorkspaceDailyMoodBreakdown(ctx, wsID, start, end)
	if err != nil {
		return nil, fmt.Errorf("failed to get daily breakdown: %w", err)
	}

	return &mood_dto.MoodAnalysis{
		Period:         period,
		StartDate:      start,
		EndDate:        end,
		TotalEntries:   aggregates.TotalEntries,
		AverageX:       avgX,
		AverageY:       avgY,
		MoodName:       avgMoodName,
		TopTags:        topTags,
		Distribution:   distribution,
		DailyBreakdown: rawDailyBreakdown(wsRows),
	}, nil
}

func (s *MoodService) getMemberAnalysis(ctx context.Context, memberID pgtype.UUID, period string, start, end time.Time) (*mood_dto.MoodAnalysis, error) {
	aggregates, err := s.repo.GetMemberMoodAggregates(ctx, memberID, start, end)
	if err != nil {
		return nil, fmt.Errorf("failed to get mood aggregates: %w", err)
	}

	distRows, err := s.repo.GetMemberMoodDistribution(ctx, memberID, start, end)
	if err != nil {
		return nil, fmt.Errorf("failed to get mood distribution: %w", err)
	}

	distribution := make(map[string]int, len(distRows))
	for _, d := range distRows {
		if d.MoodName.Valid {
			distribution[d.MoodName.String] = int(d.EntryCount)
		}
	}

	tagRows, err := s.repo.GetMemberTopMoodTags(ctx, memberID, start, end)
	if err != nil {
		return nil, fmt.Errorf("failed to get top mood tags: %w", err)
	}

	topTags := make([]string, 0, len(tagRows))
	for _, t := range tagRows {
		if tag, ok := t.Tag.(string); ok && tag != "" {
			topTags = append(topTags, tag)
		}
	}

	avgX := toFloat64(aggregates.AvgX)
	avgY := toFloat64(aggregates.AvgY)
	avgMoodName := s.getMoodName(ctx, int32(avgX), int32(avgY))

	dailyRows, err := s.repo.GetMemberDailyMoodBreakdown(ctx, memberID, start, end)
	if err != nil {
		return nil, fmt.Errorf("failed to get daily breakdown: %w", err)
	}

	return &mood_dto.MoodAnalysis{
		Period:         period,
		StartDate:      start,
		EndDate:        end,
		TotalEntries:   aggregates.TotalEntries,
		AverageX:       avgX,
		AverageY:       avgY,
		MoodName:       avgMoodName,
		TopTags:        topTags,
		Distribution:   distribution,
		DailyBreakdown: rawDailyBreakdown(dailyRows),
	}, nil
}

func (s *MoodService) getMoodName(ctx context.Context, x, y int32) string {
	mood, err := s.repo.GetMoodWithXandY(ctx, x, y)
	if err != nil {
		return "unknown"
	}
	return mood.Name
}

// currentWeekMonToFri returns the UTC start of Monday, end of Friday,
// and a slice of the 5 day timestamps for the current ISO week.
func currentWeekMonToFri() (monday, friday time.Time, days []time.Time) {
	now := time.Now().UTC()
	wd := int(now.Weekday())
	if wd == 0 {
		wd = 7 // Sunday -> 7 in ISO
	}
	monday = time.Date(now.Year(), now.Month(), now.Day()-wd+1, 0, 0, 0, 0, time.UTC)
	friday = monday.AddDate(0, 0, 4)
	friday = time.Date(friday.Year(), friday.Month(), friday.Day(), 23, 59, 59, 0, time.UTC)
	days = make([]time.Time, 5)
	for i := range days {
		days[i] = monday.AddDate(0, 0, i)
	}
	return
}

type dailyRow interface {
	date() pgtype.Date
	avgX() float64
	avgY() float64
	count() int64
}

// fillDailySlots builds a fixed 5-entry Mon–Fri slice, inserting nulls for
// days that have no rows in the DB result.
func fillDailySlots[R any](days []time.Time, rows []R) []mood_dto.DailyBreakdownEntry {
	type rowKey struct {
		AvgX       float64
		AvgY       float64
		EntryCount int64
	}
	byDate := map[string]rowKey{}

	// Use type switch to handle both workspace and member row types.
	for _, r := range rows {
		switch v := any(r).(type) {
		case sqlc.GetWorkspaceDailyMoodBreakdownRow:
			byDate[v.DayDate.Time.Format("2006-01-02")] = rowKey{v.AvgX, v.AvgY, v.EntryCount}
		case sqlc.GetMemberDailyMoodBreakdownRow:
			byDate[v.DayDate.Time.Format("2006-01-02")] = rowKey{v.AvgX, v.AvgY, v.EntryCount}
		}
	}

	dayNames := [5]string{"Mon", "Tue", "Wed", "Thu", "Fri"}
	result := make([]mood_dto.DailyBreakdownEntry, 5)
	for i, d := range days {
		key := d.Format("2006-01-02")
		entry := mood_dto.DailyBreakdownEntry{Date: key, Day: dayNames[i]}
		if rk, ok := byDate[key]; ok {
			avgX, avgY := rk.AvgX, rk.AvgY
			entry.AverageX = &avgX
			entry.AverageY = &avgY
			entry.EntryCount = rk.EntryCount
		}
		result[i] = entry
	}
	return result
}

// rawDailyBreakdown converts actual DB rows to DailyBreakdownEntry without padding.
// Works for any date range — only days with data are returned.
func rawDailyBreakdown[R any](rows []R) []mood_dto.DailyBreakdownEntry {
	result := make([]mood_dto.DailyBreakdownEntry, 0, len(rows))
	for _, r := range rows {
		switch v := any(r).(type) {
		case sqlc.GetWorkspaceDailyMoodBreakdownRow:
			avgX, avgY := v.AvgX, v.AvgY
			result = append(result, mood_dto.DailyBreakdownEntry{
				Date:       v.DayDate.Time.Format("2006-01-02"),
				Day:        v.DayDate.Time.Format("Mon"),
				AverageX:   &avgX,
				AverageY:   &avgY,
				EntryCount: v.EntryCount,
			})
		case sqlc.GetMemberDailyMoodBreakdownRow:
			avgX, avgY := v.AvgX, v.AvgY
			result = append(result, mood_dto.DailyBreakdownEntry{
				Date:       v.DayDate.Time.Format("2006-01-02"),
				Day:        v.DayDate.Time.Format("Mon"),
				AverageX:   &avgX,
				AverageY:   &avgY,
				EntryCount: v.EntryCount,
			})
		}
	}
	return result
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
