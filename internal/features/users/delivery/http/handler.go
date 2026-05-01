package users_http

import (
	"context"
	"log/slog"

	"moodo/internal/api/dto"
	"moodo/internal/api/handler"
	users_dto "moodo/internal/features/users/dto"

	"github.com/gofiber/fiber/v2"
)

type UserService interface {
	GetProfile(ctx context.Context, userID string) (*users_dto.ProfileResponse, error)
	UpdateProfile(ctx context.Context, userID string, req users_dto.UpdateProfileRequest) (*users_dto.ProfileResponse, error)
	GetAvatarUploadURL(ctx context.Context, userID string) (*users_dto.UploadURLResponse, error)
	GetAvatarURL(ctx context.Context, userID string) (*users_dto.AvatarURLResponse, error)
	ConfirmAvatarUpload(ctx context.Context, userID string, key string) (*users_dto.ProfileResponse, error)
	GetStats(ctx context.Context, userID, workspaceID string) (*users_dto.UserStatsResponse, error)
}

type UserHandler struct {
	handler.Base
	service UserService
}

func NewUserHandler(service UserService, log *slog.Logger) *UserHandler {
	return &UserHandler{
		Base:    handler.NewBase(log),
		service: service,
	}
}

// GetProfile godoc
// @Summary Get current user profile
// @Description Get the profile of the currently authenticated user
// @Tags Profile
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} dto.Response[users_dto.ProfileResponse]
// @Failure 401 {object} users_dto.ErrorResponse
// @Router /profile [get]
func (h *UserHandler) GetProfile(c *fiber.Ctx) error {
	userID, err := h.GetUserIDString(c)
	if err != nil {
		return err
	}

	profile, err := h.service.GetProfile(c.Context(), userID)
	if err != nil {
		return h.HandleServiceError(c, err, "GetProfile: Failed to get profile")
	}

	return c.JSON(dto.Response[users_dto.ProfileResponse]{
		Status:       "success",
		Message:      "Profile retrieved",
		Successfully: true,
		Data:         profile,
	})
}

// UpdateProfile godoc
// @Summary Update user profile
// @Description Update the profile of the currently authenticated user
// @Tags Profile
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body users_dto.UpdateProfileRequest true "Update Profile Request"
// @Success 200 {object} dto.Response[users_dto.ProfileResponse]
// @Failure 400 {object} users_dto.ErrorResponse
// @Failure 401 {object} users_dto.ErrorResponse
// @Router /profile [patch]
func (h *UserHandler) UpdateProfile(c *fiber.Ctx) error {
	userID, err := h.GetUserIDString(c)
	if err != nil {
		return err
	}

	var req users_dto.UpdateProfileRequest
	if err := h.ParseBody(c, &req); err != nil {
		return err
	}

	if err := h.ValidateStruct(c, req); err != nil {
		return err
	}

	profile, err := h.service.UpdateProfile(c.Context(), userID, req)
	if err != nil {
		return h.HandleServiceError(c, err, "UpdateProfile: Failed to update profile")
	}

	h.Log.Info("UpdateProfile: Profile updated successfully", "user_id", userID)
	return c.JSON(dto.Response[users_dto.ProfileResponse]{
		Status:       "success",
		Message:      "Profile updated",
		Successfully: true,
		Data:         profile,
	})
}

// GetAvatarUploadURL godoc
// @Summary Get avatar upload URL
// @Description Get a pre-signed URL to upload avatar image
// @Tags Profile
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} dto.Response[users_dto.UploadURLResponse]
// @Failure 401 {object} users_dto.ErrorResponse
// @Router /profile/avatar/upload-url [post]
func (h *UserHandler) GetAvatarUploadURL(c *fiber.Ctx) error {
	userID, err := h.GetUserIDString(c)
	if err != nil {
		return err
	}

	resp, err := h.service.GetAvatarUploadURL(c.Context(), userID)
	if err != nil {
		return h.HandleServiceError(c, err, "GetAvatarUploadURL: Failed to generate upload URL")
	}

	h.Log.Info("GetAvatarUploadURL: Upload URL generated", "user_id", userID)
	return c.JSON(dto.Response[users_dto.UploadURLResponse]{
		Status:       "success",
		Message:      "Upload URL generated",
		Successfully: true,
		Data:         resp,
	})
}

// GetAvatarURL godoc
// @Summary Get avatar URL
// @Description Get the public URL for user's avatar
// @Tags Profile
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} dto.Response[users_dto.AvatarURLResponse]
// @Failure 401 {object} users_dto.ErrorResponse
// @Router /profile/avatar [get]
func (h *UserHandler) GetAvatarURL(c *fiber.Ctx) error {
	userID, err := h.GetUserIDString(c)
	if err != nil {
		return err
	}

	resp, err := h.service.GetAvatarURL(c.Context(), userID)
	if err != nil {
		return h.HandleServiceError(c, err, "GetAvatarURL: Failed to get avatar URL")
	}

	return c.JSON(dto.Response[users_dto.AvatarURLResponse]{
		Status:       "success",
		Message:      "Avatar URL retrieved",
		Successfully: true,
		Data:         resp,
	})
}

// GetStats godoc
// @Summary Get my resource stats
// @Tags Profile
// @Produce json
// @Param workspace_id query string false "Workspace ID (omit for all workspaces)"
// @Success 200 {object} dto.Response[users_dto.UserStatsResponse]
// @Router /users/me/stats [get]
func (h *UserHandler) GetStats(c *fiber.Ctx) error {
	userID, err := h.GetUserIDString(c)
	if err != nil {
		return err
	}

	stats, err := h.service.GetStats(c.Context(), userID, c.Query("workspace_id"))
	if err != nil {
		return h.HandleServiceError(c, err, "failed to get user stats")
	}

	return c.JSON(dto.Response[users_dto.UserStatsResponse]{
		Status:       "success",
		Message:      "stats retrieved successfully",
		Successfully: true,
		Data:         stats,
	})
}

// ConfirmAvatarUpload godoc
// @Summary Confirm avatar upload
// @Description Confirm successful avatar upload and update user's avatar URL
// @Tags Profile
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body users_dto.ConfirmUploadRequest true "Confirm Upload Request"
// @Success 200 {object} dto.Response[users_dto.ProfileResponse]
// @Failure 400 {object} users_dto.ErrorResponse
// @Failure 401 {object} users_dto.ErrorResponse
// @Router /profile/avatar/confirm [post]
func (h *UserHandler) ConfirmAvatarUpload(c *fiber.Ctx) error {
	userID, err := h.GetUserIDString(c)
	if err != nil {
		return err
	}

	var req users_dto.ConfirmUploadRequest
	if err := h.ParseBody(c, &req); err != nil {
		return err
	}

	if err := h.ValidateStruct(c, req); err != nil {
		return err
	}

	profile, err := h.service.ConfirmAvatarUpload(c.Context(), userID, req.Key)
	if err != nil {
		return h.HandleServiceError(c, err, "ConfirmAvatarUpload: Failed to confirm upload")
	}

	h.Log.Info("ConfirmAvatarUpload: Avatar upload confirmed", "user_id", userID)
	return c.JSON(dto.Response[users_dto.ProfileResponse]{
		Status:       "success",
		Message:      "Avatar updated",
		Successfully: true,
		Data:         profile,
	})
}
