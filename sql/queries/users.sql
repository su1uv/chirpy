-- name: CreateUser :one
insert into users (
    id, created_at, updated_at, email
) values (
    $1, $2, $3, $4
) returning *;


-- name: DeleteAllUsers :exec
delete from users;
