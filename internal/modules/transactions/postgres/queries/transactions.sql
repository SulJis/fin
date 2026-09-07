-- name: CreateTransaction :exec
INSERT INTO transactions (
    id, user_id, account_id, category_id, type, amount_cents, occurred_at,
    description, created_at, updated_at, transfer_id, transfer_role
) VALUES (
    sqlc.arg(id), sqlc.arg(user_id), sqlc.arg(account_id), sqlc.arg(category_id),
    sqlc.arg(type), sqlc.arg(amount_cents), sqlc.arg(occurred_at),
    sqlc.narg(description), sqlc.arg(created_at), sqlc.arg(updated_at),
    sqlc.narg(transfer_id), sqlc.narg(transfer_role)
);

-- name: GetTransactionForUpdate :one
SELECT id, user_id, account_id, category_id, type, amount_cents,
       occurred_at, description, created_at, updated_at
FROM transactions
WHERE id = sqlc.arg(id) AND user_id = sqlc.arg(user_id) AND deleted_at IS NULL
  AND transfer_id IS NULL AND investment_position_id IS NULL;

-- name: GetTransaction :one
SELECT t.id, t.user_id, t.account_id, t.category_id, t.type, t.amount_cents,
       t.occurred_at, t.description, t.created_at, t.updated_at,
       a.name AS account_name, cat.name AS category_name,
       c.code AS currency_code, c.name AS currency_name, c.symbol AS currency_symbol
FROM transactions t
JOIN accounts a ON a.id = t.account_id AND a.user_id = t.user_id
JOIN categories cat ON cat.id = t.category_id
JOIN currencies c ON c.id = a.currency_id
WHERE t.id = sqlc.arg(id) AND t.user_id = sqlc.arg(user_id) AND t.deleted_at IS NULL
  AND t.transfer_id IS NULL AND t.investment_position_id IS NULL;

-- name: ListTransactions :many
WITH activity AS (
SELECT t.id, t.user_id, t.account_id, t.category_id, t.type, t.amount_cents,
       t.occurred_at, t.description, t.created_at, t.updated_at, t.transfer_id,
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
LEFT JOIN categories cat ON cat.id = t.category_id AND cat.user_id = t.user_id
JOIN currencies c ON c.id = a.currency_id
WHERE t.user_id = sqlc.arg(user_id) AND t.deleted_at IS NULL AND t.occurred_at >= a.opening_balance_at
  AND t.investment_position_id IS NULL
)
SELECT activity.*, count(*) OVER() AS total
FROM activity
WHERE activity.transfer_id IS NULL
  AND (sqlc.narg(account_id)::uuid IS NULL OR activity.account_id = sqlc.narg(account_id))
  AND (sqlc.narg(category_id)::uuid IS NULL OR activity.category_id = sqlc.narg(category_id))
  AND (sqlc.narg(type)::transaction_type IS NULL OR activity.type = sqlc.narg(type))
  AND (sqlc.narg(occurred_from)::timestamptz IS NULL OR activity.occurred_at >= sqlc.narg(occurred_from))
  AND (sqlc.narg(occurred_to)::timestamptz IS NULL OR activity.occurred_at <= sqlc.narg(occurred_to))
ORDER BY activity.occurred_at DESC, activity.id DESC
LIMIT sqlc.arg(page_size) OFFSET sqlc.arg(page_offset);

