-- name: CreateMachine :one
INSERT INTO machines (household_id, name, capacity_kg, is_hand_wash) VALUES (?, ?, ?, ?) RETURNING *;

-- name: GetMachine :one
SELECT * FROM machines WHERE id = ? AND household_id = ?;

-- name: ListMachines :many
SELECT * FROM machines WHERE household_id = ? ORDER BY is_hand_wash, id;

-- name: UpdateMachine :one
UPDATE machines SET name = ?, capacity_kg = ? WHERE id = ? AND household_id = ? RETURNING *;

-- name: DeleteMachine :execrows
DELETE FROM machines WHERE id = ? AND household_id = ? AND is_hand_wash = 0;

-- name: CreateProgram :one
INSERT INTO programs (machine_id, position, name, max_temp_c, max_spin, mode, has_prewash)
VALUES (?, ?, ?, ?, ?, ?, ?) RETURNING *;

-- name: ListPrograms :many
SELECT * FROM programs WHERE machine_id = ? ORDER BY position, id;

-- name: ListProgramsForHousehold :many
SELECT p.* FROM programs p JOIN machines m ON m.id = p.machine_id
WHERE m.household_id = ? ORDER BY p.machine_id, p.position, p.id;

-- name: DeletePrograms :exec
DELETE FROM programs WHERE machine_id = ?;
