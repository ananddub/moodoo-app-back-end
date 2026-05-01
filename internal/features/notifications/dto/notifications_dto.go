package notifications_dto

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

type NotificationUser struct {
	Name      string  `json:"name"`
	AvatarURL *string `json:"avatar_url"`
}

type NotificationResponse struct {
	ID        uuid.UUID         `json:"id"`
	Type      string            `json:"type"`
	Title     string            `json:"title"`
	Message   string            `json:"message"`
	IsRead    bool              `json:"is_read"`
	CreatedAt time.Time         `json:"created_at"`
	User      *NotificationUser `json:"user"`
	Metadata  json.RawMessage   `json:"metadata"`
}

type MarkReadResponse struct {
	ID     uuid.UUID `json:"id"`
	IsRead bool      `json:"is_read"`
}

type MarkAllReadResponse struct {
	UpdatedCount int32 `json:"updated_count"`
}

type BroadcastRequest struct {
	Message string `json:"message" validate:"required,min=1,max=500"`
}
