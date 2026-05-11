package workspace_repository

import (
	"context"
	"moodo/gen/sqlc"
	"strings"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/openfga/go-sdk/client"
)

type WorkspaceRepository interface {
	CreateWorkspace(ctx context.Context, arg sqlc.CreateWorkspaceParams) (sqlc.CreateWorkspaceRow, error)
	GetWorkspaceByID(ctx context.Context, id pgtype.UUID) (sqlc.GetWorkspaceByIDRow, error)
	GetWorkspaceBySlug(ctx context.Context, slug string) (sqlc.GetWorkspaceBySlugRow, error)
	UpdateWorkspace(ctx context.Context, arg sqlc.UpdateWorkspaceParams) (sqlc.UpdateWorkspaceRow, error)
	UpdateDetails(ctx context.Context, id pgtype.UUID, name, employeeRange string) (sqlc.UpdateWorkspaceDetailsRow, error)
	InviteWorkspaceMember(ctx context.Context, arg sqlc.InviteWorkspaceMemberParams) (sqlc.InviteWorkspaceMemberRow, error)
	AddWorkspaceMember(ctx context.Context, arg sqlc.AddWorkspaceMemberParams) (sqlc.AddWorkspaceMemberRow, error)
	AcceptWorkspaceInvitation(ctx context.Context, arg sqlc.AcceptWorkspaceInvitationParams) (sqlc.AcceptWorkspaceInvitationRow, error)
	RejectWorkspaceInvitation(ctx context.Context, arg sqlc.RejectWorkspaceInvitationParams) (sqlc.RejectWorkspaceInvitationRow, error)
	RemoveWorkspaceMember(ctx context.Context, arg sqlc.RemoveWorkspaceMemberParams) error
	GetWorkspaceMembers(ctx context.Context, workspaceID pgtype.UUID) ([]sqlc.GetWorkspaceMembersRow, error)
	GetWorkspacesByUserID(ctx context.Context, userID pgtype.UUID) ([]sqlc.GetWorkspacesByUserIDRow, error)
	GetPendingInvitations(ctx context.Context, userID pgtype.UUID) ([]sqlc.GetPendingInvitationsRow, error)
	CheckSlugExists(ctx context.Context, slug string) (bool, error)
	GetWorkspaceStats(ctx context.Context, workspaceID pgtype.UUID) (sqlc.GetWorkspaceStatsRow, error)
	GetWorkspaceMemberID(ctx context.Context, workspaceID, userID pgtype.UUID) (pgtype.UUID, error)
	CountActiveSeats(ctx context.Context, workspaceID pgtype.UUID) (sqlc.CountActiveSeatsRow, error)

	// FGA Methods
	WriteFGATuple(ctx context.Context, user, relation, objectID string) error
	DeleteFGATuple(ctx context.Context, user, relation, objectID string) error
	CheckFGAUserHasRelation(ctx context.Context, user, relation, objectID string) (bool, error)
}

type workspaceRepository struct {
	db        *sqlc.Queries
	fgaClient *client.OpenFgaClient
}

func NewWorkspaceRepository(db *sqlc.Queries, fgaClient *client.OpenFgaClient) WorkspaceRepository {
	return &workspaceRepository{
		db:        db,
		fgaClient: fgaClient,
	}
}

func (r *workspaceRepository) CreateWorkspace(ctx context.Context, arg sqlc.CreateWorkspaceParams) (sqlc.CreateWorkspaceRow, error) {
	return r.db.CreateWorkspace(ctx, arg)
}

func (r *workspaceRepository) GetWorkspaceByID(ctx context.Context, id pgtype.UUID) (sqlc.GetWorkspaceByIDRow, error) {
	return r.db.GetWorkspaceByID(ctx, id)
}

func (r *workspaceRepository) GetWorkspaceBySlug(ctx context.Context, slug string) (sqlc.GetWorkspaceBySlugRow, error) {
	return r.db.GetWorkspaceBySlug(ctx, slug)
}

func (r *workspaceRepository) UpdateWorkspace(ctx context.Context, arg sqlc.UpdateWorkspaceParams) (sqlc.UpdateWorkspaceRow, error) {
	return r.db.UpdateWorkspace(ctx, arg)
}

func (r *workspaceRepository) UpdateDetails(ctx context.Context, id pgtype.UUID, name, employeeRange string) (sqlc.UpdateWorkspaceDetailsRow, error) {
	return r.db.UpdateWorkspaceDetails(ctx, sqlc.UpdateWorkspaceDetailsParams{
		ID:      id,
		Column2: name,
		Column3: employeeRange,
	})
}

