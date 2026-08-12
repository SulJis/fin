-- name: CreateTransaction :exec
INSERT INTO transactions (
    id, user_id, account_id, category_id, type, amount_cents, occurred_at,
    description, created_at, updated_at
) VALUES (
    sqlc.arg(id), sqlc.arg(user_id), sqlc.arg(account_id), sqlc.arg(category_id),
    sqlc.arg(type), sqlc.arg(amount_cents), sqlc.arg(occurred_at),
    sqlc.narg(description), sqlc.arg(created_at), sqlc.arg(updated_at)
);

-- name: GetTransactionForUpdate :one
SELECT id, user_id, account_id, category_id, type, amount_cents,
       occurred_at, description, created_at, updated_at
FROM transactions
WHERE id = sqlc.arg(id) AND user_id = sqlc.arg(user_id) AND deleted_at IS NULL;

-- name: GetTransaction :one
SELECT t.id, t.user_id, t.account_id, t.category_id, t.type, t.amount_cents,
       t.occurred_at, t.description, t.created_at, t.updated_at,
       a.name AS account_name, cat.name AS category_name,
       c.code AS currency_code, c.name AS currency_name, c.symbol AS currency_symbol
FROM transactions t
JOIN accounts a ON a.id = t.account_id AND a.user_id = t.user_id
JOIN categories cat ON cat.id = t.category_id
JOIN currencies c ON c.id = a.currency_id
WHERE t.id = sqlc.arg(id) AND t.user_id = sqlc.arg(user_id) AND t.deleted_at IS NULL;

-- name: ListTransactions :many
WITH activity AS (
SELECT t.id, t.user_id, t.account_id, t.category_id, t.type, t.amount_cents,
       t.occurred_at, t.description, t.created_at, t.updated_at,
       a.name AS account_name, cat.name AS category_name,
       c.code AS currency_code, c.name AS currency_name, c.symbol AS currency_symbol,
       (a.opening_balance_cents + sum(
           CASE WHEN t.type = 'income' THEN t.amount_cents ELSE -t.amount_cents END
       ) OVER (
           PARTITION BY t.account_id
           ORDER BY t.occurred_at, t.id
           ROWS BETWEEN UNBOUNDED PRECEDING AND CURRENT ROW
       ))::bigint AS balance_after_cents
FROM transactions t
JOIN accounts a ON a.id = t.account_id AND a.user_id = t.user_id
JOIN categories cat ON cat.id = t.category_id AND cat.user_id = t.user_id
JOIN currencies c ON c.id = a.currency_id
WHERE t.user_id = sqlc.arg(user_id) AND t.deleted_at IS NULL AND t.occurred_at >= a.opening_balance_at
)
SELECT activity.*, count(*) OVER() AS total
FROM activity
WHERE (sqlc.narg(account_id)::uuid IS NULL OR activity.account_id = sqlc.narg(account_id))
  AND (sqlc.narg(category_id)::uuid IS NULL OR activity.category_id = sqlc.narg(category_id))
  AND (sqlc.narg(type)::transaction_type IS NULL OR activity.type = sqlc.narg(type))
  AND (sqlc.narg(occurred_from)::timestamptz IS NULL OR activity.occurred_at >= sqlc.narg(occurred_from))
  AND (sqlc.narg(occurred_to)::timestamptz IS NULL OR activity.occurred_at <= sqlc.narg(occurred_to))
ORDER BY activity.occurred_at DESC, activity.id DESC
LIMIT sqlc.arg(page_size) OFFSET sqlc.arg(page_offset);

-- name: ListAccountActivity :many
WITH activity AS (
    SELECT t.id, t.user_id, t.account_id, t.category_id, t.type, t.amount_cents,
           t.occurred_at, t.description, t.created_at, t.updated_at,
           a.name AS account_name, cat.name AS category_name,
           c.code AS currency_code, c.name AS currency_name, c.symbol AS currency_symbol,
           (a.opening_balance_cents + sum(
               CASE WHEN t.type = 'income' THEN t.amount_cents ELSE -t.amount_cents END
           ) OVER (
               PARTITION BY t.account_id
               ORDER BY t.occurred_at, t.id
               ROWS BETWEEN UNBOUNDED PRECEDING AND CURRENT ROW
           ))::bigint AS balance_after_cents,
           count(*) OVER() AS total
    FROM transactions t
    JOIN accounts a ON a.id = t.account_id AND a.user_id = t.user_id
    JOIN categories cat ON cat.id = t.category_id AND cat.user_id = t.user_id
    JOIN currencies c ON c.id = a.currency_id
    WHERE t.user_id = sqlc.arg(user_id) AND t.account_id = sqlc.arg(account_id)
      AND t.deleted_at IS NULL AND t.occurred_at >= a.opening_balance_at
)
SELECT * FROM activity
ORDER BY occurred_at DESC, id DESC
LIMIT sqlc.arg(page_size) OFFSET sqlc.arg(page_offset);

-- name: UpdateTransaction :execrows
UPDATE transactions SET account_id = sqlc.arg(account_id), category_id = sqlc.arg(category_id),
    type = sqlc.arg(type), amount_cents = sqlc.arg(amount_cents), occurred_at = sqlc.arg(occurred_at),
    description = sqlc.narg(description), updated_at = sqlc.arg(updated_at)
WHERE id = sqlc.arg(id) AND user_id = sqlc.arg(user_id) AND deleted_at IS NULL;

-- name: DeleteTransaction :execrows
UPDATE transactions SET deleted_at = sqlc.arg(deleted_at), updated_at = sqlc.arg(deleted_at)
WHERE id = sqlc.arg(id) AND user_id = sqlc.arg(user_id) AND deleted_at IS NULL;
