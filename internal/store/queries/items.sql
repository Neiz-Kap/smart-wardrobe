-- name: CreateItem :one
INSERT INTO items (
    household_id, owner_id, name, source_url, category, color, fabric, has_print, bleeds,
    wears_before_wash, wear_count, state, care_method, weight_g,
    wash_max_temp_c, wash_mode, bleach, tumble, natural_dry, dry_shade, iron_max,
    dry_clean_allowed, wet_clean_allowed
) VALUES (
    ?, ?, ?, ?, ?, ?, ?, ?, ?,
    ?, ?, ?, ?, ?,
    ?, ?, ?, ?, ?, ?, ?,
    ?, ?
) RETURNING *;

-- name: GetItem :one
SELECT * FROM items WHERE id = ? AND household_id = ?;

-- name: ListItems :many
SELECT * FROM items
WHERE household_id = sqlc.arg(household_id)
  AND owner_id = coalesce(sqlc.narg(owner_id), owner_id)
  AND state = coalesce(sqlc.narg(state), state)
ORDER BY name COLLATE NOCASE, id;

-- name: ListItemsByIDs :many
SELECT * FROM items WHERE household_id = sqlc.arg(household_id) AND id IN (sqlc.slice(ids)) ORDER BY id;

-- name: UpdateItem :one
UPDATE items SET
    owner_id = ?, name = ?, source_url = ?, category = ?, color = ?, fabric = ?, has_print = ?, bleeds = ?,
    wears_before_wash = ?, care_method = ?, weight_g = ?,
    wash_max_temp_c = ?, wash_mode = ?, bleach = ?, tumble = ?, natural_dry = ?, dry_shade = ?, iron_max = ?,
    dry_clean_allowed = ?, wet_clean_allowed = ?, updated_at = CURRENT_TIMESTAMP
WHERE id = ? AND household_id = ?
RETURNING *;

-- name: SetItemWear :one
UPDATE items SET wear_count = ?, state = ?, updated_at = CURRENT_TIMESTAMP
WHERE id = ? AND household_id = ?
RETURNING *;

-- name: SetItemPhoto :one
UPDATE items SET photo = ?, updated_at = CURRENT_TIMESTAMP
WHERE id = ? AND household_id = ?
RETURNING *;

-- name: DeleteItem :execrows
DELETE FROM items WHERE id = ? AND household_id = ?;

-- name: PutItemInLoad :exec
UPDATE items SET state = 'in_load', load_id = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?;

-- name: ClaimDirtyItem :execrows
UPDATE items SET state = 'in_load', load_id = ?, updated_at = CURRENT_TIMESTAMP
WHERE id = ? AND household_id = ? AND state = 'dirty';

-- name: CleanLoadItems :exec
UPDATE items SET state = 'clean', wear_count = 0, load_id = NULL, updated_at = CURRENT_TIMESTAMP
WHERE load_id = ?;

-- name: ReturnLoadItemsToDirty :exec
UPDATE items SET state = 'dirty', load_id = NULL, updated_at = CURRENT_TIMESTAMP
WHERE load_id = ?;

-- name: ReleaseItemFromLoad :exec
UPDATE items SET state = 'dirty', load_id = NULL, updated_at = CURRENT_TIMESTAMP
WHERE id = ? AND load_id = ?;

-- name: GetItemByPhoto :one
SELECT * FROM items WHERE photo = ? AND household_id = ?;
