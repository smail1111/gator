-- name: CreateFeedFollow :one
with inserted_feed_follow as (
    insert into feed_follows(id, created_at, updated_at, user_id, feed_id) 
    values (
        $1,
        $2,
        $3,
        $4,
        $5
    )
    returning *
)
select inserted_feed_follow.*, users.name as username, feeds.name as feed_name
from inserted_feed_follow
join users on users.id = inserted_feed_follow.user_id
join feeds on feeds.id = inserted_feed_follow.feed_id
limit 1;

-- name: DeleteFollow :exec
delete from feed_follows where user_id = $1 and feed_id = $2;

-- name: GetFeedFollowsForUser :many
select feeds.name as feed_name, users.name as username
from feed_follows
join users on users.id = feed_follows.user_id
join feeds on feeds.id = feed_follows.feed_id
where users.name = $1
group by feed_name, username;