-- 00001_init.sql: skema awal semua modul (TD §4.2).
-- Satu schema per modul. Hanya modul pemilik yang menulis ke schema-nya.

-- +goose Up

CREATE SCHEMA market;  CREATE SCHEMA profile; CREATE SCHEMA ledger; CREATE SCHEMA credit;
CREATE SCHEMA budget;  CREATE SCHEMA goals;   CREATE SCHEMA sim;    CREATE SCHEMA aiquota;
CREATE SCHEMA api;

-- ========== market: referensi mata uang, kurs, BI rate, berita ==========
CREATE TABLE market.currencies (
  code        char(3) PRIMARY KEY,          -- 'IDR', 'USD'
  minor_unit  smallint NOT NULL,            -- ISO 4217: IDR=2, USD=2
  display_decimals smallint NOT NULL        -- tampilan: IDR=0, USD=2
);

CREATE TABLE market.fx_rates (
  base       char(3) NOT NULL REFERENCES market.currencies,
  quote      char(3) NOT NULL REFERENCES market.currencies,
  rate_date  date    NOT NULL,
  rate       numeric(20,10) NOT NULL CHECK (rate > 0),
  source     text    NOT NULL,              -- 'ECB'
  PRIMARY KEY (base, quote, rate_date)
);

CREATE TABLE market.policy_rates (     -- BI rate, diisi manual/skrip
  key            text NOT NULL,     -- 'BI_RATE'
  effective_date date NOT NULL,
  rate_pct       numeric(7,4) NOT NULL,
  source_url     text NOT NULL,
  PRIMARY KEY (key, effective_date)
);

CREATE TABLE market.news_items (
  id           bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  source       text NOT NULL,
  url          text NOT NULL UNIQUE,
  title        text NOT NULL,
  snippet      text,               -- hanya cuplikan dari RSS, bukan isi artikel
  published_at timestamptz NOT NULL,
  tags         text[] NOT NULL DEFAULT '{}',   -- 'bi_rate','rupiah','kpr',...
  fetched_at   timestamptz NOT NULL DEFAULT now()
);

-- View publik: market.v_latest_rates(base, quote, rate_date, rate) = kurs terakhir per pasangan

-- ========== profile: pengaturan user ==========
CREATE TABLE profile.user_settings (
  user_id         uuid PRIMARY KEY,         -- = auth.user.id
  locale          text NOT NULL DEFAULT 'id' CHECK (locale IN ('id','en')),
  base_currency   char(3) NOT NULL DEFAULT 'IDR' REFERENCES market.currencies,
  ai_consent_at   timestamptz,              -- NULL = belum setuju, AI terkunci
  is_demo         boolean NOT NULL DEFAULT false
);

-- ========== ledger: buku 1 (jurnal) + buku 2 (amplop), satu penulis ==========
CREATE TYPE ledger.account_type AS ENUM ('asset','liability','income','expense','equity');

CREATE TABLE ledger.accounts (
  id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id     uuid NOT NULL,
  name        text NOT NULL,
  type        ledger.account_type NOT NULL,
  subtype     text NOT NULL,   -- bank, ewallet, mutual_fund, gold, jht, property,
                               -- credit_card, paylater, kta, mortgage, installment,
                               -- salary, thr, food, rent, ... (kategori = akun income/expense)
  currency    char(3) NOT NULL REFERENCES market.currencies,
  on_budget   boolean NOT NULL DEFAULT false,
  archived_at timestamptz,
  created_at  timestamptz NOT NULL DEFAULT now(),
  UNIQUE (id, currency),                    -- target FK komposit dari postings
  CHECK (NOT on_budget OR (type = 'asset' AND currency = 'IDR'))  -- MVP: on-budget hanya IDR
);

CREATE TYPE ledger.entry_kind AS ENUM ('normal','reversal','fx_conversion','valuation','opening');

