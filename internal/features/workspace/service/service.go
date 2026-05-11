package workspace_service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"

	"moodo/gen/sqlc"
	auth_repository "moodo/internal/features/auth/repository"
	workspace_dto "moodo/internal/features/workspace/dto"
	workspace_repository "moodo/internal/features/workspace/repository"
	"moodo/internal/pkg/errors/errs"
	sqlerr "moodo/internal/pkg/errors/sql"

	"github.com/IBM/sarama"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

const kafkaTopic = "otp-notifications"

type WorkspaceService struct {
	repo          workspace_repository.WorkspaceRepository
	authRepo      *auth_repository.AuthRepository
	kafkaProducer sarama.SyncProducer
	appURL        string
}

func NewWorkspaceService(
	repo workspace_repository.WorkspaceRepository,
	authRepo *auth_repository.AuthRepository,
	kafkaProducer sarama.SyncProducer,
	appURL string,
) *WorkspaceService {
	return &WorkspaceService{
		repo:          repo,
		authRepo:      authRepo,
		kafkaProducer: kafkaProducer,
		appURL:        appURL,
	}
}

func (s *WorkspaceService) CreateWorkspace(ctx context.Context, userID string, req workspace_dto.CreateWorkspaceRequest) (*workspace_dto.WorkspaceResponse, error) {
	exists, err := s.repo.CheckSlugExists(ctx, req.Slug)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, errs.NewConflictError("Slug already exists", false)
	}

	ws, err := s.repo.CreateWorkspace(ctx, sqlc.CreateWorkspaceParams{
		Name:        req.Name,
		Slug:        req.Slug,
		Description: pgtype.Text{String: req.Description, Valid: req.Description != ""},
		LogoUrl:     pgtype.Text{String: req.LogoURL, Valid: req.LogoURL != ""},
		MaxUsers:    pgtype.Int4{Int32: 10, Valid: true}, // Default max users
	})

	if err != nil {
		return nil, sqlerr.HandleError(err)
	}

	userUUID, err := uuid.Parse(userID)
	if err != nil {
		return nil, errors.New("invalid user id")
	}

	_, err = s.repo.AddWorkspaceMember(ctx, sqlc.AddWorkspaceMemberParams{
		WorkspaceID: ws.ID,
		UserID:      pgtype.UUID{Bytes: userUUID, Valid: true},
	})

	if err != nil {
		return nil, fmt.Errorf("failed to add creator as member: %w", err)
	}

	err = s.repo.WriteFGATuple(ctx, userID, "admin", fmt.Sprintf("%x", ws.ID.Bytes))
	if err != nil {
		return nil, fmt.Errorf("failed to write permissions: %w", err)
	}

	err = s.repo.WriteFGATuple(ctx, userID, "member", fmt.Sprintf("%x", ws.ID.Bytes))
	if err != nil {
		return nil, fmt.Errorf("failed to write permissions: %w", err)
	}

	return &workspace_dto.WorkspaceResponse{
		ID:          fmt.Sprintf("%x", ws.ID.Bytes),
		Name:        ws.Name,
		Slug:        ws.Slug,
		Description: ws.Description.String,
		LogoURL:     ws.LogoUrl.String,
		IsActive:    ws.IsActive.Bool,
		CreatedAt:   ws.CreatedAt.Time,
		UpdatedAt:   ws.UpdatedAt.Time,
		Role:        "admin",
	}, nil
}

