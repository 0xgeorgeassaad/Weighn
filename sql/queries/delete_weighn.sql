-- name: DeleteWeighn :exec
DELETE FROM weighns
WHERE id = $1;