CREATE TABLE ledger.journal_entries (
  id               uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id          uuid NOT NULL,
  entry_date       date NOT NULL,
  description      text NOT NULL,
  kind             ledger.entry_kind NOT NULL DEFAULT 'normal',
  reverses_id      uuid UNIQUE REFERENCES ledger.journal_entries,  -- satu jurnal hanya bisa dibalik sekali
  idempotency_key  text,
  created_at       timestamptz NOT NULL DEFAULT now(),
  UNIQUE (user_id, idempotency_key)
);

CREATE TABLE ledger.postings (
  id          bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  entry_id    uuid NOT NULL REFERENCES ledger.journal_entries,
  account_id  uuid NOT NULL,
  currency    char(3) NOT NULL,
  amount      numeric(19,4) NOT NULL CHECK (amount <> 0),   -- + debit, − kredit
  FOREIGN KEY (account_id, currency) REFERENCES ledger.accounts (id, currency)  -- mata uang harus cocok dengan akun
);
CREATE INDEX ON ledger.postings (account_id, entry_id);

-- Invarian 1: tiap jurnal seimbang PER MATA UANG, dicek saat COMMIT
-- +goose StatementBegin
CREATE FUNCTION ledger.check_entry_balanced() RETURNS trigger AS $$
BEGIN
  IF EXISTS (
    SELECT 1 FROM ledger.postings WHERE entry_id = NEW.entry_id
    GROUP BY currency HAVING sum(amount) <> 0
  ) THEN
    RAISE EXCEPTION 'journal entry % tidak seimbang', NEW.entry_id
      USING ERRCODE = 'P0001', HINT = 'ENTRY_UNBALANCED';
  END IF;
  RETURN NULL;
END $$ LANGUAGE plpgsql;
-- +goose StatementEnd

CREATE CONSTRAINT TRIGGER postings_balanced
  AFTER INSERT ON ledger.postings DEFERRABLE INITIALLY DEFERRED
  FOR EACH ROW EXECUTE FUNCTION ledger.check_entry_balanced();

-- Append-only: ledger tidak pernah di-UPDATE/DELETE (koreksi = jurnal balik)
-- +goose StatementBegin
CREATE FUNCTION ledger.forbid_mutation() RETURNS trigger AS $$
BEGIN RAISE EXCEPTION 'ledger bersifat append-only'; END $$ LANGUAGE plpgsql;
-- +goose StatementEnd
CREATE TRIGGER journal_immutable BEFORE UPDATE OR DELETE ON ledger.journal_entries
  FOR EACH ROW EXECUTE FUNCTION ledger.forbid_mutation();
CREATE TRIGGER postings_immutable BEFORE UPDATE OR DELETE ON ledger.postings
  FOR EACH ROW EXECUTE FUNCTION ledger.forbid_mutation();

CREATE TYPE ledger.envelope_kind AS ENUM ('pool','unassigned','spending','goal');
-- pool = cermin uang riil di rekening on-budget (saldonya NEGATIF dari total rekening)

CREATE TABLE ledger.envelopes (
  id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id     uuid NOT NULL,
  name        text NOT NULL,
  kind        ledger.envelope_kind NOT NULL,
  rollover    text NOT NULL DEFAULT 'carry' CHECK (rollover IN ('carry','reset')),
  sort_order  int NOT NULL DEFAULT 0,
  archived_at timestamptz
);
CREATE UNIQUE INDEX one_pool_per_user ON ledger.envelopes (user_id) WHERE kind = 'pool';
CREATE UNIQUE INDEX one_unassigned_per_user ON ledger.envelopes (user_id) WHERE kind = 'unassigned';

CREATE TABLE ledger.allocation_entries (
  id               uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id          uuid NOT NULL,
  entry_date       date NOT NULL,
  source           text NOT NULL CHECK (source IN ('mirror','rule','manual','rollover')),
  journal_entry_id uuid REFERENCES ledger.journal_entries,   -- untuk source = 'mirror'
  idempotency_key  text,
  created_at       timestamptz NOT NULL DEFAULT now(),
  UNIQUE (user_id, idempotency_key)
);

