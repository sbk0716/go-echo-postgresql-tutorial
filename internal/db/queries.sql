-- name: ListTodos :many
SELECT id, title, description, completed, created_at, updated_at
FROM todos
ORDER BY created_at DESC;

-- name: GetTodo :one
SELECT id, title, description, completed, created_at, updated_at
FROM todos
WHERE id = $1;

-- name: CreateTodo :one
INSERT INTO todos (title, description)
VALUES ($1, $2)
RETURNING id, title, description, completed, created_at, updated_at;

-- name: UpdateTodo :one
UPDATE todos
SET
  title = COALESCE($2, title),
  description = COALESCE($3, description),
  completed = COALESCE($4, completed),
  updated_at = now()
WHERE id = $1
RETURNING id, title, description, completed, created_at, updated_at;

-- name: DeleteTodo :exec
DELETE FROM todos WHERE id = $1;
