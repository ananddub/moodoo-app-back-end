package support_dto

import (
	"time"

	"github.com/google/uuid"
)

type CreateTicketRequest struct {
	Subject  string `json:"subject" validate:"required"`
	Body     string `json:"body" validate:"required"`
	Priority string `json:"priority"`
}

type ReplyRequest struct {
	Body          string      `json:"body" validate:"required"`
	AttachmentIDs []uuid.UUID `json:"attachment_ids"`
}

type AttachmentResponse struct {
	ID          uuid.UUID `json:"id"`
	Filename    string    `json:"filename"`
	URL         string    `json:"url"`
	SizeBytes   int64     `json:"size_bytes"`
	ContentType string    `json:"content_type"`
	CreatedAt   time.Time `json:"created_at"`
}

type MessageResponse struct {
	ID              uuid.UUID            `json:"id"`
	TicketID        uuid.UUID            `json:"ticket_id"`
	AuthorName      string               `json:"author_name"`
	AuthorAvatarURL *string              `json:"author_avatar_url"`
	IsSupportTeam   bool                 `json:"is_support_team"`
	Body            string               `json:"body"`
	Attachments     []AttachmentResponse `json:"attachments"`
	CreatedAt       time.Time            `json:"created_at"`
}

type TicketListItem struct {
	ID             uuid.UUID `json:"id"`
	DisplayID      string    `json:"display_id"`
	Subject        string    `json:"subject"`
	Status         string    `json:"status"`
	Priority       string    `json:"priority"`
	CreatorName    string    `json:"creator_name"`
	LastActivityAt time.Time `json:"last_activity_at"`
	CreatedAt      time.Time `json:"created_at"`
}

type TicketResponse struct {
	ID               uuid.UUID         `json:"id"`
	DisplayID        string            `json:"display_id"`
	Subject          string            `json:"subject"`
	Status           string            `json:"status"`
	Priority         string            `json:"priority"`
	CreatorName      string            `json:"creator_name"`
	CreatorAvatarURL *string           `json:"creator_avatar_url"`
	LastActivityAt   time.Time         `json:"last_activity_at"`
	CreatedAt        time.Time         `json:"created_at"`
	Messages         []MessageResponse `json:"messages"`
}