-- name: ListAccountActivity :many
WITH movements AS (
    SELECT t.id, t.user_id, t.account_id, t.category_id, t.type, t.amount_cents,
           t.occurred_at, t.description, t.created_at, t.updated_at,
           t.transfer_id, t.transfer_role, t.investment_position_id, t.investment_role,
           a.name AS account_name,
           COALESCE(cat.name, CASE t.transfer_role
               WHEN 'source' THEN 'Transfer out'
               WHEN 'destination' THEN 'Transfer in'
               WHEN 'commission' THEN 'Transfer fee'
           END, CASE t.investment_role
               WHEN 'funding' THEN 'Investment funding'
               WHEN 'payout' THEN 'Investment payout'
               WHEN 'redemption' THEN 'Investment redemption'
           END) AS category_name,
           c.code AS currency_code, c.name AS currency_name, c.symbol AS currency_symbol,
           (a.opening_balance_cents + sum(
               CASE WHEN t.type = 'income' THEN t.amount_cents ELSE -t.amount_cents END
           ) OVER (
               PARTITION BY t.account_id
               ORDER BY t.occurred_at,
                        CASE WHEN t.transfer_role = 'commission' THEN 1 ELSE 0 END,
                        t.id
               ROWS BETWEEN UNBOUNDED PRECEDING AND CURRENT ROW
           ))::bigint AS balance_after_cents,
           count(*) OVER() AS total
    FROM transactions t
    JOIN accounts a ON a.id = t.account_id AND a.user_id = t.user_id
    LEFT JOIN categories cat ON cat.id = t.category_id AND cat.user_id = t.user_id
    JOIN currencies c ON c.id = a.currency_id
    WHERE t.user_id = sqlc.arg(user_id) AND t.account_id = sqlc.arg(account_id)
      AND t.deleted_at IS NULL AND t.occurred_at >= a.opening_balance_at
), activity AS (
    SELECT COALESCE(transfer_id, id) AS id, user_id, account_id,
           (array_agg(category_id) FILTER (WHERE category_id IS NOT NULL))[1] AS category_id,
           CASE WHEN sum(CASE WHEN type = 'income' THEN amount_cents ELSE -amount_cents END) >= 0
                THEN 'income'::transaction_type ELSE 'expense'::transaction_type END AS type,
           abs(sum(CASE WHEN type = 'income' THEN amount_cents ELSE -amount_cents END))::bigint AS amount_cents,
           min(occurred_at)::timestamptz AS occurred_at,
           (array_agg(description ORDER BY id))[1] AS description,
           min(created_at)::timestamptz AS created_at, max(updated_at)::timestamptz AS updated_at,
           transfer_id,
           (array_agg(transfer_role ORDER BY CASE WHEN transfer_role = 'commission' THEN 1 ELSE 0 END)
               FILTER (WHERE transfer_role <> 'commission'))[1] AS transfer_role,
           (array_agg(investment_position_id) FILTER (WHERE investment_position_id IS NOT NULL))[1] AS investment_position_id,
           (array_agg(investment_role) FILTER (WHERE investment_role IS NOT NULL))[1] AS investment_role,
           min(account_name)::text AS account_name,
           CASE WHEN transfer_id IS NULL THEN min(category_name)::text
                WHEN bool_or(transfer_role = 'source') THEN
                    CASE WHEN bool_or(transfer_role = 'commission') THEN 'Transfer out · fee included' ELSE 'Transfer out' END
                ELSE CASE WHEN bool_or(transfer_role = 'commission') THEN 'Transfer in · fee included' ELSE 'Transfer in' END
           END AS category_name,
           min(currency_code)::text AS currency_code,
           min(currency_name)::text AS currency_name,
           min(currency_symbol)::text AS currency_symbol,
           (array_agg(balance_after_cents ORDER BY
               CASE WHEN transfer_role = 'commission' THEN 1 ELSE 0 END DESC, id DESC))[1]::bigint AS balance_after_cents
    FROM movements
    GROUP BY COALESCE(transfer_id, id), user_id, account_id, transfer_id
)
SELECT id, user_id, account_id, category_id::uuid AS category_id, type, amount_cents,
       occurred_at, description::text AS description, created_at, updated_at,
       transfer_id, transfer_role::transfer_entry_role AS transfer_role,
       investment_position_id::uuid AS investment_position_id, investment_role::investment_movement_role AS investment_role,
       account_name, category_name::text AS category_name,
       currency_code, currency_name, currency_symbol, balance_after_cents,
       count(*) OVER() AS total
FROM activity
ORDER BY occurred_at DESC, id DESC
LIMIT sqlc.arg(page_size) OFFSET sqlc.arg(page_offset);

-- name: UpdateTransaction :execrows
UPDATE transactions SET account_id = sqlc.arg(account_id), category_id = sqlc.arg(category_id),
    type = sqlc.arg(type), amount_cents = sqlc.arg(amount_cents), occurred_at = sqlc.arg(occurred_at),
    description = sqlc.narg(description), updated_at = sqlc.arg(updated_at)
WHERE id = sqlc.arg(id) AND user_id = sqlc.arg(user_id) AND deleted_at IS NULL
  AND transfer_id IS NULL AND investment_position_id IS NULL;

