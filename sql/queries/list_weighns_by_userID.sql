-- name: ListWeighnsByUserIDCreatedAtAsc :many
SELECT *
FROM weighns
WHERE user_id = $1
ORDER BY created_at ASC;


-- name: ListWeighnsByUserIDCreatedAtDesc :many
SELECT *
FROM weighns
WHERE user_id = $1
ORDER BY created_at DESC;
