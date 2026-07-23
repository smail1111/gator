-- name: CreateFeed :one
insert into feeds (id, name, url, user_id)
values (
    $1,
    $2,
    $3,
    $4
)
returning *;

-- name: GetFeed :one
select * from feeds where url = $1 limit 1;

-- name: GetFeeds :many
select feeds.name, feeds.url, users.name as username from feeds 
join users on feeds.user_id = users.id ;

-- name: MarkFeedFetched :one
update feeds
set last_fetched_at = $1, updated_at = $1 where id = $2
returning *;

-- name: GetNextFeedToFetch :one
select * from feeds order by last_fetched_at nulls first limit 1;