func (s *WorkspaceService) InviteMembers(ctx context.Context, userID, workspaceID string, req workspace_dto.InviteMembersRequest) error {
	wsUUID, err := uuid.Parse(workspaceID)
	if err != nil {
		return errors.New("invalid workspace id")
	}
	wsUUIDPg := pgtype.UUID{Bytes: [16]byte(wsUUID), Valid: true}

	// Pre-check: count how many new invites will actually be sent
	newInvites := 0
	type inviteTarget struct {
		email  string
		userID pgtype.UUID
	}
	var targets []inviteTarget

	for _, email := range req.Emails {
		user, err := s.authRepo.GetUserByEmail(ctx, email)
		var targetUserID pgtype.UUID
		if errors.Is(err, pgx.ErrNoRows) {
			name := strings.Split(email, "@")[0]
			newUser, err := s.authRepo.CreateUser(ctx, sqlc.CreateUserParams{
				Email:         email,
				Name:          name,
				PreferredName: pgtype.Text{String: name, Valid: true},
				Bio:           pgtype.Text{String: "", Valid: false},
				AvatarUrl:     pgtype.Text{String: "", Valid: false},
			})
			if err != nil {
				return fmt.Errorf("failed to auto-create user %s: %w", email, err)
			}
			targetUserID = newUser.ID
		} else if err != nil {
			return fmt.Errorf("failed to get user %s: %w", email, err)
		} else {
			targetUserID = user.ID
		}

		// Skip users who are already accepted members
		_, alreadyMemberErr := s.repo.GetWorkspaceMemberID(ctx, wsUUIDPg, targetUserID)
		if alreadyMemberErr == nil {
			continue
		}

		targets = append(targets, inviteTarget{email: email, userID: targetUserID})
		newInvites++
	}

	if newInvites == 0 {
		return nil
	}

	// Seat capacity check
	seats, err := s.repo.CountActiveSeats(ctx, wsUUIDPg)
	if err != nil {
		return fmt.Errorf("failed to check seat availability: %w", err)
	}
	available := int64(seats.MaxSeats) - seats.OccupiedSeats
	if int64(newInvites) > available {
		return errs.NewBadRequestError(
			fmt.Sprintf("not enough seats available: %d needed, %d available", newInvites, available),
			false, nil, nil, nil,
		)
	}

	// Fetch workspace name and inviter name for email
	ws, err := s.repo.GetWorkspaceByID(ctx, wsUUIDPg)
	if err != nil {
		return fmt.Errorf("failed to get workspace: %w", err)
	}

	inviterUUID, _ := uuid.Parse(userID)
	inviterPg := pgtype.UUID{Bytes: inviterUUID, Valid: true}
	inviter, err := s.authRepo.GetUserByID(ctx, inviterPg)
	if err != nil {
		return fmt.Errorf("failed to get inviter: %w", err)
	}

	// All checks passed — send invites
	for _, t := range targets {
		_, err = s.repo.InviteWorkspaceMember(ctx, sqlc.InviteWorkspaceMemberParams{
			WorkspaceID: wsUUIDPg,
			UserID:      t.userID,
		})
		if err != nil {
			return fmt.Errorf("failed to invite member %s: %w", t.email, err)
		}

		// Send invitation email via Kafka
		s.sendInviteEmail(t.email, inviter.Name, ws.Name)
	}
	return nil
}

func (s *WorkspaceService) sendInviteEmail(email, inviterName, workspaceName string) {
	payload := map[string]string{
		"email":          email,
		"type":           "INVITE",
		"inviter_name":   inviterName,
		"workspace_name": workspaceName,
		"app_url":        s.appURL,
	}
	payloadBytes, _ := json.Marshal(payload)

	msg := &sarama.ProducerMessage{
		Topic: kafkaTopic,
		Value: sarama.StringEncoder(payloadBytes),
	}
	_, _, err := s.kafkaProducer.SendMessage(msg)
	if err != nil {
		slog.Error("failed to send invite email via Kafka", "email", email, "error", err)
	}
}

func (s *WorkspaceService) AcceptInvitation(ctx context.Context, userID, workspaceID string) error {
	wsUUID, err := uuid.Parse(workspaceID)
	if err != nil {
		return errors.New("invalid workspace id")
	}
	userUUID, err := uuid.Parse(userID)
	if err != nil {
		return errors.New("invalid user id")
	}

	// Check if user is already a member
	_, err = s.repo.GetWorkspaceMemberID(ctx, pgtype.UUID{Bytes: wsUUID, Valid: true}, pgtype.UUID{Bytes: userUUID, Valid: true})
	if err == nil {
		return errs.NewConflictError("user is already a member of this workspace", false)
	}

	_, err = s.repo.AcceptWorkspaceInvitation(ctx, sqlc.AcceptWorkspaceInvitationParams{
		WorkspaceID: pgtype.UUID{Bytes: [16]byte(wsUUID), Valid: true},
		UserID:      pgtype.UUID{Bytes: [16]byte(userUUID), Valid: true},
	})
	if err != nil {
		return err
	}

	return s.repo.WriteFGATuple(ctx, userID, "member", fmt.Sprintf("%x", wsUUID[:]))
}

