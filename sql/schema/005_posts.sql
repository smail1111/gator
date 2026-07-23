-- +goose Up
create table posts (
    id integer primary key,
    created_at timestamp,
    updated_at timestamp,
    title text not null,
    url text unique not null,
    description text not null,
    published_at text not null,
    feed_id integer not null references feeds on delete cascade,
    foreign key (feed_id) references feeds(id)
);

-- +goose Down
drop table posts;