-- name: CreatePosition :exec
INSERT INTO investment_positions (
    id, user_id, currency_id, type, status, name, opened_on, maturity_on,
    principal_cents, face_value_cents, quantity, annual_rate, payment_frequency_months,
    capitalizes_interest, ticker, mic_code, acquisition_value_cents, funding_account_id,
    created_at, updated_at
) SELECT sqlc.arg(id), sqlc.arg(user_id), c.id, sqlc.arg(type), sqlc.arg(status),
    sqlc.arg(name), sqlc.arg(opened_on), sqlc.narg(maturity_on), sqlc.narg(principal_cents),
    sqlc.narg(face_value_cents), sqlc.narg(quantity)::numeric, sqlc.narg(annual_rate)::numeric,
    sqlc.narg(payment_frequency_months), sqlc.arg(capitalizes_interest), sqlc.narg(ticker),
    sqlc.narg(mic_code), sqlc.narg(acquisition_value_cents), sqlc.narg(funding_account_id),
    sqlc.arg(created_at), sqlc.arg(updated_at)
FROM currencies c WHERE c.code = sqlc.arg(currency_code) AND c.deleted_at IS NULL;

-- name: GetPositionForUpdate :one
SELECT p.id, p.user_id, p.type, p.status, p.name, c.code AS currency_code, c.symbol,
       p.opened_on, p.maturity_on, p.principal_cents, p.face_value_cents,
       COALESCE(p.quantity::text, '') AS quantity, COALESCE(p.annual_rate::text, '') AS annual_rate,
       p.payment_frequency_months, p.capitalizes_interest, p.ticker, p.mic_code,
       p.acquisition_value_cents, p.funding_account_id, p.archived_at, p.created_at, p.updated_at
FROM investment_positions p JOIN currencies c ON c.id = p.currency_id
WHERE p.id = sqlc.arg(id) AND p.user_id = sqlc.arg(user_id)
FOR UPDATE OF p;

-- name: UpdatePosition :execrows
UPDATE investment_positions p SET
    currency_id = c.id, type = sqlc.arg(type), status = sqlc.arg(status), name = sqlc.arg(name),
    opened_on = sqlc.arg(opened_on), maturity_on = sqlc.narg(maturity_on),
    principal_cents = sqlc.narg(principal_cents), face_value_cents = sqlc.narg(face_value_cents),
    quantity = sqlc.narg(quantity)::numeric, annual_rate = sqlc.narg(annual_rate)::numeric,
    payment_frequency_months = sqlc.narg(payment_frequency_months),
    capitalizes_interest = sqlc.arg(capitalizes_interest), ticker = sqlc.narg(ticker),
    mic_code = sqlc.narg(mic_code), acquisition_value_cents = sqlc.narg(acquisition_value_cents),
    funding_account_id = sqlc.narg(funding_account_id), updated_at = sqlc.arg(updated_at)
FROM currencies c
WHERE p.id = sqlc.arg(id) AND p.user_id = sqlc.arg(user_id)
  AND c.code = sqlc.arg(currency_code) AND c.deleted_at IS NULL;

-- name: ArchivePosition :execrows
UPDATE investment_positions SET archived_at = sqlc.arg(archived_at), updated_at = sqlc.arg(archived_at)
WHERE id = sqlc.arg(id) AND user_id = sqlc.arg(user_id) AND archived_at IS NULL;

-- name: DeleteFundingMovements :exec
UPDATE transactions SET deleted_at = sqlc.arg(deleted_at), updated_at = sqlc.arg(deleted_at)
WHERE user_id = sqlc.arg(user_id) AND investment_position_id = sqlc.arg(position_id)
  AND investment_role = 'funding' AND deleted_at IS NULL;

-- name: CreatePayment :exec
INSERT INTO investment_payments (
    id, user_id, position_id, kind, due_on, expected_cents, source, edited,
    received_at, received_cents, receiving_account_id, ledger_transaction_id, created_at, updated_at
) VALUES (
    sqlc.arg(id), sqlc.arg(user_id), sqlc.arg(position_id), sqlc.arg(kind), sqlc.arg(due_on),
    sqlc.arg(expected_cents), sqlc.arg(source), sqlc.arg(edited), sqlc.narg(received_at),
    sqlc.narg(received_cents), sqlc.narg(receiving_account_id), sqlc.narg(ledger_transaction_id),
    sqlc.arg(created_at), sqlc.arg(updated_at)
);

-- name: DeleteFutureGeneratedPayments :exec
DELETE FROM investment_payments
WHERE user_id = sqlc.arg(user_id) AND position_id = sqlc.arg(position_id)
  AND source = 'generated' AND edited = false AND received_at IS NULL AND due_on >= sqlc.arg(today);

-- name: GetPaymentForUpdate :one
SELECT id, user_id, position_id, kind, due_on, expected_cents, source, edited,
       received_at, received_cents, receiving_account_id, ledger_transaction_id, created_at, updated_at
