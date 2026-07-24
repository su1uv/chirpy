-- +goose Up
create table if not exists chirps (
    id uuid primary key,
    created_at timestamp not null,
    updated_at timestamp not null,
    body text not null,
    user_id uuid not null,
    foreign key (user_id) references users(id) on delete cascade
);


-- +goose Down
drop table if exists chirps;