func (s *WorkspaceService) RejectInvitation(ctx context.Context, userID, workspaceID string) error {
	wsUUID, err := uuid.Parse(workspaceID)
	if err != nil {
		return errors.New("invalid workspace id")
	}
	userUUID, err := uuid.Parse(userID)
	if err != nil {
		return errors.New("invalid user id")
	}

	_, err = s.repo.RejectWorkspaceInvitation(ctx, sqlc.RejectWorkspaceInvitationParams{
		WorkspaceID: pgtype.UUID{Bytes: [16]byte(wsUUID), Valid: true},
		UserID:      pgtype.UUID{Bytes: [16]byte(userUUID), Valid: true},
	})

	return err
}

func (s *WorkspaceService) GetPendingInvitations(ctx context.Context, userID string) ([]workspace_dto.InvitationResponse, error) {
	userUUID, err := uuid.Parse(userID)
	if err != nil {
		return nil, errors.New("invalid user id")
	}

	rows, err := s.repo.GetPendingInvitations(ctx, pgtype.UUID{Bytes: userUUID, Valid: true})
	if err != nil {
		return nil, err
	}

	res := make([]workspace_dto.InvitationResponse, len(rows))
	for i, r := range rows {
		res[i] = workspace_dto.InvitationResponse{
			ID:        fmt.Sprintf("%x", r.ID.Bytes),
			Name:      r.Name,
			Slug:      r.Slug,
			LogoURL:   r.LogoUrl.String,
			InvitedAt: r.InvitedAt.Time,
		}
	}
	return res, nil
}

func (s *WorkspaceService) GetWorkspaces(ctx context.Context, userID string) ([]workspace_dto.WorkspaceResponse, error) {
	userUUID, err := uuid.Parse(userID)
	if err != nil {
		return nil, errors.New("invalid user id")
	}

	rows, err := s.repo.GetWorkspacesByUserID(ctx, pgtype.UUID{Bytes: userUUID, Valid: true})
	if err != nil {
		return nil, err
	}

	res := make([]workspace_dto.WorkspaceResponse, len(rows))
	for i, r := range rows {
		res[i] = workspace_dto.WorkspaceResponse{
			ID:      fmt.Sprintf("%x", r.ID.Bytes),
			Name:    r.Name,
			Slug:    r.Slug,
			LogoURL: r.LogoUrl.String,
		}
	}

	return res, nil
}

func (s *WorkspaceService) GetWorkspace(ctx context.Context, workspaceID string) (*workspace_dto.WorkspaceResponse, error) {
	wsUUID, err := uuid.Parse(workspaceID)
	if err != nil {
		return nil, errors.New("invalid workspace id")
	}

	ws, err := s.repo.GetWorkspaceByID(ctx, pgtype.UUID{Bytes: wsUUID, Valid: true})
	if err != nil {
		return nil, err
	}

	stats, err := s.repo.GetWorkspaceStats(ctx, pgtype.UUID{Bytes: wsUUID, Valid: true})
	statsDTO := &workspace_dto.WorkspaceStats{}
	if err == nil {
		// Calculate available seats
		seatInfo, seatErr := s.repo.CountActiveSeats(ctx, pgtype.UUID{Bytes: wsUUID, Valid: true})
		availableSeats := int64(0)
		if seatErr == nil {
			availableSeats = int64(seatInfo.MaxSeats) - seatInfo.OccupiedSeats
			if availableSeats < 0 {
				availableSeats = 0
			}
		}

		statsDTO = &workspace_dto.WorkspaceStats{
			TotalMembers:    stats.TotalMembers,
			AcceptedMembers: stats.AcceptedMembers,
			PendingMembers:  stats.PendingMembers,
			RejectedMembers: stats.RejectedMembers,
			MaxUsers:        ws.MaxUsers.Int32,
			AvailableSeats:  availableSeats,
		}
	}

	return &workspace_dto.WorkspaceResponse{
		ID:            fmt.Sprintf("%x", ws.ID.Bytes),
		Name:          ws.Name,
		Slug:          ws.Slug,
		Description:   ws.Description.String,
		LogoURL:       ws.LogoUrl.String,
		EmployeeRange: ws.EmployeeRange.String,
		IsActive:      ws.IsActive.Bool,
		CreatedAt:     ws.CreatedAt.Time,
		UpdatedAt:     ws.UpdatedAt.Time,
		Stats:         statsDTO,
	}, nil
}

