package support_service

import (
	"context"
	"errors"
	"fmt"
	"io"

	"moodo/gen/sqlc"
	support_dto "moodo/internal/features/support/dto"
	support_repo "moodo/internal/features/support/repository"
	"moodo/internal/pkg/errors/errs"
	"moodo/internal/pkg/storage"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type SupportService interface {
	ListTickets(ctx context.Context, userID uuid.UUID) ([]support_dto.TicketListItem, error)
	GetTicket(ctx context.Context, ticketID, userID uuid.UUID) (*support_dto.TicketResponse, error)
	CreateTicket(ctx context.Context, req support_dto.CreateTicketRequest, userID uuid.UUID) (*support_dto.TicketResponse, error)
	ReplyToTicket(ctx context.Context, ticketID uuid.UUID, req support_dto.ReplyRequest, userID uuid.UUID) (*support_dto.TicketResponse, error)
	UploadAttachment(ctx context.Context, file io.Reader, filename, contentType string, size int64, userID uuid.UUID) (*support_dto.AttachmentResponse, error)
}

type supportService struct {
	repo    support_repo.SupportRepository
	storage *storage.S3Storage
}

func NewSupportService(repo support_repo.SupportRepository, s3 *storage.S3Storage) SupportService {
	return &supportService{repo: repo, storage: s3}
}

func (s *supportService) ListTickets(ctx context.Context, userID uuid.UUID) ([]support_dto.TicketListItem, error) {
	rows, err := s.repo.ListTickets(ctx, userID)
	if err != nil {
		return nil, err
	}

	items := make([]support_dto.TicketListItem, len(rows))
	for i, row := range rows {
		items[i] = support_dto.TicketListItem{
			ID:             uuid.UUID(row.ID.Bytes),
			DisplayID:      row.DisplayID,
			Subject:        row.Subject,
			Status:         row.Status,
			Priority:       row.Priority,
			CreatorName:    row.CreatorName,
			LastActivityAt: row.LastActivityAt.Time,
			CreatedAt:      row.CreatedAt.Time,
		}
	}
	return items, nil
}

func (s *supportService) GetTicket(ctx context.Context, ticketID, userID uuid.UUID) (*support_dto.TicketResponse, error) {
	ticket, err := s.repo.GetTicketByID(ctx, ticketID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errs.NewNotFoundError("Ticket not found", false, nil)
		}
		return nil, err
	}

	if uuid.UUID(ticket.UserID.Bytes) != userID {
		return nil, errs.NewForbiddenError("Access denied", false)
	}

	return s.buildTicketResponse(ctx, ticket)
}

func (s *supportService) CreateTicket(ctx context.Context, req support_dto.CreateTicketRequest, userID uuid.UUID) (*support_dto.TicketResponse, error) {
	priority := req.Priority
	if priority == "" {
		priority = "low"
	}

	ticket, err := s.repo.CreateTicket(ctx, userID, req.Subject, priority)
	if err != nil {
		return nil, err
	}

	ticketID := uuid.UUID(ticket.ID.Bytes)

	if _, err := s.repo.CreateMessage(ctx, ticketID, userID, false, req.Body); err != nil {
		return nil, err
	}

	fullTicket, err := s.repo.GetTicketByID(ctx, ticketID)
	if err != nil {
		return nil, err
	}

	return s.buildTicketResponse(ctx, fullTicket)
}

func (s *supportService) ReplyToTicket(ctx context.Context, ticketID uuid.UUID, req support_dto.ReplyRequest, userID uuid.UUID) (*support_dto.TicketResponse, error) {
	ticket, err := s.repo.GetTicketByID(ctx, ticketID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errs.NewNotFoundError("Ticket not found", false, nil)
		}
		return nil, err
	}

	isCreator := uuid.UUID(ticket.UserID.Bytes) == userID
	isAdmin, err := s.repo.IsAdminUser(ctx, userID)
	if err != nil {
		return nil, err
	}

	if !isCreator && !isAdmin {
		return nil, errs.NewForbiddenError("Access denied", false)
	}

	if ticket.Status == "closed" {
		return nil, errs.NewBadRequestError("Cannot reply to a closed ticket", false, nil, nil, nil)
	}

	msg, err := s.repo.CreateMessage(ctx, ticketID, userID, isAdmin, req.Body)
	if err != nil {
		return nil, err
	}

	msgID := uuid.UUID(msg.ID.Bytes)
	for _, attID := range req.AttachmentIDs {
		if _, linkErr := s.repo.LinkAttachmentToMessage(ctx, msgID, attID, userID); linkErr != nil {
			if errors.Is(linkErr, pgx.ErrNoRows) {
				return nil, errs.NewBadRequestError("Invalid attachment ID: "+attID.String(), false, nil, nil, nil)
			}
			return nil, linkErr
		}
	}

	_ = s.repo.UpdateLastActivity(ctx, ticketID)

	if isAdmin && ticket.Status == "open" {
		_ = s.repo.UpdateTicketStatus(ctx, ticketID, "in_progress")
	}

	updatedTicket, err := s.repo.GetTicketByID(ctx, ticketID)
	if err != nil {
		return nil, err
	}

	return s.buildTicketResponse(ctx, updatedTicket)
}

