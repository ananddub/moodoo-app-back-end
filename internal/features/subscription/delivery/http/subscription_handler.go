package payment_http

import (
	"strconv"

	"moodo/internal/api/dto"
	payment_dto "moodo/internal/features/subscription/dto"
	"moodo/internal/pkg/errors/errs"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

// CreateSubscription creates a new subscription.
// @Summary Create a new subscription
// @Description Create a new subscription for the authenticated user
// @Tags subscriptions
// @Accept json
// @Produce json
// @Param request body payment_dto.CreateSubscriptionRequest true "Create Subscription Request"
// @Success 201 {object} dto.Response[payment_dto.SubscriptionResponse]
// @Failure 400 {object} object
// @Failure 401 {object} object
// @Failure 404 {object} object
// @Failure 500 {object} object
// @Router /subscriptions [post]
func (h *PaymentHandler) CreateSubscription(c *fiber.Ctx) error {
	userIDStr, ok := c.Locals("user_id").(string)
	if !ok {
		return h.sendError(c, errs.NewUnauthorizedError("User not authenticated", false))
	}
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		return h.sendError(c, errs.NewUnauthorizedError("Invalid user ID", false))
	}

	var req payment_dto.CreateSubscriptionRequest
	if err := c.BodyParser(&req); err != nil {
		return h.sendError(c, errs.NewBadRequestError("Invalid request body", false, nil, nil, nil))
	}
	if err := h.validate.Struct(req); err != nil {
		return h.sendError(c, errs.ValidationError(err))
	}

	sub, err := h.service.CreateSubscription(c.Context(), req, userID)
	if err != nil {
		return h.handleServiceError(c, err, "Failed to create subscription")
	}

	return c.Status(fiber.StatusCreated).JSON(dto.Response[payment_dto.SubscriptionResponse]{
		Status:       "success",
		Message:      "Subscription created successfully",
		Successfully: true,
		Data:         sub,
	})
}

// VerifySubscriptionPayment verifies the Razorpay payment for a subscription.
// @Summary Verify subscription payment
// @Description Verify the Razorpay payment signature and capture the payment
// @Tags subscriptions
// @Accept json
// @Produce json
// @Param id path int true "Subscription ID"
// @Param request body payment_dto.VerifyPaymentRequest true "Verify Payment Request"
// @Success 200 {object} dto.Response[payment_dto.SubscriptionResponse]
// @Failure 400 {object} object
// @Failure 404 {object} object
// @Failure 500 {object} object
// @Router /subscriptions/{id}/verify [post]
func (h *PaymentHandler) VerifySubscriptionPayment(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return h.sendError(c, errs.NewBadRequestError("Invalid subscription ID", false, nil, nil, nil))
	}

	var req payment_dto.VerifyPaymentRequest
	if err := c.BodyParser(&req); err != nil {
		return h.sendError(c, errs.NewBadRequestError("Invalid request body", false, nil, nil, nil))
	}

	req.SubscriptionID = int64(id)

	if err := h.validate.Struct(req); err != nil {
		return h.sendError(c, errs.ValidationError(err))
	}

	_, err = h.service.VerifyPaymentSignature(c.Context(), req)
	if err != nil {
		return h.handleServiceError(c, err, "Payment verification failed")
	}

	sub, err := h.service.UpdateSubscriptionStatus(c.Context(), int32(id), "active")
	if err != nil {
		return h.handleServiceError(c, err, "Payment verified but failed to activate subscription")
	}

	return c.JSON(dto.Response[payment_dto.SubscriptionResponse]{
		Status:       "success",
		Message:      "Payment verified and subscription activated successfully",
		Successfully: true,
		Data:         sub,
	})
}

// GetSubscriptionByID retrieves a subscription by ID.
// @Summary Get subscription by ID
// @Description Retrieve a specific subscription by its ID
// @Tags subscriptions
// @Produce json
// @Param id path int true "Subscription ID"
// @Success 200 {object} dto.Response[payment_dto.SubscriptionResponse]
// @Failure 400 {object} object
// @Failure 404 {object} object
// @Failure 500 {object} object
// @Router /subscriptions/{id} [get]
func (h *PaymentHandler) GetSubscriptionByID(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return h.sendError(c, errs.NewBadRequestError("Invalid subscription ID", false, nil, nil, nil))
	}

	sub, err := h.service.GetSubscriptionByID(c.Context(), int32(id))
	if err != nil {
		return h.handleServiceError(c, err, "Failed to get subscription")
	}

	return c.JSON(dto.Response[payment_dto.SubscriptionResponse]{
		Status:       "success",
		Message:      "Subscription retrieved successfully",
		Successfully: true,
		Data:         sub,
	})
}

// GetMySubscriptions retrieves all subscriptions for the authenticated user.
// @Summary Get my subscriptions
// @Description Retrieve all subscriptions for the currently authenticated user
// @Tags subscriptions
// @Produce json
// @Success 200 {object} dto.Response[[]payment_dto.SubscriptionResponse]
// @Failure 401 {object} object
// @Failure 500 {object} object
// @Router /subscriptions/me [get]
func (h *PaymentHandler) GetMySubscriptions(c *fiber.Ctx) error {
	userIDStr, ok := c.Locals("user_id").(string)
	if !ok {
		return h.sendError(c, errs.NewUnauthorizedError("User not authenticated", false))
	}
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		return h.sendError(c, errs.NewUnauthorizedError("Invalid user ID", false))
	}

	subs, err := h.service.GetMySubscriptions(c.Context(), userID)
	if err != nil {
		return h.handleServiceError(c, err, "Failed to get subscriptions")
	}

	return c.JSON(dto.Response[[]payment_dto.SubscriptionResponse]{
		Status:       "success",
		Message:      "Subscriptions retrieved successfully",
		Successfully: true,
		Data:         &subs,
	})
}

