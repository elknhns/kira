-- 00009_privacy.sql: ekspor & hapus semua data satu user (UU PDP, PLAN §11 M13, TD §14).
--
-- Hapus akun adalah satu-satunya pengecualian aturan append-only ledger. Pengecualiannya sempit:
-- privacy.purge_user memasang `kira.purge_user` (SET LOCAL, hanya untuk transaksi ini), dan trigger
-- ledger hanya mengizinkan DELETE baris milik user itu. UPDATE tetap ditolak, dan DELETE di luar
-- purge tetap ditolak. Ini pagar terhadap salah kode, bukan batas keamanan: role aplikasi pemilik
-- tabel tetap bisa mematikan trigger.
--
-- Schema privacy sengaja melintasi batas modul (TD §4.0) karena hapus akun harus atomik. Modul
-- lain tidak memanggilnya; hanya modul Go `privacy`.

-- +goose Up
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION ledger.forbid_mutation() RETURNS trigger AS $$
DECLARE
  v_purge text := coalesce(current_setting('kira.purge_user', true), '');
  v_owner uuid;
BEGIN
  IF TG_OP = 'DELETE' AND v_purge <> '' THEN
    -- Cabang terpisah: OLD.user_id hanya ada di tabel entri, bukan di tabel posting.
    IF TG_TABLE_NAME IN ('journal_entries', 'allocation_entries') THEN
      v_owner := OLD.user_id;
    ELSIF TG_TABLE_NAME = 'postings' THEN
      SELECT user_id INTO v_owner FROM ledger.journal_entries WHERE id = OLD.entry_id;
    ELSIF TG_TABLE_NAME = 'allocation_postings' THEN
      SELECT user_id INTO v_owner FROM ledger.allocation_entries WHERE id = OLD.entry_id;
    END IF;
    IF v_owner::text = v_purge THEN
      RETURN OLD;
    END IF;
  END IF;
  RAISE EXCEPTION 'ledger bersifat append-only';
END $$ LANGUAGE plpgsql;
-- +goose StatementEnd

CREATE SCHEMA privacy;

