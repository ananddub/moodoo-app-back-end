package plan_http

import (
	"strconv"

	"moodo/internal/api/dto"
	plan_dto "moodo/internal/features/plan/dto"
	"moodo/internal/pkg/errors/errs"

	"github.com/gofiber/fiber/v2"
)

// CreatePlan creates a new plan.
// @Summary Create a new plan
// @Description Create a new subscription plan
// @Tags plans
// @Accept json
// @Produce json
// @Param request body plan_dto.CreatePlanRequest true "Create Plan Request"
// @Success 201 {object} dto.Response[plan_dto.PlanResponse]
// @Failure 400 {object} object
// @Failure 500 {object} object
// @Router /payments/plans [post]
func (h *PlanHandler) CreatePlan(c *fiber.Ctx) error {
	var req plan_dto.CreatePlanRequest
	if err := c.BodyParser(&req); err != nil {
		return h.sendError(c, errs.NewBadRequestError("Invalid request body", false, nil, nil, nil))
	}
	if err := h.validate.Struct(req); err != nil {
		return h.sendError(c, errs.ValidationError(err))
	}

	plan, err := h.service.CreatePlan(c.Context(), req)
	if err != nil {
		return h.handleServiceError(c, err, "Failed to create plan")
	}

	return c.Status(fiber.StatusCreated).JSON(dto.Response[plan_dto.PlanResponse]{
		Status:       "success",
		Message:      "Plan created successfully",
		Successfully: true,
		Data:         plan,
	})
}

// GetAllPlans retrieves all active plans.
// @Summary Get all plans
// @Description Retrieve all active subscription plans
// @Tags plans
// @Produce json
// @Success 200 {object} dto.Response[[]plan_dto.PlanResponse]
// @Failure 500 {object} object
// @Router /payments/plans [get]
func (h *PlanHandler) GetAllPlans(c *fiber.Ctx) error {
	plans, err := h.service.GetAllPlans(c.Context())
	if err != nil {
		return h.handleServiceError(c, err, "Failed to get plans")
	}

	return c.JSON(dto.Response[[]plan_dto.PlanResponse]{
		Status:       "success",
		Message:      "Plans retrieved successfully",
		Successfully: true,
		Data:         &plans,
	})
}

// GetPlanByID retrieves a plan by ID.
// @Summary Get plan by ID
// @Description Retrieve a specific plan by its ID
// @Tags plans
// @Produce json
// @Param id path int true "Plan ID"
// @Success 200 {object} dto.Response[plan_dto.PlanResponse]
// @Failure 400 {object} object
// @Failure 404 {object} object
// @Failure 500 {object} object
// @Router /payments/plans/{id} [get]
func (h *PlanHandler) GetPlanByID(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return h.sendError(c, errs.NewBadRequestError("Invalid plan ID", false, nil, nil, nil))
	}

	plan, err := h.service.GetPlanByID(c.Context(), int32(id))
	if err != nil {
		return h.handleServiceError(c, err, "Failed to get plan")
	}

	return c.JSON(dto.Response[plan_dto.PlanResponse]{
		Status:       "success",
		Message:      "Plan retrieved successfully",
		Successfully: true,
		Data:         plan,
	})
}

// UpdatePlan updates an existing plan.
// @Summary Update a plan
// @Description Update an existing subscription plan
// @Tags plans
// @Accept json
// @Produce json
// @Param id path int true "Plan ID"
// @Param request body plan_dto.UpdatePlanRequest true "Update Plan Request"
// @Success 200 {object} dto.Response[plan_dto.PlanResponse]
// @Failure 400 {object} object
// @Failure 404 {object} object
// @Failure 500 {object} object
// @Router /payments/plans/{id} [patch]
func (h *PlanHandler) UpdatePlan(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return h.sendError(c, errs.NewBadRequestError("Invalid plan ID", false, nil, nil, nil))
	}

	var req plan_dto.UpdatePlanRequest
	if err := c.BodyParser(&req); err != nil {
		return h.sendError(c, errs.NewBadRequestError("Invalid request body", false, nil, nil, nil))
	}
	if err := h.validate.Struct(req); err != nil {
		return h.sendError(c, errs.ValidationError(err))
	}

	plan, err := h.service.UpdatePlan(c.Context(), int32(id), req)
	if err != nil {
		return h.handleServiceError(c, err, "Failed to update plan")
	}

	return c.JSON(dto.Response[plan_dto.PlanResponse]{
		Status:       "success",
		Message:      "Plan updated successfully",
		Successfully: true,
		Data:         plan,
	})
}
