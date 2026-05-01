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

// errResponseSent is returned by guard methods (ParseBody, ValidateStruct,
// GetUserID, GetUserIDString) after they have already written an error response.
// AppErrorHandler ignores this sentinel so the response is not overwritten.
var errResponseSent = errors.New("response already sent")

// AppErrorHandler is the Fiber error handler for all app instances (production and tests).
// It converts *errs.HTTPError to a JSON response, and silently absorbs errResponseSent
// (which guard methods return after they've already written an error response).
func AppErrorHandler(c *fiber.Ctx, err error) error {
	if errors.Is(err, errResponseSent) {
		return nil
	}
	var httpErr *errs.HTTPError
	if errors.As(err, &httpErr) {
		return c.Status(httpErr.Status).JSON(dto.Response[dto.Empty]{
			Status:       "error",
			Message:      httpErr.Message,
			Successfully: false,
			Error:        httpErr,
		})
	}
	var fiberErr *fiber.Error
	if errors.As(err, &fiberErr) {
		return c.Status(fiberErr.Code).JSON(dto.Response[dto.Empty]{
			Status:       "error",
			Message:      fiberErr.Message,
			Successfully: false,
		})
	}
	return c.Status(fiber.StatusInternalServerError).JSON(dto.Response[dto.Empty]{
		Status:       "error",
		Message:      "Internal Server Error",
		Successfully: false,
	})
}

// Base provides shared utilities for all feature handlers.
// Embed this struct in your handler to get SendError, HandleServiceError,
// ParseBody, ValidateStruct, GetUserID, and GetUserIDString for free.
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

// SendError writes a standardized error response directly. Use this for
// business-logic errors in handler bodies (e.g. service call failures).
// Returns nil so callers can write `return h.SendError(c, ...)`.
func (b *Base) SendError(c *fiber.Ctx, httpErr *errs.HTTPError) error {
	c.Status(httpErr.Status).JSON(dto.Response[dto.Empty]{ //nolint:errcheck
		Status:       "error",
		Message:      httpErr.Message,
		Successfully: false,
		Error:        httpErr,
	})
	return nil
}

// HandleServiceError maps a service error to the correct HTTP response.
// Known errors (*errs.HTTPError) are sent as-is; unknown errors become 500.
func (b *Base) HandleServiceError(c *fiber.Ctx, err error, logMsg string) error {
	var httpErr *errs.HTTPError
	if errors.As(err, &httpErr) {
		return b.SendError(c, httpErr)
	}
	b.Log.Error(logMsg, "error", err)
	return b.SendError(c, errs.NewInternalServerError())
}

// ParseBody parses the request body. On failure it writes a 400 response and
// returns errResponseSent so the handler exits immediately.
func (b *Base) ParseBody(c *fiber.Ctx, out interface{}) error {
	if err := c.BodyParser(out); err != nil {
		b.SendError(c, errs.NewBadRequestError("Invalid request body", false, nil, nil, nil))
		return errResponseSent
	}
	return nil
}

// ValidateStruct validates a struct. On failure it writes a 400 response and
// returns errResponseSent so the handler exits immediately.
func (b *Base) ValidateStruct(c *fiber.Ctx, s interface{}) error {
	if err := b.Validate.Struct(s); err != nil {
		b.SendError(c, errs.ValidationError(err))
		return errResponseSent
	}
	return nil
}

// GetUserID extracts and parses the user ID from the Fiber context.
// On failure it writes a 401 response and returns errResponseSent.
func (b *Base) GetUserID(c *fiber.Ctx) (uuid.UUID, error) {
	userIDStr, ok := c.Locals("user_id").(string)
	if !ok {
		b.SendError(c, errs.NewUnauthorizedError("User not authenticated", false))
		return uuid.Nil, errResponseSent
	}
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		b.SendError(c, errs.NewUnauthorizedError("Invalid user ID", false))
		return uuid.Nil, errResponseSent
	}
	return userID, nil
}

// GetUserIDString extracts the user ID as a string from the Fiber context.
// On failure it writes a 401 response and returns errResponseSent.
func (b *Base) GetUserIDString(c *fiber.Ctx) (string, error) {
	userID, ok := c.Locals("user_id").(string)
	if !ok {
		b.SendError(c, errs.NewUnauthorizedError("User not authenticated", false))
		return "", errResponseSent
	}
	return userID, nil
}
