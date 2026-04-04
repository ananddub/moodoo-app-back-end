package workspace_http

import (
	"log/slog"
	"moodo/internal/api/dto"
	workspace_dto "moodo/internal/features/workspace/dto"
	"moodo/internal/pkg/errors/errs"

	"context"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
)

type WorkspaceService interface {
	CreateWorkspace(ctx context.Context, userID string, req workspace_dto.CreateWorkspaceRequest) (*workspace_dto.WorkspaceResponse, error)
	GetWorkspaces(ctx context.Context, userID string) ([]workspace_dto.WorkspaceResponse, error)
	GetWorkspace(ctx context.Context, workspaceID string) (*workspace_dto.WorkspaceResponse, error)
	InviteMembers(ctx context.Context, userID, workspaceID string, req workspace_dto.InviteMembersRequest) error
	RemoveMember(ctx context.Context, workspaceID, userID string) error
	ListMembers(ctx context.Context, workspaceID string) ([]workspace_dto.MemberResponse, error)
	GetPendingInvitations(ctx context.Context, userID string) ([]workspace_dto.InvitationResponse, error)
	AcceptInvitation(ctx context.Context, userID, workspaceID string) error
	RejectInvitation(ctx context.Context, userID, workspaceID string) error
}

type WorkspaceHandler struct {
	service  WorkspaceService
	validate *validator.Validate
	log      *slog.Logger
}

func NewWorkspaceHandler(service WorkspaceService, log *slog.Logger) *WorkspaceHandler {
	return &WorkspaceHandler{
		service:  service,
		validate: validator.New(),
		log:      log,
	}
}

func (h *WorkspaceHandler) sendError(c *fiber.Ctx, httpErr *errs.HTTPError) error {
	return c.Status(httpErr.Status).JSON(dto.Response[dto.Empty]{
		Status:       "error",
		Message:      httpErr.Message,
		Successfully: false,
		Error:        httpErr,
	})
}

// CreateWorkspace godoc
// @Summary Create a new workspace
// @Tags Workspace
// @Accept json
// @Produce json
// @Param request body workspace_dto.CreateWorkspaceRequest true "Create Workspace Request"
// @Success 200 {object} dto.Response[workspace_dto.WorkspaceResponse]
// @Router /workspaces [post]
func (h *WorkspaceHandler) Create(c *fiber.Ctx) error {

	userID := c.Locals("user_id").(string)

	var req workspace_dto.CreateWorkspaceRequest
	if err := c.BodyParser(&req); err != nil {
		return h.sendError(c, errs.NewBadRequestError("Invalid request body", false, nil, nil, nil))
	}

	if err := h.validate.Struct(req); err != nil {
		return h.sendError(c, errs.ValidationError(err))
	}

	res, err := h.service.CreateWorkspace(c.Context(), userID, req)
	if err != nil {
		if err.Error() == "workspace already exists" {
			return h.sendError(c, errs.NewConflictError("Slug already exists", false))
		}
		h.log.Error("CreateWorkspace: Failed", "error", err)
		return h.sendError(c, errs.NewInternalServerError().WithMessage(err.Error()))
	}

	return c.Status(fiber.StatusCreated).JSON(dto.Response[workspace_dto.WorkspaceResponse]{
		Status:       "success",
		Message:      "Workspace created successfully",
		Successfully: true,
		Data:         res,
	})
}

// GetWorkspaces godoc
// @Summary List user's workspaces
// @Tags Workspace
// @Produce json
// @Success 200 {object} dto.Response[[]workspace_dto.WorkspaceResponse]
// @Router /workspaces [get]
func (h *WorkspaceHandler) ListWorkspaces(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(string)

	res, err := h.service.GetWorkspaces(c.Context(), userID)
	if err != nil {
		h.log.Error("ListWorkspaces: Failed", "error", err)
		return h.sendError(c, errs.NewInternalServerError().WithMessage(err.Error()))
	}

	return c.JSON(dto.Response[[]workspace_dto.WorkspaceResponse]{
		Status:       "success",
		Message:      "Workspaces retrieved successfully",
		Successfully: true,
		Data:         &res,
	})
}

// GetWorkspace godoc
// @Summary Get workspace details
// @Tags Workspace
// @Produce json
// @Param id path string true "Workspace ID"
// @Success 200 {object} dto.Response[workspace_dto.WorkspaceResponse]
// @Router /workspaces/{id} [get]
func (h *WorkspaceHandler) GetDetails(c *fiber.Ctx) error {
	workspaceID := c.Params("id")

	res, err := h.service.GetWorkspace(c.Context(), workspaceID)
	if err != nil {
		// Assume internal error unless not found specific
		h.log.Error("GetDetails: Failed", "error", err)
		return h.sendError(c, errs.NewInternalServerError().WithMessage(err.Error()))
	}

	return c.JSON(dto.Response[workspace_dto.WorkspaceResponse]{
		Status:       "success",
		Message:      "Workspace details retrieved",
		Successfully: true,
		Data:         res,
	})
}

