-- name: CreateProject :exec
INSERT INTO projects (id,user_id,name,currency_code,budget_cents,margin_below_cents,margin_above_cents,created_at,updated_at)
VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$8);

-- name: GetProject :one
SELECT * FROM projects WHERE user_id=$1 AND id=$2;

-- name: UpdateProject :execrows
UPDATE projects SET name=$3,budget_cents=$4,margin_below_cents=$5,margin_above_cents=$6,updated_at=$7
WHERE user_id=$1 AND id=$2;

-- name: DeleteProject :execrows
DELETE FROM projects WHERE user_id=$1 AND id=$2;

-- name: GetProjectView :one
SELECT * FROM project_summaries WHERE user_id=$1 AND id=$2;

-- name: ListProjects :many
SELECT * FROM project_summaries WHERE user_id=$1 ORDER BY created_at DESC,id
LIMIT sqlc.arg(page_size) OFFSET sqlc.arg(page_offset);

-- name: CountProjects :one
SELECT count(*) FROM projects WHERE user_id=$1;

-- name: CreateItem :exec
INSERT INTO project_items (id,user_id,project_id,name,price_cents,created_at) VALUES ($1,$2,$3,$4,$5,$6);

-- name: UpdateItem :execrows
UPDATE project_items SET name=$4,price_cents=$5 WHERE user_id=$1 AND project_id=$2 AND id=$3;

-- name: DeleteItem :execrows
DELETE FROM project_items WHERE user_id=$1 AND project_id=$2 AND id=$3;

-- name: ListItems :many
SELECT * FROM project_items WHERE user_id=$1 AND project_id=$2 ORDER BY created_at,id
LIMIT sqlc.arg(page_size) OFFSET sqlc.arg(page_offset);

-- name: CountItems :one
SELECT count(*) FROM project_items WHERE user_id=$1 AND project_id=$2;

-- name: LinkTransaction :execrows
INSERT INTO project_transactions (user_id,project_id,transaction_id,role,linked_at)
SELECT p.user_id,p.id,t.id,sqlc.arg(role)::text,sqlc.arg(linked_at)
FROM projects p
JOIN transactions t ON t.user_id=p.user_id AND t.id=sqlc.arg(transaction_id) AND t.deleted_at IS NULL
JOIN accounts a ON a.id=t.account_id AND a.user_id=t.user_id
JOIN currencies c ON c.id=a.currency_id AND c.code=p.currency_code
WHERE p.user_id=sqlc.arg(user_id) AND p.id=sqlc.arg(project_id);

-- name: UnlinkTransaction :execrows
DELETE FROM project_transactions WHERE user_id=$1 AND project_id=$2 AND transaction_id=$3;

-- name: ListProjectActivity :many
SELECT t.id AS transaction_id,l.role,a.name AS account_name,COALESCE(t.description,'')::text AS description,t.amount_cents,t.occurred_at,c.code AS currency_code
FROM project_transactions l
JOIN transactions t ON t.id=l.transaction_id AND t.user_id=l.user_id AND t.deleted_at IS NULL
JOIN accounts a ON a.id=t.account_id AND a.user_id=t.user_id
JOIN currencies c ON c.id=a.currency_id
JOIN projects p ON p.id=l.project_id AND p.user_id=l.user_id
WHERE l.user_id=$1 AND l.project_id=$2 ORDER BY t.occurred_at DESC,t.id
LIMIT sqlc.arg(page_size) OFFSET sqlc.arg(page_offset);

-- name: CountProjectActivity :one
SELECT count(*) FROM project_transactions l
JOIN transactions t ON t.id=l.transaction_id AND t.user_id=l.user_id AND t.deleted_at IS NULL
JOIN accounts a ON a.id=t.account_id AND a.user_id=t.user_id
JOIN currencies c ON c.id=a.currency_id
JOIN projects p ON p.id=l.project_id AND p.user_id=l.user_id
WHERE l.user_id=$1 AND l.project_id=$2;

-- name: ListCandidates :many
SELECT t.id AS transaction_id,a.name AS account_name,c.code AS currency_code,
COALESCE(t.description,'')::text AS description,t.amount_cents,t.occurred_at,
CASE WHEN t.type='income' THEN 'contribution' ELSE 'purchase' END::text AS role
FROM transactions t
JOIN accounts a ON a.id=t.account_id AND a.user_id=t.user_id
JOIN currencies c ON c.id=a.currency_id
JOIN projects p ON p.user_id=t.user_id AND p.currency_code=c.code AND p.id=sqlc.arg(project_id)
WHERE t.user_id=sqlc.arg(user_id) AND t.deleted_at IS NULL
AND NOT EXISTS (SELECT 1 FROM project_transactions l WHERE l.transaction_id=t.id)
ORDER BY t.occurred_at DESC,t.id LIMIT sqlc.arg(page_size) OFFSET sqlc.arg(page_offset);

-- name: CountCandidates :one
SELECT count(*) FROM transactions t
JOIN accounts a ON a.id=t.account_id AND a.user_id=t.user_id
JOIN currencies c ON c.id=a.currency_id
JOIN projects p ON p.user_id=t.user_id AND p.currency_code=c.code AND p.id=sqlc.arg(project_id)
WHERE t.user_id=sqlc.arg(user_id) AND t.deleted_at IS NULL
AND NOT EXISTS (SELECT 1 FROM project_transactions l WHERE l.transaction_id=t.id);
