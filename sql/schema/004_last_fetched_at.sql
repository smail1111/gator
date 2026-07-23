-- +goose Up
alter table feeds
add column last_fetched_at timestamp;
alter table feeds
add column updated_at timestamp;

-- +goose Down
alter table feeds
drop column last_fetched_at;
alter table feeds
drop column updated_at;
