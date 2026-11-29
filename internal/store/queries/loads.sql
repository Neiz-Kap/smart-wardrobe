-- name: NextLoadPosition :one
SELECT CAST(COALESCE(MAX(position), 0) + 1 AS INTEGER) FROM loads WHERE household_id = ?;

-- name: CreateLoad :one
INSERT INTO loads (
    household_id, machine_id, machine_name, position, status, strategy, heavy_soil,
    program_name, temp_c, mode, spin_rpm, hand_wash, plan_json, rationale
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?) RETURNING *;

-- name: GetLoad :one
SELECT * FROM loads WHERE id = ? AND household_id = ?;

-- name: ListActiveLoads :many
SELECT * FROM loads WHERE household_id = ? AND status <> 'archived' ORDER BY position, id;

-- name: ListArchivedLoads :many
SELECT * FROM loads WHERE household_id = ? AND status = 'archived' ORDER BY updated_at DESC, id DESC;

-- name: UpdateLoadPlan :one
UPDATE loads SET program_name = ?, temp_c = ?, mode = ?, spin_rpm = ?, hand_wash = ?, plan_json = ?, rationale = ?,
    updated_at = CURRENT_TIMESTAMP
WHERE id = ? AND household_id = ?
RETURNING *;

-- name: SetLoadStatus :one
UPDATE loads SET status = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ? AND household_id = ? RETURNING *;

-- name: MarkLoadCancelled :exec
UPDATE loads SET cancelled = 1 WHERE id = ? AND household_id = ?;

-- name: DeleteLoad :execrows
DELETE FROM loads WHERE id = ? AND household_id = ?;

-- name: AddLoadItem :exec
INSERT INTO load_items (load_id, item_id) VALUES (?, ?);

-- name: RemoveLoadItem :execrows
DELETE FROM load_items WHERE load_id = ? AND item_id = ?;

-- name: ListLoadItemsForHousehold :many
SELECT sqlc.embed(li), sqlc.embed(i) FROM load_items li
JOIN items i ON i.id = li.item_id
JOIN loads l ON l.id = li.load_id
WHERE l.household_id = ?
ORDER BY li.load_id, i.id;

-- name: ListLoadItems :many
SELECT i.* FROM load_items li JOIN items i ON i.id = li.item_id WHERE li.load_id = ? ORDER BY i.id;
