package mood_dto

import "time"

// SubmitMoodRequest represents the request to submit a mood
type SubmitMoodRequest struct {
	X int `json:"x" validate:"required,min=0,max=10"`
	Y int `json:"y" validate:"required,min=0,max=10"`
}

// MoodResponse represents a single mood entry
type MoodResponse struct {
	ID        int32     `json:"id"`
	X         int32     `json:"x"`
	Y         int32     `json:"y"`
	MoodName  string    `json:"mood_name"`
	CreatedAt time.Time `json:"created_at"`
}

// MoodAnalysis represents the analysis of workspace moods
type MoodAnalysis struct {
	Period       string              `json:"period"` // "weekly" or "monthly"
	StartDate    time.Time           `json:"start_date"`
	EndDate      time.Time           `json:"end_date"`
	TotalEntries int64               `json:"total_entries"`
	AverageX     float64             `json:"average_x"`
	AverageY     float64             `json:"average_y"`
	MoodName     string              `json:"mood_name"` // Based on avg x,y
	Distribution map[string]int      `json:"distribution"`
	MemberMoods  []MemberMoodSummary `json:"member_moods,omitempty"`
}

// MemberMoodSummary represents individual member's mood summary
type MemberMoodSummary struct {
	UserID     string  `json:"user_id"`
	UserName   string  `json:"user_name"`
	AverageX   float64 `json:"average_x"`
	AverageY   float64 `json:"average_y"`
	MoodName   string  `json:"mood_name"`
	EntryCount int64   `json:"entry_count"`
}
