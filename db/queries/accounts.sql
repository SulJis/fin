-- name: CreateAccount :one
INSERT INTO accounts (id, name, created_at)
VALUES ($1, $2, NOW())
RETURNING *;

-- name: GetAccount :one
SELECT *
FROM accounts
WHERE id = $1;

-- name: ListAccounts :many
SELECT *
FROM accounts
ORDER BY created_at DESC
LIMIT $1 OFFSET $2;

-- name: DeleteAccount :exec
DELETE FROM accounts
WHERE id = $1;