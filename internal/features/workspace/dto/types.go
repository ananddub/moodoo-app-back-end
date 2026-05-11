package workspace_dto

import "time"

type CreateWorkspaceRequest struct {
	Name        string `json:"name" validate:"required,min=3,max=50"`
	Slug        string `json:"slug" validate:"required,min=3,max=50"`
	Description string `json:"description" validate:"max=255"`
	LogoURL     string `json:"logo_url" validate:"omitempty,url"`
}

type UpdateWorkspaceRequest struct {
	Name          string `json:"name"           validate:"omitempty,min=1,max=100"`
	EmployeeRange string `json:"employee_range" validate:"omitempty"`
}

type InviteMembersRequest struct {
	Emails []string `json:"emails" validate:"required,min=1,dive,email"`
}

type WorkspaceStats struct {
	TotalMembers    int64 `json:"total_members"`
	AcceptedMembers int64 `json:"accepted_members"`
	PendingMembers  int64 `json:"pending_members"`
	RejectedMembers int64 `json:"rejected_members"`
	MaxUsers        int32 `json:"max_users"`
	AvailableSeats  int64 `json:"available_seats"`
}

type WorkspaceResponse struct {
	ID            string          `json:"id"`
	Name          string          `json:"name"`
	Slug          string          `json:"slug"`
	Description   string          `json:"description"`
	LogoURL       string          `json:"logo_url"`
	EmployeeRange string          `json:"employee_range,omitempty"`
	IsActive      bool            `json:"is_active"`
	CreatedAt     time.Time       `json:"created_at"`
	UpdatedAt     time.Time       `json:"updated_at"`
	Role          string          `json:"role,omitempty"`
	Stats         *WorkspaceStats `json:"stats,omitempty"`
}

type InvitationResponse struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Slug      string    `json:"slug"`
	LogoURL   string    `json:"logo_url"`
	InvitedAt time.Time `json:"invited_at"`
}

type MemberResponse struct {
	ID            string    `json:"id"`
	Email         string    `json:"email"`
	Name          string    `json:"name"`
	PreferredName string    `json:"preferred_name"`
	AvatarURL     string    `json:"avatar_url"`
	Role          string    `json:"role"` // "admin" or "member" (derived from FGA?) or just "member" for now
	JoinedAt      time.Time `json:"joined_at"`
	Status        string    `json:"status"` // "accepted", "pending", "rejected"
}