var validEmployeeRanges = map[string]struct{}{
	"1 - 10": {}, "10 - 50": {}, "50 - 100": {}, "100 - 500": {}, "500+": {},
}

func (s *WorkspaceService) UpdateWorkspace(ctx context.Context, workspaceID string, req workspace_dto.UpdateWorkspaceRequest) (*workspace_dto.WorkspaceResponse, error) {
	if req.Name == "" && req.EmployeeRange == "" {
		return nil, errs.NewBadRequestError("at least one field (name or employee_range) is required", false, nil, nil, nil)
	}
	if req.EmployeeRange != "" {
		if _, ok := validEmployeeRanges[req.EmployeeRange]; !ok {
			return nil, errs.NewBadRequestError("employee_range must be one of: 1 - 10, 10 - 50, 50 - 100, 100 - 500, 500+", false, nil, nil, nil)
		}
	}

	wsUUID, err := uuid.Parse(workspaceID)
	if err != nil {
		return nil, errors.New("invalid workspace id")
	}

	row, err := s.repo.UpdateDetails(ctx, pgtype.UUID{Bytes: wsUUID, Valid: true}, req.Name, req.EmployeeRange)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errs.NewNotFoundError("workspace not found", false, nil)
		}
		return nil, fmt.Errorf("failed to update workspace: %w", err)
	}

	return &workspace_dto.WorkspaceResponse{
		ID:            fmt.Sprintf("%x", row.ID.Bytes),
		Name:          row.Name,
		Slug:          row.Slug,
		EmployeeRange: row.EmployeeRange.String,
		IsActive:      row.IsActive.Bool,
		CreatedAt:     row.CreatedAt.Time,
		UpdatedAt:     row.UpdatedAt.Time,
	}, nil
}

func (s *WorkspaceService) ListMembers(ctx context.Context, workspaceID string) ([]workspace_dto.MemberResponse, error) {
	wsUUID, err := uuid.Parse(workspaceID)
	if err != nil {
		return nil, errors.New("invalid workspace id")
	}

	rows, err := s.repo.GetWorkspaceMembers(ctx, pgtype.UUID{Bytes: wsUUID, Valid: true})
	if err != nil {
		return nil, err
	}

	res := make([]workspace_dto.MemberResponse, len(rows))
	for i, r := range rows {
		status := "pending"
		if r.IsAccepted.Bool {
			status = "accepted"
		} else if r.IsRejected.Bool {
			status = "rejected"
		}

		res[i] = workspace_dto.MemberResponse{
			ID:            fmt.Sprintf("%x", r.ID.Bytes),
			Email:         r.Email,
			Name:          r.Name,
			PreferredName: r.PreferredName.String,
			AvatarURL:     r.AvatarUrl.String,
			Role:          "member",
			JoinedAt:      r.JoinedAt.Time,
			Status:        status,
		}
	}

	return res, nil
}

func (s *WorkspaceService) RemoveMember(ctx context.Context, workspaceID, userID string) error {
	wsUUID, err := uuid.Parse(workspaceID)
	if err != nil {
		return errors.New("invalid workspace id")
	}
	userUUID, err := uuid.Parse(userID)
	if err != nil {
		return errors.New("invalid user id")
	}

	err = s.repo.RemoveWorkspaceMember(ctx, sqlc.RemoveWorkspaceMemberParams{
		WorkspaceID: pgtype.UUID{Bytes: wsUUID, Valid: true},
		UserID:      pgtype.UUID{Bytes: userUUID, Valid: true},
	})
	if err != nil {
		return err
	}

	err = s.repo.DeleteFGATuple(ctx, userID, "member", workspaceID)
	if err != nil {
		return err
	}
	err = s.repo.DeleteFGATuple(ctx, userID, "admin", workspaceID)
	if err != nil {
		return err
	}

	return nil
}
