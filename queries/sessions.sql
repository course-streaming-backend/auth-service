-- name: CreateSession :one
INSERT INTO sessions (
	user_id, refresh_hash
) VALUES (@user_id, @refresh_hash)
RETURNING id;
