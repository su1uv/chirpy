-- +goose Up
create table if not exists users (
    id uuid primary key,
    created_at timestamp not null,
    updated_at timestamp not null,
    email text not null,
    unique(email)
);


-- +goose Down
drop table if exists users;
