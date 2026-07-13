-- name: CreateCategory :exec
INSERT INTO categories (id, user_id, name, type, created_at, updated_at)
VALUES (sqlc.arg(id), sqlc.arg(user_id), sqlc.arg(name), sqlc.arg(type), sqlc.arg(created_at), sqlc.arg(updated_at));

-- name: GetCategory :one
SELECT id, user_id, name, type, created_at, updated_at
FROM categories
WHERE id = sqlc.arg(id) AND user_id = sqlc.arg(user_id) AND deleted_at IS NULL;

-- name: ListCategories :many
SELECT id, user_id, name, type, created_at, updated_at, count(*) OVER() AS total
FROM categories
WHERE user_id = sqlc.arg(user_id) AND deleted_at IS NULL
ORDER BY type, lower(name), id
LIMIT sqlc.arg(page_size) OFFSET sqlc.arg(page_offset);

-- name: UpdateCategory :execrows
UPDATE categories c SET name = sqlc.arg(name), type = sqlc.arg(type), updated_at = sqlc.arg(updated_at)
WHERE c.id = sqlc.arg(id) AND c.user_id = sqlc.arg(user_id) AND c.deleted_at IS NULL
  AND (c.type = sqlc.arg(type) OR NOT EXISTS (
      SELECT 1 FROM transactions t WHERE t.category_id = c.id
  ));

-- name: DeleteCategory :execrows
UPDATE categories c SET deleted_at = sqlc.arg(deleted_at), updated_at = sqlc.arg(deleted_at)
WHERE c.id = sqlc.arg(id) AND c.user_id = sqlc.arg(user_id) AND c.deleted_at IS NULL
  AND NOT EXISTS (SELECT 1 FROM transactions t WHERE t.category_id = c.id);
