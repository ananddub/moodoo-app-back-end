package support_http

import (
	"log/slog"

	"moodo/internal/api/dto"
	"moodo/internal/api/handler"
	support_dto "moodo/internal/features/support/dto"
	support_service "moodo/internal/features/support/service"
	"moodo/internal/pkg/errors/errs"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type SupportHandler struct {
	handler.Base
	service support_service.SupportService
}

func NewSupportHandler(service support_service.SupportService, log *slog.Logger) *SupportHandler {
	return &SupportHandler{
		Base:    handler.NewBase(log),
		service: service,
	}
}

// ListTickets returns all tickets for the authenticated user.
// @Summary List support tickets
// @Tags support
// @Produce json
// @Success 200 {object} dto.Response[[]support_dto.TicketListItem]
// @Router /support/tickets [get]
func (h *SupportHandler) ListTickets(c *fiber.Ctx) error {
	userID, err := h.GetUserID(c)
	if err != nil {
		return err
	}

	tickets, err := h.service.ListTickets(c.Context(), userID)
	if err != nil {
		return h.HandleServiceError(c, err, "Failed to list tickets")
	}

	return c.JSON(dto.Response[[]support_dto.TicketListItem]{
		Status:       "success",
		Message:      "Tickets retrieved successfully",
		Successfully: true,
		Data:         &tickets,
	})
}

// GetTicket returns a single ticket with all messages (creator only).
// @Summary Get support ticket
// @Tags support
// @Produce json
// @Param id path string true "Ticket ID"
// @Success 200 {object} dto.Response[support_dto.TicketResponse]
// @Router /support/tickets/{id} [get]
func (h *SupportHandler) GetTicket(c *fiber.Ctx) error {
	userID, err := h.GetUserID(c)
	if err != nil {
		return err
	}

	ticketID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return h.SendError(c, errs.NewBadRequestError("Invalid ticket ID", false, nil, nil, nil))
	}

	ticket, err := h.service.GetTicket(c.Context(), ticketID, userID)
	if err != nil {
		return h.HandleServiceError(c, err, "Failed to get ticket")
	}

	return c.JSON(dto.Response[support_dto.TicketResponse]{
		Status:       "success",
		Message:      "Ticket retrieved successfully",
		Successfully: true,
		Data:         ticket,
	})
}

// CreateTicket opens a new support ticket.
// @Summary Create support ticket
// @Tags support
// @Accept json
// @Produce json
// @Param request body support_dto.CreateTicketRequest true "Create Ticket Request"
// @Success 201 {object} dto.Response[support_dto.TicketResponse]
// @Router /support/tickets [post]
func (h *SupportHandler) CreateTicket(c *fiber.Ctx) error {
	userID, err := h.GetUserID(c)
	if err != nil {
		return err
	}

	var req support_dto.CreateTicketRequest
	if err := h.ParseBody(c, &req); err != nil {
		return err
	}

	if err := h.ValidateStruct(c, req); err != nil {
		return err
	}

	ticket, err := h.service.CreateTicket(c.Context(), req, userID)
	if err != nil {
		return h.HandleServiceError(c, err, "Failed to create ticket")
	}

	return c.Status(fiber.StatusCreated).JSON(dto.Response[support_dto.TicketResponse]{
		Status:       "success",
		Message:      "Ticket created successfully",
		Successfully: true,
		Data:         ticket,
	})
}

// ReplyToTicket adds a message to an existing ticket.
// @Summary Reply to support ticket
// @Tags support
// @Accept json
// @Produce json
// @Param id path string true "Ticket ID"
// @Param request body support_dto.ReplyRequest true "Reply Request"
// @Success 200 {object} dto.Response[support_dto.TicketResponse]
// @Router /support/tickets/{id}/reply [post]
func (h *SupportHandler) ReplyToTicket(c *fiber.Ctx) error {
	userID, err := h.GetUserID(c)
	if err != nil {
		return err
	}

	ticketID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return h.SendError(c, errs.NewBadRequestError("Invalid ticket ID", false, nil, nil, nil))
	}

	var req support_dto.ReplyRequest
	if err := h.ParseBody(c, &req); err != nil {
		return err
	}

	if err := h.ValidateStruct(c, req); err != nil {
		return err
	}

	ticket, err := h.service.ReplyToTicket(c.Context(), ticketID, req, userID)
	if err != nil {
		return h.HandleServiceError(c, err, "Failed to reply to ticket")
	}

	return c.JSON(dto.Response[support_dto.TicketResponse]{
		Status:       "success",
		Message:      "Reply added successfully",
		Successfully: true,
		Data:         ticket,
	})
}

// UploadAttachment uploads a file attachment for use in a reply.
// @Summary Upload support attachment
// @Tags support
// @Accept multipart/form-data
// @Produce json
// @Param file formData file true "Attachment file"
// @Success 201 {object} dto.Response[support_dto.AttachmentResponse]
// @Router /support/attachments [post]
func (h *SupportHandler) UploadAttachment(c *fiber.Ctx) error {
	userID, err := h.GetUserID(c)
	if err != nil {
		return err
	}

	fileHeader, err := c.FormFile("file")
	if err != nil {
		return h.SendError(c, errs.NewBadRequestError("file is required", false, nil, nil, nil))
	}

	const maxSize = 10 * 1024 * 1024 // 10 MB
	if fileHeader.Size > maxSize {
		return h.SendError(c, &errs.HTTPError{
			Code:    "REQUEST_ENTITY_TOO_LARGE",
			Message: "File too large. Maximum size is 10 MB.",
			Status:  fiber.StatusRequestEntityTooLarge,
		})
	}

	file, openErr := fileHeader.Open()
	if openErr != nil {
		return h.HandleServiceError(c, openErr, "Failed to open uploaded file")
	}
	defer file.Close()

	contentType := fileHeader.Header.Get("Content-Type")
	if contentType == "" {
		contentType = "application/octet-stream"
	}

	att, err := h.service.UploadAttachment(c.Context(), file, fileHeader.Filename, contentType, fileHeader.Size, userID)
	if err != nil {
		return h.HandleServiceError(c, err, "Failed to upload attachment")
	}

	return c.Status(fiber.StatusCreated).JSON(dto.Response[support_dto.AttachmentResponse]{
		Status:       "success",
		Message:      "Attachment uploaded successfully",
		Successfully: true,
		Data:         att,
	})
}