-- name: DeleteTransaction :execrows
UPDATE transactions SET deleted_at = sqlc.arg(deleted_at), updated_at = sqlc.arg(deleted_at)
WHERE id = sqlc.arg(id) AND user_id = sqlc.arg(user_id) AND deleted_at IS NULL
  AND transfer_id IS NULL AND investment_position_id IS NULL;

-- name: GetInvestmentMovementView :one
SELECT t.id, t.user_id, t.account_id, t.type, t.amount_cents, t.occurred_at,
       t.description, t.created_at, t.updated_at, t.investment_position_id,
       t.investment_role::text AS investment_role, a.name AS account_name,
       CASE t.investment_role WHEN 'funding' THEN 'Investment funding'
            WHEN 'payout' THEN 'Investment payout' ELSE 'Investment redemption' END AS category_name,
       c.code AS currency_code, c.name AS currency_name, c.symbol AS currency_symbol,
       (a.opening_balance_cents + (
          SELECT COALESCE(sum(CASE WHEN prior.type = 'income' THEN prior.amount_cents ELSE -prior.amount_cents END), 0)
          FROM transactions prior WHERE prior.account_id = t.account_id AND prior.user_id = t.user_id
            AND prior.deleted_at IS NULL AND prior.occurred_at >= a.opening_balance_at
            AND (prior.occurred_at, prior.id) <= (t.occurred_at, t.id)
       ))::bigint AS balance_after_cents
FROM transactions t
JOIN accounts a ON a.id = t.account_id AND a.user_id = t.user_id
JOIN currencies c ON c.id = a.currency_id
WHERE t.id = sqlc.arg(id) AND t.user_id = sqlc.arg(user_id)
  AND t.deleted_at IS NULL AND t.investment_position_id IS NOT NULL;

-- name: CreateTransfer :exec
INSERT INTO transfers (
    id, user_id, exchange_rate, commission_side, occurred_at, description, created_at, updated_at
) VALUES (
    sqlc.arg(id), sqlc.arg(user_id), sqlc.narg(exchange_rate)::numeric,
    sqlc.narg(commission_side), sqlc.arg(occurred_at), sqlc.narg(description),
    sqlc.arg(created_at), sqlc.arg(updated_at)
);

-- name: UpdateTransfer :execrows
UPDATE transfers
SET exchange_rate = sqlc.narg(exchange_rate)::numeric,
    commission_side = sqlc.narg(commission_side), occurred_at = sqlc.arg(occurred_at),
    description = sqlc.narg(description), updated_at = sqlc.arg(updated_at)
WHERE id = sqlc.arg(id) AND user_id = sqlc.arg(user_id) AND deleted_at IS NULL;

-- name: SoftDeleteTransferEntries :exec
UPDATE transactions
SET deleted_at = sqlc.arg(deleted_at), updated_at = sqlc.arg(deleted_at)
WHERE transfer_id = sqlc.arg(transfer_id) AND user_id = sqlc.arg(user_id) AND deleted_at IS NULL;

-- name: UpsertTransferEntry :exec
INSERT INTO transactions (
    id, user_id, account_id, category_id, type, amount_cents, occurred_at,
    description, created_at, updated_at, transfer_id, transfer_role
) VALUES (
    sqlc.arg(id), sqlc.arg(user_id), sqlc.arg(account_id), sqlc.narg(category_id),
    sqlc.arg(type), sqlc.arg(amount_cents), sqlc.arg(occurred_at),
    sqlc.narg(description), sqlc.arg(created_at), sqlc.arg(updated_at),
    sqlc.arg(transfer_id), sqlc.arg(transfer_role)
)
ON CONFLICT (id) DO UPDATE SET
    account_id = EXCLUDED.account_id, category_id = EXCLUDED.category_id,
    type = EXCLUDED.type, amount_cents = EXCLUDED.amount_cents,
    occurred_at = EXCLUDED.occurred_at, description = EXCLUDED.description,
    updated_at = EXCLUDED.updated_at, transfer_id = EXCLUDED.transfer_id,
    transfer_role = EXCLUDED.transfer_role, deleted_at = NULL;

