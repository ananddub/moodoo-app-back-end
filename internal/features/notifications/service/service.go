package notifications_service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	notifications_dto "moodo/internal/features/notifications/dto"
	notifications_repo "moodo/internal/features/notifications/repository"
	"moodo/internal/pkg/errors/errs"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

type NotificationsService interface {
	List(ctx context.Context, userID uuid.UUID, filter string) ([]notifications_dto.NotificationResponse, error)
	MarkRead(ctx context.Context, id, userID uuid.UUID) (*notifications_dto.MarkReadResponse, error)
	MarkAllRead(ctx context.Context, userID uuid.UUID) (*notifications_dto.MarkAllReadResponse, error)
	Delete(ctx context.Context, id, userID uuid.UUID) error
	Broadcast(ctx context.Context, actorID uuid.UUID, workspaceID, message string) error
}

type notificationsService struct {
	repo notifications_repo.NotificationsRepository
}

func NewNotificationsService(repo notifications_repo.NotificationsRepository) NotificationsService {
	return &notificationsService{repo: repo}
}

func (s *notificationsService) List(ctx context.Context, userID uuid.UUID, filter string) ([]notifications_dto.NotificationResponse, error) {
	if filter == "" {
		filter = "all"
	}

	rows, err := s.repo.List(ctx, userID, filter)
	if err != nil {
		return nil, err
	}

	result := make([]notifications_dto.NotificationResponse, len(rows))
	for i, row := range rows {
		result[i] = buildNotificationResponse(
			uuid.UUID(row.ID.Bytes),
			row.Type, row.Title, row.Message, row.IsRead,
			row.CreatedAt.Time,
			row.ActorName, row.ActorAvatarUrl,
			row.Metadata,
		)
	}
	return result, nil
}

func (s *notificationsService) MarkRead(ctx context.Context, id, userID uuid.UUID) (*notifications_dto.MarkReadResponse, error) {
	row, err := s.repo.MarkRead(ctx, id, userID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errs.NewNotFoundError("Notification not found", false, nil)
		}
		return nil, err
	}

	return &notifications_dto.MarkReadResponse{
		ID:     uuid.UUID(row.ID.Bytes),
		IsRead: row.IsRead,
	}, nil
}

func (s *notificationsService) MarkAllRead(ctx context.Context, userID uuid.UUID) (*notifications_dto.MarkAllReadResponse, error) {
	count, err := s.repo.MarkAllRead(ctx, userID)
	if err != nil {
		return nil, err
	}
	return &notifications_dto.MarkAllReadResponse{UpdatedCount: count}, nil
}

func (s *notificationsService) Delete(ctx context.Context, id, userID uuid.UUID) error {
	row, err := s.repo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return errs.NewNotFoundError("Notification not found", false, nil)
		}
		return err
	}

	if uuid.UUID(row.UserID.Bytes) != userID {
		return errs.NewNotFoundError("Notification not found", false, nil)
	}

	return s.repo.Delete(ctx, id, userID)
}

func (s *notificationsService) Broadcast(ctx context.Context, actorID uuid.UUID, workspaceID, message string) error {
	wsUUID, err := uuid.Parse(workspaceID)
	if err != nil {
		return errs.NewBadRequestError("invalid workspace id", false, nil, nil, nil)
	}

	count, err := s.repo.Broadcast(ctx, actorID,
		pgtype.UUID{Bytes: wsUUID, Valid: true},
		"Message from your admin",
		message,
	)
	if err != nil {
		return fmt.Errorf("broadcast failed: %w", err)
	}
	if count == 0 {
		return errs.NewBadRequestError("no active members in this workspace", false, nil, nil, nil)
	}
	return nil
}

func buildNotificationResponse(
	id uuid.UUID,
	notifType, title, message string,
	isRead bool,
	createdAt time.Time,
	actorName pgtype.Text,
	actorAvatarURL pgtype.Text,
	metadata []byte,
) notifications_dto.NotificationResponse {
	var user *notifications_dto.NotificationUser
	if actorName.Valid && actorName.String != "" {
		var avatarURL *string
		if actorAvatarURL.Valid && actorAvatarURL.String != "" {
			v := actorAvatarURL.String
			avatarURL = &v
		}
		user = &notifications_dto.NotificationUser{
			Name:      actorName.String,
			AvatarURL: avatarURL,
		}
	}

	var meta json.RawMessage
	if len(metadata) > 0 {
		meta = json.RawMessage(metadata)
	}

	return notifications_dto.NotificationResponse{
		ID:        id,
		Type:      notifType,
		Title:     title,
		Message:   message,
		IsRead:    isRead,
		CreatedAt: createdAt,
		User:      user,
		Metadata:  meta,
	}
}
