package payment_http

import (
	"log/slog"

	"moodo/internal/api/handler"
	"moodo/internal/features/subscription/service"
)

type PaymentHandler struct {
	handler.Base
	service service.PaymentService
}

func NewPaymentHandler(service service.PaymentService, log *slog.Logger) *PaymentHandler {
	return &PaymentHandler{
		Base:    handler.NewBase(log),
		service: service,
	}
}
