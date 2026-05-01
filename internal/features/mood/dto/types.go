package mood_dto

import "time"

type SubmitMoodRequest struct {
	X    int      `json:"x" validate:"gte=0,lte=10"`
	Y    int      `json:"y" validate:"gte=0,lte=10"`
	Tags []string `json:"tags"`
}

type MoodResponse struct {
	ID        int32     `json:"id"`
	X         int32     `json:"x"`
	Y         int32     `json:"y"`
	MoodName  string    `json:"mood_name"`
	Tags      []string  `json:"tags"`
	CreatedAt time.Time `json:"created_at"`
}

type DailyBreakdownEntry struct {
	Date       string   `json:"date"`
	Day        string   `json:"day"`
	AverageX   *float64 `json:"average_x"`
	AverageY   *float64 `json:"average_y"`
	EntryCount int64    `json:"entry_count"`
}

type MoodHistoryBreakdown struct {
	DailyBreakdown []DailyBreakdownEntry `json:"daily_breakdown"`
}

type MoodAnalysis struct {
	Period         string                `json:"period"` // "weekly" or "monthly"
	StartDate      time.Time             `json:"start_date"`
	EndDate        time.Time             `json:"end_date"`
	TotalEntries   int64                 `json:"total_entries"`
	AverageX       float64               `json:"average_x"`
	AverageY       float64               `json:"average_y"`
	MoodName       string                `json:"mood_name"`
	TopTags        []string              `json:"top_tags"`
	Distribution   map[string]int        `json:"distribution"`
	DailyBreakdown []DailyBreakdownEntry `json:"daily_breakdown,omitempty"`
}
