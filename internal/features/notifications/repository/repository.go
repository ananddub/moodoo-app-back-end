package notifications_repository

import (
	"context"

	"moodo/gen/sqlc"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

type NotificationsRepository interface {
	List(ctx context.Context, userID uuid.UUID, filter string) ([]sqlc.ListNotificationsRow, error)
	GetByID(ctx context.Context, id uuid.UUID) (sqlc.GetNotificationByIDRow, error)
	MarkRead(ctx context.Context, id, userID uuid.UUID) (sqlc.MarkNotificationReadRow, error)
	MarkAllRead(ctx context.Context, userID uuid.UUID) (int32, error)
	Delete(ctx context.Context, id, userID uuid.UUID) error
	Broadcast(ctx context.Context, actorID uuid.UUID, workspaceID pgtype.UUID, title, message string) (int64, error)
}

type notificationsRepository struct {
	queries *sqlc.Queries
}

func NewNotificationsRepository(queries *sqlc.Queries) NotificationsRepository {
	return &notificationsRepository{queries: queries}
}

func (r *notificationsRepository) List(ctx context.Context, userID uuid.UUID, filter string) ([]sqlc.ListNotificationsRow, error) {
	return r.queries.ListNotifications(ctx, sqlc.ListNotificationsParams{
		UserID:  pgtype.UUID{Bytes: userID, Valid: true},
		Column2: filter,
	})
}

func (r *notificationsRepository) GetByID(ctx context.Context, id uuid.UUID) (sqlc.GetNotificationByIDRow, error) {
	return r.queries.GetNotificationByID(ctx, pgtype.UUID{Bytes: id, Valid: true})
}

func (r *notificationsRepository) MarkRead(ctx context.Context, id, userID uuid.UUID) (sqlc.MarkNotificationReadRow, error) {
	return r.queries.MarkNotificationRead(ctx, sqlc.MarkNotificationReadParams{
		ID:     pgtype.UUID{Bytes: id, Valid: true},
		UserID: pgtype.UUID{Bytes: userID, Valid: true},
	})
}

func (r *notificationsRepository) MarkAllRead(ctx context.Context, userID uuid.UUID) (int32, error) {
	return r.queries.MarkAllNotificationsRead(ctx, pgtype.UUID{Bytes: userID, Valid: true})
}

func (r *notificationsRepository) Delete(ctx context.Context, id, userID uuid.UUID) error {
	return r.queries.DeleteNotification(ctx, sqlc.DeleteNotificationParams{
		ID:     pgtype.UUID{Bytes: id, Valid: true},
		UserID: pgtype.UUID{Bytes: userID, Valid: true},
	})
}

func (r *notificationsRepository) Broadcast(ctx context.Context, actorID uuid.UUID, workspaceID pgtype.UUID, title, message string) (int64, error) {
	return r.queries.BroadcastNotification(ctx, sqlc.BroadcastNotificationParams{
		ActorUserID: pgtype.UUID{Bytes: actorID, Valid: true},
		WorkspaceID: workspaceID,
		Title:       title,
		Message:     message,
	})
}
