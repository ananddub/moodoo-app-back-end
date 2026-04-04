package auth_repository

import (
	"context"
	"moodo/gen/sqlc"
	"strings"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/redis/go-redis/v9"
)

type AuthRepository struct {
	db    *sqlc.Queries
	redis *redis.Client
}

func NewAuthRepository(db *sqlc.Queries, redis *redis.Client) *AuthRepository {
	return &AuthRepository{
		db:    db,
		redis: redis,
	}
}

func (r *AuthRepository) CreateUser(ctx context.Context, user sqlc.CreateUserParams) (sqlc.CreateUserRow, error) {
	return r.db.CreateUser(ctx, user)
}

func (r *AuthRepository) CreateAdminUser(ctx context.Context, arg sqlc.CreateAdminUserParams) (sqlc.CreateAdminUserRow, error) {
	return r.db.CreateAdminUser(ctx, arg)
}

func (r *AuthRepository) GetUserByEmail(ctx context.Context, email string) (sqlc.GetUserByEmailRow, error) {
	return r.db.GetUserByEmail(ctx, email)
}

func (r *AuthRepository) BulkInsertEmail(ctx context.Context, emails []string) error {
	for _, email := range emails {
		name := email[:strings.Index(email, "@")]
		_, err := r.db.CreateUser(ctx, sqlc.CreateUserParams{
			Email: email,
			Name:  name,
		})
		if err != nil {
			return err
		}
	}
	return nil
}

func (r *AuthRepository) GetUserByID(ctx context.Context, id pgtype.UUID) (sqlc.GetUserByIDRow, error) {
	return r.db.GetUserByID(ctx, id)
}

func (r *AuthRepository) IsUserInAnyWorkspace(ctx context.Context, userID pgtype.UUID) (bool, error) {
	return r.db.IsUserInAnyWorkspace(ctx, userID)
}

func (r *AuthRepository) UpdateUser(ctx context.Context, user sqlc.UpdateUserParams) (sqlc.UpdateUserRow, error) {
	return r.db.UpdateUser(ctx, user)
}

func (r *AuthRepository) BlacklistToken(ctx context.Context, token string) error {
	return r.db.UpdateBlacklistToken(ctx, token)
}

func (r *AuthRepository) IsTokenBlacklisted(ctx context.Context, token string) (pgtype.Bool, error) {
	return r.db.IsTokenBlacklisted(ctx, token)
}

func (r *AuthRepository) GetOtpByKey(ctx context.Context, key string) (string, error) {
	return r.redis.GetDel(ctx, key).Result()
}

func (r *AuthRepository) CreateToken(ctx context.Context, token sqlc.CreateTokenParams) (sqlc.Jwtoken, error) {
	return r.db.CreateToken(ctx, token)
}

func (r *AuthRepository) GetRefreshToken(ctx context.Context, userID string) (string, error) {
	return r.redis.Get(ctx, userID).Result()
}
