-- name: CreateEleve :one
INSERT INTO eleve (
    first_name, last_name, age, ville, parent_contact
) VALUES (
    ?, ?, ?, ?, ?
)
RETURNING *;


-- name: GetEleve :one
SELECT * FROM eleve
WHERE id = ?;


-- name: ListEleves :many
SELECT * FROM eleve
ORDER BY first_name;


-- name: PutEleve :one
UPDATE eleve
SET
    first_name = ?,
    last_name = ?,
    age = ?,
    ville = ?,
    parent_contact = ?
WHERE id = ?
RETURNING *;


-- name: PatchEleve :one
UPDATE eleve
SET
    first_name = COALESCE(?, first_name),
    last_name = COALESCE(?, last_name),
    age = COALESCE(?, age),
    ville = COALESCE(?, ville),
    parent_contact = COALESCE(?, parent_contact)
WHERE id = ?
RETURNING *;

