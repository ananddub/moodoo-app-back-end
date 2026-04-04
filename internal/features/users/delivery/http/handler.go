package users_http

import (
	"context"
	"log/slog"
	"strings"

	"moodo/internal/api/dto"
	users_dto "moodo/internal/features/users/dto"
	"moodo/internal/pkg/errors/errs"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
)

type UserService interface {
	GetProfile(ctx context.Context, userID string) (*users_dto.ProfileResponse, error)
	UpdateProfile(ctx context.Context, userID string, req users_dto.UpdateProfileRequest) (*users_dto.ProfileResponse, error)
	GetAvatarUploadURL(ctx context.Context, userID string) (*users_dto.UploadURLResponse, error)
	GetAvatarURL(ctx context.Context, userID string) (*users_dto.AvatarURLResponse, error)
	ConfirmAvatarUpload(ctx context.Context, userID string, key string) (*users_dto.ProfileResponse, error)
}

type UserHandler struct {
	service  UserService
	validate *validator.Validate
	log      *slog.Logger
}

func NewUserHandler(service UserService, log *slog.Logger) *UserHandler {
	return &UserHandler{
		service:  service,
		validate: validator.New(),
		log:      log,
	}
}

// sendError sends a standardized error response
func (h *UserHandler) sendError(c *fiber.Ctx, httpErr *errs.HTTPError) error {
	return c.Status(httpErr.Status).JSON(dto.Response[struct{}]{
		Status:       "error",
		Message:      httpErr.Message,
		Successfully: false,
		Error:        httpErr,
	})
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
	userID, ok := c.Locals("user_id").(string)
	if !ok {
		return h.sendError(c, errs.NewUnauthorizedError("User ID not found in context", false))
	}

	profile, err := h.service.GetProfile(c.Context(), userID)
	if err != nil {
		h.log.Error("GetProfile: Failed to get profile", "error", err)
		if strings.Contains(err.Error(), "user not found") {
			return h.sendError(c, errs.NewNotFoundError(err.Error(), false, nil))
		}
		return h.sendError(c, errs.NewInternalServerError().WithMessage(err.Error()))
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
	userID, ok := c.Locals("user_id").(string)
	if !ok {
		return h.sendError(c, errs.NewUnauthorizedError("User ID not found in context", false))
	}

	var req users_dto.UpdateProfileRequest
	if err := c.BodyParser(&req); err != nil {
		h.log.Error("UpdateProfile: Invalid request body", "error", err)
		return h.sendError(c, errs.NewBadRequestError("Invalid request body", false, nil, nil, nil))
	}

	if err := h.validate.Struct(req); err != nil {
		return h.sendError(c, errs.ValidationError(err))
	}

	profile, err := h.service.UpdateProfile(c.Context(), userID, req)
	if err != nil {
		h.log.Error("UpdateProfile: Failed to update profile", "error", err)
		return h.sendError(c, errs.NewInternalServerError().WithMessage(err.Error()))
	}

	h.log.Info("UpdateProfile: Profile updated successfully", "user_id", userID)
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
	userID, ok := c.Locals("user_id").(string)
	if !ok {
		return h.sendError(c, errs.NewUnauthorizedError("User ID not found in context", false))
	}

	resp, err := h.service.GetAvatarUploadURL(c.Context(), userID)
	if err != nil {
		h.log.Error("GetAvatarUploadURL: Failed to generate upload URL", "error", err)
		return h.sendError(c, errs.NewInternalServerError().WithMessage(err.Error()))
	}

	h.log.Info("GetAvatarUploadURL: Upload URL generated", "user_id", userID)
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
	userID, ok := c.Locals("user_id").(string)
	if !ok {
		return h.sendError(c, errs.NewUnauthorizedError("User ID not found in context", false))
	}

	resp, err := h.service.GetAvatarURL(c.Context(), userID)
	if err != nil {
		h.log.Error("GetAvatarURL: Failed to get avatar URL", "error", err)
		return h.sendError(c, errs.NewInternalServerError().WithMessage(err.Error()))
	}

	return c.JSON(dto.Response[users_dto.AvatarURLResponse]{
		Status:       "success",
		Message:      "Avatar URL retrieved",
		Successfully: true,
		Data:         resp,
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
	userID, ok := c.Locals("user_id").(string)
	if !ok {
		return h.sendError(c, errs.NewUnauthorizedError("User ID not found in context", false))
	}

	var req users_dto.ConfirmUploadRequest
	if err := c.BodyParser(&req); err != nil {
		h.log.Error("ConfirmAvatarUpload: Invalid request body", "error", err)
		return h.sendError(c, errs.NewBadRequestError("Invalid request body", false, nil, nil, nil))
	}

	if err := h.validate.Struct(req); err != nil {
		return h.sendError(c, errs.ValidationError(err))
	}

	profile, err := h.service.ConfirmAvatarUpload(c.Context(), userID, req.Key)
	if err != nil {
		h.log.Error("ConfirmAvatarUpload: Failed to confirm upload", "error", err)
		if strings.Contains(err.Error(), "not found") {
			return h.sendError(c, errs.NewBadRequestError(err.Error(), false, nil, nil, nil))
		}
		return h.sendError(c, errs.NewInternalServerError().WithMessage(err.Error()))
	}

	h.log.Info("ConfirmAvatarUpload: Avatar upload confirmed", "user_id", userID)
	return c.JSON(dto.Response[users_dto.ProfileResponse]{
		Status:       "success",
		Message:      "Avatar updated",
		Successfully: true,
		Data:         profile,
	})
}
