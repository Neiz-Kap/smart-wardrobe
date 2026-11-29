-- name: GetSetting :one
SELECT value FROM app_settings WHERE key = ?;

-- name: PutSettingIfAbsent :exec
INSERT INTO app_settings (key, value) VALUES (?, ?) ON CONFLICT (key) DO NOTHING;

-- name: CreateHousehold :one
INSERT INTO households (name) VALUES (?) RETURNING *;

-- name: GetHousehold :one
SELECT * FROM households WHERE id = ?;

-- name: CreateUser :one
INSERT INTO users (household_id, display_name) VALUES (?, ?) RETURNING *;

-- name: GetUser :one
SELECT * FROM users WHERE id = ?;

-- name: ListUsers :many
SELECT * FROM users WHERE household_id = ? ORDER BY id;

-- name: CreateInvite :one
INSERT INTO invites (token, household_id, created_by, expires_at) VALUES (?, ?, ?, ?) RETURNING *;

-- name: GetInvite :one
SELECT * FROM invites WHERE token = ?;

-- name: UseInvite :execrows
UPDATE invites SET used_by = ?, used_at = CURRENT_TIMESTAMP
WHERE token = ? AND used_by IS NULL AND used_at IS NULL AND expires_at > ?;

-- name: CreateSession :exec
INSERT INTO sessions (token_hash, user_id, expires_at) VALUES (?, ?, ?);

-- name: GetSessionUser :one
SELECT u.* FROM sessions s JOIN users u ON u.id = s.user_id
WHERE s.token_hash = ? AND s.expires_at > ?;

-- name: DeleteSession :exec
DELETE FROM sessions WHERE token_hash = ?;

-- name: DeleteExpiredSessions :exec
DELETE FROM sessions WHERE expires_at <= ?;