FROM investment_payments
WHERE id = sqlc.arg(id) AND user_id = sqlc.arg(user_id)
;

-- name: UpdatePayment :execrows
UPDATE investment_payments SET received_at = sqlc.narg(received_at),
    received_cents = sqlc.narg(received_cents), receiving_account_id = sqlc.narg(receiving_account_id),
    ledger_transaction_id = sqlc.narg(ledger_transaction_id), updated_at = sqlc.arg(updated_at)
WHERE id = sqlc.arg(id) AND user_id = sqlc.arg(user_id);

-- name: UpdatePaymentTerms :execrows
UPDATE investment_payments SET kind = sqlc.arg(kind), due_on = sqlc.arg(due_on),
    expected_cents = sqlc.arg(expected_cents), edited = true, updated_at = sqlc.arg(updated_at)
WHERE id = sqlc.arg(id) AND user_id = sqlc.arg(user_id) AND received_at IS NULL;

-- name: ReversePaymentReceipt :execrows
UPDATE investment_payments SET received_at = NULL, received_cents = NULL,
    receiving_account_id = NULL, ledger_transaction_id = NULL, updated_at = sqlc.arg(updated_at)
WHERE id = sqlc.arg(id) AND user_id = sqlc.arg(user_id) AND received_at IS NOT NULL;

-- name: DeletePaymentMovement :exec
UPDATE transactions SET deleted_at = sqlc.arg(deleted_at), updated_at = sqlc.arg(deleted_at)
WHERE id = sqlc.arg(id) AND user_id = sqlc.arg(user_id)
  AND investment_payment_id = sqlc.arg(payment_id) AND deleted_at IS NULL;

-- name: CreateInvestmentMovement :exec
INSERT INTO transactions (
    id, user_id, account_id, category_id, type, amount_cents, occurred_at, description,
    created_at, updated_at, investment_position_id, investment_payment_id, investment_role
) VALUES (
    sqlc.arg(id), sqlc.arg(user_id), sqlc.arg(account_id), NULL,
    CASE WHEN sqlc.arg(role)::investment_movement_role = 'funding' THEN 'expense'::transaction_type ELSE 'income'::transaction_type END,
    sqlc.arg(amount_cents), sqlc.arg(occurred_at), sqlc.narg(description), sqlc.arg(created_at),
    sqlc.arg(created_at), sqlc.arg(position_id), sqlc.narg(payment_id), sqlc.arg(role)
);

-- name: CreateQuote :exec
INSERT INTO investment_quotes (id, user_id, position_id, price_cents, valued_on, source, manual, created_at)
VALUES (sqlc.arg(id), sqlc.arg(user_id), sqlc.arg(position_id), sqlc.arg(price_cents),
        sqlc.arg(valued_on), sqlc.arg(source), sqlc.arg(manual), sqlc.arg(created_at));

-- name: ListPositions :many
SELECT p.id, p.user_id, p.type, p.status, p.name, c.code AS currency_code, c.symbol,
       p.opened_on, p.maturity_on, p.principal_cents, p.face_value_cents,
       COALESCE(p.quantity::text, '') AS quantity, COALESCE(p.annual_rate::text, '') AS annual_rate,
       p.payment_frequency_months, p.capitalizes_interest, p.ticker, p.mic_code,
       p.acquisition_value_cents, p.funding_account_id, p.archived_at, p.created_at, p.updated_at,
       q.id AS quote_id, q.price_cents AS quote_price_cents, q.valued_on AS quote_valued_on,
       q.source AS quote_source, q.manual AS quote_manual, q.created_at AS quote_created_at,
       np.id AS next_payment_id, np.kind AS next_payment_kind, np.due_on AS next_payment_due_on,
       np.expected_cents AS next_payment_expected_cents,
       COALESCE(ps.capitalized_cents, 0)::bigint AS capitalized_cents,
       ps.accrual_from,
       count(*) OVER() AS total
FROM investment_positions p
JOIN currencies c ON c.id = p.currency_id
LEFT JOIN LATERAL (
    SELECT * FROM investment_quotes iq WHERE iq.position_id = p.id
    ORDER BY iq.valued_on DESC, iq.manual DESC, iq.created_at DESC LIMIT 1
) q ON true
LEFT JOIN LATERAL (
    SELECT * FROM investment_payments ip WHERE ip.position_id = p.id AND ip.received_at IS NULL
      AND NOT (ip.kind = 'capitalization' AND ip.due_on <= sqlc.arg(as_of)::date)
    ORDER BY ip.due_on, ip.id LIMIT 1
) np ON true
LEFT JOIN LATERAL (
    SELECT
        COALESCE(sum(ip.expected_cents) FILTER (
            WHERE ip.kind = 'capitalization' AND ip.due_on <= sqlc.arg(as_of)::date
        ), 0) AS capitalized_cents,
        GREATEST(
            max(ip.due_on) FILTER (WHERE ip.received_at IS NOT NULL AND ip.kind <> 'redemption'),
            max(ip.due_on) FILTER (WHERE ip.kind = 'capitalization' AND ip.due_on <= sqlc.arg(as_of)::date)
        )::date AS accrual_from
    FROM investment_payments ip
    WHERE ip.position_id = p.id
) ps ON true
WHERE p.user_id = sqlc.arg(user_id) AND p.archived_at IS NULL
ORDER BY c.code, p.type, p.name, p.id
LIMIT sqlc.arg(page_size) OFFSET sqlc.arg(page_offset);

