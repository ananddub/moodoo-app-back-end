-- name: GetUserByEmail :one
SELECT id, email, name, preferred_name, bio, avatar_url, is_verified, is_admin, is_active, is_deleted, created_at, updated_at FROM users WHERE email = $1;

-- name: CreateUser :one
INSERT INTO users (email, name, preferred_name, bio, avatar_url, is_verified, is_admin) VALUES ($1, $2, $3, $4, $5, true, false)
RETURNING id, email, name, preferred_name, bio, avatar_url, is_verified, is_admin, is_active, is_deleted, created_at, updated_at;

-- name: CreateAdminUser :one
INSERT INTO users (email, name, preferred_name, bio, avatar_url, is_verified, is_admin) VALUES ($1, $2, $3, $4, $5, true, true)
RETURNING id, email, name, preferred_name, bio, avatar_url, is_verified, is_admin, is_active, is_deleted, created_at, updated_at;

-- name: UpdateUser :one
UPDATE users SET name = $2, preferred_name = $3, bio = $4, avatar_url = $5, updated_at = CURRENT_TIMESTAMP WHERE email = $1
RETURNING id, email, name, preferred_name, bio, avatar_url, created_at, updated_at;

-- name: UpdateBlacklistToken :exec
UPDATE JWTokens SET blacklisted = TRUE WHERE token = $1;

-- name: GetRefreshToken :one
SELECT token FROM JWTokens WHERE user_id = $1 AND blacklisted = FALSE;



-- name: IsTokenBlacklisted :one
SELECT blacklisted FROM JWTokens WHERE token = $1;

-- name: CreateToken :one
INSERT INTO JWTokens (user_id, token, expires_at) VALUES ($1, $2, $3) RETURNING id, user_id, token, blacklisted, created_at, expires_at;

-- name: DeleteTokensByUserID :exec
DELETE FROM JWTokens WHERE user_id = $1;

-- name: GetUserByID :one
SELECT id, email, name, preferred_name, bio, avatar_url, is_verified, is_admin, is_active, is_deleted, created_at, updated_at FROM users WHERE id = $1;

-- name: IsUserInAnyWorkspace :one
SELECT EXISTS (
    SELECT 1 FROM workspace_members 
    WHERE user_id = $1 
    AND is_active = TRUE 
    AND is_deleted = FALSE
);

-- name: UpdateUserProfile :one
UPDATE users 
SET name = COALESCE(NULLIF($2, ''), name),
    preferred_name = COALESCE(NULLIF($3, ''), preferred_name),
    bio = COALESCE(NULLIF($4, ''), bio),
    updated_at = CURRENT_TIMESTAMP 
WHERE id = $1
RETURNING id, email, name, preferred_name, bio, avatar_url, created_at, updated_at;

-- name: UpdateUserAvatarURL :one
UPDATE users SET avatar_url = $2, updated_at = CURRENT_TIMESTAMP WHERE id = $1
RETURNING id, email, name, preferred_name, bio, avatar_url, created_at, updated_at;