func (s *supportService) UploadAttachment(ctx context.Context, file io.Reader, filename, contentType string, size int64, userID uuid.UUID) (*support_dto.AttachmentResponse, error) {
	key := fmt.Sprintf("support-attachments/%s-%s", uuid.New().String(), filename)

	if err := s.storage.UploadObject(ctx, key, contentType, file, size); err != nil {
		return nil, fmt.Errorf("failed to upload attachment: %w", err)
	}

	url := s.storage.GetPublicURL(key)

	att, err := s.repo.CreateAttachment(ctx, userID, filename, url, size, contentType)
	if err != nil {
		return nil, err
	}

	return toAttachmentResponse(att), nil
}

func (s *supportService) buildTicketResponse(ctx context.Context, ticket sqlc.GetSupportTicketByIDRow) (*support_dto.TicketResponse, error) {
	ticketID := uuid.UUID(ticket.ID.Bytes)

	messages, err := s.repo.GetMessagesByTicketID(ctx, ticketID)
	if err != nil {
		return nil, err
	}

	attachments, err := s.repo.GetAttachmentsByTicketID(ctx, ticketID)
	if err != nil {
		return nil, err
	}

	attByMsg := make(map[uuid.UUID][]support_dto.AttachmentResponse)
	for _, att := range attachments {
		msgID := uuid.UUID(att.MessageID.Bytes)
		attByMsg[msgID] = append(attByMsg[msgID], *toAttachmentResponse(att))
	}

	msgResponses := make([]support_dto.MessageResponse, len(messages))
	for i, msg := range messages {
		var avatarURL *string
		if msg.AuthorAvatarUrl.Valid && msg.AuthorAvatarUrl.String != "" {
			v := msg.AuthorAvatarUrl.String
			avatarURL = &v
		}

		msgID := uuid.UUID(msg.ID.Bytes)
		atts := attByMsg[msgID]
		if atts == nil {
			atts = []support_dto.AttachmentResponse{}
		}

		msgResponses[i] = support_dto.MessageResponse{
			ID:              msgID,
			TicketID:        uuid.UUID(msg.TicketID.Bytes),
			AuthorName:      msg.AuthorName,
			AuthorAvatarURL: avatarURL,
			IsSupportTeam:   msg.IsSupportTeam,
			Body:            msg.Body,
			Attachments:     atts,
			CreatedAt:       msg.CreatedAt.Time,
		}
	}

	var creatorAvatarURL *string
	if ticket.CreatorAvatarUrl.Valid && ticket.CreatorAvatarUrl.String != "" {
		v := ticket.CreatorAvatarUrl.String
		creatorAvatarURL = &v
	}

	return &support_dto.TicketResponse{
		ID:               ticketID,
		DisplayID:        ticket.DisplayID,
		Subject:          ticket.Subject,
		Status:           ticket.Status,
		Priority:         ticket.Priority,
		CreatorName:      ticket.CreatorName,
		CreatorAvatarURL: creatorAvatarURL,
		LastActivityAt:   ticket.LastActivityAt.Time,
		CreatedAt:        ticket.CreatedAt.Time,
		Messages:         msgResponses,
	}, nil
}

func toAttachmentResponse(att sqlc.SupportAttachment) *support_dto.AttachmentResponse {
	return &support_dto.AttachmentResponse{
		ID:          uuid.UUID(att.ID.Bytes),
		Filename:    att.Filename,
		URL:         att.Url,
		SizeBytes:   att.SizeBytes,
		ContentType: att.ContentType,
		CreatedAt:   att.CreatedAt.Time,
	}
}
