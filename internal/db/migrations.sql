-- name: DeleteEleve :exec
DELETE FROM eleve
WHERE id = ?;

CREATE TABLE eleve (
    id TEXT PRIMARY KEY DEFAULT (lower(hex(randomblob(16)))),
    first_name TEXT NOT NULL,
    last_name TEXT NOT NULL,
    age INTEGER NOT NULL,
    ville TEXT NOT NULL,
    parent_contact TEXT NOT NULL
);