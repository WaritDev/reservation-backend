-- name: ListRoomsByRoomType :many
SELECT r.*
FROM rooms r
WHERE r.shop_id = current_setting('app.current_shop_id')::uuid
  AND r.room_type_id = $1
  AND r.is_active = TRUE
ORDER BY r.sort_order ASC;

-- name: ListRoomTypesByShop :many
SELECT rt.*
FROM room_types rt
WHERE rt.shop_id = current_setting('app.current_shop_id')::uuid
ORDER BY rt.name ASC;
