-- 00002_aiquota_client.sql: batas AI per pengunjung, bukan hanya per user.
-- Selama login belum ada, semua pengunjung demo memakai satu user (Raka), jadi batas harian
-- dihitung per "client": hash IP yang dibuat web (bukan IP mentah). Kosong = tanpa client.

-- +goose Up
ALTER TABLE aiquota.ai_usage_daily ADD COLUMN client text NOT NULL DEFAULT '';
ALTER TABLE aiquota.ai_usage_daily DROP CONSTRAINT ai_usage_daily_pkey;
ALTER TABLE aiquota.ai_usage_daily ADD PRIMARY KEY (user_id, day, client);
CREATE INDEX ai_usage_daily_day ON aiquota.ai_usage_daily (day);

-- +goose Down
DROP INDEX aiquota.ai_usage_daily_day;
DELETE FROM aiquota.ai_usage_daily WHERE client <> '';
ALTER TABLE aiquota.ai_usage_daily DROP CONSTRAINT ai_usage_daily_pkey;
ALTER TABLE aiquota.ai_usage_daily ADD PRIMARY KEY (user_id, day);
ALTER TABLE aiquota.ai_usage_daily DROP COLUMN client;
