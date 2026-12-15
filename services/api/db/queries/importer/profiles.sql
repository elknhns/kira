-- name: GetProfile :one
SELECT mapping FROM importer.csv_profiles WHERE user_id = $1 AND account_id = $2;

-- name: SaveProfile :exec
INSERT INTO importer.csv_profiles (user_id, account_id, mapping)
VALUES ($1, $2, $3)
ON CONFLICT (user_id, account_id) DO UPDATE SET mapping = EXCLUDED.mapping, updated_at = now();
