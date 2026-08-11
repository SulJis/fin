-- name: GetUser :one
SELECT id, email, password_hash, updated_at
FROM identity.users
WHERE id = $1;

-- name: GetUserByEmail :one
SELECT id, email, password_hash, updated_at
FROM identity.users
WHERE email = $1;

-- name: AddUser :exec
INSERT INTO identity.users (id, email, password_hash)
VALUES ($1, $2, $3);

-- name: SaveUser :exec
UPDATE identity.users
SET password_hash = $2, updated_at = $3
WHERE id = $1;

-- name: AddSession :exec
INSERT INTO identity.sessions (
    id, user_id, token_hash, expires_at, user_agent, ip_address
)
VALUES ($1, $2, $3, $4, $5, $6);

-- name: GetPrincipalBySessionHash :one
SELECT users.id AS user_id, users.email
FROM identity.sessions
JOIN identity.users ON identity.users.id = identity.sessions.user_id
WHERE identity.sessions.token_hash = $1
  AND identity.sessions.revoked_at IS NULL
  AND identity.sessions.expires_at > $2;

-- name: RevokeSession :exec
UPDATE identity.sessions
SET revoked_at = $2, last_used_at = $2
WHERE token_hash = $1 AND revoked_at IS NULL;

-- name: RevokeSessions :exec
UPDATE identity.sessions
SET revoked_at = $2, last_used_at = $2
WHERE user_id = $1 AND revoked_at IS NULL;
