-- name: CreateFeedFollow :one
WITH inserted_feed_follow AS (
    INSERT INTO feed_follows (id, created_at, updated_at, feed_id, user_id)
    VALUES ($1, $2, $3, $4, $5)
    RETURNING *
)

SELECT
    feed_follows.*,
    users.name AS user_name,
    feeds.name AS feed_name
FROM users
INNER JOIN inserted_feed_follow AS feed_follows
    ON users.id = feed_follows.user_id
INNER JOIN feeds
    ON feed_follows.feed_id = feeds.id;

-- name: GetFeedsFollowForUser :many
SELECT 
    feed_follows.*,
    feeds.name AS feed_name,
    users.name AS user_name
FROM feed_follows
INNER JOIN users ON feed_follows.user_id = users.id
INNER JOIN feeds ON feed_follows.feed_id = feeds.id
WHERE
    users.id = $1;


-- name: DeleteFeedFollow :exec
DELETE FROM feed_follows
WHERE 
    feed_follows.user_id = $1
    AND feed_follows.feed_id = $2;