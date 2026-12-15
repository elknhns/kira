-- 00006_onboarding.sql: onboarding user beta (PLAN §11, M10).
-- Baris user_settings dibuat saat onboarding selesai (onboarded_at terisi); tanpa baris = belum.
-- Gerbang wizard hanya untuk user bersesi, jadi user demo (tanpa baris) tidak terpengaruh.
-- Gaji & tanggal gajian dipakai aturan gajian (preview tanpa riwayat) dan proyeksi arus kas.

-- +goose Up
ALTER TABLE profile.user_settings
  ADD COLUMN payday_day      smallint CHECK (payday_day BETWEEN 1 AND 31),
  ADD COLUMN expected_income numeric(19,4) CHECK (expected_income >= 0),
  ADD COLUMN onboarded_at    timestamptz;

-- +goose Down
ALTER TABLE profile.user_settings DROP COLUMN payday_day, DROP COLUMN expected_income, DROP COLUMN onboarded_at;
