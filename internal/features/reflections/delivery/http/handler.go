package reflections_http

import (
	"context"
	"log/slog"
	"strconv"

	"moodo/internal/api/dto"
	"moodo/internal/api/handler"
	reflections_dto "moodo/internal/features/reflections/dto"
	"moodo/internal/pkg/errors/errs"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type ReflectionsService interface {
	CreateReflection(ctx context.Context, userID uuid.UUID, req reflections_dto.CreateReflectionRequest) (*reflections_dto.ReflectionResponse, error)
	ListReflections(ctx context.Context, userID uuid.UUID, workspaceID string, limit, offset int, search string) (*reflections_dto.ListReflectionsResponse, error)
	DeleteReflection(ctx context.Context, userID uuid.UUID, reflectionID string) error
}

type ReflectionsHandler struct {
	handler.Base
	service ReflectionsService
}

func NewReflectionsHandler(service ReflectionsService, log *slog.Logger) *ReflectionsHandler {
	return &ReflectionsHandler{
		Base:    handler.NewBase(log),
		service: service,
	}
}

// CreateReflection godoc
// @Summary Create a reflection
// @Tags Reflections
// @Accept json
// @Produce json
// @Param request body reflections_dto.CreateReflectionRequest true "Reflection Request"
// @Success 201 {object} dto.Response[reflections_dto.ReflectionResponse]
// @Router /users/me/reflections [post]
func (h *ReflectionsHandler) CreateReflection(c *fiber.Ctx) error {
	userID, err := h.GetUserID(c)
	if err != nil {
		return err
	}

	var req reflections_dto.CreateReflectionRequest
	if err := h.ParseBody(c, &req); err != nil {
		return err
	}
	if err := h.ValidateStruct(c, req); err != nil {
		return err
	}

	result, err := h.service.CreateReflection(c.Context(), userID, req)
	if err != nil {
		return h.HandleServiceError(c, err, "failed to create reflection")
	}

	return c.Status(fiber.StatusCreated).JSON(dto.Response[reflections_dto.ReflectionResponse]{
		Status:       "success",
		Message:      "reflection created successfully",
		Successfully: true,
		Data:         result,
	})
}

// ListReflections godoc
// @Summary List my reflections
// @Tags Reflections
// @Produce json
// @Param workspace_id query string true "Workspace ID"
// @Param limit query int false "Limit (default 20, max 50)"
// @Param offset query int false "Offset (default 0)"
// @Param q query string false "Search query"
// @Success 200 {object} dto.Response[reflections_dto.ListReflectionsResponse]
// @Router /users/me/reflections [get]
func (h *ReflectionsHandler) ListReflections(c *fiber.Ctx) error {
	userID, err := h.GetUserID(c)
	if err != nil {
		return err
	}

	workspaceID := c.Query("workspace_id")
	if workspaceID == "" {
		return h.SendError(c, errs.NewBadRequestError("workspace_id is required", false, nil, nil, nil))
	}

	limit := 20
	if l := c.Query("limit"); l != "" {
		if parsed, err := strconv.Atoi(l); err == nil && parsed > 0 {
			limit = parsed
		}
	}

	offset := 0
	if o := c.Query("offset"); o != "" {
		if parsed, err := strconv.Atoi(o); err == nil && parsed >= 0 {
			offset = parsed
		}
	}

	result, err := h.service.ListReflections(c.Context(), userID, workspaceID, limit, offset, c.Query("q"))
	if err != nil {
		return h.HandleServiceError(c, err, "failed to list reflections")
	}

	return c.JSON(dto.Response[reflections_dto.ListReflectionsResponse]{
		Status:       "success",
		Message:      "reflections retrieved successfully",
		Successfully: true,
		Data:         result,
	})
}

// DeleteReflection godoc
// @Summary Delete a reflection
// @Tags Reflections
// @Produce json
// @Param id path string true "Reflection ID"
// @Success 200 {object} dto.Response[dto.Empty]
// @Router /users/me/reflections/{id} [delete]
func (h *ReflectionsHandler) DeleteReflection(c *fiber.Ctx) error {
	userID, err := h.GetUserID(c)
	if err != nil {
		return err
	}

	if err := h.service.DeleteReflection(c.Context(), userID, c.Params("id")); err != nil {
		return h.HandleServiceError(c, err, "failed to delete reflection")
	}

	return c.JSON(dto.Response[dto.Empty]{
		Status:       "success",
		Message:      "reflection deleted successfully",
		Successfully: true,
	})
}
