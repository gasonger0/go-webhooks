-- name: CreateEvent :one
INSERT INTO webhook_events (
    id, url, headers, payload, max_attempts, timeout, status, created_at, updated_at
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, NOW(), NOW()
)
RETURNING *;

-- name: GetEvent :one
SELECT * FROM webhook_events WHERE id = $1;

-- name: GertEventForUpdate :one
SELECT * FROM webhook_events WHERE id = $1 FOR UPDATE;

-- name: ListPendingEvents :many
SELECT * FROM webhook_events WHERE status = 'pending' ORDER BY created_at LIMIT $1;

-- name: UpdateEventStatus :exec
UPDATE webhook_events
SET STATUS = $2
WHERE id = $1;

-- name: UpdateEventStatusAndPayload :exec
UPDATE webhook_events
SET STATUS = $2, payload = $3
WHERE id = $1;
