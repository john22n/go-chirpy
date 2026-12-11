-- name: CreateUser :one
INSERT INTO
  users (
    id,
    created_at,
    updated_at,
    email,
    hashed_password,
    is_chirpy_red
  )
VALUES
  (uuidv7(), NOW(), NOW(), $1, $2, false)
RETURNING
  *;

-- name: GetUser :one
SELECT
  id,
  created_at,
  updated_at,
  email,
  hashed_password,
  is_chirpy_red
FROM
  users
WHERE
  email = $1;

-- name: UpdateUser :one
UPDATE users
SET
  hashed_password = $1,
  email = $2,
  updated_at = NOW()
WHERE
  id = $3
RETURNING
  *;

-- name: UpdateChirpyRed :one
update users
SET
  is_chirpy_red = true
WHERE
  id = $1
RETURNING
  *;