// GetSubscriptionStatus retrieves the verification status of a subscription.
// @Summary Get subscription status
// @Description Retrieve just the status and whether the payment is verified for a subscription
// @Tags subscriptions
// @Produce json
// @Param id path int true "Subscription ID"
// @Success 200 {object} dto.Response[payment_dto.SubscriptionStatusResponse]
// @Failure 400 {object} object
// @Failure 404 {object} object
// @Failure 500 {object} object
// @Router /subscriptions/{id}/status [get]
func (h *PaymentHandler) GetSubscriptionStatus(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return h.sendError(c, errs.NewBadRequestError("Invalid subscription ID", false, nil, nil, nil))
	}

	sub, err := h.service.GetSubscriptionByID(c.Context(), int32(id))
	if err != nil {
		return h.handleServiceError(c, err, "Failed to get subscription")
	}

	isVerified := sub.Status == "active" || sub.Status == "completed"

	responseData := payment_dto.SubscriptionStatusResponse{
		Status:     sub.Status,
		IsVerified: isVerified,
	}

	return c.JSON(dto.Response[payment_dto.SubscriptionStatusResponse]{
		Status:       "success",
		Message:      "Subscription status retrieved successfully",
		Successfully: true,
		Data:         &responseData,
	})
}

// GetActiveSubscriptionByWorkspaceID retrieves the active subscription for a workspace.
// @Summary Get active subscription by workspace ID
// @Description Retrieve the active subscription for a specific workspace
// @Tags subscriptions
// @Produce json
// @Param workspace_id path string true "Workspace ID (UUID)"
// @Success 200 {object} dto.Response[payment_dto.SubscriptionResponse]
// @Failure 400 {object} object
// @Failure 404 {object} object
// @Failure 500 {object} object
// @Router /subscriptions/workspace/{workspace_id} [get]
func (h *PaymentHandler) GetActiveSubscriptionByWorkspaceID(c *fiber.Ctx) error {
	workspaceID, err := uuid.Parse(c.Params("workspace_id"))
	if err != nil {
		return h.sendError(c, errs.NewBadRequestError("Invalid workspace ID", false, nil, nil, nil))
	}

	sub, err := h.service.GetActiveSubscriptionByWorkspaceID(c.Context(), workspaceID)
	if err != nil {
		return h.handleServiceError(c, err, "Failed to get active subscription")
	}

	return c.JSON(dto.Response[payment_dto.SubscriptionResponse]{
		Status:       "success",
		Message:      "Active subscription retrieved successfully",
		Successfully: true,
		Data:         sub,
	})
}

// GetSubscriptionWithPlan retrieves a subscription with its plan details.
// @Summary Get subscription with plan details
// @Description Retrieve a subscription along with its associated plan information
// @Tags subscriptions
// @Produce json
// @Param id path int true "Subscription ID"
// @Success 200 {object} dto.Response[payment_dto.SubscriptionWithPlanResponse]
// @Failure 400 {object} object
// @Failure 404 {object} object
// @Failure 500 {object} object
// @Router /subscriptions/{id}/details [get]
func (h *PaymentHandler) GetSubscriptionWithPlan(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return h.sendError(c, errs.NewBadRequestError("Invalid subscription ID", false, nil, nil, nil))
	}

	sub, err := h.service.GetSubscriptionWithPlan(c.Context(), int32(id))
	if err != nil {
		return h.handleServiceError(c, err, "Failed to get subscription with plan")
	}

	return c.JSON(dto.Response[payment_dto.SubscriptionWithPlanResponse]{
		Status:       "success",
		Message:      "Subscription with plan retrieved successfully",
		Successfully: true,
		Data:         sub,
	})
}

// CancelSubscription cancels a subscription (owner only).
// @Summary Cancel subscription
// @Description Cancel an existing subscription (only the owner can cancel)
// @Tags subscriptions
// @Produce json
// @Param id path int true "Subscription ID"
// @Success 200 {object} dto.Response[payment_dto.SubscriptionResponse]
// @Failure 400 {object} object
// @Failure 401 {object} object
// @Failure 403 {object} object
// @Failure 404 {object} object
// @Failure 500 {object} object
// @Router /subscriptions/{id}/cancel [post]
func (h *PaymentHandler) CancelSubscription(c *fiber.Ctx) error {
	userIDStr, ok := c.Locals("user_id").(string)
	if !ok {
		return h.sendError(c, errs.NewUnauthorizedError("User not authenticated", false))
	}
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		return h.sendError(c, errs.NewUnauthorizedError("Invalid user ID", false))
	}

	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return h.sendError(c, errs.NewBadRequestError("Invalid subscription ID", false, nil, nil, nil))
	}

	sub, err := h.service.CancelSubscription(c.Context(), int32(id), userID)
	if err != nil {
		return h.handleServiceError(c, err, "Failed to cancel subscription")
	}

	return c.JSON(dto.Response[payment_dto.SubscriptionResponse]{
		Status:       "success",
		Message:      "Subscription cancelled successfully",
		Successfully: true,
		Data:         sub,
	})
}
