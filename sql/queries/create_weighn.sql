-- name: CreateWeighn :one
INSERT INTO weighns (
    body,
    user_id,
    created_at,
    updated_at
)
VALUES (
    $1,
    $2,
    $3,
    $4
)
RETURNING
    id,
    created_at,
    updated_at,
    body,
    user_id;
