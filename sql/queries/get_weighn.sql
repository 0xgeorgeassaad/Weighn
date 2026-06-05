-- name: GetWeighn :one
SELECT *
FROM weighns
WHERE id=$1;
