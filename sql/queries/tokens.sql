-- name: CreateToken :one
INSERT INTO tokens (token, expires_at, user_id)
VALUES (
    $1, $2, $3
)
RETURNING *;

-- name: GetToken :one
SELECT * FROM tokens WHERE token = $1;

-- name: RevokeToken :exec
UPDATE tokens
SET revoked_at = $2, updated_at = CURRENT_TIMESTAMP
WHERE token = $1;

-- name: ClearTokens :exec
DELETE FROM tokens;
