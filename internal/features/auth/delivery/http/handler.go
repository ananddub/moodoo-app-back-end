package auth_http

import (
	"context"
	"log/slog"
	"moodo/internal/api/dto"
	"moodo/internal/api/handler"
	auth_dto "moodo/internal/features/auth/dto"
	"moodo/internal/pkg/errors/errs"

	"strings"

	"github.com/gofiber/fiber/v2"
)

type AuthService interface {
	RequestAdminSignUp(ctx context.Context, req auth_dto.SignUpRequest) error
	RequestAdminSignIn(ctx context.Context, req auth_dto.SignInRequest) error
	RequestSignIn(ctx context.Context, req auth_dto.SignInRequest) error
	VerifyOTP(ctx context.Context, req auth_dto.VerifyRequest) (*auth_dto.AuthResponse, error)
	RefreshToken(ctx context.Context, req auth_dto.RefreshRequest) (*auth_dto.AuthResponse, error)
	Logout(ctx context.Context, req auth_dto.LogoutRequest) error
	WhoAmI(ctx context.Context, userID string) (*auth_dto.UserProfile, error)
}

type AuthHandler struct {
	handler.Base
	service AuthService
}

func NewAuthHandler(service AuthService, log *slog.Logger) *AuthHandler {
	return &AuthHandler{
		Base:    handler.NewBase(log),
		service: service,
	}
}

// AdminSignUp godoc
// @Summary Register a new admin user
// @Description Initiate admin sign up flow, sends OTP to email
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body auth_dto.SignUpRequest true "SignUp Request"
// @Success 200 {object} auth_dto.SuccessResponse "OTP sent successfully"
// @Failure 400 {object} auth_dto.ErrorResponse "Invalid request"
// @Failure 500 {object} auth_dto.ErrorResponse "Internal server error"
// @Router /auth/admin/signup [post]
func (h *AuthHandler) AdminSignUp(c *fiber.Ctx) error {
	var req auth_dto.SignUpRequest
	if err := h.ParseBody(c, &req); err != nil {
		return err
	}

	if err := h.ValidateStruct(c, req); err != nil {
		return err
	}

	if err := h.service.RequestAdminSignUp(c.Context(), req); err != nil {
		h.Log.Error("AdminSignUp: Failed to request sign up", "email", req.Email, "error", err)
		return h.SendError(c, errs.NewInternalServerError().WithMessage(err.Error()))
	}

	h.Log.Info("AdminSignUp: OTP sent successfully", "email", req.Email)
	return c.JSON(dto.Response[struct{}]{
		Status:       "success",
		Message:      "OTP sent to email",
		Successfully: true,
	})
}

// AdminSignIn godoc
// @Summary Sign in admin user
// @Description Initiate admin sign in flow, sends OTP to email
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body auth_dto.SignInRequest true "SignIn Request"
// @Success 200 {object} auth_dto.SuccessResponse "OTP sent successfully"
// @Failure 400 {object} auth_dto.ErrorResponse "Invalid request"
// @Failure 401 {object} auth_dto.ErrorResponse "User not found"
// @Router /auth/admin/signin [post]
func (h *AuthHandler) AdminSignIn(c *fiber.Ctx) error {
	var req auth_dto.SignInRequest
	if err := h.ParseBody(c, &req); err != nil {
		return err
	}

	if err := h.ValidateStruct(c, req); err != nil {
		return err
	}

	if err := h.service.RequestAdminSignIn(c.Context(), req); err != nil {
		h.Log.Warn("AdminSignIn: Failed to request sign in", "email", req.Email, "error", err)
		return h.SendError(c, errs.NewUnauthorizedError(err.Error(), false))
	}

	h.Log.Info("AdminSignIn: OTP sent successfully", "email", req.Email)
	return c.JSON(dto.Response[struct{}]{
		Status:       "success",
		Message:      "OTP sent to email",
		Successfully: true,
	})
}

// SignIn godoc
// @Summary Sign in existing user
// @Description Initiate sign in flow, sends OTP to email
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body auth_dto.SignInRequest true "SignIn Request"
// @Success 200 {object} auth_dto.SuccessResponse "OTP sent successfully"
// @Failure 400 {object} auth_dto.ErrorResponse "Invalid request"
// @Failure 401 {object} auth_dto.ErrorResponse "User not found"
// @Router /auth/signin [post]
func (h *AuthHandler) SignIn(c *fiber.Ctx) error {
	var req auth_dto.SignInRequest
	if err := h.ParseBody(c, &req); err != nil {
		return err
	}

	if err := h.ValidateStruct(c, req); err != nil {
		return err
	}

	if err := h.service.RequestSignIn(c.Context(), req); err != nil {
		h.Log.Warn("SignIn: Failed to request sign in", "email", req.Email, "error", err)
		return h.SendError(c, errs.NewUnauthorizedError(err.Error(), false))
	}

	h.Log.Info("SignIn: OTP sent successfully", "email", req.Email)
	return c.JSON(dto.Response[struct{}]{
		Status:       "success",
		Message:      "OTP sent to email",
		Successfully: true,
	})
}