CREATE TABLE ledger.allocation_postings (
  id          bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  entry_id    uuid NOT NULL REFERENCES ledger.allocation_entries,
  envelope_id uuid NOT NULL REFERENCES ledger.envelopes,
  amount      numeric(19,4) NOT NULL CHECK (amount <> 0)   -- selalu IDR
);
-- + constraint trigger yang sama: tiap allocation_entry berjumlah 0.
-- + trigger append-only yang sama.

-- Invarian 2 (lintas buku), dicek di akhir transaksi yang menyentuh rekening on-budget:
--   Σ saldo envelope (kecuali pool) = −saldo pool = Σ saldo akun on_budget
-- Diterapkan sebagai deferred constraint trigger per user (skala demo kecil);
-- juga dicek property test + endpoint /v1/health/invariants.

-- View publik (antarmuka baca untuk modul lain, mis. reports)
-- ledger.v_account_balances(user_id, account_id, type, currency, on_budget, balance)
-- ledger.v_envelope_balances(user_id, envelope_id, kind, balance)

-- ========== credit: limit & cicilan ==========
CREATE TABLE credit.credit_terms (            -- hanya untuk akun liability yang punya limit
  account_id      uuid PRIMARY KEY REFERENCES ledger.accounts ON DELETE CASCADE,
  credit_limit    numeric(19,4) NOT NULL CHECK (credit_limit >= 0),
  statement_day   smallint CHECK (statement_day BETWEEN 1 AND 31),
  due_day         smallint CHECK (due_day BETWEEN 1 AND 31),
  monthly_rate    numeric(7,4)              -- mis. 1.7500 (%/bulan)
);

CREATE TABLE credit.installments (            -- cicilan (termasuk 0%) & KTA/KPR
  id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  account_id      uuid NOT NULL REFERENCES ledger.accounts,
  description     text NOT NULL,
  principal       numeric(19,4) NOT NULL,
  monthly_amount  numeric(19,4) NOT NULL,
  tenor_months    smallint NOT NULL,
  start_month     date NOT NULL,            -- tanggal 1 bulan pertama
  rate_schedule   jsonb                     -- KPR: [{from_month, annual_rate, type:'fixed'|'floating'}]
);

-- View publik: credit.v_active_installments(user_id, account_id, monthly_amount, months_left)

-- ========== budget: rencana bulanan & aturan gajian ==========
CREATE TABLE budget.envelope_budgets (
  envelope_id uuid NOT NULL REFERENCES ledger.envelopes,
  month       date NOT NULL CHECK (extract(day FROM month) = 1),
  budgeted    numeric(19,4) NOT NULL,
  PRIMARY KEY (envelope_id, month)
);

CREATE TABLE budget.rules (
  id            uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id       uuid NOT NULL,
  name          text NOT NULL,
  trigger_type  text NOT NULL CHECK (trigger_type IN ('income_posted','month_start')),
  trigger_cfg   jsonb NOT NULL,   -- mis. {"income_account_id": "..."}
  actions       jsonb NOT NULL,   -- [{"type":"allocate_pct","envelope_id":"...","pct":"20"}], divalidasi JSON Schema
  enabled       boolean NOT NULL DEFAULT true,
  schema_version smallint NOT NULL DEFAULT 1
);

CREATE TABLE budget.rule_runs (
  id           uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  rule_id      uuid NOT NULL REFERENCES budget.rules,
  trigger_ref  text NOT NULL,     -- id jurnal gaji, atau '2026-12' untuk month_start
  allocation_entry_id uuid REFERENCES ledger.allocation_entries,  -- hasil alokasi (NULL kalau skipped/failed)
  status       text NOT NULL CHECK (status IN ('posted','skipped','failed')),
  result       jsonb NOT NULL,    -- alokasi per envelope, alasan skip
  created_at   timestamptz NOT NULL DEFAULT now(),
  UNIQUE (rule_id, trigger_ref)   -- exactly-once
);

