package resource_http

import (
	"log/slog"

	"moodo/internal/api/dto"
	"moodo/internal/api/handler"
	resource_dto "moodo/internal/features/resource/dto"
	"moodo/internal/features/resource/service"
	"moodo/internal/pkg/errors/errs"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type ResourceHandler struct {
	handler.Base
	service service.ResourceService
}

func NewResourceHandler(service service.ResourceService, log *slog.Logger) *ResourceHandler {
	return &ResourceHandler{
		Base:    handler.NewBase(log),
		service: service,
	}
}

// CreateResource creates a new resource.
// @Summary Create a new resource
// @Description Create a new resource in a workspace
// @Tags resources
// @Accept json
// @Produce json
// @Param request body resource_dto.CreateResourceRequest true "Create Resource Request"
// @Success 201 {object} dto.Response[resource_dto.ResourceResponse]
// @Failure 400 {object} object
// @Failure 403 {object} object
// @Failure 500 {object} object
// @Router /resources [post]
func (h *ResourceHandler) CreateResource(c *fiber.Ctx) error {
	userID, err := h.GetUserID(c)
	if err != nil {
		return err
	}

	var req resource_dto.CreateResourceRequest
	if err := h.ParseBody(c, &req); err != nil {
		return err
	}

	if err := h.ValidateStruct(c, req); err != nil {
		return err
	}

	resource, err := h.service.CreateResource(c.Context(), req, userID)
	if err != nil {
		return h.HandleServiceError(c, err, "Failed to create resource")
	}

	return c.Status(fiber.StatusCreated).JSON(dto.Response[resource_dto.ResourceResponse]{
		Status:       "success",
		Message:      "Resource created successfully",
		Successfully: true,
		Data:         resource,
	})
}

// GetResource gets a resource by ID.
// @Summary Get a resource
// @Description Get a resource by its ID
// @Tags resources
// @Accept json
// @Produce json
// @Param id path string true "Resource ID"
// @Success 200 {object} dto.Response[resource_dto.ResourceResponse]
// @Failure 400 {object} object
// @Failure 403 {object} object
// @Failure 404 {object} object
// @Failure 500 {object} object
// @Router /resources/{id} [get]
func (h *ResourceHandler) GetResource(c *fiber.Ctx) error {
	userID, err := h.GetUserID(c)
	if err != nil {
		return err
	}

	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return h.SendError(c, errs.NewBadRequestError("Invalid resource ID", false, nil, nil, nil))
	}

	resource, err := h.service.GetResource(c.Context(), id, userID)
	if err != nil {
		return h.HandleServiceError(c, err, "Failed to get resource")
	}

	return c.JSON(dto.Response[resource_dto.ResourceResponse]{
		Status:       "success",
		Message:      "Resource retrieved successfully",
		Successfully: true,
		Data:         resource,
	})
}

// ListResources lists resources for a workspace.
// @Summary List resources
// @Description List resources for a workspace
// @Tags resources
// @Accept json
// @Produce json
// @Param workspace_id query string true "Workspace ID"
// @Success 200 {object} dto.Response[[]resource_dto.ResourceResponse]
// @Failure 400 {object} object
// @Failure 403 {object} object
// @Failure 500 {object} object
// @Router /resources [get]
func (h *ResourceHandler) ListResources(c *fiber.Ctx) error {
	workspaceIDStr := c.Query("workspace_id")
	if workspaceIDStr == "" {
		return h.SendError(c, errs.NewBadRequestError("workspace_id is required", false, nil, nil, nil))
	}

	workspaceID, err := uuid.Parse(workspaceIDStr)
	if err != nil {
		return h.SendError(c, errs.NewBadRequestError("Invalid workspace ID", false, nil, nil, nil))
	}

	resources, err := h.service.ListResources(c.Context(), workspaceID)
	if err != nil {
		return h.HandleServiceError(c, err, "Failed to list resources")
	}

	return c.JSON(dto.Response[[]resource_dto.ResourceResponse]{
		Status:       "success",
		Message:      "Resources retrieved successfully",
		Successfully: true,
		Data:         &resources,
	})
}

// UpdateResource updates a resource.
// @Summary Update a resource
// @Description Update a resource by its ID (creator only)
// @Tags resources
// @Accept json
// @Produce json
// @Param id path string true "Resource ID"
// @Param request body resource_dto.UpdateResourceRequest true "Update Resource Request"
// @Success 200 {object} dto.Response[resource_dto.ResourceResponse]
// @Failure 400 {object} object
// @Failure 403 {object} object
// @Failure 404 {object} object
// @Failure 500 {object} object
// @Router /resources/{id} [patch]
func (h *ResourceHandler) UpdateResource(c *fiber.Ctx) error {
	userID, err := h.GetUserID(c)
	if err != nil {
		return err
	}

	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return h.SendError(c, errs.NewBadRequestError("Invalid resource ID", false, nil, nil, nil))
	}

	var req resource_dto.UpdateResourceRequest
	if err := h.ParseBody(c, &req); err != nil {
		return err
	}

	resource, err := h.service.UpdateResource(c.Context(), id, req, userID)
	if err != nil {
		return h.HandleServiceError(c, err, "Failed to update resource")
	}

	return c.JSON(dto.Response[resource_dto.ResourceResponse]{
		Status:       "success",
		Message:      "Resource updated successfully",
		Successfully: true,
		Data:         resource,
	})
}

// DeleteResource deletes a resource.
// @Summary Delete a resource
// @Description Delete a resource by its ID (creator only)
// @Tags resources
// @Accept json
// @Produce json
// @Param id path string true "Resource ID"
// @Success 200 {object} object
// @Failure 400 {object} object
// @Failure 403 {object} object
// @Failure 404 {object} object
// @Failure 500 {object} object
// @Router /resources/{id} [delete]
func (h *ResourceHandler) DeleteResource(c *fiber.Ctx) error {
	userID, err := h.GetUserID(c)
	if err != nil {
		return err
	}

	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return h.SendError(c, errs.NewBadRequestError("Invalid resource ID", false, nil, nil, nil))
	}

	if err := h.service.DeleteResource(c.Context(), id, userID); err != nil {
		return h.HandleServiceError(c, err, "Failed to delete resource")
	}

	return c.JSON(dto.Response[struct{}]{
		Status:       "success",
		Message:      "Resource deleted successfully",
		Successfully: true,
	})
}

// LogView godoc
// @Summary Log a resource view
// @Description Records that the authenticated user viewed a resource (for consumed_count stats)
// @Tags resources
// @Produce json
// @Param id path string true "Resource ID"
// @Success 200 {object} dto.Response[dto.Empty]
// @Router /resources/{id}/view [post]
func (h *ResourceHandler) LogView(c *fiber.Ctx) error {
	userID, err := h.GetUserID(c)
	if err != nil {
		return err
	}

	resourceID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return h.SendError(c, errs.NewBadRequestError("invalid resource id", false, nil, nil, nil))
	}

	if err := h.service.LogView(c.Context(), resourceID, userID); err != nil {
		return h.HandleServiceError(c, err, "failed to log resource view")
	}

	return c.JSON(dto.Response[dto.Empty]{
		Status:       "success",
		Successfully: true,
	})
}