// Verify godoc
// @Summary Verify OTP and Get Tokens
// @Description Verify the OTP sent to email and receive Access/Refresh tokens
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body auth_dto.VerifyRequest true "Verify Request"
// @Success 200 {object} auth_dto.AuthSuccessResponse "Authentication successful"
// @Failure 400 {object} auth_dto.ErrorResponse "Invalid request"
// @Failure 401 {object} auth_dto.ErrorResponse "Invalid OTP"
// @Router /auth/verify [post]
func (h *AuthHandler) Verify(c *fiber.Ctx) error {
	var req auth_dto.VerifyRequest
	if err := h.ParseBody(c, &req); err != nil {
		return err
	}

	if err := h.ValidateStruct(c, req); err != nil {
		return err
	}

	res, err := h.service.VerifyOTP(c.Context(), req)
	if err != nil {
		h.Log.Warn("Verify: Failed to verify OTP", "email", req.Email, "error", err)
		return h.SendError(c, errs.NewUnauthorizedError(err.Error(), false))
	}

	h.Log.Info("Verify: OTP verified successfully", "email", req.Email)
	return c.JSON(dto.Response[auth_dto.AuthResponse]{
		Status:       "success",
		Message:      "OTP verified",
		Successfully: true,
		Data:         res,
	})
}

// RefreshToken godoc
// @Summary Refresh Access Token
// @Description Get a new Access Token using a valid Refresh Token
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body auth_dto.RefreshRequest true "Refresh Request"
// @Success 200 {object} auth_dto.AuthSuccessResponse "Token refreshed successfully"
// @Failure 400 {object} auth_dto.ErrorResponse "Invalid request"
// @Failure 401 {object} auth_dto.ErrorResponse "Invalid refresh token"
// @Router /auth/refresh [post]
func (h *AuthHandler) RefreshToken(c *fiber.Ctx) error {
	var req auth_dto.RefreshRequest
	if err := h.ParseBody(c, &req); err != nil {
		return err
	}

	res, err := h.service.RefreshToken(c.Context(), req)
	if err != nil {
		h.Log.Warn("RefreshToken: Failed to refresh token", "error", err)
		return h.SendError(c, errs.NewUnauthorizedError(err.Error(), false))
	}

	h.Log.Info("RefreshToken: Token refreshed successfully")
	return c.JSON(dto.Response[auth_dto.AuthResponse]{
		Status:       "success",
		Message:      "Token refreshed",
		Successfully: true,
		Data:         res,
	})
}

// Logout godoc
// @Summary Logout User
// @Description Revoke the Refresh Token
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body auth_dto.LogoutRequest true "Logout Request"
// @Success 200 {object} auth_dto.SuccessResponse "Logged out successfully"
// @Failure 400 {object} auth_dto.ErrorResponse "Invalid request"
// @Failure 500 {object} auth_dto.ErrorResponse "Internal server error"
// @Router /auth/logout [post]
func (h *AuthHandler) Logout(c *fiber.Ctx) error {
	var req auth_dto.LogoutRequest
	if err := h.ParseBody(c, &req); err != nil {
		return err
	}

	if err := h.service.Logout(c.Context(), req); err != nil {
		h.Log.Error("Logout: Failed to logout", "error", err)
		if strings.Contains(err.Error(), "token") {
			return h.SendError(c, errs.NewBadRequestError(err.Error(), false, nil, nil, nil))
		}
		return h.SendError(c, errs.NewInternalServerError().WithMessage(err.Error()))
	}

	return c.JSON(dto.Response[struct{}]{
		Status:       "success",
		Message:      "Logged out successfully",
		Successfully: true,
	})
}

// WhoAmI godoc
// @Summary Get Current User Profile
// @Description Get the profile of the currently authenticated user
// @Tags Auth
// @Accept json
// @Produce json
// @Success 200 {object} auth_dto.AuthSuccessResponse "User profile retrieved successfully"
// @Failure 401 {object} auth_dto.ErrorResponse "Unauthorized"
// @Failure 404 {object} auth_dto.ErrorResponse "User not found"
// @Router /auth/whoami [get]
func (h *AuthHandler) WhoAmI(c *fiber.Ctx) error {
	userID, err := h.GetUserIDString(c)
	if err != nil {
		return err
	}

	res, err := h.service.WhoAmI(c.Context(), userID)
	if err != nil {
		h.Log.Error("WhoAmI: Failed to get user profile", "error", err)
		if strings.Contains(err.Error(), "user not found") {
			return h.SendError(c, errs.NewNotFoundError(err.Error(), false, nil))
		}
		return h.SendError(c, errs.NewInternalServerError().WithMessage(err.Error()))
	}

	h.Log.Info("WhoAmI: User profile retrieved successfully", "user_id", userID)
	return c.JSON(dto.Response[auth_dto.UserProfile]{
		Status:       "success",
		Message:      "User profile retrieved",
		Successfully: true,
		Data:         res,
	})
}