-- ========== goals: tujuan keuangan ==========
CREATE TABLE goals.goals (
  envelope_id   uuid PRIMARY KEY REFERENCES ledger.envelopes,
  target_amount numeric(19,4) NOT NULL CHECK (target_amount > 0),
  target_date   date,
  priority      smallint NOT NULL DEFAULT 0
);

-- ========== sim: skenario tersimpan ==========
CREATE TABLE sim.scenarios (
  id             uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id        uuid NOT NULL,
  name           text NOT NULL,
  params         jsonb NOT NULL,  -- slider: saving, return, inflation, horizon
  events         jsonb NOT NULL,  -- [{"type":"kpr",...},{"type":"market_dip",...}]
  schema_version smallint NOT NULL DEFAULT 1,
  updated_at     timestamptz NOT NULL DEFAULT now()
);

-- ========== aiquota: pemakaian AI ==========
CREATE TABLE aiquota.ai_usage_daily (
  user_id   uuid NOT NULL,
  day       date NOT NULL,
  messages  int NOT NULL DEFAULT 0,
  tokens_in int NOT NULL DEFAULT 0,
  tokens_out int NOT NULL DEFAULT 0,
  cost_usd  numeric(10,6) NOT NULL DEFAULT 0,
  PRIMARY KEY (user_id, day)
);
-- Isi percakapan TIDAK disimpan di MVP (privasi + biaya). Ingatan AI = P2.

-- ========== api: idempotency request HTTP ==========
CREATE TABLE api.idempotency_keys (
  user_id      uuid NOT NULL,
  key          text NOT NULL,
  request_hash text NOT NULL,
  response     jsonb NOT NULL,
  status_code  smallint NOT NULL,
  created_at   timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (user_id, key)
);

-- ========== ledger: aturan buku alokasi (buku 2) ==========
-- +goose StatementBegin
CREATE FUNCTION ledger.check_allocation_balanced() RETURNS trigger AS $$
BEGIN
  IF EXISTS (
    SELECT 1 FROM ledger.allocation_postings WHERE entry_id = NEW.entry_id
    HAVING sum(amount) <> 0
  ) THEN
    RAISE EXCEPTION 'allocation entry % tidak seimbang', NEW.entry_id
      USING ERRCODE = 'P0001', HINT = 'ENTRY_UNBALANCED';
  END IF;
  RETURN NULL;
END $$ LANGUAGE plpgsql;
-- +goose StatementEnd

CREATE CONSTRAINT TRIGGER allocation_postings_balanced
  AFTER INSERT ON ledger.allocation_postings DEFERRABLE INITIALLY DEFERRED
  FOR EACH ROW EXECUTE FUNCTION ledger.check_allocation_balanced();
CREATE TRIGGER allocation_entries_immutable BEFORE UPDATE OR DELETE ON ledger.allocation_entries
  FOR EACH ROW EXECUTE FUNCTION ledger.forbid_mutation();
CREATE TRIGGER allocation_postings_immutable BEFORE UPDATE OR DELETE ON ledger.allocation_postings
  FOR EACH ROW EXECUTE FUNCTION ledger.forbid_mutation();

-- ========== ledger: invarian 2 (lintas buku) ==========
-- Σ saldo amplop (kecuali pool) = −saldo pool = Σ saldo akun on_budget.
-- Dicek saat COMMIT untuk setiap user yang bukunya disentuh transaksi itu.
-- +goose StatementBegin
CREATE FUNCTION ledger.check_books_consistent(p_user uuid) RETURNS void AS $$
DECLARE
  v_envelopes numeric; v_pool numeric; v_on_budget numeric;
