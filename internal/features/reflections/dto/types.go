package reflections_dto

import "time"

type CreateReflectionRequest struct {
	Body        string `json:"body"        validate:"required,min=1,max=1000"`
	WorkspaceID string `json:"workspace_id" validate:"required,uuid"`
}

type MoodSnapshot struct {
	MoodName string `json:"mood_name"`
	X        int32  `json:"x"`
	Y        int32  `json:"y"`
}

type ReflectionResponse struct {
	ID           string        `json:"id"`
	Body         string        `json:"body"`
	WorkspaceID  string        `json:"workspace_id"`
	MoodSnapshot *MoodSnapshot `json:"mood_snapshot"`
	CreatedAt    time.Time     `json:"created_at"`
}

type ListReflectionsResponse struct {
	Reflections []ReflectionResponse `json:"reflections"`
	Total       int64                `json:"total"`
	HasMore     bool                 `json:"has_more"`
}
