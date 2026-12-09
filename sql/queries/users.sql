-- name: CreateUser :one
INSERT INTO
  users (
    id,
    created_at,
    updated_at,
    email,
    hashed_password
  )
VALUES
  (uuidv7(), NOW(), NOW(), $1, $2)
RETURNING
  *;

-- name: GetUser :one
SELECT
  id,
  created_at,
  updated_at,
  email,
  hashed_password
FROM
  users
WHERE
  email = $1;
