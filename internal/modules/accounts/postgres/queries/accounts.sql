-- name: AddAccount :one
WITH inserted AS (
    INSERT INTO accounts (
        id, user_id, name, currency_id, account_type, opening_balance_cents,
        opening_balance_at, include_in_position, created_at, updated_at, version
    )
    SELECT sqlc.arg(id), sqlc.arg(user_id), sqlc.arg(name), currencies.id,
           sqlc.arg(account_type), sqlc.arg(opening_balance_cents),
           sqlc.arg(opening_balance_at), sqlc.arg(include_in_position),
           sqlc.arg(created_at), sqlc.arg(updated_at), sqlc.arg(version)
    FROM currencies
    WHERE currencies.code = sqlc.arg(currency_code) AND currencies.deleted_at IS NULL
    RETURNING id, user_id, name, currency_id, account_type, opening_balance_cents,
              opening_balance_at, include_in_position, created_at, updated_at, archived_at, version
)
SELECT i.id, i.user_id, i.name, i.created_at, i.updated_at, i.archived_at, i.version,
       i.account_type, i.opening_balance_cents, i.opening_balance_at,
       i.include_in_position, c.code
FROM inserted i JOIN currencies c ON c.id = i.currency_id;

-- name: GetAccountForWrite :one
SELECT a.id, a.user_id, a.name, a.created_at, a.updated_at, a.archived_at, a.version,
       a.account_type, a.opening_balance_cents, a.opening_balance_at,
       a.include_in_position, c.code
FROM accounts a JOIN currencies c ON c.id = a.currency_id
WHERE a.id = sqlc.arg(id) AND a.user_id = sqlc.arg(user_id) AND a.deleted_at IS NULL;

-- name: SaveAccount :one
WITH updated AS (
    UPDATE accounts
    SET name = sqlc.arg(name), account_type = sqlc.arg(account_type),
        opening_balance_cents = sqlc.arg(opening_balance_cents),
        include_in_position = sqlc.arg(include_in_position),
        archived_at = sqlc.narg(archived_at), updated_at = sqlc.arg(updated_at),
        version = version + 1
    WHERE accounts.id = sqlc.arg(id) AND accounts.user_id = sqlc.arg(user_id)
      AND accounts.version = sqlc.arg(version) AND accounts.deleted_at IS NULL
    RETURNING id, user_id, name, currency_id, created_at, updated_at, archived_at, version,
              account_type, opening_balance_cents, opening_balance_at, include_in_position
)
SELECT u.id, u.user_id, u.name, u.created_at, u.updated_at, u.archived_at, u.version,
       u.account_type, u.opening_balance_cents, u.opening_balance_at,
       u.include_in_position, c.code
FROM updated u JOIN currencies c ON c.id = u.currency_id;

-- name: RemoveAccount :execrows
UPDATE accounts
SET deleted_at = now(), updated_at = now(), version = version + 1
WHERE accounts.id = sqlc.arg(id) AND accounts.user_id = sqlc.arg(user_id)
  AND accounts.version = sqlc.arg(version) AND accounts.deleted_at IS NULL;

-- name: GetAccountVersion :one
SELECT version FROM accounts
WHERE id = sqlc.arg(id) AND user_id = sqlc.arg(user_id) AND deleted_at IS NULL;

-- name: GetAccountView :one
SELECT a.id, a.user_id, a.name, a.account_type, a.opening_balance_cents,
       a.opening_balance_at, a.include_in_position, a.archived_at,
       c.code, c.name AS currency_name, c.symbol,
       (a.opening_balance_cents + activity.movement_cents)::bigint AS current_balance_cents,
       activity.last_activity_at, activity.transaction_count
FROM accounts a
JOIN currencies c ON c.id = a.currency_id
LEFT JOIN LATERAL (
    SELECT COALESCE(sum(CASE WHEN t.type = 'income' THEN t.amount_cents ELSE -t.amount_cents END), 0)::bigint AS movement_cents,
           max(t.occurred_at)::timestamptz AS last_activity_at,
           count(t.id)::bigint AS transaction_count
    FROM transactions t
    WHERE t.account_id = a.id AND t.user_id = a.user_id AND t.deleted_at IS NULL
      AND t.occurred_at >= a.opening_balance_at
) activity ON true
WHERE a.id = sqlc.arg(id) AND a.user_id = sqlc.arg(user_id) AND a.deleted_at IS NULL;

-- name: ListAccountViews :many
SELECT a.id, a.user_id, a.name, a.account_type, a.opening_balance_cents,
       a.opening_balance_at, a.include_in_position, a.archived_at,
       c.code, c.name AS currency_name, c.symbol,
       (a.opening_balance_cents + activity.movement_cents)::bigint AS current_balance_cents,
       activity.last_activity_at, activity.transaction_count,
       count(*) OVER() AS total
