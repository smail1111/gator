-- +goose Up
create table feed_follows (
    id integer primary key,
    created_at timestamp not null,
    updated_at timestamp not null,
    user_id integer not null references users on delete cascade,
    feed_id integer not null references feeds on delete cascade,
    unique (user_id, feed_id),
    foreign key (user_id) references users(id),
    foreign key (feed_id) references feeds(id)
);

-- +goose Down
drop table feed_follows;