-- name: GetTransferRecord :one
SELECT tr.id, tr.user_id, COALESCE(tr.exchange_rate::text, '') AS exchange_rate,
       tr.commission_side, tr.occurred_at, tr.description, tr.created_at, tr.updated_at,
       src.id AS source_id, src.account_id AS source_account_id,
       src.amount_cents AS source_amount_cents, src.created_at AS source_created_at,
       dst.id AS destination_id, dst.account_id AS destination_account_id,
       dst.amount_cents AS destination_amount_cents, dst.created_at AS destination_created_at,
       fee.id AS commission_id, fee.account_id AS commission_account_id,
       fee.category_id AS commission_category_id, fee.amount_cents AS commission_amount_cents,
       fee.created_at AS commission_created_at
FROM transfers tr
JOIN transactions src ON src.transfer_id = tr.id AND src.transfer_role = 'source' AND src.deleted_at IS NULL
JOIN transactions dst ON dst.transfer_id = tr.id AND dst.transfer_role = 'destination' AND dst.deleted_at IS NULL
LEFT JOIN transactions fee ON fee.transfer_id = tr.id AND fee.transfer_role = 'commission' AND fee.deleted_at IS NULL
WHERE tr.id = sqlc.arg(id) AND tr.user_id = sqlc.arg(user_id) AND tr.deleted_at IS NULL
FOR UPDATE OF tr;

-- name: GetTransferView :one
SELECT tr.id, tr.user_id, COALESCE(tr.exchange_rate::text, '') AS exchange_rate,
       tr.commission_side, tr.occurred_at, tr.description, tr.created_at, tr.updated_at,
       src.id AS source_id, src.account_id AS source_account_id, src.amount_cents AS source_amount_cents,
       sa.name AS source_account_name, sc.code AS source_currency_code, sc.symbol AS source_currency_symbol,
       dst.id AS destination_id, dst.account_id AS destination_account_id, dst.amount_cents AS destination_amount_cents,
       da.name AS destination_account_name, dc.code AS destination_currency_code, dc.symbol AS destination_currency_symbol,
       fee.id AS commission_id, fee.account_id AS commission_account_id,
       fee.category_id AS commission_category_id, fee.amount_cents AS commission_amount_cents,
       cat.name AS commission_category_name,
       (sa.opening_balance_cents + (
           SELECT COALESCE(sum(CASE WHEN st.type = 'income' THEN st.amount_cents ELSE -st.amount_cents END), 0)
           FROM transactions st
           WHERE st.user_id = tr.user_id AND st.account_id = sa.id AND st.deleted_at IS NULL
             AND st.occurred_at >= sa.opening_balance_at AND st.occurred_at <= tr.occurred_at
       ))::bigint AS source_balance_after_cents,
       (da.opening_balance_cents + (
           SELECT COALESCE(sum(CASE WHEN dt.type = 'income' THEN dt.amount_cents ELSE -dt.amount_cents END), 0)
           FROM transactions dt
           WHERE dt.user_id = tr.user_id AND dt.account_id = da.id AND dt.deleted_at IS NULL
             AND dt.occurred_at >= da.opening_balance_at AND dt.occurred_at <= tr.occurred_at
       ))::bigint AS destination_balance_after_cents
FROM transfers tr
JOIN transactions src ON src.transfer_id = tr.id AND src.transfer_role = 'source' AND src.deleted_at IS NULL
JOIN accounts sa ON sa.id = src.account_id AND sa.user_id = tr.user_id
JOIN currencies sc ON sc.id = sa.currency_id
JOIN transactions dst ON dst.transfer_id = tr.id AND dst.transfer_role = 'destination' AND dst.deleted_at IS NULL
JOIN accounts da ON da.id = dst.account_id AND da.user_id = tr.user_id
JOIN currencies dc ON dc.id = da.currency_id
LEFT JOIN transactions fee ON fee.transfer_id = tr.id AND fee.transfer_role = 'commission' AND fee.deleted_at IS NULL
LEFT JOIN categories cat ON cat.id = fee.category_id AND cat.user_id = tr.user_id
WHERE tr.id = sqlc.arg(id) AND tr.user_id = sqlc.arg(user_id) AND tr.deleted_at IS NULL;

-- name: DeleteTransfer :execrows
UPDATE transfers
SET deleted_at = sqlc.arg(deleted_at), updated_at = sqlc.arg(deleted_at)
WHERE id = sqlc.arg(id) AND user_id = sqlc.arg(user_id) AND deleted_at IS NULL;

