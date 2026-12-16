-- 00008_rule_undo.sql: run aturan gajian bisa dibatalkan lewat jurnal balik di buku amplop (M12).
-- Satu gaji tetap paling banyak punya satu run aktif; setelah dibatalkan, gaji yang sama boleh
-- dijalankan lagi sebagai percobaan (attempt) berikutnya. Riwayat run lama tidak dihapus.

-- +goose Up
ALTER TABLE budget.rule_runs
  ADD COLUMN attempt           smallint NOT NULL DEFAULT 1 CHECK (attempt >= 1),
  ADD COLUMN reverted_at       timestamptz,
  ADD COLUMN reversal_entry_id uuid REFERENCES ledger.allocation_entries;
ALTER TABLE budget.rule_runs DROP CONSTRAINT rule_runs_rule_id_trigger_ref_key;
ALTER TABLE budget.rule_runs ADD CONSTRAINT rule_runs_attempt_key UNIQUE (rule_id, trigger_ref, attempt);
CREATE UNIQUE INDEX rule_runs_one_active ON budget.rule_runs (rule_id, trigger_ref) WHERE reverted_at IS NULL;

-- +goose Down
DROP INDEX budget.rule_runs_one_active;
ALTER TABLE budget.rule_runs DROP CONSTRAINT rule_runs_attempt_key;
DELETE FROM budget.rule_runs WHERE attempt > 1;
ALTER TABLE budget.rule_runs ADD CONSTRAINT rule_runs_rule_id_trigger_ref_key UNIQUE (rule_id, trigger_ref);
ALTER TABLE budget.rule_runs DROP COLUMN reversal_entry_id, DROP COLUMN reverted_at, DROP COLUMN attempt;
