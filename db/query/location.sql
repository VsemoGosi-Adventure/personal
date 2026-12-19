-- name: SetProfileLocation :exec
UPDATE personal.profiles
SET last_location = ST_SetSRID(ST_MakePoint(sqlc.arg(longitude)::float8, sqlc.arg(latitude)::float8), 4326)::geography,
    location_updated_at = NOW()
WHERE user_id = sqlc.arg(user_id);

-- name: ClearProfileLocation :exec
UPDATE personal.profiles
SET last_location = NULL, location_updated_at = NULL
WHERE user_id = $1;

-- name: FindNearbyProfiles :many
SELECT p.user_id
FROM personal.profiles p
JOIN personal.credentials c ON c.user_id = p.user_id
WHERE NOT c.is_blocked
  AND p.location_updated_at >= NOW() - INTERVAL '24 hours'
  AND ST_DWithin(
    p.last_location,
    ST_SetSRID(ST_MakePoint(sqlc.arg(longitude)::float8, sqlc.arg(latitude)::float8), 4326)::geography,
    sqlc.arg(radius)::float8
  )
  AND EXISTS (
    SELECT 1
    FROM personal.user_interests ui
    JOIN personal.interests i ON i.id = ui.interest_id
    WHERE ui.user_id = p.user_id AND i.slug = ANY(sqlc.arg(interests)::text[])
  )
ORDER BY p.user_id
LIMIT 1000;
