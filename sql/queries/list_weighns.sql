-- name: ListWeighnsByCreatedAtAsc :many
SELECT *
FROM weighns
ORDER BY created_at ASC;

-- name: ListWeighnsByCreatedAtDesc :many
SELECT *
FROM weighns
ORDER BY created_at DESC;