func (r *workspaceRepository) InviteWorkspaceMember(ctx context.Context, arg sqlc.InviteWorkspaceMemberParams) (sqlc.InviteWorkspaceMemberRow, error) {
	return r.db.InviteWorkspaceMember(ctx, arg)
}

func (r *workspaceRepository) AddWorkspaceMember(ctx context.Context, arg sqlc.AddWorkspaceMemberParams) (sqlc.AddWorkspaceMemberRow, error) {
	return r.db.AddWorkspaceMember(ctx, arg)
}

func (r *workspaceRepository) AcceptWorkspaceInvitation(ctx context.Context, arg sqlc.AcceptWorkspaceInvitationParams) (sqlc.AcceptWorkspaceInvitationRow, error) {
	return r.db.AcceptWorkspaceInvitation(ctx, arg)
}

func (r *workspaceRepository) RejectWorkspaceInvitation(ctx context.Context, arg sqlc.RejectWorkspaceInvitationParams) (sqlc.RejectWorkspaceInvitationRow, error) {
	return r.db.RejectWorkspaceInvitation(ctx, arg)
}

func (r *workspaceRepository) RemoveWorkspaceMember(ctx context.Context, arg sqlc.RemoveWorkspaceMemberParams) error {
	return r.db.RemoveWorkspaceMember(ctx, arg)
}

func (r *workspaceRepository) GetWorkspaceMembers(ctx context.Context, workspaceID pgtype.UUID) ([]sqlc.GetWorkspaceMembersRow, error) {
	return r.db.GetWorkspaceMembers(ctx, workspaceID)
}

func (r *workspaceRepository) GetWorkspacesByUserID(ctx context.Context, userID pgtype.UUID) ([]sqlc.GetWorkspacesByUserIDRow, error) {
	return r.db.GetWorkspacesByUserID(ctx, userID)
}

func (r *workspaceRepository) GetPendingInvitations(ctx context.Context, userID pgtype.UUID) ([]sqlc.GetPendingInvitationsRow, error) {
	return r.db.GetPendingInvitations(ctx, userID)
}

func (r *workspaceRepository) CheckSlugExists(ctx context.Context, slug string) (bool, error) {
	return r.db.CheckSlugExists(ctx, slug)
}

func (r *workspaceRepository) GetWorkspaceStats(ctx context.Context, workspaceID pgtype.UUID) (sqlc.GetWorkspaceStatsRow, error) {
	return r.db.GetWorkspaceStats(ctx, workspaceID)
}

func (r *workspaceRepository) GetWorkspaceMemberID(ctx context.Context, workspaceID, userID pgtype.UUID) (pgtype.UUID, error) {
	return r.db.GetWorkspaceMemberID(ctx, sqlc.GetWorkspaceMemberIDParams{
		WorkspaceID: workspaceID,
		UserID:      userID,
	})
}

func (r *workspaceRepository) CountActiveSeats(ctx context.Context, workspaceID pgtype.UUID) (sqlc.CountActiveSeatsRow, error) {
	return r.db.CountActiveSeats(ctx, workspaceID)
}

func (r *workspaceRepository) WriteFGATuple(ctx context.Context, user, relation, objectID string) error {
	req := client.ClientWriteRequest{
		Writes: []client.ClientTupleKey{
			{
				User:     "user:" + user,
				Relation: relation,
				Object:   "workspace:" + objectID,
			},
		},
	}
	_, err := r.fgaClient.Write(ctx).Body(req).Execute()
	return err
}

func (r *workspaceRepository) DeleteFGATuple(ctx context.Context, user, relation, objectID string) error {
	req := client.ClientWriteRequest{
		Deletes: []client.ClientTupleKeyWithoutCondition{
			{
				User:     "user:" + user,
				Relation: relation,
				Object:   "workspace:" + objectID,
			},
		},
	}

	_, err := r.fgaClient.Write(ctx).Body(req).Execute()
	if err != nil && strings.Contains(err.Error(), "does not exist") {
		return nil
	}
	return err
}

func (r *workspaceRepository) CheckFGAUserHasRelation(ctx context.Context, user, relation, objectID string) (bool, error) {
	req := client.ClientCheckRequest{
		User:     "user:" + user,
		Relation: relation,
		Object:   "workspace:" + objectID,
	}

	resp, err := r.fgaClient.Check(ctx).Body(req).Execute()
	if err != nil {
		return false, err
	}

	return resp.GetAllowed(), nil
}
