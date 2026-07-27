-- name: CreateRefreshToken :one
insert into refresh_tokens (
	token, created_at, updated_at, user_id, expires_at
) values (
	$1, $2, $3, $4, $5
) returning *;

-- name: GetRefreshToken :one
select
	token,
	created_at,
	updated_at,
	user_id,
	expires_at,
	revoked_at
from refresh_tokens
where token = $1;

-- name: GetUserFromRefreshToken :one
select
	u.id,
	u.created_at,
	u.updated_at,
	u.email
from users u
inner join refresh_tokens r on r.user_id = u.id
where r.token = $1;

-- name: RevokeRefreshToken :exec
update refresh_tokens
set revoked_at = $1, updated_at = $2 where token = $3;
