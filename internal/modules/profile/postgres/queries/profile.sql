-- name: GetProfile :one
SELECT
    users.id AS user_id,
    users.email,
    profiles.first_name,
    profiles.last_name,
    profiles.display_name,
    profiles.avatar_url,
    profiles.created_at,
    profiles.updated_at
FROM identity.users
LEFT JOIN profile.profiles ON profiles.user_id = users.id
WHERE users.id = $1;

-- name: SaveProfile :one
WITH saved AS (
    INSERT INTO profile.profiles (
        user_id, first_name, last_name, display_name, avatar_url
    )
    VALUES (
        sqlc.arg(user_id),
        NULLIF(sqlc.arg(first_name), ''),
        NULLIF(sqlc.arg(last_name), ''),
        NULLIF(sqlc.arg(display_name), ''),
        NULLIF(sqlc.arg(avatar_url), '')
    )
    ON CONFLICT (user_id) DO UPDATE SET
        first_name = EXCLUDED.first_name,
        last_name = EXCLUDED.last_name,
        display_name = EXCLUDED.display_name,
        avatar_url = EXCLUDED.avatar_url,
        updated_at = now()
    RETURNING *
)
SELECT
    saved.user_id,
    users.email,
    saved.first_name,
    saved.last_name,
    saved.display_name,
    saved.avatar_url,
    saved.created_at,
    saved.updated_at
FROM saved
JOIN identity.users ON users.id = saved.user_id;