BEGIN
  SELECT coalesce(sum(ap.amount) FILTER (WHERE e.kind <> 'pool'), 0),
         coalesce(sum(ap.amount) FILTER (WHERE e.kind = 'pool'), 0)
    INTO v_envelopes, v_pool
    FROM ledger.allocation_postings ap JOIN ledger.envelopes e ON e.id = ap.envelope_id
   WHERE e.user_id = p_user;
  SELECT coalesce(sum(p.amount), 0) INTO v_on_budget
    FROM ledger.postings p JOIN ledger.accounts a ON a.id = p.account_id
   WHERE a.user_id = p_user AND a.on_budget;
  IF v_envelopes <> -v_pool OR -v_pool <> v_on_budget THEN
    RAISE EXCEPTION 'buku jurnal dan buku amplop user % tidak cocok (amplop %, pool %, on-budget %)',
      p_user, v_envelopes, v_pool, v_on_budget
      USING ERRCODE = 'P0001', HINT = 'BOOKS_INCONSISTENT';
  END IF;
END $$ LANGUAGE plpgsql;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION ledger.trg_books_from_posting() RETURNS trigger AS $$
DECLARE v_user uuid;
BEGIN
  SELECT user_id INTO v_user FROM ledger.accounts WHERE id = NEW.account_id AND on_budget;
  IF v_user IS NOT NULL THEN PERFORM ledger.check_books_consistent(v_user); END IF;
  RETURN NULL;
END $$ LANGUAGE plpgsql;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION ledger.trg_books_from_allocation() RETURNS trigger AS $$
DECLARE v_user uuid;
BEGIN
  SELECT user_id INTO v_user FROM ledger.envelopes WHERE id = NEW.envelope_id;
  PERFORM ledger.check_books_consistent(v_user);
  RETURN NULL;
END $$ LANGUAGE plpgsql;
-- +goose StatementEnd

CREATE CONSTRAINT TRIGGER postings_books_consistent
  AFTER INSERT ON ledger.postings DEFERRABLE INITIALLY DEFERRED
  FOR EACH ROW EXECUTE FUNCTION ledger.trg_books_from_posting();
CREATE CONSTRAINT TRIGGER allocation_books_consistent
  AFTER INSERT ON ledger.allocation_postings DEFERRABLE INITIALLY DEFERRED
  FOR EACH ROW EXECUTE FUNCTION ledger.trg_books_from_allocation();

-- ========== view publik (antarmuka baca untuk modul lain) ==========
CREATE VIEW market.v_latest_rates AS
SELECT DISTINCT ON (base, quote) base, quote, rate_date, rate
  FROM market.fx_rates ORDER BY base, quote, rate_date DESC;

CREATE VIEW ledger.v_account_balances AS
SELECT a.user_id, a.id AS account_id, a.type, a.currency, a.on_budget,
       coalesce(sum(p.amount), 0)::numeric(19,4) AS balance
  FROM ledger.accounts a LEFT JOIN ledger.postings p ON p.account_id = a.id
 WHERE a.archived_at IS NULL
 GROUP BY a.id;

CREATE VIEW ledger.v_envelope_balances AS
SELECT e.user_id, e.id AS envelope_id, e.kind,
       coalesce(sum(ap.amount), 0)::numeric(19,4) AS balance
  FROM ledger.envelopes e LEFT JOIN ledger.allocation_postings ap ON ap.envelope_id = e.id
 WHERE e.archived_at IS NULL
 GROUP BY e.id;

CREATE VIEW credit.v_active_installments AS
SELECT a.user_id, i.account_id, i.monthly_amount,
       greatest(0, i.tenor_months - ((extract(year FROM age(date_trunc('month', current_date), i.start_month)) * 12
                                     + extract(month FROM age(date_trunc('month', current_date), i.start_month)))::int)) AS months_left
  FROM credit.installments i JOIN ledger.accounts a ON a.id = i.account_id;

-- Mata uang yang didukung MVP
INSERT INTO market.currencies (code, minor_unit, display_decimals) VALUES ('IDR', 2, 0), ('USD', 2, 2);

-- +goose Down
DROP SCHEMA api, aiquota, sim, goals, budget, credit, ledger, profile, market CASCADE;
