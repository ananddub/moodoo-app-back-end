package payment_http

import (
	"errors"
	"log/slog"

	"moodo/internal/api/dto"
	"moodo/internal/features/subscription/service"
	"moodo/internal/pkg/errors/errs"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
)

type PaymentHandler struct {
	service  service.PaymentService
	validate *validator.Validate
	log      *slog.Logger
}

func NewPaymentHandler(service service.PaymentService, log *slog.Logger) *PaymentHandler {
	return &PaymentHandler{
		service:  service,
		validate: validator.New(),
		log:      log,
	}
}

func (h *PaymentHandler) sendError(c *fiber.Ctx, httpErr *errs.HTTPError) error {
	return c.Status(httpErr.Status).JSON(dto.Response[dto.Empty]{
		Status:       "error",
		Message:      httpErr.Message,
		Successfully: false,
		Error:        httpErr,
	})
}

func (h *PaymentHandler) handleServiceError(c *fiber.Ctx, err error, logMsg string) error {
	var httpErr *errs.HTTPError
	if errors.As(err, &httpErr) {
		return h.sendError(c, httpErr)
	}
	h.log.Error(logMsg, "error", err)
	return h.sendError(c, errs.NewInternalServerError().WithMessage(err.Error()))
}
