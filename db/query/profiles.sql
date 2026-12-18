-- name: GetProfile :one
SELECT user_id, username, display_name, bio, avatar_url, created_at, updated_at
FROM personal.profiles
WHERE user_id = $1;

-- name: UpsertProfile :one
INSERT INTO personal.profiles (user_id, username, display_name, bio, avatar_url)
VALUES ($1, $2, $3, $4, $5)
ON CONFLICT (user_id) DO UPDATE SET
    username = EXCLUDED.username,
    display_name = COALESCE(EXCLUDED.display_name, profiles.display_name),
    bio = EXCLUDED.bio,
    avatar_url = EXCLUDED.avatar_url,
    updated_at = NOW()
RETURNING user_id, username, display_name, bio, avatar_url, created_at, updated_at;
