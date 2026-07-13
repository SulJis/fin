-- name: GetAccountCurrencyCode :one
SELECT c.code FROM accounts a JOIN currencies c ON c.id = a.currency_id
WHERE a.id = sqlc.arg(account_id) AND a.deleted_at IS NULL AND c.deleted_at IS NULL;

-- name: GetTransactionCategory :one
SELECT id, user_id, name, type, created_at, updated_at
FROM categories
WHERE id = sqlc.arg(category_id) AND user_id = sqlc.arg(user_id) AND deleted_at IS NULL;

-- name: CreateTransaction :exec
INSERT INTO transactions (
    id, user_id, account_id, category_id, type, amount_cents, occurred_at,
    description, created_at, updated_at
) VALUES (
    sqlc.arg(id), sqlc.arg(user_id), sqlc.arg(account_id), sqlc.arg(category_id),
    sqlc.arg(type), sqlc.arg(amount_cents), sqlc.arg(occurred_at),
    sqlc.narg(description), sqlc.arg(created_at), sqlc.arg(updated_at)
);

-- name: GetTransaction :one
SELECT t.id, t.user_id, t.account_id, t.category_id, t.type, t.amount_cents,
       t.occurred_at, t.description, t.created_at, t.updated_at,
       a.name AS account_name, cat.name AS category_name,
       c.code AS currency_code, c.name AS currency_name, c.symbol AS currency_symbol
FROM transactions t
JOIN accounts a ON a.id = t.account_id
JOIN categories cat ON cat.id = t.category_id
JOIN currencies c ON c.id = a.currency_id
WHERE t.id = sqlc.arg(id) AND t.user_id = sqlc.arg(user_id) AND t.deleted_at IS NULL;

-- name: ListTransactions :many
SELECT t.id, t.user_id, t.account_id, t.category_id, t.type, t.amount_cents,
       t.occurred_at, t.description, t.created_at, t.updated_at,
       a.name AS account_name, cat.name AS category_name,
       c.code AS currency_code, c.name AS currency_name, c.symbol AS currency_symbol,
       count(*) OVER() AS total
FROM transactions t
JOIN accounts a ON a.id = t.account_id
JOIN categories cat ON cat.id = t.category_id
JOIN currencies c ON c.id = a.currency_id
WHERE t.user_id = sqlc.arg(user_id) AND t.deleted_at IS NULL
  AND (sqlc.narg(account_id)::uuid IS NULL OR t.account_id = sqlc.narg(account_id))
  AND (sqlc.narg(category_id)::uuid IS NULL OR t.category_id = sqlc.narg(category_id))
  AND (sqlc.narg(type)::transaction_type IS NULL OR t.type = sqlc.narg(type))
  AND (sqlc.narg(occurred_from)::timestamptz IS NULL OR t.occurred_at >= sqlc.narg(occurred_from))
  AND (sqlc.narg(occurred_to)::timestamptz IS NULL OR t.occurred_at <= sqlc.narg(occurred_to))
ORDER BY t.occurred_at DESC, t.id DESC
LIMIT sqlc.arg(page_size) OFFSET sqlc.arg(page_offset);

-- name: UpdateTransaction :execrows
UPDATE transactions SET account_id = sqlc.arg(account_id), category_id = sqlc.arg(category_id),
    type = sqlc.arg(type), amount_cents = sqlc.arg(amount_cents), occurred_at = sqlc.arg(occurred_at),
    description = sqlc.narg(description), updated_at = sqlc.arg(updated_at)
WHERE id = sqlc.arg(id) AND user_id = sqlc.arg(user_id) AND deleted_at IS NULL;

-- name: DeleteTransaction :execrows
UPDATE transactions SET deleted_at = sqlc.arg(deleted_at), updated_at = sqlc.arg(deleted_at)
WHERE id = sqlc.arg(id) AND user_id = sqlc.arg(user_id) AND deleted_at IS NULL;
