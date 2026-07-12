-- name: ListCurrencyViews :many
SELECT code, name, symbol, count(*) OVER() AS total
FROM currencies WHERE deleted_at IS NULL
ORDER BY code LIMIT sqlc.arg(page_size) OFFSET sqlc.arg(page_offset);
