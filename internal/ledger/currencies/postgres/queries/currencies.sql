-- name: ListCurrencyViews :many
SELECT code, name, symbol, count(*) OVER() AS total
FROM currencies WHERE deleted_at IS NULL
ORDER BY code LIMIT sqlc.arg(page_size) OFFSET sqlc.arg(page_offset);

-- name: CreateCurrency :exec
INSERT INTO currencies (id, code, name, symbol, created_at, updated_at)
VALUES (sqlc.arg(id), sqlc.arg(code), sqlc.arg(name), sqlc.arg(symbol), sqlc.arg(created_at), sqlc.arg(updated_at));

-- name: GetCurrency :one
SELECT id, code, name, symbol, created_at, updated_at
FROM currencies WHERE code = sqlc.arg(code) AND deleted_at IS NULL;

-- name: UpdateCurrency :execrows
UPDATE currencies SET code = sqlc.arg(code), name = sqlc.arg(name), symbol = sqlc.arg(symbol),
    updated_at = sqlc.arg(updated_at)
WHERE code = sqlc.arg(current_code) AND deleted_at IS NULL;

-- name: DeleteCurrency :execrows
UPDATE currencies c SET deleted_at = sqlc.arg(deleted_at), updated_at = sqlc.arg(deleted_at)
WHERE c.code = sqlc.arg(code) AND c.deleted_at IS NULL
  AND NOT EXISTS (SELECT 1 FROM accounts a WHERE a.currency_id = c.id);