-- Semua data user dalam satu dokumen JSON. Nominal & kurs sebagai string (aturan uang: tidak
-- pernah angka JSON). Rahasia login (hash password, token OAuth, kunci passkey) tidak ikut.
-- +goose StatementBegin
CREATE FUNCTION privacy.export_user(p_user uuid) RETURNS jsonb AS $$
SELECT jsonb_build_object(
  'format', 'kira-export',
  'version', 1,
  'exported_at', now(),
  'user', (SELECT jsonb_build_object('id', u.id, 'name', u.name, 'email', u.email,
                                     'email_verified', u."emailVerified", 'created_at', u."createdAt")
             FROM auth."user" u WHERE u.id = p_user),
  'sign_in_methods', coalesce((SELECT jsonb_agg(a."providerId" ORDER BY a."providerId")
                                 FROM auth.account a WHERE a."userId" = p_user), '[]'),
  'passkeys', coalesce((SELECT jsonb_agg(jsonb_build_object('name', k.name, 'device_type', k."deviceType",
                                                            'created_at', k."createdAt") ORDER BY k."createdAt")
                          FROM auth.passkey k WHERE k."userId" = p_user), '[]'),
  'settings', (SELECT jsonb_build_object('locale', s.locale, 'base_currency', s.base_currency,
                                         'payday_day', s.payday_day, 'expected_income', s.expected_income::text,
                                         'ai_consent_at', s.ai_consent_at, 'onboarded_at', s.onboarded_at)
                 FROM profile.user_settings s WHERE s.user_id = p_user),
  'accounts', coalesce((SELECT jsonb_agg(jsonb_build_object(
                          'id', a.id, 'name', a.name, 'type', a.type, 'subtype', a.subtype, 'currency', a.currency,
                          'on_budget', a.on_budget, 'archived_at', a.archived_at, 'created_at', a.created_at,
                          'credit_terms', (SELECT jsonb_build_object('credit_limit', t.credit_limit::text,
                                             'statement_day', t.statement_day, 'due_day', t.due_day,
                                             'monthly_rate_pct', t.monthly_rate::text)
                                             FROM credit.credit_terms t WHERE t.account_id = a.id),
                          'installments', coalesce((SELECT jsonb_agg(jsonb_build_object(
                                             'id', i.id, 'description', i.description, 'principal', i.principal::text,
                                             'monthly_amount', i.monthly_amount::text, 'tenor_months', i.tenor_months,
                                             'start_month', i.start_month, 'rate_schedule', i.rate_schedule) ORDER BY i.start_month)
                                             FROM credit.installments i WHERE i.account_id = a.id), '[]')
                        ) ORDER BY a.created_at, a.name)
                          FROM ledger.accounts a WHERE a.user_id = p_user), '[]'),
  'journal_entries', coalesce((SELECT jsonb_agg(jsonb_build_object(
                          'id', e.id, 'date', e.entry_date, 'description', e.description, 'kind', e.kind,
                          'reverses_id', e.reverses_id, 'created_at', e.created_at,
                          'postings', (SELECT jsonb_agg(jsonb_build_object('account_id', p.account_id,
                                         'currency', p.currency, 'amount', p.amount::text) ORDER BY p.id)
                                         FROM ledger.postings p WHERE p.entry_id = e.id)
                        ) ORDER BY e.entry_date, e.created_at)
                          FROM ledger.journal_entries e WHERE e.user_id = p_user), '[]'),
  'envelopes', coalesce((SELECT jsonb_agg(jsonb_build_object(
                          'id', v.id, 'name', v.name, 'kind', v.kind, 'rollover', v.rollover,
                          'sort_order', v.sort_order, 'archived_at', v.archived_at,
                          'goal', (SELECT jsonb_build_object('target_amount', g.target_amount::text,
                                     'target_date', g.target_date, 'priority', g.priority)
                                     FROM goals.goals g WHERE g.envelope_id = v.id),
                          'monthly_budgets', coalesce((SELECT jsonb_agg(jsonb_build_object(
                                     'month', b.month, 'budgeted', b.budgeted::text) ORDER BY b.month)
                                     FROM budget.envelope_budgets b WHERE b.envelope_id = v.id), '[]')
                        ) ORDER BY v.sort_order, v.name)
                          FROM ledger.envelopes v WHERE v.user_id = p_user), '[]'),
  'allocation_entries', coalesce((SELECT jsonb_agg(jsonb_build_object(
                          'id', e.id, 'date', e.entry_date, 'source', e.source,
                          'journal_entry_id', e.journal_entry_id, 'created_at', e.created_at,
                          'postings', (SELECT jsonb_agg(jsonb_build_object('envelope_id', p.envelope_id,
                                         'amount', p.amount::text) ORDER BY p.id)
                                         FROM ledger.allocation_postings p WHERE p.entry_id = e.id)
                        ) ORDER BY e.entry_date, e.created_at)
                          FROM ledger.allocation_entries e WHERE e.user_id = p_user), '[]'),
  'rules', coalesce((SELECT jsonb_agg(jsonb_build_object(
                          'id', r.id, 'name', r.name, 'trigger_type', r.trigger_type, 'trigger_cfg', r.trigger_cfg,
                          'actions', r.actions, 'enabled', r.enabled,
                          'runs', coalesce((SELECT jsonb_agg(jsonb_build_object(
                                     'id', x.id, 'trigger_ref', x.trigger_ref, 'attempt', x.attempt, 'status', x.status,
                                     'allocation_entry_id', x.allocation_entry_id, 'result', x.result,
                                     'created_at', x.created_at, 'reverted_at', x.reverted_at) ORDER BY x.created_at)
                                     FROM budget.rule_runs x WHERE x.rule_id = r.id), '[]')
                        ) ORDER BY r.name)
                          FROM budget.rules r WHERE r.user_id = p_user), '[]'),
  'scenarios', coalesce((SELECT jsonb_agg(jsonb_build_object(
                          'id', s.id, 'name', s.name, 'params', s.params, 'events', s.events,
                          'updated_at', s.updated_at) ORDER BY s.updated_at)
                          FROM sim.scenarios s WHERE s.user_id = p_user), '[]'),
  'import_profiles', coalesce((SELECT jsonb_agg(jsonb_build_object(
                          'account_id', c.account_id, 'mapping', c.mapping, 'updated_at', c.updated_at) ORDER BY c.updated_at)
                          FROM importer.csv_profiles c WHERE c.user_id = p_user), '[]'),
  'ai_usage', coalesce((SELECT jsonb_agg(jsonb_build_object(
                          'day', q.day, 'messages', q.messages, 'tokens_in', q.tokens_in,
                          'tokens_out', q.tokens_out, 'cost_usd', q.cost_usd::text) ORDER BY q.day)
                          FROM (SELECT day, sum(messages) AS messages, sum(tokens_in) AS tokens_in,
                                       sum(tokens_out) AS tokens_out, sum(cost_usd) AS cost_usd
                                  FROM aiquota.ai_usage_daily WHERE user_id = p_user GROUP BY day) q), '[]')
);
$$ LANGUAGE sql STABLE;
-- +goose StatementEnd

