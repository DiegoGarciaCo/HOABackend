-- name: CreateUser :exec
INSERT INTO users (username, password, created_at, updated_at)
VALUES (?, ?, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP);

-- name: GetUserByUsername :one
SELECT * FROM users WHERE username = ?;

-- name: GetUserByID :one
SELECT * FROM users WHERE id = ?;

-- name: GetAllRefreshTokens :many
SELECT * FROM refreshTokens WHERE user_id = ? AND revoked_at IS NULL;

-- name: StoreRefreshToken :exec
INSERT INTO refreshTokens (token, created_at, updated_at, user_id, expires_at)
VALUES (?, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP, ?, ?);

-- name: GetRefreshToken :one
SELECT * FROM refreshTokens WHERE token = ?;

-- name: InvalidateRefreshToken :exec
UPDATE refreshTokens
SET revoked_at = CURRENT_TIMESTAMP
WHERE token = ?;

-- name: GetHomePageContent :one
SELECT * FROM home_page_content WHERE id = ?;

-- name: UpdateHomePageContent :one
UPDATE home_page_content
SET
    hero_heading1 = ?,
    hero_paragraph1 = ?,
    hero_button1 = ?,
    hero_button2 = ?,
    content_heading2 = ?,
    content_paragraph2 = ?,
    content_paragraph3 = ?,
    content_paragraph4 = ?,
    content_heading3 = ?,
    content_paragraph5 = ?,
    content_paragraph6 = ?,
    content_heading4 = ?,
    content_paragraph7 = ?,
    content_paragraph8 = ?,
    content_announcements = ?,
    footer_heading1 = ?,
    footer_heading2 = ?,
    footer_paragraph1 = ?,
    footer_paragraph2 = ?,
    updated_at = CURRENT_TIMESTAMP
WHERE id = ?
RETURNING *;