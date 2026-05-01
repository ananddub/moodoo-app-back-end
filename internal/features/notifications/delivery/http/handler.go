package notifications_http

import (
	"log/slog"

	"moodo/internal/api/dto"
	"moodo/internal/api/handler"
	notifications_dto "moodo/internal/features/notifications/dto"
	notifications_service "moodo/internal/features/notifications/service"
	"moodo/internal/pkg/errors/errs"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type NotificationsHandler struct {
	handler.Base
	service notifications_service.NotificationsService
}

func NewNotificationsHandler(service notifications_service.NotificationsService, log *slog.Logger) *NotificationsHandler {
	return &NotificationsHandler{
		Base:    handler.NewBase(log),
		service: service,
	}
}

// ListNotifications returns all notifications for the authenticated user.
// @Summary List notifications
// @Tags notifications
// @Produce json
// @Param filter query string false "Filter: all|read|unread" Enums(all, read, unread)
// @Success 200 {object} dto.Response[[]notifications_dto.NotificationResponse]
// @Router /notifications [get]
func (h *NotificationsHandler) ListNotifications(c *fiber.Ctx) error {
	userID, err := h.GetUserID(c)
	if err != nil {
		return err
	}

	filter := c.Query("filter", "all")

	notifications, err := h.service.List(c.Context(), userID, filter)
	if err != nil {
		return h.HandleServiceError(c, err, "Failed to list notifications")
	}

	return c.JSON(dto.Response[[]notifications_dto.NotificationResponse]{
		Status:       "success",
		Message:      "Notifications retrieved successfully",
		Successfully: true,
		Data:         &notifications,
	})
}

// MarkNotificationRead marks a single notification as read.
// @Summary Mark notification as read
// @Tags notifications
// @Produce json
// @Param id path string true "Notification ID"
// @Success 200 {object} dto.Response[notifications_dto.MarkReadResponse]
// @Router /notifications/{id}/read [patch]
func (h *NotificationsHandler) MarkNotificationRead(c *fiber.Ctx) error {
	userID, err := h.GetUserID(c)
	if err != nil {
		return err
	}

	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return h.SendError(c, errs.NewBadRequestError("Invalid notification ID", false, nil, nil, nil))
	}

	result, err := h.service.MarkRead(c.Context(), id, userID)
	if err != nil {
		return h.HandleServiceError(c, err, "Failed to mark notification as read")
	}

	return c.JSON(dto.Response[notifications_dto.MarkReadResponse]{
		Status:       "success",
		Message:      "Notification marked as read",
		Successfully: true,
		Data:         result,
	})
}

// MarkAllNotificationsRead marks every notification for the user as read.
// @Summary Mark all notifications as read
// @Tags notifications
// @Produce json
// @Success 200 {object} dto.Response[notifications_dto.MarkAllReadResponse]
// @Router /notifications/read-all [patch]
func (h *NotificationsHandler) MarkAllNotificationsRead(c *fiber.Ctx) error {
	userID, err := h.GetUserID(c)
	if err != nil {
		return err
	}

	result, err := h.service.MarkAllRead(c.Context(), userID)
	if err != nil {
		return h.HandleServiceError(c, err, "Failed to mark all notifications as read")
	}

	return c.JSON(dto.Response[notifications_dto.MarkAllReadResponse]{
		Status:       "success",
		Message:      "All notifications marked as read",
		Successfully: true,
		Data:         result,
	})
}

// DeleteNotification permanently deletes a notification.
// @Summary Delete notification
// @Tags notifications
// @Produce json
// @Param id path string true "Notification ID"
// @Success 200 {object} dto.Response[any]
// @Router /notifications/{id} [delete]
func (h *NotificationsHandler) DeleteNotification(c *fiber.Ctx) error {
	userID, err := h.GetUserID(c)
	if err != nil {
		return err
	}

	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return h.SendError(c, errs.NewBadRequestError("Invalid notification ID", false, nil, nil, nil))
	}

	if err := h.service.Delete(c.Context(), id, userID); err != nil {
		return h.HandleServiceError(c, err, "Failed to delete notification")
	}

	return c.JSON(dto.Response[any]{
		Status:       "success",
		Message:      "Notification deleted",
		Successfully: true,
		Data:         nil,
	})
}
