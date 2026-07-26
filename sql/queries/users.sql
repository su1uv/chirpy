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
