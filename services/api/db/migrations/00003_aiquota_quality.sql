-- 00003_aiquota_quality.sql: sinyal kualitas & performa asisten AI per client per hari.
-- answers = jawaban yang selesai dan tercatat (messages juga menghitung yang gagal/ditolak),
-- flagged = jawaban yang memuat angka yang tidak cocok dengan data tool (pemeriksa angka),
-- latency_ms_sum/max = waktu dari request masuk sampai jawaban selesai. Rata-rata = sum/answers.

-- +goose Up
ALTER TABLE aiquota.ai_usage_daily
  ADD COLUMN answers int NOT NULL DEFAULT 0,
  ADD COLUMN flagged int NOT NULL DEFAULT 0,
  ADD COLUMN latency_ms_sum bigint NOT NULL DEFAULT 0,
  ADD COLUMN latency_ms_max int NOT NULL DEFAULT 0;

-- +goose Down
ALTER TABLE aiquota.ai_usage_daily
  DROP COLUMN latency_ms_max,
  DROP COLUMN latency_ms_sum,
  DROP COLUMN flagged,
  DROP COLUMN answers;