-- name: GetPositionView :one
SELECT p.id, p.user_id, p.type, p.status, p.name, c.code AS currency_code, c.symbol,
       p.opened_on, p.maturity_on, p.principal_cents, p.face_value_cents,
       COALESCE(p.quantity::text, '') AS quantity, COALESCE(p.annual_rate::text, '') AS annual_rate,
       p.payment_frequency_months, p.capitalizes_interest, p.ticker, p.mic_code,
       p.acquisition_value_cents, p.funding_account_id, p.archived_at, p.created_at, p.updated_at,
       q.id AS quote_id, q.price_cents AS quote_price_cents, q.valued_on AS quote_valued_on,
       q.source AS quote_source, q.manual AS quote_manual, q.created_at AS quote_created_at
FROM investment_positions p
JOIN currencies c ON c.id = p.currency_id
LEFT JOIN LATERAL (
    SELECT * FROM investment_quotes iq WHERE iq.position_id = p.id
    ORDER BY iq.valued_on DESC, iq.manual DESC, iq.created_at DESC LIMIT 1
) q ON true
WHERE p.id = sqlc.arg(id) AND p.user_id = sqlc.arg(user_id);

-- name: ListPositionPayments :many
SELECT id, user_id, position_id, kind, due_on, expected_cents, source, edited,
       received_at, received_cents, receiving_account_id, ledger_transaction_id, created_at, updated_at
FROM investment_payments
WHERE position_id = sqlc.arg(position_id) AND user_id = sqlc.arg(user_id)
ORDER BY due_on, id;

-- name: ListUpcomingPayments :many
SELECT ip.id, ip.user_id, ip.position_id, p.name AS position_name, ip.kind, ip.due_on,
       ip.expected_cents, ip.source, ip.edited, ip.received_at, ip.received_cents,
       ip.receiving_account_id, ip.ledger_transaction_id, ip.created_at, ip.updated_at,
       c.code AS currency_code, c.symbol AS currency_symbol
FROM investment_payments ip
JOIN investment_positions p ON p.id = ip.position_id AND p.user_id = ip.user_id
JOIN currencies c ON c.id = p.currency_id
WHERE ip.user_id = sqlc.arg(user_id) AND ip.received_at IS NULL AND p.archived_at IS NULL
  AND NOT (ip.kind = 'capitalization' AND ip.due_on <= sqlc.arg(as_of)::date)
ORDER BY ip.due_on, ip.id LIMIT sqlc.arg(item_limit);

-- name: ListCurrencyValuationInputs :many
SELECT p.id, p.type, c.code, c.name, c.symbol, p.principal_cents, p.face_value_cents,
       COALESCE(p.quantity::text, '') AS quantity, COALESCE(p.annual_rate::text, '') AS annual_rate,
       p.opened_on, p.maturity_on,
       q.price_cents AS quote_price_cents, q.valued_on AS quote_valued_on,
       ps.capitalized_cents, ps.accrual_from
FROM investment_positions p
JOIN currencies c ON c.id = p.currency_id
LEFT JOIN LATERAL (
    SELECT * FROM investment_quotes iq WHERE iq.position_id = p.id
    ORDER BY iq.valued_on DESC, iq.manual DESC, iq.created_at DESC LIMIT 1
) q ON true
LEFT JOIN LATERAL (
    SELECT
        COALESCE(sum(ip.expected_cents) FILTER (
            WHERE ip.kind = 'capitalization' AND ip.due_on <= sqlc.arg(as_of)::date
        ), 0)::bigint AS capitalized_cents,
        GREATEST(
            max(ip.due_on) FILTER (WHERE ip.received_at IS NOT NULL AND ip.kind <> 'redemption'),
            max(ip.due_on) FILTER (WHERE ip.kind = 'capitalization' AND ip.due_on <= sqlc.arg(as_of)::date)
        )::date AS accrual_from
    FROM investment_payments ip
    WHERE ip.position_id = p.id
) ps ON true
WHERE p.user_id = sqlc.arg(user_id) AND p.archived_at IS NULL AND p.status = 'active'
ORDER BY c.code, p.id;
