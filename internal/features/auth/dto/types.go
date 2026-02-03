package auth_dto

import "time"

type SignUpRequest struct {
	Email         string `json:"email" validate:"required,email"`
	Name          string `json:"name" validate:"required,min=2"`
	PreferredName string `json:"preferred_name"`
	IsAdmin       bool   `json:"is_admin"`
}

type SignInRequest struct {
	Email string `json:"email" validate:"required,email"`
}

type VerifyRequest struct {
	Email string `json:"email" validate:"required,email"`
	OTP   string `json:"otp" validate:"required,len=6"`
}

type RefreshRequest struct {
	RefreshToken string `json:"refresh_token" validate:"required"`
}

type LogoutRequest struct {
	RefreshToken string `json:"refresh_token" validate:"required"` // To delete it from DB
}

type UserProfile struct {
	ID            string    `json:"id"`
	Email         string    `json:"email"`
	Name          string    `json:"name"`
	PreferredName string    `json:"preferred_name"`
	AvatarURL     string    `json:"avatar_url"`
	IsAdmin       bool      `json:"is_admin"`
	CreatedAt     time.Time `json:"created_at"`
}

type AuthResponse struct {
	AccessToken  string      `json:"access_token"`
	RefreshToken string      `json:"refresh_token"`
	User         UserProfile `json:"user"`
}

// Swagger response types
type SuccessResponse struct {
	Status       string `json:"status" example:"success"`
	Message      string `json:"message" example:"Operation completed successfully"`
	Successfully bool   `json:"successfully" example:"true"`
}

type ErrorResponse struct {
	Status       string       `json:"status" example:"error"`
	Message      string       `json:"message" example:"Something went wrong"`
	Successfully bool         `json:"successfully" example:"false"`
	Error        *ErrorDetail `json:"error,omitempty"`
}

type ErrorDetail struct {
	Code    int    `json:"code" example:"400"`
	Message string `json:"message" example:"Validation failed"`
	Error   any    `json:"error,omitempty"`
}

type AuthSuccessResponse struct {
	Status       string        `json:"status" example:"success"`
	Message      string        `json:"message" example:"Authentication successful"`
	Successfully bool          `json:"successfully" example:"true"`
	Data         *AuthResponse `json:"data"`
}
