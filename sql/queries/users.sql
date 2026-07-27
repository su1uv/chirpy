-- name: CreateUser :one
with inserted_user as (
    insert into users (
    id, created_at, updated_at, email, hashed_password
    ) values (
    $1, $2, $3, $4, $5
    ) returning *
)
select
    id,
    created_at,
    updated_at,
    email
from inserted_user;

-- name: GetUserForAuth :one
select
    id,
    created_at,
    updated_at,
    email,
    hashed_password
from users
where email = $1;


-- name: DeleteAllUsers :exec
delete from users;

-- name: UpdateUser :one
with updated_user as (
	update users
	set email = $1, hashed_password = $2, updated_at = $3
	where id = $4
	returning *
) select
	u.id,
	u.created_at,
	u.updated_at,
	u.email
from updated_user u;
