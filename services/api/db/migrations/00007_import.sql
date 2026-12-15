-- 00007_import.sql: impor mutasi rekening (M11). File tidak disimpan; yang disimpan hanya
-- pemetaan kolom terakhir per akun supaya impor berikutnya tinggal pilih file.

-- +goose Up
CREATE SCHEMA importer;
CREATE TABLE importer.csv_profiles (
  user_id    uuid NOT NULL,
  account_id uuid NOT NULL,
  mapping    jsonb NOT NULL CHECK (jsonb_typeof(mapping) = 'object' AND octet_length(mapping::text) <= 2000),
  updated_at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (user_id, account_id)
);

-- +goose Down
DROP SCHEMA importer CASCADE;