-- name: LatestTransferRate :one
SELECT COALESCE(tr.exchange_rate::text, '') AS exchange_rate, tr.occurred_at
FROM transfers tr
JOIN transactions src ON src.transfer_id = tr.id AND src.transfer_role = 'source' AND src.deleted_at IS NULL
JOIN transactions dst ON dst.transfer_id = tr.id AND dst.transfer_role = 'destination' AND dst.deleted_at IS NULL
JOIN accounts historical_source ON historical_source.id = src.account_id AND historical_source.user_id = tr.user_id
JOIN accounts historical_destination ON historical_destination.id = dst.account_id AND historical_destination.user_id = tr.user_id
JOIN accounts requested_source ON requested_source.id = sqlc.arg(source_account_id) AND requested_source.user_id = tr.user_id
JOIN accounts requested_destination ON requested_destination.id = sqlc.arg(destination_account_id) AND requested_destination.user_id = tr.user_id
WHERE tr.user_id = sqlc.arg(user_id) AND tr.deleted_at IS NULL
  AND tr.exchange_rate IS NOT NULL
  AND historical_source.currency_id = requested_source.currency_id
  AND historical_destination.currency_id = requested_destination.currency_id
  AND tr.occurred_at <= sqlc.arg(as_of)
ORDER BY tr.occurred_at DESC, tr.created_at DESC, tr.id DESC
LIMIT 1;

-- name: ListLedgerEvents :many
WITH events AS (
    SELECT 'transaction'::text AS kind, t.id, t.occurred_at
    FROM transactions t
    WHERE t.user_id = sqlc.arg(user_id) AND t.deleted_at IS NULL AND t.transfer_id IS NULL
      AND t.investment_position_id IS NULL
      AND (sqlc.narg(account_id)::uuid IS NULL OR t.account_id = sqlc.narg(account_id))
      AND (sqlc.narg(category_id)::uuid IS NULL OR t.category_id = sqlc.narg(category_id))
      AND (sqlc.narg(kind)::text IS NULL OR sqlc.narg(kind)::text = t.type::text)
      AND (sqlc.narg(occurred_from)::timestamptz IS NULL OR t.occurred_at >= sqlc.narg(occurred_from))
      AND (sqlc.narg(occurred_to)::timestamptz IS NULL OR t.occurred_at <= sqlc.narg(occurred_to))
    UNION ALL
    SELECT 'investment'::text AS kind, t.id, t.occurred_at
    FROM transactions t
    WHERE t.user_id = sqlc.arg(user_id) AND t.deleted_at IS NULL
      AND t.investment_position_id IS NOT NULL
      AND (sqlc.narg(account_id)::uuid IS NULL OR t.account_id = sqlc.narg(account_id))
      AND sqlc.narg(category_id)::uuid IS NULL
      AND (sqlc.narg(kind)::text IS NULL OR sqlc.narg(kind)::text = 'investment')
      AND (sqlc.narg(occurred_from)::timestamptz IS NULL OR t.occurred_at >= sqlc.narg(occurred_from))
      AND (sqlc.narg(occurred_to)::timestamptz IS NULL OR t.occurred_at <= sqlc.narg(occurred_to))
    UNION ALL
    SELECT 'transfer'::text AS kind, tr.id, tr.occurred_at
    FROM transfers tr
    WHERE tr.user_id = sqlc.arg(user_id) AND tr.deleted_at IS NULL
      AND (sqlc.narg(account_id)::uuid IS NULL OR EXISTS (
          SELECT 1 FROM transactions te
          WHERE te.transfer_id = tr.id AND te.account_id = sqlc.narg(account_id) AND te.deleted_at IS NULL
      ))
      AND (sqlc.narg(category_id)::uuid IS NULL OR EXISTS (
          SELECT 1 FROM transactions te
          WHERE te.transfer_id = tr.id AND te.category_id = sqlc.narg(category_id) AND te.deleted_at IS NULL
      ))
      AND (sqlc.narg(kind)::text IS NULL OR sqlc.narg(kind)::text = 'transfer')
      AND (sqlc.narg(occurred_from)::timestamptz IS NULL OR tr.occurred_at >= sqlc.narg(occurred_from))
      AND (sqlc.narg(occurred_to)::timestamptz IS NULL OR tr.occurred_at <= sqlc.narg(occurred_to))
)
SELECT kind, id, occurred_at, count(*) OVER() AS total
FROM events
ORDER BY occurred_at DESC, id DESC
LIMIT sqlc.arg(page_size) OFFSET sqlc.arg(page_offset);
