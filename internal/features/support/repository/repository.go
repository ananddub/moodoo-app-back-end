package support_repository

import (
	"context"

	"moodo/gen/sqlc"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

type SupportRepository interface {
	ListTickets(ctx context.Context, userID uuid.UUID) ([]sqlc.ListSupportTicketsRow, error)
	GetTicketByID(ctx context.Context, id uuid.UUID) (sqlc.GetSupportTicketByIDRow, error)
	CreateTicket(ctx context.Context, userID uuid.UUID, subject, priority string) (sqlc.SupportTicket, error)
	UpdateLastActivity(ctx context.Context, ticketID uuid.UUID) error
	UpdateTicketStatus(ctx context.Context, ticketID uuid.UUID, status string) error

	GetMessagesByTicketID(ctx context.Context, ticketID uuid.UUID) ([]sqlc.GetSupportMessagesByTicketIDRow, error)
	CreateMessage(ctx context.Context, ticketID, authorID uuid.UUID, isSupportTeam bool, body string) (sqlc.SupportTicketMessage, error)

	GetAttachmentsByTicketID(ctx context.Context, ticketID uuid.UUID) ([]sqlc.SupportAttachment, error)
	CreateAttachment(ctx context.Context, uploaderID uuid.UUID, filename, url string, sizeBytes int64, contentType string) (sqlc.SupportAttachment, error)
	LinkAttachmentToMessage(ctx context.Context, messageID, attachmentID, uploaderID uuid.UUID) (sqlc.SupportAttachment, error)

	IsAdminUser(ctx context.Context, userID uuid.UUID) (bool, error)
}

type supportRepository struct {
	queries *sqlc.Queries
}

func NewSupportRepository(queries *sqlc.Queries) SupportRepository {
	return &supportRepository{queries: queries}
}

func (r *supportRepository) ListTickets(ctx context.Context, userID uuid.UUID) ([]sqlc.ListSupportTicketsRow, error) {
	return r.queries.ListSupportTickets(ctx, pgtype.UUID{Bytes: userID, Valid: true})
}

func (r *supportRepository) GetTicketByID(ctx context.Context, id uuid.UUID) (sqlc.GetSupportTicketByIDRow, error) {
	return r.queries.GetSupportTicketByID(ctx, pgtype.UUID{Bytes: id, Valid: true})
}

func (r *supportRepository) CreateTicket(ctx context.Context, userID uuid.UUID, subject, priority string) (sqlc.SupportTicket, error) {
	return r.queries.CreateSupportTicket(ctx, sqlc.CreateSupportTicketParams{
		UserID:   pgtype.UUID{Bytes: userID, Valid: true},
		Subject:  subject,
		Priority: priority,
	})
}

func (r *supportRepository) UpdateLastActivity(ctx context.Context, ticketID uuid.UUID) error {
	return r.queries.UpdateTicketLastActivity(ctx, pgtype.UUID{Bytes: ticketID, Valid: true})
}

func (r *supportRepository) UpdateTicketStatus(ctx context.Context, ticketID uuid.UUID, status string) error {
	return r.queries.UpdateTicketStatus(ctx, sqlc.UpdateTicketStatusParams{
		ID:     pgtype.UUID{Bytes: ticketID, Valid: true},
		Status: status,
	})
}

func (r *supportRepository) GetMessagesByTicketID(ctx context.Context, ticketID uuid.UUID) ([]sqlc.GetSupportMessagesByTicketIDRow, error) {
	return r.queries.GetSupportMessagesByTicketID(ctx, pgtype.UUID{Bytes: ticketID, Valid: true})
}

func (r *supportRepository) CreateMessage(ctx context.Context, ticketID, authorID uuid.UUID, isSupportTeam bool, body string) (sqlc.SupportTicketMessage, error) {
	return r.queries.CreateSupportTicketMessage(ctx, sqlc.CreateSupportTicketMessageParams{
		TicketID:      pgtype.UUID{Bytes: ticketID, Valid: true},
		AuthorID:      pgtype.UUID{Bytes: authorID, Valid: true},
		IsSupportTeam: isSupportTeam,
		Body:          body,
	})
}

func (r *supportRepository) GetAttachmentsByTicketID(ctx context.Context, ticketID uuid.UUID) ([]sqlc.SupportAttachment, error) {
	return r.queries.GetSupportAttachmentsByTicketID(ctx, pgtype.UUID{Bytes: ticketID, Valid: true})
}

func (r *supportRepository) CreateAttachment(ctx context.Context, uploaderID uuid.UUID, filename, url string, sizeBytes int64, contentType string) (sqlc.SupportAttachment, error) {
	return r.queries.CreateSupportAttachment(ctx, sqlc.CreateSupportAttachmentParams{
		UploaderID:  pgtype.UUID{Bytes: uploaderID, Valid: true},
		Filename:    filename,
		Url:         url,
		SizeBytes:   sizeBytes,
		ContentType: contentType,
	})
}

func (r *supportRepository) LinkAttachmentToMessage(ctx context.Context, messageID, attachmentID, uploaderID uuid.UUID) (sqlc.SupportAttachment, error) {
	return r.queries.LinkAttachmentToMessage(ctx, sqlc.LinkAttachmentToMessageParams{
		MessageID:  pgtype.UUID{Bytes: messageID, Valid: true},
		ID:         pgtype.UUID{Bytes: attachmentID, Valid: true},
		UploaderID: pgtype.UUID{Bytes: uploaderID, Valid: true},
	})
}

func (r *supportRepository) IsAdminUser(ctx context.Context, userID uuid.UUID) (bool, error) {
	user, err := r.queries.GetUserByID(ctx, pgtype.UUID{Bytes: userID, Valid: true})
	if err != nil {
		return false, err
	}
	return user.IsAdmin.Bool, nil
}
