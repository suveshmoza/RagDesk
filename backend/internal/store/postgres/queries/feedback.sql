-- name: UpsertFeedback :one
INSERT INTO feedback (query_id, user_id, rating, comment)
VALUES ($1, $2, $3, $4)
ON CONFLICT (query_id, user_id) DO UPDATE SET
  rating = EXCLUDED.rating,
  comment = EXCLUDED.comment
RETURNING *;

-- name: GetFeedback :one
SELECT * FROM feedback
WHERE query_id = $1 AND user_id = $2;
