package auth_handler

import (
	"moodo/internal/common/dto"
	auth_dto "moodo/internal/features/auth/dto"
	auth_service "moodo/internal/features/auth/service"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
)

type AuthHandler struct {
	service  *auth_service.AuthService
	validate *validator.Validate
}

func NewAuthHandler(service *auth_service.AuthService) *AuthHandler {
	return &AuthHandler{
		service:  service,
		validate: validator.New(),
	}
}

// SignUp godoc
// @Summary Register a new user
// @Description Initiate sign up flow, sends OTP to email
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body auth_dto.SignUpRequest true "SignUp Request"
// @Success 200 {object} auth_dto.SuccessResponse "OTP sent successfully"
// @Failure 400 {object} auth_dto.ErrorResponse "Invalid request"
// @Failure 500 {object} auth_dto.ErrorResponse "Internal server error"
// @Router /auth/signup [post]
func (h *AuthHandler) SignUp(c *fiber.Ctx) error {
	var req auth_dto.SignUpRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(dto.Response[struct{}]{
			Status:       "error",
			Message:      "Invalid request body",
			Successfully: false,
			Error: &dto.Error{
				Code:    fiber.StatusBadRequest,
				Message: "Invalid request body",
				Error:   err.Error(),
			},
		})
	}

	if err := h.validate.Struct(req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(dto.Response[struct{}]{
			Status:       "error",
			Message:      err.Error(),
			Successfully: false,
			Error: &dto.Error{
				Code:    fiber.StatusBadRequest,
				Message: err.Error(),
				Error:   err,
			},
		})
	}

	if err := h.service.RequestSignUp(c.Context(), req); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(dto.Response[struct{}]{
			Status:       "error",
			Message:      err.Error(),
			Successfully: false,
			Error: &dto.Error{
				Code:    fiber.StatusInternalServerError,
				Message: err.Error(),
				Error:   err,
			},
		})
	}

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
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(dto.Response[struct{}]{
			Status:       "error",
			Message:      "Invalid request body",
			Successfully: false,
			Error: &dto.Error{
				Code:    fiber.StatusBadRequest,
				Message: "Invalid request body",
				Error:   err.Error(),
			},
		})
	}

	if err := h.validate.Struct(req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(dto.Response[struct{}]{
			Status:       "error",
			Message:      err.Error(),
			Successfully: false,
			Error: &dto.Error{
				Code:    fiber.StatusBadRequest,
				Message: err.Error(),
				Error:   err,
			},
		})
	}

	if err := h.service.RequestSignIn(c.Context(), req); err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(dto.Response[struct{}]{
			Status:       "error",
			Message:      err.Error(),
			Successfully: false,
			Error: &dto.Error{
				Code:    fiber.StatusUnauthorized,
				Message: err.Error(),
				Error:   err,
			},
		})
	}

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
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(dto.Response[struct{}]{
			Status:       "error",
			Message:      "Invalid request body",
			Successfully: false,
			Error: &dto.Error{
				Code:    fiber.StatusBadRequest,
				Message: "Invalid request body",
				Error:   err.Error(),
			},
		})
	}

	if err := h.validate.Struct(req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(dto.Response[struct{}]{
			Status:       "error",
			Message:      err.Error(),
			Successfully: false,
			Error: &dto.Error{
				Code:    fiber.StatusBadRequest,
				Message: err.Error(),
				Error:   err,
			},
		})
	}

	res, err := h.service.VerifyOTP(c.Context(), req)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(dto.Response[struct{}]{
			Status:       "error",
			Message:      err.Error(),
			Successfully: false,
			Error: &dto.Error{
				Code:    fiber.StatusUnauthorized,
				Message: err.Error(),
				Error:   err,
			},
		})
	}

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
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(dto.Response[struct{}]{
			Status:       "error",
			Message:      "Invalid request body",
			Successfully: false,
			Error: &dto.Error{
				Code:    fiber.StatusBadRequest,
				Message: "Invalid request body",
				Error:   err.Error(),
			},
		})
	}

	res, err := h.service.RefreshToken(c.Context(), req)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(dto.Response[struct{}]{
			Status:       "error",
			Message:      err.Error(),
			Successfully: false,
			Error: &dto.Error{
				Code:    fiber.StatusUnauthorized,
				Message: err.Error(),
				Error:   err,
			},
		})
	}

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
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(dto.Response[struct{}]{
			Status:       "error",
			Message:      "Invalid request body",
			Successfully: false,
			Error: &dto.Error{
				Code:    fiber.StatusBadRequest,
				Message: "Invalid request body",
				Error:   err.Error(),
			},
		})
	}

	if err := h.service.Logout(c.Context(), req); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(dto.Response[struct{}]{
			Status:       "error",
			Message:      err.Error(),
			Successfully: false,
			Error: &dto.Error{
				Code:    fiber.StatusInternalServerError,
				Message: err.Error(),
				Error:   err,
			},
		})
	}

	return c.JSON(dto.Response[struct{}]{
		Status:       "success",
		Message:      "Logged out successfully",
		Successfully: true,
	})
}
