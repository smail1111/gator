-- +goose Up
create table feeds (
    id integer primary key,
    name text not null,
    url text unique not null,
    user_id int not null references users on delete cascade,
    foreign key (user_id) references users(id)
);

-- +goose Down
drop table feeds;
