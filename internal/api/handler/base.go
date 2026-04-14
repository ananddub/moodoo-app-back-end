package handler

import (
	"errors"
	"log/slog"

	"moodo/internal/api/dto"
	"moodo/internal/pkg/errors/errs"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

// Base provides shared utilities for all feature handlers.
// Embed this struct in your handler to get sendError, HandleServiceError,
// ParseBody, Validate, and GetUserID for free.
type Base struct {
	Log      *slog.Logger
	Validate *validator.Validate
}

func NewBase(log *slog.Logger) Base {
	return Base{
		Log:      log,
		Validate: validator.New(),
	}
}

// SendError sends a standardized error response.
func (b *Base) SendError(c *fiber.Ctx, httpErr *errs.HTTPError) error {
	return c.Status(httpErr.Status).JSON(dto.Response[dto.Empty]{
		Status:       "error",
		Message:      httpErr.Message,
		Successfully: false,
		Error:        httpErr,
	})
}

// HandleServiceError maps a service error to the correct HTTP response.
// Known errors (*errs.HTTPError) are sent as-is; unknown errors become 500.
func (b *Base) HandleServiceError(c *fiber.Ctx, err error, logMsg string) error {
	var httpErr *errs.HTTPError
	if errors.As(err, &httpErr) {
		return b.SendError(c, httpErr)
	}
	b.Log.Error(logMsg, "error", err)
	return b.SendError(c, errs.NewInternalServerError().WithMessage(err.Error()))
}

// ParseBody parses the request body and returns a bad request error on failure.
func (b *Base) ParseBody(c *fiber.Ctx, out interface{}) error {
	if err := c.BodyParser(out); err != nil {
		return b.SendError(c, errs.NewBadRequestError("Invalid request body", false, nil, nil, nil))
	}
	return nil
}

// ValidateStruct validates a struct and returns a validation error on failure.
func (b *Base) ValidateStruct(c *fiber.Ctx, s interface{}) error {
	if err := b.Validate.Struct(s); err != nil {
		return b.SendError(c, errs.ValidationError(err))
	}
	return nil
}

// GetUserID extracts and parses the user ID from the Fiber context.
// Returns the UUID and nil on success, or sends an error response and returns a non-nil error.
func (b *Base) GetUserID(c *fiber.Ctx) (uuid.UUID, error) {
	userIDStr, ok := c.Locals("user_id").(string)
	if !ok {
		return uuid.Nil, b.SendError(c, errs.NewUnauthorizedError("User not authenticated", false))
	}
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		return uuid.Nil, b.SendError(c, errs.NewUnauthorizedError("Invalid user ID", false))
	}
	return userID, nil
}

// GetUserIDString extracts the user ID as a string from the Fiber context.
// For handlers that only need the string form (auth, mood, workspace, users).
func (b *Base) GetUserIDString(c *fiber.Ctx) (string, error) {
	userID, ok := c.Locals("user_id").(string)
	if !ok {
		return "", b.SendError(c, errs.NewUnauthorizedError("User not authenticated", false))
	}
	return userID, nil
}
