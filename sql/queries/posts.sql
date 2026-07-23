-- name: CreatePost :one
insert into posts (id, created_at, updated_at, title, url, description, published_at, feed_id)
values (
    $1,
    $2,
    $3,
    $4,
    $5,
    $6,
    $7,
    $8
)
returning *;

-- name: GetPostsForUser :many
select posts.* from posts
join feeds on feeds.id = posts.feed_id
join feed_follows on feed_follows.feed_id = feeds.id
join users on users.id = feed_follows.user_id
where users.name = $1 limit $2;