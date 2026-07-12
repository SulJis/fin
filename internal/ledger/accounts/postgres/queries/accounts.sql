-- name: AddAccount :one
WITH inserted AS (
    INSERT INTO accounts (id, name, currency_id, created_at, updated_at, version)
    SELECT sqlc.arg(id), sqlc.arg(name), currencies.id,
           sqlc.arg(created_at), sqlc.arg(updated_at), sqlc.arg(version)
    FROM currencies
    WHERE currencies.code = sqlc.arg(currency_code) AND currencies.deleted_at IS NULL
    RETURNING id, name, currency_id, created_at, updated_at, archived_at, version
)
SELECT i.id, i.name, i.created_at, i.updated_at, i.archived_at, i.version, c.code
FROM inserted i JOIN currencies c ON c.id = i.currency_id;

-- name: GetAccountForWrite :one
SELECT a.id, a.name, a.created_at, a.updated_at, a.archived_at, a.version, c.code
FROM accounts a JOIN currencies c ON c.id = a.currency_id
WHERE a.id = $1 AND a.deleted_at IS NULL;

-- name: SaveAccount :one
WITH updated AS (
    UPDATE accounts
    SET name = sqlc.arg(name), archived_at = sqlc.narg(archived_at),
        updated_at = sqlc.arg(updated_at), version = version + 1
    WHERE accounts.id = sqlc.arg(id) AND accounts.version = sqlc.arg(version)
      AND accounts.deleted_at IS NULL
    RETURNING id, name, currency_id, created_at, updated_at, archived_at, version
)
SELECT u.id, u.name, u.created_at, u.updated_at, u.archived_at, u.version, c.code
FROM updated u JOIN currencies c ON c.id = u.currency_id;

-- name: RemoveAccount :execrows
UPDATE accounts
SET deleted_at = now(), updated_at = now(), version = version + 1
WHERE accounts.id = sqlc.arg(id) AND accounts.version = sqlc.arg(version)
  AND accounts.deleted_at IS NULL;

-- name: GetAccountVersion :one
SELECT version FROM accounts WHERE id = $1 AND deleted_at IS NULL;

-- name: GetAccountView :one
SELECT a.id, a.name, c.code, c.name AS currency_name, c.symbol, a.archived_at
FROM accounts a JOIN currencies c ON c.id = a.currency_id
WHERE a.id = $1 AND a.deleted_at IS NULL;

-- name: ListAccountViews :many
SELECT a.id, a.name, c.code, c.name AS currency_name, c.symbol,
       a.archived_at, count(*) OVER() AS total
FROM accounts a JOIN currencies c ON c.id = a.currency_id
WHERE a.deleted_at IS NULL
ORDER BY a.created_at, a.id LIMIT sqlc.arg(page_size) OFFSET sqlc.arg(page_offset);
