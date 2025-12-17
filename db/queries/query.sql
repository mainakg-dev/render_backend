-- name: CreateUser :one
INSERT INTO
    users (id, email)
VALUES
    ($ 1, $ 2) RETURNING *;

-- name: GetUserByEmail :one
SELECT
    *
FROM
    users
WHERE
    email = $ 1;

-- name: UpsertGitHubUser :one 
INSERT INTO
    users (
        github_id,
        login,
        name,
        email,
        avatar_url,
        access_token
    )
VALUES
    ($ 1, $ 2, $ 3, $ 4, $ 5, $ 6) ON CONFLICT (github_id) DO
UPDATE
SET
    login = EXCLUDED.login,
    name = EXCLUDED.name,
    email = EXCLUDED.email,
    avatar_url = EXCLUDED.avatar_url,
    access_token = EXCLUDED.access_token RETURNING *;