FROM accounts a
JOIN currencies c ON c.id = a.currency_id
LEFT JOIN LATERAL (
    SELECT COALESCE(sum(CASE WHEN t.type = 'income' THEN t.amount_cents ELSE -t.amount_cents END), 0)::bigint AS movement_cents,
           max(t.occurred_at)::timestamptz AS last_activity_at,
           count(t.id)::bigint AS transaction_count
    FROM transactions t
    WHERE t.account_id = a.id AND t.user_id = a.user_id AND t.deleted_at IS NULL
      AND t.occurred_at >= a.opening_balance_at
) activity ON true
WHERE a.user_id = sqlc.arg(user_id) AND a.deleted_at IS NULL
  AND (sqlc.narg(search)::text IS NULL OR a.name ILIKE '%' || sqlc.narg(search)::text || '%')
ORDER BY c.code, a.created_at, a.id
LIMIT sqlc.arg(page_size) OFFSET sqlc.arg(page_offset);

-- name: AccountPositionByCurrency :many
SELECT c.code, c.name, c.symbol,
       sum(a.opening_balance_cents + activity.movement_cents)::bigint AS balance_cents,
       count(a.id)::bigint AS account_count
FROM accounts a
JOIN currencies c ON c.id = a.currency_id
LEFT JOIN LATERAL (
    SELECT COALESCE(sum(CASE WHEN t.type = 'income' THEN t.amount_cents ELSE -t.amount_cents END), 0)::bigint AS movement_cents
    FROM transactions t
    WHERE t.account_id = a.id AND t.user_id = a.user_id AND t.deleted_at IS NULL
      AND t.occurred_at >= a.opening_balance_at
) activity ON true
WHERE a.user_id = sqlc.arg(user_id) AND a.deleted_at IS NULL
  AND a.archived_at IS NULL AND a.include_in_position
GROUP BY c.code, c.name, c.symbol
ORDER BY c.code;

-- name: PositionHistory :many
WITH points AS (
    SELECT generate_series(
        date_trunc('day', sqlc.arg(history_from)::timestamptz),
        date_trunc('day', sqlc.arg(as_of)::timestamptz),
        interval '1 day'
    ) AS at
    UNION
    SELECT sqlc.arg(as_of)::timestamptz AS at
)
SELECT p.at::timestamptz AS at,
       COALESCE(sum((a.opening_balance_cents + activity.movement_cents)::numeric), 0)::bigint AS balance_cents
FROM points p
LEFT JOIN accounts a
  ON a.user_id = sqlc.arg(user_id) AND a.deleted_at IS NULL
 AND a.archived_at IS NULL AND a.include_in_position
 AND a.opening_balance_at <= p.at
 AND a.currency_id IN (SELECT id FROM currencies WHERE code = sqlc.arg(currency_code) AND deleted_at IS NULL)
LEFT JOIN LATERAL (
    SELECT COALESCE(sum(CASE WHEN t.type = 'income' THEN t.amount_cents ELSE -t.amount_cents END), 0)::bigint AS movement_cents
    FROM transactions t
    WHERE t.account_id = a.id AND t.user_id = a.user_id AND t.deleted_at IS NULL
      AND t.occurred_at >= a.opening_balance_at AND t.occurred_at <= p.at
) activity ON true
GROUP BY p.at
ORDER BY p.at;

-- name: LargestAccountPositions :many
SELECT a.id, a.name,
       (a.opening_balance_cents + activity.movement_cents)::bigint AS balance_cents
FROM accounts a
JOIN currencies c ON c.id = a.currency_id AND c.code = sqlc.arg(currency_code)
LEFT JOIN LATERAL (
    SELECT COALESCE(sum(CASE WHEN t.type = 'income' THEN t.amount_cents ELSE -t.amount_cents END), 0)::bigint AS movement_cents
    FROM transactions t
    WHERE t.account_id = a.id AND t.user_id = a.user_id AND t.deleted_at IS NULL
      AND t.occurred_at >= a.opening_balance_at AND t.occurred_at <= sqlc.arg(as_of)
) activity ON true
WHERE a.user_id = sqlc.arg(user_id) AND a.deleted_at IS NULL
  AND a.archived_at IS NULL AND a.include_in_position
  AND a.opening_balance_at <= sqlc.arg(as_of)
ORDER BY abs((a.opening_balance_cents + activity.movement_cents)::numeric) DESC, a.name, a.id
LIMIT sqlc.arg(account_limit);