// InviteMembers godoc
// @Summary Invite members to workspace
// @Tags Workspace
// @Accept json
// @Produce json
// @Param id path string true "Workspace ID"
// @Param request body workspace_dto.InviteMembersRequest true "Invite Request"
// @Success 200 {object} dto.Response[dto.Empty]
// @Router /workspaces/{id}/members [post]
func (h *WorkspaceHandler) InviteMembers(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(string)
	workspaceID := c.Params("id")

	var req workspace_dto.InviteMembersRequest
	if err := c.BodyParser(&req); err != nil {
		return h.sendError(c, errs.NewBadRequestError("Invalid request body", false, nil, nil, nil))
	}

	if err := h.validate.Struct(req); err != nil {
		return h.sendError(c, errs.ValidationError(err))
	}

	err := h.service.InviteMembers(c.Context(), userID, workspaceID, req)
	if err != nil {
		h.log.Error("InviteMembers: Failed", "error", err)
		return h.sendError(c, errs.NewInternalServerError().WithMessage(err.Error()))
	}

	return c.JSON(dto.Response[dto.Empty]{
		Status:       "success",
		Message:      "Members invited successfully (pending acceptance)",
		Successfully: true,
	})
}

// GetPendingInvitations lists invitations for the current user
// @Summary List pending invitations
// @Tags Workspace
// @Produce json
// @Success 200 {object} dto.Response[[]workspace_dto.InvitationResponse]
// @Router /workspaces/invitations [get]
func (h *WorkspaceHandler) GetPendingInvitations(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(string)
	res, err := h.service.GetPendingInvitations(c.Context(), userID)

	if err != nil {
		return h.sendError(c, errs.NewInternalServerError().WithMessage(err.Error()))
	}

	return c.JSON(dto.Response[[]workspace_dto.InvitationResponse]{
		Status:       "success",
		Message:      "Pending invitations retrieved",
		Successfully: true,
		Data:         &res,
	})
}

// AcceptInvitation
// @Summary Accept workspace invitation
// @Tags Workspace
// @Produce json
// @Param id path string true "Workspace ID"
// @Success 200 {object} dto.Response[dto.Empty]
// @Failure 409 {object} dto.Response[dto.Empty] "User is already a member"
// @Router /workspaces/{id}/invitations/accept [post]
func (h *WorkspaceHandler) AcceptInvitation(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(string)
	workspaceID := c.Params("id")

	err := h.service.AcceptInvitation(c.Context(), userID, workspaceID)
	if err != nil {
		if err.Error() == "user is already a member of this workspace" {
			return h.sendError(c, errs.NewConflictError(err.Error(), false))
		}
		return h.sendError(c, errs.NewInternalServerError().WithMessage(err.Error()))
	}
	return c.JSON(dto.Response[dto.Empty]{
		Status:       "success",
		Message:      "Invitation accepted",
		Successfully: true,
	})
}

// RejectInvitation
// @Summary Reject workspace invitation
// @Tags Workspace
// @Produce json
// @Param id path string true "Workspace ID"
// @Success 200 {object} dto.Response[dto.Empty]
// @Router /workspaces/{id}/invitations/reject [post]
func (h *WorkspaceHandler) RejectInvitation(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(string)
	workspaceID := c.Params("id")

	err := h.service.RejectInvitation(c.Context(), userID, workspaceID)
	if err != nil {
		return h.sendError(c, errs.NewInternalServerError().WithMessage(err.Error()))
	}
	return c.JSON(dto.Response[dto.Empty]{
		Status:       "success",
		Message:      "Invitation rejected",
		Successfully: true,
	})
}

// ListMembers godoc
// @Summary List workspace members
// @Tags Workspace
// @Produce json
// @Param id path string true "Workspace ID"
// @Success 200 {object} dto.Response[[]workspace_dto.MemberResponse]
// @Router /workspaces/{id}/members [get]
func (h *WorkspaceHandler) ListMembers(c *fiber.Ctx) error {
	workspaceID := c.Params("id")

	res, err := h.service.ListMembers(c.Context(), workspaceID)
	if err != nil {
		h.log.Error("ListMembers: Failed", "error", err)
		return h.sendError(c, errs.NewInternalServerError().WithMessage(err.Error()))
	}

	return c.JSON(dto.Response[[]workspace_dto.MemberResponse]{
		Status:       "success",
		Message:      "Workspace members retrieved successfully",
		Successfully: true,
		Data:         &res,
	})
}

// RemoveMember godoc
// @Summary Remove member from workspace
// @Tags Workspace
// @Produce json
// @Param id path string true "Workspace ID"
// @Param userId path string true "User ID to remove"
// @Success 200 {object} dto.Response[dto.Empty]
// @Router /workspaces/{id}/members/{userId} [delete]
func (h *WorkspaceHandler) RemoveMember(c *fiber.Ctx) error {
	workspaceID := c.Params("id")
	targetUserID := c.Params("userId")

	err := h.service.RemoveMember(c.Context(), workspaceID, targetUserID)
	if err != nil {
		h.log.Error("RemoveMember: Failed", "error", err)
		return h.sendError(c, errs.NewInternalServerError().WithMessage(err.Error()))
	}

	return c.JSON(dto.Response[dto.Empty]{
		Status:       "success",
		Message:      "Member removed successfully",
		Successfully: true,
	})
}
