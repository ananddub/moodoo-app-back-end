package resource_http

import (
	"errors"
	"log/slog"

	"moodo/internal/api/dto"
	resource_dto "moodo/internal/features/resource/dto"
	"moodo/internal/features/resource/service"
	"moodo/internal/pkg/errors/errs"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type ResourceHandler struct {
	service  service.ResourceService
	validate *validator.Validate
	log      *slog.Logger
}

func NewResourceHandler(service service.ResourceService, log *slog.Logger) *ResourceHandler {
	return &ResourceHandler{
		service:  service,
		validate: validator.New(),
		log:      log,
	}
}

// sendError sends a standardized error response.
func (h *ResourceHandler) sendError(c *fiber.Ctx, httpErr *errs.HTTPError) error {
	return c.Status(httpErr.Status).JSON(dto.Response[dto.Empty]{
		Status:       "error",
		Message:      httpErr.Message,
		Successfully: false,
		Error:        httpErr,
	})
}

// handleServiceError maps a service error to the correct HTTP response.
// Service methods return *errs.HTTPError for known errors (forbidden, not found).
// Unknown errors become 500.
func (h *ResourceHandler) handleServiceError(c *fiber.Ctx, err error, logMsg string) error {
	var httpErr *errs.HTTPError
	if errors.As(err, &httpErr) {
		return h.sendError(c, httpErr)
	}
	h.log.Error(logMsg, "error", err)
	return h.sendError(c, errs.NewInternalServerError().WithMessage(err.Error()))
}

// CreateResource creates a new resource.
// @Summary Create a new resource
// @Description Create a new resource in a workspace
// @Tags resources
// @Accept json
// @Produce json
// @Param request body resource_dto.CreateResourceRequest true "Create Resource Request"
// @Success 201 {object} dto.Response[resource_dto.ResourceResponse]
// @Failure 400 {object} dto.Response[struct{}]
// @Failure 403 {object} dto.Response[struct{}]
// @Failure 500 {object} dto.Response[struct{}]
// @Router /resources [post]
func (h *ResourceHandler) CreateResource(c *fiber.Ctx) error {
	userIDStr, ok := c.Locals("user_id").(string)
	if !ok {
		return h.sendError(c, errs.NewUnauthorizedError("User not authenticated", false))
	}
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		return h.sendError(c, errs.NewUnauthorizedError("Invalid user ID", false))
	}

	var req resource_dto.CreateResourceRequest
	if err := c.BodyParser(&req); err != nil {
		return h.sendError(c, errs.NewBadRequestError("Invalid request body", false, nil, nil, nil))
	}

	if err := h.validate.Struct(req); err != nil {
		return h.sendError(c, errs.ValidationError(err))
	}

	resource, err := h.service.CreateResource(c.Context(), req, userID)
	if err != nil {
		return h.handleServiceError(c, err, "Failed to create resource")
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
// @Failure 400 {object} dto.Response[struct{}]
// @Failure 403 {object} dto.Response[struct{}]
// @Failure 404 {object} dto.Response[struct{}]
// @Failure 500 {object} dto.Response[struct{}]
// @Router /resources/{id} [get]
func (h *ResourceHandler) GetResource(c *fiber.Ctx) error {
	userIDStr, ok := c.Locals("user_id").(string)
	if !ok {
		return h.sendError(c, errs.NewUnauthorizedError("User not authenticated", false))
	}
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		return h.sendError(c, errs.NewUnauthorizedError("Invalid user ID", false))
	}

	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return h.sendError(c, errs.NewBadRequestError("Invalid resource ID", false, nil, nil, nil))
	}

	resource, err := h.service.GetResource(c.Context(), id, userID)
	if err != nil {
		return h.handleServiceError(c, err, "Failed to get resource")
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
// @Failure 400 {object} dto.Response[struct{}]
// @Failure 403 {object} dto.Response[struct{}]
// @Failure 500 {object} dto.Response[struct{}]
// @Router /resources [get]
func (h *ResourceHandler) ListResources(c *fiber.Ctx) error {
	workspaceIDStr := c.Query("workspace_id")
	if workspaceIDStr == "" {
		return h.sendError(c, errs.NewBadRequestError("workspace_id is required", false, nil, nil, nil))
	}

	workspaceID, err := uuid.Parse(workspaceIDStr)
	if err != nil {
		return h.sendError(c, errs.NewBadRequestError("Invalid workspace ID", false, nil, nil, nil))
	}

	resources, err := h.service.ListResources(c.Context(), workspaceID)
	if err != nil {
		return h.handleServiceError(c, err, "Failed to list resources")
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
// @Failure 400 {object} dto.Response[struct{}]
// @Failure 403 {object} dto.Response[struct{}]
// @Failure 404 {object} dto.Response[struct{}]
// @Failure 500 {object} dto.Response[struct{}]
// @Router /resources/{id} [patch]
func (h *ResourceHandler) UpdateResource(c *fiber.Ctx) error {
	userIDStr, ok := c.Locals("user_id").(string)
	if !ok {
		return h.sendError(c, errs.NewUnauthorizedError("User not authenticated", false))
	}
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		return h.sendError(c, errs.NewUnauthorizedError("Invalid user ID", false))
	}

	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return h.sendError(c, errs.NewBadRequestError("Invalid resource ID", false, nil, nil, nil))
	}

	var req resource_dto.UpdateResourceRequest
	if err := c.BodyParser(&req); err != nil {
		return h.sendError(c, errs.NewBadRequestError("Invalid request body", false, nil, nil, nil))
	}

	resource, err := h.service.UpdateResource(c.Context(), id, req, userID)
	if err != nil {
		return h.handleServiceError(c, err, "Failed to update resource")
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
// @Success 200 {object} dto.Response[struct{}]
// @Failure 400 {object} dto.Response[struct{}]
// @Failure 403 {object} dto.Response[struct{}]
// @Failure 404 {object} dto.Response[struct{}]
// @Failure 500 {object} dto.Response[struct{}]
// @Router /resources/{id} [delete]
func (h *ResourceHandler) DeleteResource(c *fiber.Ctx) error {
	userIDStr, ok := c.Locals("user_id").(string)
	if !ok {
		return h.sendError(c, errs.NewUnauthorizedError("User not authenticated", false))
	}
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		return h.sendError(c, errs.NewUnauthorizedError("Invalid user ID", false))
	}

	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return h.sendError(c, errs.NewBadRequestError("Invalid resource ID", false, nil, nil, nil))
	}

	if err := h.service.DeleteResource(c.Context(), id, userID); err != nil {
		return h.handleServiceError(c, err, "Failed to delete resource")
	}

	return c.JSON(dto.Response[struct{}]{
		Status:       "success",
		Message:      "Resource deleted successfully",
		Successfully: true,
	})
}
