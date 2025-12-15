
INSERT INTO users (id, email)
VALUES ($1, $2)
RETURNING *;


SELECT * FROM users
WHERE email = $1;
