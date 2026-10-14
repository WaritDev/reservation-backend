-- name: CreateAuditLog :one
INSERT INTO audit_logs (user_id, user_type, action, target_entity, target_id)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: ListAuditLogsByTarget :many
SELECT * FROM audit_logs
WHERE target_entity = $1 AND target_id = $2;

-- name: ListAuditLogs :many
SELECT * FROM audit_logs
ORDER BY id DESC;