-- Hapus semua data user, termasuk login-nya, dalam satu transaksi (dipanggil dalam satu statement).
-- Urutan mengikuti arah FK: anak dulu, lalu induk. Tabel baru yang punya user_id wajib ditambahkan
-- di sini; privacy_test memeriksa semua kolom user_id di database supaya yang terlewat ketahuan.
-- +goose StatementBegin
CREATE FUNCTION privacy.purge_user(p_user uuid) RETURNS void AS $$
DECLARE v_email text;
BEGIN
  SELECT email INTO v_email FROM auth."user" WHERE id = p_user;
  PERFORM set_config('kira.purge_user', p_user::text, true);

  DELETE FROM budget.rule_runs WHERE rule_id IN (SELECT id FROM budget.rules WHERE user_id = p_user);
  DELETE FROM budget.rules WHERE user_id = p_user;
  DELETE FROM budget.envelope_budgets WHERE envelope_id IN (SELECT id FROM ledger.envelopes WHERE user_id = p_user);
  DELETE FROM goals.goals WHERE envelope_id IN (SELECT id FROM ledger.envelopes WHERE user_id = p_user);

  DELETE FROM ledger.allocation_postings WHERE entry_id IN (SELECT id FROM ledger.allocation_entries WHERE user_id = p_user);
  DELETE FROM ledger.allocation_entries WHERE user_id = p_user;
  DELETE FROM ledger.envelopes WHERE user_id = p_user;
  DELETE FROM ledger.postings WHERE entry_id IN (SELECT id FROM ledger.journal_entries WHERE user_id = p_user);
  DELETE FROM ledger.journal_entries WHERE user_id = p_user;

  DELETE FROM credit.installments WHERE account_id IN (SELECT id FROM ledger.accounts WHERE user_id = p_user);
  DELETE FROM credit.credit_terms WHERE account_id IN (SELECT id FROM ledger.accounts WHERE user_id = p_user);
  DELETE FROM ledger.accounts WHERE user_id = p_user;

  DELETE FROM importer.csv_profiles WHERE user_id = p_user;
  DELETE FROM sim.scenarios WHERE user_id = p_user;
  DELETE FROM api.idempotency_keys WHERE user_id = p_user;
  DELETE FROM profile.user_settings WHERE user_id = p_user;

  -- Pemakaian AI dianonimkan, bukan dihapus: batas global (budget bulanan, total pesan harian)
  -- menjumlahkan semua baris, jadi menghapusnya membuat sistem "lupa" biaya yang sudah keluar.
  -- Baris dilebur ke user nol dengan client kosong (hash IP ber-salt masih pseudonim). Tidak ada
  -- user yang login dengan id nol, jadi baris ini tidak pernah kena batas per client siapa pun.
  -- Kolom angka baru di ai_usage_daily WAJIB ditambahkan di sini; privacy_test membandingkan
  -- jumlah setiap kolom angka sebelum & sesudah purge.
  INSERT INTO aiquota.ai_usage_daily AS u
         (user_id, day, client, messages, tokens_in, tokens_out, cost_usd,
          answers, flagged, latency_ms_sum, latency_ms_max)
  SELECT '00000000-0000-0000-0000-000000000000', day, '', sum(messages), sum(tokens_in), sum(tokens_out),
         sum(cost_usd), sum(answers), sum(flagged), sum(latency_ms_sum), max(latency_ms_max)
    FROM aiquota.ai_usage_daily WHERE user_id = p_user GROUP BY day
  ON CONFLICT (user_id, day, client) DO UPDATE
     SET messages = u.messages + EXCLUDED.messages,
         tokens_in = u.tokens_in + EXCLUDED.tokens_in,
         tokens_out = u.tokens_out + EXCLUDED.tokens_out,
         cost_usd = u.cost_usd + EXCLUDED.cost_usd,
         answers = u.answers + EXCLUDED.answers,
         flagged = u.flagged + EXCLUDED.flagged,
         latency_ms_sum = u.latency_ms_sum + EXCLUDED.latency_ms_sum,
         latency_ms_max = greatest(u.latency_ms_max, EXCLUDED.latency_ms_max);
  DELETE FROM aiquota.ai_usage_daily WHERE user_id = p_user;

  -- Undangan tetap tercatat terpakai (metrik undangan → user), tanpa email. used_by sudah
  -- jadi NULL lewat FK saat auth.user dihapus. used_email tidak boleh NULL selama used_at terisi.
  UPDATE auth.invite SET used_email = '(dihapus)' WHERE used_by = p_user OR used_email = v_email;

  DELETE FROM auth.verification WHERE identifier = v_email;
  DELETE FROM auth."user" WHERE id = p_user;  -- session, account, passkey ikut lewat ON DELETE CASCADE

  PERFORM set_config('kira.purge_user', '', true);
END $$ LANGUAGE plpgsql;
-- +goose StatementEnd

-- +goose Down
DROP SCHEMA privacy CASCADE;
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION ledger.forbid_mutation() RETURNS trigger AS $$
BEGIN RAISE EXCEPTION 'ledger bersifat append-only'; END $$ LANGUAGE plpgsql;
-- +goose StatementEnd
