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
join users on feeds.user_id = users.id 
group by feeds.name, feeds.url, users.name;
