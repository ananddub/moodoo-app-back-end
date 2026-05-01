package users_dto

import "time"

// UpdateProfileRequest - request to update user profile
type UpdateProfileRequest struct {
	Name          string `json:"name" validate:"omitempty,min=2,max=100"`
	PreferredName string `json:"preferred_name" validate:"omitempty,max=100"`
	Bio           string `json:"bio" validate:"omitempty,max=500"`
}

// ProfileResponse - user profile response
type ProfileResponse struct {
	ID            string    `json:"id"`
	Email         string    `json:"email"`
	Name          string    `json:"name"`
	PreferredName string    `json:"preferred_name,omitempty"`
	Bio           string    `json:"bio,omitempty"`
	AvatarURL     string    `json:"avatar_url,omitempty"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// UploadURLResponse - response for avatar upload URL
type UploadURLResponse struct {
	UploadURL string `json:"upload_url"`
	Key       string `json:"key"`
	ExpiresIn int    `json:"expires_in"` // seconds
}

// AvatarURLResponse - response for avatar view URL
type AvatarURLResponse struct {
	URL string `json:"url"` // permanent public URL
}

// ConfirmUploadRequest - request to confirm avatar upload
type ConfirmUploadRequest struct {
	Key string `json:"key" validate:"required"`
}

// UserStatsResponse - aggregate stats for the current user
type UserStatsResponse struct {
	CheckinCount            int64 `json:"checkin_count"`
	SharedResourceCount     int64 `json:"shared_resource_count"`
	ConsumedResourceCount   int64 `json:"consumed_resource_count"`
}

// ErrorResponse - error response for swagger documentation
type ErrorResponse struct {
	Status       string `json:"status"`
	Message      string `json:"message"`
	Successfully bool   `json:"successfully"`
}
