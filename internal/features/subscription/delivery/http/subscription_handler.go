package payment_http

import (
	"fmt"
	"strconv"
	"time"

	"moodo/internal/api/dto"
	payment_dto "moodo/internal/features/subscription/dto"
	"moodo/internal/pkg/errors/errs"
	pkgjwt "moodo/internal/pkg/jwt"

	"github.com/golang-jwt/jwt/v5"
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
	userID, err := h.GetUserID(c)
	if err != nil {
		return err
	}

	var req payment_dto.CreateSubscriptionRequest
	if err := h.ParseBody(c, &req); err != nil {
		return err
	}
	if err := h.ValidateStruct(c, req); err != nil {
		return err
	}

	sub, err := h.service.CreateSubscription(c.Context(), req, userID)
	if err != nil {
		return h.HandleServiceError(c, err, "Failed to create subscription")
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
		return h.SendError(c, errs.NewBadRequestError("Invalid subscription ID", false, nil, nil, nil))
	}

	var req payment_dto.VerifyPaymentRequest
	if err := h.ParseBody(c, &req); err != nil {
		return err
	}

	req.SubscriptionID = int64(id)

	if err := h.ValidateStruct(c, req); err != nil {
		return err
	}

	payment, err := h.service.VerifyPaymentSignature(c.Context(), req)
	if err != nil {
		return h.HandleServiceError(c, err, "Payment verification failed")
	}

	if err := h.service.UpdateSubscriptionAmountPaid(c.Context(), int32(id), payment.Amount); err != nil {
		return h.HandleServiceError(c, err, "Payment verified but failed to update amount paid")
	}

	sub, err := h.service.UpdateSubscriptionStatus(c.Context(), int32(id), "active")
	if err != nil {
		return h.HandleServiceError(c, err, "Payment verified but failed to activate subscription")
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
	userID, err := h.GetUserID(c)
	if err != nil {
		return err
	}

	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return h.SendError(c, errs.NewBadRequestError("Invalid subscription ID", false, nil, nil, nil))
	}

	sub, err := h.service.GetSubscriptionByID(c.Context(), int32(id))
	if err != nil {
		return h.HandleServiceError(c, err, "Failed to get subscription")
	}

	if sub.UserID != userID {
		return h.SendError(c, errs.NewForbiddenError("You do not have access to this subscription", false))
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
	userID, err := h.GetUserID(c)
	if err != nil {
		return err
	}

	subs, err := h.service.GetMySubscriptions(c.Context(), userID)
	if err != nil {
		return h.HandleServiceError(c, err, "Failed to get subscriptions")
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
	userID, err := h.GetUserID(c)
	if err != nil {
		return err
	}

	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return h.SendError(c, errs.NewBadRequestError("Invalid subscription ID", false, nil, nil, nil))
	}

	sub, err := h.service.GetSubscriptionByID(c.Context(), int32(id))
	if err != nil {
		return h.HandleServiceError(c, err, "Failed to get subscription")
	}

	if sub.UserID != userID {
		return h.SendError(c, errs.NewForbiddenError("You do not have access to this subscription", false))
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
		return h.SendError(c, errs.NewBadRequestError("Invalid workspace ID", false, nil, nil, nil))
	}

	sub, err := h.service.GetActiveSubscriptionByWorkspaceID(c.Context(), workspaceID)
	if err != nil {
		return h.HandleServiceError(c, err, "Failed to get active subscription")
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
	userID, err := h.GetUserID(c)
	if err != nil {
		return err
	}

	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return h.SendError(c, errs.NewBadRequestError("Invalid subscription ID", false, nil, nil, nil))
	}

	sub, err := h.service.GetSubscriptionWithPlan(c.Context(), int32(id))
	if err != nil {
		return h.HandleServiceError(c, err, "Failed to get subscription with plan")
	}

	if sub.UserID != userID {
		return h.SendError(c, errs.NewForbiddenError("You do not have access to this subscription", false))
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
	userID, err := h.GetUserID(c)
	if err != nil {
		return err
	}

	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return h.SendError(c, errs.NewBadRequestError("Invalid subscription ID", false, nil, nil, nil))
	}

	sub, err := h.service.CancelSubscription(c.Context(), int32(id), userID)
	if err != nil {
		return h.HandleServiceError(c, err, "Failed to cancel subscription")
	}

	return c.JSON(dto.Response[payment_dto.SubscriptionResponse]{
		Status:       "success",
		Message:      "Subscription cancelled successfully",
		Successfully: true,
		Data:         sub,
	})
}

// GetInvoice godoc
// @Summary Get a short-lived invoice download URL for a subscription
// @Tags subscriptions
// @Produce json
// @Param id path int true "Subscription ID"
// @Success 200 {object} dto.Response[payment_dto.InvoiceResponse]
// @Failure 403 {object} object
// @Failure 404 {object} object
// @Router /subscriptions/{id}/invoice [get]
func (h *PaymentHandler) GetInvoice(c *fiber.Ctx) error {
	userID, err := h.GetUserID(c)
	if err != nil {
		return err
	}

	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return h.SendError(c, errs.NewBadRequestError("Invalid subscription ID", false, nil, nil, nil))
	}

	payment, err := h.service.GetCapturedPayment(c.Context(), int32(id), userID)
	if err != nil {
		return h.HandleServiceError(c, err, "Failed to get invoice")
	}

	claims := jwt.MapClaims{
		"type":   "invoice",
		"sub_id": id,
		"exp":    time.Now().Add(5 * time.Minute).Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString([]byte(h.jwtSecret))
	if err != nil {
		return h.SendError(c, errs.NewInternalServerError())
	}

	paidAt := time.Now()
	if payment.PaidAt != nil {
		paidAt = *payment.PaidAt
	}

	downloadURL := fmt.Sprintf("%s/api/v1/subscriptions/%d/invoice/download?token=%s",
		c.BaseURL(), id, signed)

	return c.JSON(dto.Response[payment_dto.InvoiceResponse]{
		Status:       "success",
		Message:      "Invoice URL generated",
		Successfully: true,
		Data: &payment_dto.InvoiceResponse{
			URL:       downloadURL,
			Filename:  fmt.Sprintf("invoice-%s.pdf", paidAt.Format("2006-01")),
			ExpiresIn: 300,
		},
	})
}

// DownloadInvoice godoc
// @Summary Download invoice data via a pre-signed token (no Bearer auth required)
// @Tags subscriptions
// @Produce json
// @Param id path int true "Subscription ID"
// @Param token query string true "Short-lived invoice token"
// @Success 200 {object} dto.Response[payment_dto.InvoiceReceiptResponse]
// @Failure 401 {object} object
// @Failure 404 {object} object
// @Router /subscriptions/{id}/invoice/download [get]
func (h *PaymentHandler) DownloadInvoice(c *fiber.Ctx) error {
	tokenStr := c.Query("token")
	if tokenStr == "" {
		return h.SendError(c, errs.NewBadRequestError("token is required", false, nil, nil, nil))
	}

	claimsMap, err := pkgjwt.ValidateToken(tokenStr, h.jwtSecret)
	if err != nil {
		return h.SendError(c, errs.NewUnauthorizedError("invalid or expired token", false))
	}

	tokenType, _ := claimsMap["type"].(string)
	if tokenType != "invoice" {
		return h.SendError(c, errs.NewUnauthorizedError("invalid token type", false))
	}

	subIDFloat, ok := claimsMap["sub_id"].(float64)
	if !ok {
		return h.SendError(c, errs.NewUnauthorizedError("invalid token claims", false))
	}

	pathID, err := strconv.Atoi(c.Params("id"))
	if err != nil || int(subIDFloat) != pathID {
		return h.SendError(c, errs.NewForbiddenError("token does not match subscription", false))
	}

	receipt, err := h.service.GetInvoiceReceipt(c.Context(), int32(pathID))
	if err != nil {
		return h.HandleServiceError(c, err, "Failed to get invoice data")
	}

	return c.JSON(dto.Response[payment_dto.InvoiceReceiptResponse]{
		Status:       "success",
		Message:      "Invoice data retrieved",
		Successfully: true,
		Data:         receipt,
	})
}
