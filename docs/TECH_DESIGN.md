# Kira — Tech Design (v1.1)

> Pasangan dari [PLAN.md](PLAN.md) (requirements v4.4). PLAN.md menjawab **apa & kenapa**; dokumen ini menjawab **bagaimana**.
> **Prototype interaktif (mobile):** https://claude.ai/artifact/MFG2SCbtm7dyvfwJENkHSe, berisi 5 layar (Beranda, Akun & Utang, Simulasi, Anggaran, Asisten AI) yang bisa diklik.
> Versi library tidak dikunci di sini: pakai **versi stabil terbaru saat setup minggu 1**, lalu kunci di lockfile (`pnpm-lock.yaml`, `go.sum`).

## Daftar isi
1. [Arsitektur](#1-arsitektur)
2. [Struktur repo & peta modul](#2-struktur-repo)
3. [Library & tools](#3-library--tools)
4. [Desain database](#4-desain-database)
5. [Aturan uang & presisi](#5-aturan-uang--presisi)
6. [Desain API](#6-desain-api)
7. [Engine simulasi (Go → WASM)](#7-engine-simulasi-go--wasm)
8. [Asisten AI](#8-asisten-ai)
9. [Arsitektur frontend](#9-arsitektur-frontend)
10. [User flow](#10-user-flow)
11. [UI: layar & design token](#11-ui-layar--design-token)
12. [Job terjadwal](#12-job-terjadwal)
13. [Strategi testing](#13-strategi-testing)
14. [Keamanan & privasi](#14-keamanan--privasi)
15. [Observability](#15-observability)
16. [ADR yang akan ditulis](#16-adr-yang-akan-ditulis)
17. [Risiko & pertanyaan terbuka](#17-risiko--pertanyaan-terbuka)

---

## 1. Arsitektur

```mermaid
flowchart LR
  subgraph Browser["Browser (HP / desktop)"]
    UI["Next.js UI<br/>(React, id/en)"]
    W["Web Worker<br/>engine.wasm"]
    UI <-- "postMessage (Comlink)" --> W
  end

  subgraph Vercel["Vercel (1 project)"]
    NX["Next.js server<br/>RSC + route /api/chat<br/>+ Better Auth"]
    GO["Go API (chi)<br/>Vercel Function, runtime Go"]
    SCH["Vercel Schedules<br/>kurs · RSS"]
  end

  DB[("Postgres (Neon)")]
  GW["AI Gateway → Claude"]
  ECB["ECB rates"]
  RSS["RSS media"]

  UI -- "REST (client OpenAPI)" --> GO
  UI -- "chat stream" --> NX
  NX -- "tool calls (REST + JWT)" --> GO
  NX -- "LLM" --> GW
  NX -- "session" --> DB
  GO --> DB
  SCH --> GO
  GO -- fetch --> ECB
  GO -- fetch --> RSS
```

**Prinsip:**
- **Go API adalah satu-satunya sumber kebenaran** untuk data & hitungan uang. Next.js tidak pernah menulis ke tabel ledger.
- **Satu engine, tiga pemakai:** slider (WASM di browser), tool AI (native di Go API), dan skenario tersimpan (native). Kode Go yang sama, dijaga test paritas.
- **AI hanya orkestrator:** LLM memilih tool dan menulis penjelasan; angka selalu dari tool.
- **Semua di free tier** kecuali LLM (lihat PLAN.md §7).

**Hosting & portabilitas:**
- **Region:** Vercel Functions dan Neon sama-sama di **Singapura** (Vercel `sin1`, Neon AWS `ap-southeast-1`). Kalau berbeda region, setiap query menyeberang benua.
- **Koneksi DB dari serverless:** pakai **endpoint pooled** Neon + pool `pgx` kecil per instance (mis. `MaxConns` 2–4).
- **API Go portabel:** router chi diekspos sebagai `http.Handler` standar; adapter Vercel hanya satu file tipis (`api/index.go`). Ada **Dockerfile** sejak minggu 1, sehingga API yang sama bisa jalan sebagai container di **Fly.io** atau **Railway** tanpa ubah kode, kalau kelak butuh proses jangka panjang (WebSocket, job berat) atau keluar dari syarat non-komersial Vercel Hobby.

**Alur auth (M9):** Better Auth di Next.js mengelola login/session (tabel di schema `auth`: email+password, Google, passkey). Setiap panggilan server Next.js → Go membawa **JWT EdDSA berumur 5 menit** (plugin JWT Better Auth, `iss=kira-web`, `aud=kira-api`) yang ditandatangani di server; browser tidak pernah memegangnya. Go (`internal/auth`) membaca **kunci publik dari view `auth.v_jwks`** di database yang sama, bukan dari endpoint JWKS HTTP: service Go privat di Vercel tidak bisa memanggil balik web, dan satu baca DB yang di-cache lebih sederhana. `kid` yang belum dikenal memicu baca ulang (rotasi kunci), paling sering sekali per 30 detik. Pengunjung tanpa sesi tetap mendapat token dengan `sub` = user demo (Raka), jadi demo tanpa daftar tetap jalan; Go menolak tulis untuk user itu. Go tidak menyimpan session sendiri.

**Beta tertutup:** user baru (email maupun Google) wajib membawa kode undangan sekali pakai (`auth.invite`, dibuat dengan `task invite`). Kode dicek dulu oleh server action (cookie httpOnly `kira_invite`), lalu dipakai **atomik** di hook `user.create.before` Better Auth, satu-satunya titik yang dilewati semua jalur pendaftaran, termasuk callback OAuth. Passkey hanya untuk masuk: ditambahkan setelah akun ada.

---

## 2. Struktur repo

Monorepo; `pnpm` workspace untuk TypeScript dan `go.work` untuk Go.

```
kira/
├─ apps/
│  └─ web/                 # Next.js (App Router), UI + /api/chat + auth
│     ├─ app/[locale]/     # id | en
│     ├─ components/ui/    # primitives (shadcn + MoneyInput, DateField)
│     ├─ components/charts/ # visx + tabel alternatif a11y
│     ├─ features/         # ledger, budget, goals, sim, kira, home (lihat §2.2)
│     ├─ lib/              # api, money, engine (Web Worker + Comlink)
│     ├─ messages/         # id.json, en.json (next-intl)
│     └─ ai/               # tools, system prompt, evals
├─ services/
│  └─ api/                 # Go API (chi)
│     ├─ internal/         # 1 folder = 1 deep module (lihat §2.2)
│     │  ├─ ledger/  budget/  goals/  credit/
│     │  ├─ reports/  sim/  market/  profile/  aiquota/
│     │  ├─ httpapi/       # handler tipis: decode → modul → encode
│     │  └─ platform/      # DB, tx, config, clock, logger
│     ├─ db/migrations/    # goose
│     ├─ db/queries/       # SQL untuk sqlc, 1 folder per modul (ledger/, budget/, ...)
│     └─ cmd/seed/         # seed persona Raka
├─ packages/
│  ├─ engine/              # Go murni: proyeksi + Monte Carlo + aturan
│  │  └─ cmd/wasm/         # entry point WASM (TinyGo)
│  ├─ api-spec/            # openapi.yaml (sumber kontrak)
│  └─ api-client/          # TS client hasil generate
├─ docs/                   # PLAN.md, TECH_DESIGN.md, GLOSSARY.md, adr/, TESTING.md
├─ AGENTS.md               # peta repo singkat untuk agen AI (CLAUDE.md menunjuk ke sini)
├─ .github/workflows/      # CI
├─ go.work
├─ pnpm-workspace.yaml
└─ Taskfile.yml            # perintah lintas bahasa (gen, test, dev)
```

**Aturan batas import (dicek CI):** `packages/engine` tidak boleh import `database/sql`, `net/*`, `os` (kecuali test), atau `shopspring/decimal`. Modul di `services/api/internal/*` hanya boleh saling memanggil lewat antarmuka publiknya; `httpapi` tidak boleh import kode sqlc. Pengecekannya pakai `go list -deps` + skrip kecil.

### 2.1 Prinsip desain kode: deep module & ramah AI

Satu tujuan: **mengurangi beban kognitif**. Kode yang mudah dipahami manusia dari sedikit bacaan juga murah dibaca agen AI. Konteks yang dibutuhkan lebih sedikit, token lebih hemat, dan kesalahan lebih jarang.

**Deep module** (Ousterhout, *A Philosophy of Software Design*): antarmuka kecil, kerumitan disembunyikan di dalam.
- Contoh: `ledger.Post` menyembunyikan validasi seimbang per mata uang, FX, idempotency, transaksi DB, posting ke buku amplop, dan sqlc. Tidak ada jalan lain untuk menulis ke ledger.
- Frontend: hook mutasi per fitur (mis. `useCreateTransaction`) menyimpan **peta invalidasi** di satu tempat; `<MoneyInput>` menyembunyikan parsing locale dan string desimal.
- **Hindari:** lapisan pass-through (`Controller → Service → Repository` per entitas), package `utils`/`helpers`/`common`, interface Go sebelum ada dua implementasi atau kebutuhan test.
- **Error domain adalah bagian antarmuka:** `ErrUnbalanced`, `ErrDuplicateKey`, `ErrInsufficientEnvelope`. Error Postgres mentah tidak boleh keluar dari modul.
- **Kode generated tetap di dalam:** sqlc & oapi-codegen dipakai di dalam modul, bukan sebagai antarmuka antar modul.
- **Jangan jadi god module:** satu modul = satu tanggung jawab yang bisa dijelaskan dalam satu kalimat.

**Ramah AI** (hampir semuanya juga ramah manusia):
1. **Setiap modul punya kartu ringkas** di `doc.go` (Go) atau `README.md` (folder fitur TS), maksimal ±30 baris: tujuan, antarmuka publik, **invarian**, hal yang dilarang, dan perintah test modul itu. Agen cukup membaca kartu ini, bukan seluruh isi modul.
2. **`AGENTS.md` di root, pendek** (peta repo + perintah penting + tautan). Detail ada di kartu modul dan ADR (*progressive disclosure*), bukan satu file raksasa. `CLAUDE.md` cukup menunjuk ke `AGENTS.md`.
3. **Kontrak eksplisit sebagai sumber kebenaran:** `openapi.yaml`, tipe TS strict, skema zod, DDL. Agen tidak perlu menebak bentuk data.
4. **Invarian ditegakkan oleh kode, bukan komentar:** constraint DB, tipe, property test. Kesalahan agen tertangkap otomatis.
5. **Feedback loop cepat:** `task test:ledger`, `task test:web -- features/budget`, dan sejenisnya selesai dalam hitungan detik, sehingga agen bisa memverifikasi perubahannya sendiri.
6. **Nama unik & bisa di-grep:** identifier kode dalam bahasa Inggris, konsisten dengan `docs/GLOSSARY.md` (mis. amplop = `envelope`, gajian = `payday`, DP = `down_payment`). Hindari nama generik (`data`, `item`, `handle`).
7. **Kolokasi:** kode, test, story, dan kartu satu fitur ada di folder yang sama. Hindari barrel file yang me-re-export semuanya.
8. **Tanpa sihir:** tidak ada DI container, reflection, atau global mutable state. Alur bisa diikuti dengan "go to definition".
9. **ADR menyimpan "kenapa":** supaya agen (dan kontributor) tidak membatalkan keputusan yang disengaja.

**Batasan:** dokumentasi yang basi lebih menyesatkan daripada tidak ada dokumentasi. Karena itu kartu modul dibuat **pendek dan dekat dengan kode**, diperbarui di PR yang sama dengan perubahan antarmukanya (ada item di template PR), dan test menjadi dokumentasi yang bisa dijalankan.

### 2.2 Peta modul

Satu baris = satu modul = satu kartu (`doc.go` / `README.md`) saat implementasi. Kolom "Tabel" = isi **schema Postgres** modul itu (§4.0). Kolom "Disembunyikan" adalah hal yang **tidak perlu** diketahui pemanggil.

#### Backend (`services/api/internal/`)

| Modul | Tanggung jawab (1 kalimat) | Antarmuka publik | Disembunyikan | Error domain | Boleh memanggil | Tabel |
|---|---|---|---|---|---|---|
| `ledger` | Satu-satunya penulis **kedua buku** (jurnal & alokasi amplop) dan penjaga invariannya. | `Post`, `Reverse`, `Move` (pindah dana antar amplop), `Balances`, `EnvelopeBalances`, `Entries`, `CreateAccount`, `Accounts`, `CreateEnvelope`, `Envelopes` | Validasi seimbang per mata uang, posting ke buku amplop dalam transaksi yang sama, invarian lintas buku, idempotency key jurnal, konversi FX (`fx_conversion`), query sqlc | `ErrUnbalanced`, `ErrDuplicateKey`, `ErrCurrencyMismatch`, `ErrAccountClosed`, `ErrInsufficientEnvelope` | `market` (kurs), `platform` | accounts, journal_entries, postings, envelopes, allocation_entries, allocation_postings |
| `budget` | Merencanakan uang: amplop, budget bulanan, dan aturan gajian. | `Envelopes(month)` (amplop + budget + saldo), `CreateEnvelope` (meneruskan ke `ledger.CreateEnvelope`), `SetBudget`, `PreviewRule` (dry-run), `RunRule`, `Rules`, `CreateRule` | Urutan aturan, pembulatan ke rupiah utuh, sisa ke `unassigned`, idempotency per `trigger_ref` | `ErrRuleAlreadyRun`, `ErrInvalidRule`, `ErrOverAllocated` | `ledger`, `platform` | envelope_budgets, rules, rule_runs |
| `goals` | Tujuan keuangan dan progresnya. | `List`, `Create`, `Progress` | Pembuatan amplop `goal`, hitung target per bulan & perkiraan tanggal tercapai | `ErrGoalInvalid` | `ledger`, `budget`, `platform` | goals |
| `credit` | Utang, limit, dan cicilan. | `Debts`, `SetTerms`, `AddInstallment` | Sisa limit dari saldo liability, jadwal cicilan (termasuk 0%), rasio cicilan | `ErrLimitExceeded`, `ErrInvalidTerms` | `ledger`, `platform` | credit_terms, installments |
| `reports` | Ringkasan **baca-saja** untuk UI dan AI. | `NetWorth`, `Cashflow`, `Health`, `RelevantNews` | Konversi ke IDR per tanggal, ambang cek kesehatan (dana darurat, rasio cicilan, dll.), pencocokan berita dengan kondisi user | (meneruskan error modul sumber) | `ledger`, `budget`, `goals`, `credit`, `market`, `platform` | (tidak punya tabel) |
| `sim` | Menyiapkan input engine dari data nyata dan menjalankannya. | `Baseline`, `Run`, `MonteCarlo`, `Scenarios`, `SaveScenario` | `engine.FromLedger()` (desimal → float64), seed Monte Carlo, validasi skenario | `ErrScenarioInvalid` | `ledger`, `credit`, `goals`, `packages/engine`, `platform` | scenarios |
| `market` | Data pasar eksternal: kurs, BI rate, berita. | `Rate(from, to, date)`, `Latest`, `PolicyRate`, `News`, `RefreshFX`, `RefreshNews` | Adapter ECB & RSS per sumber, cache, fallback ke hari kerja sebelumnya, sanitasi teks berita | `ErrRateUnavailable` | `platform` | currencies, fx_rates, policy_rates, news_items |
| `profile` | Pengaturan user. | `Get`, `UpdateSettings` | Default locale & mata uang, status persetujuan AI | `ErrInvalidSetting` | `market` (mata uang), `platform` | user_settings |
| `aiquota` | Penjaga biaya AI. | `Allow(user)`, `Record(usage)` | Batas harian per user, batas lebih ketat untuk demo, budget global bulanan | `ErrQuotaExceeded` | `platform` | ai_usage_daily |
| `httpapi` | Pintu HTTP: tipis, tanpa logika bisnis. | `Router() http.Handler` | Verifikasi JWT (kunci dari `auth.v_jwks`, modul `auth`), middleware idempotency request, guard demo read-only, validasi OpenAPI, pemetaan error domain → status HTTP | (memetakan semua error di atas) | semua modul di atas | idempotency_keys |
| `platform` | Infrastruktur bersama yang sengaja dangkal. | `DB`, `InTx`, `Config`, `Clock`, `Logger` | Pool pgx, konfigurasi env, jam yang bisa dipalsukan di test | – | – | – |

**Arah dependensi (tanpa siklus, dicek CI):**

```
market · aiquota · profile(→market) · ledger(→market)
        ↑
budget(→ledger) · credit(→ledger)
        ↑
goals(→ledger, budget)
        ↑
reports(→ledger, budget, goals, credit, market)
        ↑
sim(→reports, credit, goals; engine via JSON)
        ↑
httpapi(→ semua)          platform: boleh dipakai siapa saja
```

**Keputusan penting di peta ini:**
- **Dua buku, satu penulis.** Invarian lintas buku harus dijaga dalam satu transaksi DB, jadi `ledger` yang menulis jurnal *dan* alokasi amplop. `budget` hanya **menghitung** rencana alokasi lalu memanggil `ledger.Move`.
- **`reports` tidak menulis apa pun.** Semua tool AI memanggil endpoint yang dilayani `reports`, `sim`, `budget`, `goals`, atau `credit`, dan semuanya read-only di MVP.
- **`platform` boleh dangkal.** Ia sengaja tipis karena isinya infrastruktur umum, bukan aturan domain.

#### Frontend (`apps/web`)

| Modul | Tanggung jawab | Antarmuka publik | Disembunyikan |
|---|---|---|---|
| `lib/api` | Satu-satunya jalan ke API Go. | Client `openapi-fetch` bertipe, `qk` (query key factory) | Base URL, pengambilan & pembaruan JWT, pemetaan error → pesan i18n |
| `lib/money` | Uang di sisi TS. | `formatMoney`, `parseMoney`, tipe `Money` (string desimal + currency) | Format locale `id`/`en`, aturan IDR tanpa sen, larangan `Number()` |
| `lib/engine` | Simulasi di browser. | `simulate(input)`, `monteCarlo(input, seed)` (async) | Web Worker, Comlink, pemuatan lazy `engine.wasm`, fallback kalau WASM gagal |
| `components/ui` | Primitives tampilan. | `Button`, `Sheet`, `MoneyInput`, `DateField`, ... | Radix, React Aria, token desain |
| `components/charts` | Grafik + tabel alternatif a11y. | `NetWorthChart`, `CashflowSankey`, `ProjectionChart`, `FanChart` | visx, d3 scales, tooltip, responsive |
| `features/ledger` | Akun & transaksi. | Halaman/komponen + hook `useAccounts`, `useCreateTransaction`, `useReverseEntry` | Optimistic update, rollback, **peta invalidasi** |
| `features/budget` | Amplop & aturan gajian. | `useEnvelopes`, `useRulePreview`, `useRunRule` | Dry-run → konfirmasi, invalidasi amplop & goal |
| `features/goals` | Tujuan. | `useGoals`, `useCreateGoal` | Hitung tampilan progres |
| `features/sim` | Simulator. | Halaman Simulasi, `useSimulation` | Parameter di URL (nuqs + `parseAsMoney`), throttle slider, `useDeferredValue` |
| `features/kira` | Chat AI. | Halaman Kira, `ChatToolCard` | AI SDK `useChat`, render kartu tool memakai `components/charts` |
| `features/home` | Beranda. | Halaman Beranda | Prefetch RSC + `HydrationBoundary`, berita & ticker (RSC) |

**Aturan frontend:** `features/*` tidak saling import. Kebutuhan bersama naik ke `lib/` atau `components/`. Hanya `lib/api` yang boleh memanggil `fetch` ke API Go.

---

## 3. Library & tools

### Frontend (`apps/web`)
| Kebutuhan | Pilihan | Alasan |
|---|---|---|
| Framework | **Next.js** (App Router, TypeScript strict) | RSC untuk halaman data, route handler untuk chat streaming |
| Styling | **Tailwind CSS** + CSS variables untuk token | Token dari §11 jadi satu sumber |
| Komponen dasar | **shadcn/ui** (di atas **Radix UI primitives**, komponen disalin ke repo) | Aksesibel, tampilan milik Kira, ekosistem terbesar. *Saat setup: cek aktivitas rilis Radix; kalau stagnan dan shadcn mendukung **Base UI**, pakai varian itu* |
| Input nominal & tanggal | **React Aria** (`NumberField`, `DatePicker`) dibungkus jadi `<MoneyInput>` dan `<DateField>` di `ui/` | Format angka & tanggal sesuai locale `id`/`en`; bagian yang paling sulit dibuat benar sendiri |
| Grafik | **visx** + **d3-sankey** | Kontrol penuh, ringan, Sankey tersedia |
| Server state | **TanStack Query** | Cache, refetch, optimistic update |
| URL state | **nuqs** | Parameter skenario & slider tersimpan di URL, bisa dibagikan |
| Form & validasi | **react-hook-form** + **zod** | Skema validasi dipakai ulang |
| i18n | **next-intl** | Routing `/id` `/en`, format `Intl` |
| Worker | **Comlink** | Panggil engine WASM di worker seperti fungsi async |
| AI | **AI SDK** (`ai`, `@ai-sdk/react`) lewat **AI Gateway** | Streaming, tool calling, generative UI; model diganti lewat string config |
| Auth | **Better Auth** (+ plugin JWT) | Self-hosted, gratis, session di Postgres |
| Analytics | **Vercel Analytics** atau Plausible-style tanpa cookie | Validasi PoC tanpa mengorbankan privasi |
| Error | **Sentry** (Next.js SDK) | Free tier cukup |

### Backend & engine (`services/api`, `packages/engine`)
| Kebutuhan | Pilihan | Alasan |
|---|---|---|
| Bahasa | **Go** (stabil terbaru) | Lihat PLAN.md |
| Router | **chi** | Kompatibel `net/http`, idiomatis |
| Desimal | **shopspring/decimal** | Uang tepat di ledger |
| DB driver | **pgx v5** | Driver Postgres paling matang di Go |
| Query | **sqlc** | SQL murni → kode Go type-safe |
| Migrasi | **goose** | Sederhana, migrasi SQL |
| Kontrak API | **oapi-codegen** (Go) + **openapi-typescript** / `openapi-fetch` (TS) | Satu `openapi.yaml`, dua sisi di-generate |
| Validasi request | Middleware validasi OpenAPI (mis. `kin-openapi`) | Request divalidasi terhadap spec |
| Logging | **log/slog** (stdlib) | JSON terstruktur |
| WASM | **TinyGo** (fallback: Go standar `GOOS=js GOARCH=wasm`) | Ukuran file kecil; diputuskan di ADR setelah diukur |
| Random (Monte Carlo) | `math/rand/v2` dengan PCG + seed | Hasil bisa diulang. *Cek dukungan TinyGo saat setup* |

### Testing & tooling
| Kebutuhan | Pilihan |
|---|---|
| Unit TS | **Vitest** + Testing Library |
| E2E & visual regression | **Playwright** (screenshot grafik) |
| Aksesibilitas | **axe-core** (lewat Playwright) |
| Komponen | **Storybook** (+ interaction tests) |
| Performa | **Lighthouse CI** + pengukuran INP slider |
| Go property test | **rapid** |
| Go integration test | **testcontainers-go** (Postgres asli) |
| Go fuzz | `go test -fuzz` (P2) |
| Lint | ESLint, Prettier, `golangci-lint` |
| CI | GitHub Actions |

---

## 4. Desain database

Satu database Postgres, **satu schema per modul** (*modular monolith*). Schema `auth` dikelola Better Auth; schema lainnya milik modul Go dengan nama yang sama (§2.2). Semua tabel data user punya `user_id`, dan setiap query difilter dengannya (RLS = P2).

### 4.0 Prinsip: database per modul

| Schema | Pemilik | Tabel | View publik (read-only, bagian antarmuka) |
|---|---|---|---|
| `auth` | Better Auth (Next.js) | user, session, account (OAuth), verification, jwks, passkey, invite | `v_jwks` (kunci publik untuk Go) |
| `market` | `market` | currencies, fx_rates, policy_rates, news_items | `market.v_latest_rates` |
| `profile` | `profile` | user_settings | – |
| `ledger` | `ledger` | accounts, journal_entries, postings, **envelopes**, allocation_entries, allocation_postings | `ledger.v_account_balances`, `ledger.v_envelope_balances` |
| `credit` | `credit` | credit_terms, installments | `credit.v_active_installments` |
| `budget` | `budget` | envelope_budgets, rules, rule_runs | – |
| `goals` | `goals` | goals | – |
| `sim` | `sim` | scenarios | – |
| `aiquota` | `aiquota` | ai_usage_daily | – |
| `api` | `httpapi` | idempotency_keys | – |

**Aturan main:**
1. **Hanya modul pemilik yang menulis** ke schema-nya.
2. **Modul lain membaca lewat antarmuka Go** modul pemilik, bukan query langsung ke tabelnya.
3. **Pengecualian:** modul boleh menerbitkan **view read-only** (`v_*`) sebagai bagian antarmukanya. `reports` membuat agregat (kekayaan bersih, Sankey, cek kesehatan) dari view ini dalam satu query, tanpa menyentuh tabel mentah.
4. **FK lintas schema boleh, asal searah dengan dependensi modul** (mis. `credit → ledger`, `ledger → market`). FK berlawanan arah = tanda desain salah.
5. **Invarian lintas buku tetap dalam satu transaksi**, karena kedua buku ada di schema `ledger`.

**Keputusan yang muncul dari pemodulan:**
- **`envelopes` milik `ledger`**, bukan `budget`. Amplop adalah "daftar akun" buku kedua, sama seperti `accounts` untuk buku pertama, dan `allocation_postings` butuh FK ke sana. `budget` memiliki *rencana* (budget bulanan, aturan, riwayat aturan) dan membuat amplop lewat `ledger.CreateEnvelope`.
- **Relasi aturan → alokasi dibalik arahnya:** `budget.rule_runs.allocation_entry_id → ledger.allocation_entries`, bukan `ledger.allocation_entries.rule_run_id → budget`. Ledger tidak perlu tahu soal aturan.

**Tooling:**
- **sqlc:** query per modul di `db/queries/<modul>/*.sql`, hasil generate ke `internal/<modul>/store` (tidak terlihat dari luar modul).
- **goose:** tetap **satu urutan migrasi** untuk seluruh database; nama file diberi prefiks modul, mis. `00012_ledger_add_reversal_index.sql`.
- **CI:** skrip memastikan query modul X hanya menyebut schema X dan view `v_*` milik modul yang memang boleh ia panggil (§2.2).
- **Sengaja tidak dilakukan:** role Postgres per modul. Satu binary dengan satu pool; pengecekan CI sudah cukup.
- **Ramah AI:** agen yang mengerjakan satu modul cukup membaca kartu modul + DDL schema-nya + view yang dipakainya, bukan seluruh DDL.

### 4.1 ERD

Label entitas = `schema.tabel`. `auth.user` dikelola Better Auth; kolom `user_id` di tabel kita **sengaja tanpa FK** ke sana, jadi garis dari `auth.user` bersifat konseptual. Tidak digambar karena tidak berelasi dengan tabel lain: `market.policy_rates`, `market.news_items`, `api.idempotency_keys`.

```mermaid
erDiagram
  user["auth.user"]

  currencies["market.currencies"]
  fx_rates["market.fx_rates"]

  user_settings["profile.user_settings"]

  accounts["ledger.accounts"]
  journal_entries["ledger.journal_entries"]
  postings["ledger.postings"]
  envelopes["ledger.envelopes"]
  allocation_entries["ledger.allocation_entries"]
  allocation_postings["ledger.allocation_postings"]

  credit_terms["credit.credit_terms"]
  installments["credit.installments"]

  envelope_budgets["budget.envelope_budgets"]
  rules["budget.rules"]
  rule_runs["budget.rule_runs"]

  goals["goals.goals"]
  scenarios["sim.scenarios"]
  ai_usage_daily["aiquota.ai_usage_daily"]

  %% market
  currencies ||--o{ fx_rates : kurs
  currencies ||--o{ accounts : mata_uang
  currencies ||--o{ user_settings : mata_uang_dasar

  %% ledger: buku 1
  user ||--o{ accounts : memiliki
  user ||--o{ journal_entries : mencatat
  journal_entries ||--|{ postings : berisi
  accounts ||--o{ postings : menerima
  journal_entries |o--o| journal_entries : "dibalik oleh"

  %% ledger: buku 2
  user ||--o{ envelopes : memiliki
  user ||--o{ allocation_entries : mencatat
  allocation_entries ||--|{ allocation_postings : berisi
  envelopes ||--o{ allocation_postings : menerima
  journal_entries ||--o{ allocation_entries : "dicerminkan oleh"

  %% credit
  accounts ||--o| credit_terms : "limit (utang)"
  accounts ||--o{ installments : cicilan

  %% budget
  envelopes ||--o{ envelope_budgets : "budget per bulan"
  user ||--o{ rules : memiliki
  rules ||--o{ rule_runs : dijalankan
  rule_runs |o--o| allocation_entries : menghasilkan

  %% goals, sim, profile, aiquota
  envelopes ||--o| goals : "target (tujuan)"
  user ||--o{ scenarios : menyimpan
  user ||--|| user_settings : pengaturan
  user ||--o{ ai_usage_daily : pemakaian
```

#### FK lintas schema

Hanya FK yang **menyeberang schema**. Setiap panah harus searah dengan dependensi modul di §2.2; panah ke arah sebaliknya berarti desainnya salah.

```mermaid
flowchart BT
  market["market<br/>currencies · fx_rates<br/>policy_rates · news_items"]
  profile["profile<br/>user_settings"]
  ledger["ledger<br/>accounts · journal_entries · postings<br/>envelopes · allocation_*"]
  credit["credit<br/>credit_terms · installments"]
  budget["budget<br/>envelope_budgets · rules · rule_runs"]
  goals["goals<br/>goals"]
  sim["sim<br/>scenarios"]
  aiquota["aiquota<br/>ai_usage_daily"]
  api["api<br/>idempotency_keys"]
  auth[("auth<br/>Better Auth")]

  profile -- "base_currency" --> market
  ledger -- "accounts.currency" --> market
  credit -- "account_id" --> ledger
  budget -- "envelope_budgets.envelope_id<br/>rule_runs.allocation_entry_id" --> ledger
  goals -- "envelope_id" --> ledger

  sim -. "user_id (tanpa FK)" .-> auth
  aiquota -. "user_id (tanpa FK)" .-> auth
  api -. "user_id (tanpa FK)" .-> auth
```

Panah putus-putus ke `auth` berlaku untuk **semua** schema yang punya `user_id`; hanya tiga yang digambar supaya diagram tetap terbaca. `sim`, `aiquota`, dan `api` tidak punya FK ke schema lain.

### 4.2 DDL inti (draft, untuk migrasi goose pertama; diurutkan mengikuti arah FK)

```sql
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
CREATE FUNCTION ledger.check_entry_balanced() RETURNS trigger AS $$
BEGIN
  IF EXISTS (
    SELECT 1 FROM ledger.postings WHERE entry_id = NEW.entry_id
    GROUP BY currency HAVING sum(amount) <> 0
  ) THEN
    RAISE EXCEPTION 'journal entry % tidak seimbang', NEW.entry_id;
  END IF;
  RETURN NULL;
END $$ LANGUAGE plpgsql;

CREATE CONSTRAINT TRIGGER postings_balanced
  AFTER INSERT ON ledger.postings DEFERRABLE INITIALLY DEFERRED
  FOR EACH ROW EXECUTE FUNCTION ledger.check_entry_balanced();

-- Append-only: ledger tidak pernah di-UPDATE/DELETE (koreksi = jurnal balik)
CREATE FUNCTION ledger.forbid_mutation() RETURNS trigger AS $$
BEGIN RAISE EXCEPTION 'ledger bersifat append-only'; END $$ LANGUAGE plpgsql;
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
```

### 4.3 Contoh posting

| Kejadian | Buku 1: ledger (postings) | Buku 2: alokasi |
|---|---|---|
| Gaji Rp 18.345.678 masuk ke rekening gaji | Rekening gaji **+18.345.678** · Pendapatan gaji **−18.345.678** | Unassigned **+18.345.678** · Pool **−18.345.678** (mirror) |
| Aturan gajian 20% → Dana Darurat | *(tidak ada)* | Dana Darurat **+3.669.135** · Unassigned **−3.669.135** |
| Bayar makan Rp 50.000 dari e-wallet | Beban makan **+50.000** · E-wallet **−50.000** | Pool **+50.000** · Amplop Makan **−50.000** (mirror) |
| Tukar Rp 16,2 jt → $1.000 | Rek. USD **+1.000 USD** · Selisih kurs **−1.000 USD**; Selisih kurs **+16.200.000 IDR** · Rekening **−16.200.000 IDR** | Pool **+16.200.000** · Unassigned **−16.200.000** (uang keluar dari on-budget) |
| Koreksi salah input | Jurnal `reversal` membalik semua posting; jurnal asli tidak diubah | Mirror ikut dibalik |

### 4.4 Query penting
- **Saldo akun per tanggal:** `SUM(amount)` posting dengan `entry_date <= :tgl`. Indeks `(account_id, entry_id)` cukup untuk skala demo; snapshot harian = P2.
- **Kekayaan bersih dalam IDR:** saldo per akun × kurs terakhir `<= tanggal` (pakai `LATERAL` join ke `fx_rates`).
- **Rasio cicilan:** Σ `monthly_amount` cicilan aktif ÷ rata-rata pemasukan gaji 3 bulan terakhir.

---

## 5. Aturan uang & presisi

| Lapisan | Representasi |
|---|---|
| Postgres | `numeric(19,4)` untuk nominal, `numeric(20,10)` untuk kurs |
| Go (ledger, aturan) | `decimal.Decimal`, tidak pernah `float64` |
| JSON API | **string** (`"18345678.0000"`) + kode mata uang |
| TypeScript | string; hanya diformat lewat `Intl.NumberFormat`, tidak pernah dihitung |
| Engine simulasi | `float64` (estimasi). Konversi decimal → float **hanya** di satu fungsi `engine.FromLedger()` |
| Pembulatan alokasi IDR | Turun ke rupiah penuh (`Truncate(0)`); sisa pecahan tetap di Unassigned |
| Tampilan | IDR 0 desimal, USD 2 desimal; sumbu grafik ringkas (`Rp 12,5 jt` / `IDR 12.5M`) |

---

## 6. Desain API

**Konvensi**
- REST JSON di bawah `/v1`, kontraknya di `packages/api-spec/openapi.yaml`.
- Auth: `Authorization: Bearer <JWT>` (dari Better Auth). Akun demo bersifat read-only, kecuali endpoint dry-run.
- Write endpoint wajib header **`Idempotency-Key`**. Respons disimpan, dan request yang sama dengan key yang sama mengembalikan respons yang sama.
- Error: **RFC 9457** `application/problem+json` dengan `code` yang stabil (mis. `ENTRY_UNBALANCED`, `CREDIT_LIMIT_EXCEEDED`).
- Pagination: cursor (`?cursor=…&limit=50`).
- Nominal: string; tanggal: `YYYY-MM-DD`; waktu: RFC 3339.

**Endpoint MVP**

| Method & path | Fungsi |
|---|---|
| `GET /v1/me` | Profil + settings (locale, mata uang dasar, status persetujuan AI) |
| `PATCH /v1/me/settings` | Ubah locale, persetujuan AI |
| `GET /v1/accounts` · `POST /v1/accounts` | Daftar/buat akun (termasuk `credit_terms`) |
| `GET /v1/accounts/{id}` | Detail akun + cicilan aktif di akun itu |
| `GET /v1/accounts/{id}/balance?at=` | Saldo per tanggal |
| `GET /v1/entries?account_id=&cursor=` | Riwayat jurnal |
| `POST /v1/entries` | Buat jurnal (postings seimbang per mata uang) |
| `POST /v1/entries/{id}/reverse` | Jurnal balik |
| `POST /v1/fx/convert` | Helper konversi IDR↔USD (membuat jurnal `fx_conversion`) |
| `GET /v1/debts` | Utang + sisa limit + cicilan + **rasio cicilan** |
| `GET /v1/goals` | Tujuan (amplop goal) + target, saldo, progres; urut prioritas |
| `GET /v1/reports/net-worth?months=` | Kekayaan bersih hari ini + seri akhir bulan (IDR, kurs per tanggal) |
| `GET /v1/reports/cashflow?month=` | Node & link untuk Sankey |
| `GET /v1/reports/health` | Cek kesehatan keuangan (dana darurat, rasio cicilan, rasio tabungan, pemakaian limit, progres tujuan) |
| `GET /v1/envelopes?month=` · `POST /v1/envelopes` | Amplop + budget + saldo |
| `POST /v1/allocations` | Pindah dana antar amplop (manual) |
| `GET /v1/goals` · `POST /v1/goals` | Tujuan (amplop `goal`) |
| `GET /v1/rules` · `POST /v1/rules` | Aturan |
| `POST /v1/rules/{id}/preview` | **Dry-run**: kembalikan alokasi tanpa posting |
| `POST /v1/rules/{id}/run` | Jalankan (idempoten per `trigger_ref` = id jurnal gaji). Akun demo: 403 `DEMO_READ_ONLY` |
| `GET /v1/scenarios` · `POST` · `PUT /v1/scenarios/{id}` | Skenario tersimpan |
| `GET /v1/simulation/baseline` | **Input engine** dari ledger (saldo likuid, arus kas rutin, cicilan, tujuan). Dipakai WASM di browser |
| `POST /v1/simulation/run` | Jalankan engine native (untuk tool AI) |
| `POST /v1/simulation/monte-carlo` | Monte Carlo native (untuk tool AI, P1) |
| `GET /v1/market` | Kurs USD/IDR terbaru (+tanggal) + BI rate (+tanggal berlaku) |
| `GET /v1/news?relevant=true` | Berita, ditandai yang relevan dengan kondisi user |
| `GET /v1/health/invariants` | Cek invarian ledger & lintas buku (internal/demo) |
| `POST /internal/jobs/{fx,news}` | Dipanggil Vercel Schedules (dilindungi secret) |

---

## 7. Engine simulasi (Go → WASM)

**Package `packages/engine`**: fungsi murni, tanpa I/O.

```go
type Input struct {
    StartMonth   Month          // mis. 2026-12
    HorizonMonths int           // 120
    Liquid       float64        // dana likuid awal (IDR)
    MonthlySaving float64
    AnnualReturn float64        // 0.06
    Inflation    float64        // 0.03
    Installments []Installment  // ikut mengurangi arus kas
    Goals        []Goal         // target + tanggal
    Events       []Event        // KPR, market_dip, wedding, parents_support, income_change
}

type Result struct {
    Nominal   []float64         // per bulan
    Real      []float64
    GoalHits  map[string]*Month // kapan tiap tujuan tercapai (nil = tidak dalam horizon)
}

func Project(in Input) Result
func MonteCarlo(in Input, paths int, seed uint64) MCResult // persentil 10/50/90 + peluang tiap tujuan
```

> **Implementasi (minggu 3):** field Input yang sebenarnya ada di `packages/engine/project.go` (tambahan: `monthly_income` untuk rasio cicilan KPR; event `kpr` bisa tanpa bulan = dibeli begitu uang muka terkumpul tanpa mengganggu `reserve_goal`). Tujuan bersifat kumulatif sesuai urutan prioritas. WASM membaca input dari objek JS dan menulis hasil dengan `Result.AppendJSON` (tanpa `encoding/json`, lihat ADR 0004). `sim` menyiapkan baseline (`GET /v1/simulation/baseline`) dan memanggil `reports` untuk dana likuid & rata-rata 3 bulan; `sim` belum meng-import engine (lihat ADR 0004, konsekuensi).

> **Implementasi (minggu 6):** `MonteCarlo(MCInput)` di `packages/engine/montecarlo.go`. Return bulanan lognormal dengan rata-rata = `annual_return` dan volatilitas tahunan 5/10/15% (pilihan "tenang/sedang/bergejolak"); RNG PCG `math/rand/v2` dengan seed tetap (web & AI memakai seed 42, 1.000 jalur), jadi hasil bisa diulang dan identik antara native dan WASM (fixture paritas di `testdata/montecarlo`). Hasil: pita p10/p50/p90 nominal & riil per bulan, peluang tiap tujuan tercapai tepat waktu (+ bulan median), peluang KPR, dan peluang dana likuid sempat negatif. Event baru `lump_sum` (pengeluaran sekali, mis. biaya nikah) dan `monthly_change` (tabungan bulanan berubah selama N bulan, mis. menanggung orang tua) dipakai skenario `wedding` dan `parents`. Benchmark: 1.000 jalur ≈ 7 ms native, ≈ 15 ms WASM. Di server: `POST /v1/simulation/monte-carlo`.

**Antarmuka WASM** (`cmd/wasm`): mengekspor `project(json) → json` dan `monteCarlo(json) → json` ke JS. Di browser:

```
UI (slider berubah) → nuqs update URL → hook useProjection(input)
  → Comlink → Worker → engine.wasm.project() → hasil
  → kalau ada hasil lebih baru yang ditunggu: buang hasil lama
  → visx render
```

**Test:**
- Golden test rumus (bunga majemuk, anuitas KPR) dicocokkan dengan spreadsheet yang di-commit.
- **Test paritas:** fixture skenario dijalankan di Go native dan di WASM (Node + `wasm_exec.js` di CI), hasilnya harus identik.
- Benchmark: `Project` < 1 ms; Monte Carlo 1.000 jalur < 100 ms di HP menengah (diukur).

---

## 8. Asisten AI

### 8.1 Alur

```mermaid
sequenceDiagram
  actor U as User
  participant UI as Chat UI (useChat)
  participant R as /api/chat (Next.js)
  participant L as Claude (AI Gateway)
  participant G as Go API

  U->>UI: "Kapan aku bisa DP rumah?"
  UI->>R: pesan + locale
  R->>R: cek session, persetujuan AI, limit harian
  R->>L: system prompt + pesan + definisi tool
  L-->>R: tool_call list_goals()
  R->>G: GET /v1/goals (JWT user)
  G-->>R: tujuan
  L-->>R: tool_call run_projection({...})
  R->>G: POST /v1/simulation/run
  G-->>R: Result
  R-->>UI: stream: kartu grafik (tool result) + teks penjelasan
  R->>G: catat token & biaya (ai_usage_daily)
  UI-->>U: jawaban + kartu "Buka di Simulator"
```

### 8.2 Tool (semua read-only di MVP)

| Tool | Endpoint | Output yang ditampilkan |
|---|---|---|
| `get_net_worth` | `/v1/reports/net-worth` | Kartu kekayaan bersih |
| `get_cashflow(month)` | `/v1/reports/cashflow` | Mini Sankey |
| `list_goals` | `/v1/goals` | Kartu progres tujuan |
| `get_debts_and_limits` | `/v1/debts` | Kartu rasio cicilan |
| `get_budget_status(month)` | `/v1/envelopes` | Kartu amplop |
| `get_financial_health` | `/v1/reports/health` | Kartu cek kesehatan |
| `run_projection(scenario)` | `/v1/simulation/run` | Kartu grafik proyeksi |
| `compare_scenarios(a, b)` | `/v1/simulation/run` ×2 | Kartu perbandingan |
| `run_monte_carlo(scenario, risk)` | `/v1/simulation/monte-carlo` | Mini fan chart |
| `get_market_snapshot` | `/v1/market` | Ticker kurs + BI rate |

> **Implementasi (minggu 6):** di `apps/web/features/kira/tools.ts`. Yang aktif: `get_net_worth`, `get_cashflow`, `list_goals`, `get_debts_and_limits`, `get_financial_health`, `run_projection`, `run_monte_carlo`. `compare_scenarios` diganti dengan `delay_vs_baseline` di ringkasan `run_projection` (selisih bulan dihitung server, bukan LLM). Cek kesehatan (`reports.Health`): dana darurat (bulan), rasio cicilan, tingkat tabungan, utilisasi limit, masing-masing dengan zona ok/waspada/bahaya.

Input tool divalidasi **zod**. Output tool yang dikirim ke LLM berupa **ringkasan** (angka agregat, tanpa nomor rekening atau deskripsi transaksi mentah).

### 8.3 Guardrail
- **System prompt** (id/en): peran = asisten perencanaan & edukasi; larangan merekomendasikan produk/saham/reksa dana tertentu atau menjanjikan return; semua angka harus dari tool; sebutkan asumsi; jawab dalam bahasa user; sertakan disclaimer singkat.
- **Post-check di server:** setiap angka di teks jawaban dicocokkan dengan output tool di giliran itu. Kalau ada angka asing, tambahkan peringatan (dan catat untuk eval).
- **Model:** default kelas kecil/cepat (Haiku); `get_financial_health` dan analisis panjang memakai kelas Sonnet. String model ada di config.
- **Limit:** demo 20 pesan/hari per hash IP (satu user dipakai banyak pengunjung); user beta 30 pesan/hari per user (semua perangkat dijumlah) dan US$1/bulan per user; total 500 pesan/hari dan budget global US$8/bulan (di bawah batas keras AI Gateway US$10). Semua dicek sebelum memanggil LLM; ditolak dengan pesan ramah (`AI_DAILY_LIMIT`, `AI_MONTHLY_LIMIT`, `AI_BUDGET_EXHAUSTED`). Hash IP tidak disimpan untuk user beta. Celah "akun baru = kuota baru" direm kode undangan selama beta.

### 8.4 Evaluasi (`apps/web/features/kira/evals`)
- ±15 kasus di minggu 6 (target ~30): pertanyaan ID & EN + ekspektasi (tool yang harus dipanggil, harus menolak, bahasa jawaban).
- Penilai otomatis: (1) angka ⊆ output tool, (2) kasus rekomendasi produk ditolak, (3) bahasa cocok, (4) tool yang benar dipanggil.
- Jalan di CI (nightly + manual) dengan budget terpisah; hasilnya (pass rate, biaya rata-rata, latensi p50/p95) ditulis ke `docs/evals.md`.
- **Implementasi (minggu 6):** Vitest dengan config terpisah (`task eval`, `vitest.eval.config.mts`), memanggil `streamKira` yang sama dengan `/api/chat` terhadap API lokal. Angka dicek oleh `checkAnswer` (pemeriksa yang sama dengan production); penolakan produk dinilai LLM dengan structured output (`AI_EVAL_JUDGE_MODEL`, default = model asisten). Workflow `.github/workflows/evals.yml`: manual + nightly (aktif bila variabel repo `EVALS_NIGHTLY=true`), memakai secret `AI_GATEWAY_EVAL_KEY` agar budget terpisah. Gagal bila pass rate < 90%.

---

## 9. Arsitektur frontend

**Route (App Router)**
```
app/[locale]/
├─ (public)/page.tsx            # landing + tombol "Coba demo"
├─ (public)/login, privacy
└─ (app)/
   ├─ page.tsx                  # Beranda
   ├─ accounts/  accounts/[id]/  debts/
   ├─ budget/                   # amplop + aturan
   ├─ goals/
   ├─ simulate/                 # ?s=<scenario state di URL>
   ├─ assistant/
   └─ settings/
api/chat/route.ts               # AI streaming
api/auth/[...all]/route.ts      # Better Auth
```

**Di mana state tinggal** (jadi ADR):

| Jenis state | Tempat | Contoh |
|---|---|---|
| Server state | TanStack Query (client generate dari OpenAPI) | Akun, jurnal, amplop |
| URL state | nuqs | Parameter slider, skenario aktif, bulan anggaran |
| Worker state | Web Worker + engine WASM | Hasil proyeksi / Monte Carlo |
| UI lokal | `useState` | Tab terbuka, sheet |
| Chat | `useChat` (AI SDK) | Pesan & kartu tool |

**Lapisan komponen:** `ui/` (tombol, input, sheet; pola shadcn/Radix) → `charts/` (NetWorthChart, Sankey, ProjectionChart, FanChart; semua punya tabel alternatif untuk a11y) → `features/` (AccountList, EnvelopeCard, RuleCard, ChatToolCard, ...). Kartu tool AI **memakai ulang** komponen `charts/` yang sama.

**Budget performa:**
- Respons slider → grafik < 100 ms (INP) di profil HP menengah.
- JS awal per halaman < 200 KB gzip; `engine.wasm` dimuat lazy hanya di Simulasi dan Asisten.
- Target LCP < 2,5 s di 4G.

---

## 10. User flow

### 10.1 Masuk pertama kali (demo vs akun baru)
```mermaid
flowchart TD
  A[Landing] -->|Coba demo| B[Login sebagai persona Raka<br/>read-only]
  A -->|Daftar| C[Buat akun]
  C --> D[Pilih bahasa & mata uang dasar]
  D --> E[Tambah akun pertama<br/>saldo awal = jurnal 'opening']
  E --> F[Set gaji & tanggal gajian]
  F --> G[Buat amplop default + aturan gajian?]
  G --> H[Beranda]
  B --> H
```

### 10.2 Catat transaksi
```mermaid
flowchart TD
  A[+ Transaksi] --> B{Jenis}
  B -->|Pengeluaran| C[Pilih akun sumber & kategori]
  B -->|Pemasukan| D[Pilih akun tujuan & sumber pemasukan]
  B -->|Transfer / tukar USD| E[Pilih dua akun; kurs terisi otomatis]
  C & D & E --> F[POST /v1/entries + Idempotency-Key]
  F --> G{Akun on-budget?}
  G -->|Ya| H[Mirror ke jurnal alokasi<br/>dalam transaksi DB yang sama]
  G -->|Tidak| I[Selesai]
  H --> J{Pemasukan memicu aturan?}
  J -->|Ya| K[Tawarkan: lihat dry-run / jalankan]
  J -->|Tidak| I
```

### 10.3 Gajian → aturan amplop
```mermaid
flowchart LR
  A[Gaji tercatat] --> B[Kartu aturan: Siap dijalankan]
  B --> C[Lihat dry-run<br/>POST /rules/id/preview]
  C --> D{Setuju?}
  D -->|Ya| E[POST /rules/id/run<br/>unique rule_id + trigger_ref]
  E --> F[Amplop terisi, Unassigned berkurang]
  D -->|Ubah| G[Edit aturan] --> C
```

### 10.4 Simulasi
```mermaid
flowchart LR
  A[Buka Simulasi] --> B[GET /simulation/baseline]
  B --> C[Worker: engine.wasm.project]
  C --> D[Grafik + tanggal DP siap]
  D --> E[Geser slider / pilih skenario]
  E -->|URL berubah| C
  D --> F[Simpan / Bagikan<br/>scenario di URL atau DB]
```

### 10.5 Tanya AI
```mermaid
flowchart TD
  A[Buka Asisten] --> B{Sudah setuju AI?}
  B -->|Belum| C[Layar persetujuan:<br/>data apa yang dikirim] --> D
  B -->|Sudah| D[Pilih prompt / ketik]
  D --> E[AI memanggil tool → kartu grafik]
  E --> F{Lanjut?}
  F -->|Buka di Simulator| G[Simulasi dengan state dari kartu]
  F -->|Tanya lagi| D
  D -->|Minta rekomendasi produk| H[Penolakan sopan + tawaran alternatif]
```

---

## 11. UI: layar & design token

**Prototype:** https://claude.ai/artifact/MFG2SCbtm7dyvfwJENkHSe (data contoh persona Raka). Kanvas punya 3 baris: layar utama mobile, layar pendukung mobile, dan desktop.

**Navigasi bawah (mobile):** Beranda · Akun · **Kira** · Simulasi · Anggaran.
- Kira adalah tombol bulat 60 px warna `color.primary` di tengah. Posisinya sedikit terangkat di atas bar dan diberi ikon bintang.
- Alasannya: asisten adalah pembeda produk, jadi aksesnya harus paling mudah dijangkau jempol.
- Di desktop, "Tanya Kira" adalah tombol primary di sidebar. Ada juga panel Kira tetap di kanan Beranda.

**Layar utama (mobile 390×844):**
- **Beranda:** kekayaan bersih, ticker kurs + BI rate, cek kesehatan, tujuan, berita (judul berita masih placeholder). Header punya "+ Catat" dan ikon pengaturan.
- **Akun & Utang:** tab Aset/Utang; rasio cicilan dengan zona; limit & sisa limit; cicilan.
- **Simulasi:** slider tabungan/return/inflasi, toggle nominal/riil, skenario KPR & pasar turun. Grafik dihitung ulang saat slider digeser.
- **Anggaran:** Belum dialokasikan, aturan gajian dengan **dry-run** & tombol jalankan (idempoten), amplop termasuk yang jebol.
- **Asisten (Kira):** 3 contoh pertanyaan. Ada jawaban dengan kartu grafik, perbandingan skenario, dan **penolakan rekomendasi saham** (guardrail).

**Layar pendukung (mobile):**
- **Onboarding (§10.1):** 4 langkah, yaitu bahasa & mata uang, akun pertama, gajian (nominal + tanggal), lalu pilih amplop awal.
- **Catat transaksi:** toggle Pengeluaran/Pemasukan/Transfer. Panel "dampak" langsung memperlihatkan efek ke saldo akun dan amplop, jadi kedua buku terlihat. Di akun demo ada pemberitahuan read-only.
- **Detail akun (kartu kredit):** pemakaian vs limit, tanggal cetak & jatuh tempo, cicilan 0%, riwayat termasuk entri yang di-*reverse*.
- **Tujuan & detail tujuan:** status Sesuai jalur/Tertinggal. Detail menunjukkan perkiraan tercapai dengan laju sekarang vs setoran per bulan yang dibutuhkan, plus tombol Tanya Kira / Simulasikan.
- **Persetujuan AI:** penjelasan data yang dikirim (Claude via gateway, percakapan tidak disimpan, bukan penasihat OJK). Tombol "Setuju" baru aktif setelah checkbox dicentang.
- **Pengaturan:** profil, bahasa, mata uang dasar, tanggal gajian, status persetujuan AI, kuota AI, ekspor data, hapus akun (nonaktif di demo), keluar.

**Desktop (lebar 1440, layout responsif dengan komponen yang sama):**
- **Landing:** headline, "Coba demo", fitur, cara kerja, bagian teknis (stack + tautan repo/case study), dan disclaimer.
  - Ini halaman pertama yang dilihat interviewer.
- **Beranda desktop:** sidebar navigasi, konten utama (kekayaan bersih, kurs/BI, kesehatan, tujuan, "Ke mana gaji bulan ini"), dan panel Kira di kanan (insight proaktif + contoh pertanyaan).
- **Simulasi desktop:** kontrol di kiri, grafik besar, toggle "Lihat sebagai tabel", kartu DP & cicilan KPR vs batas 30% bank.
- **Aturan layout:**
  - Sidebar + konten pakai flex-wrap, jadi di layar sempit otomatis bertumpuk.
  - Mulai < 768 px, navigasi pindah ke bar bawah mobile.

**Logo (board "Logo" di kanvas, file di `docs/brand/`):**
- Monogram "Ki". Bintang 4 sudut jadi titik huruf i, mewakili "kira-kira"/simulasi dan sekaligus ikon asisten Kira.
- Wordmark "Kira": "ra" pakai **Lexend 800** yang sudah diubah jadi path vektor, jadi tidak bergantung pada font yang dimuat. Tinggi x disamakan dengan batang i (14 unit).
- Ikon app: tile `color.primary` dengan long shadow 45° `#0B5C55`. Varian terang memakai tile putih dan shadow `#DDEFEB`.
- File:
  - `kira-icon.svg` / `kira-icon-light.svg` untuk favicon dan app icon.
  - `kira-glyph.svg` untuk monogram tanpa tile.
  - `kira-wordmark.svg` / `kira-wordmark-white.svg` untuk header dan Landing.
- Geometri dibuat dengan skrip (shapely + fontTools), bukan digambar tangan. Celah bintang ke K dan kaki K ke i rata 4,5 unit.

**Masih placeholder:** judul berita, angka kurs/BI rate, tautan repo/case study di Landing, nama pemilik di footer.

**Design token (dari prototype)**

| Token | Nilai | Pakai untuk |
|---|---|---|
| `font.family` | Plus Jakarta Sans (didesain untuk identitas Jakarta), fallback system-ui | Semua teks |
| `color.bg` | `#F3F5F4` | Latar halaman |
| `color.surface` | `#FFFFFF` | Kartu |
| `color.text` | `#10201C` | Teks utama |
| `color.text-muted` | `#55635F` | Label, keterangan (kontras ≥ 4,5:1 di putih) |
| `color.primary` | `#0F766E` | Aksi, garis grafik utama |
| `color.hero` | `#0F3D38` | Kartu kekayaan bersih |
| `color.warn-bg` / `warn-fg` | `#FEF3C7` / `#92400E` | Waspada, DP siap |
| `color.ok-bg` / `ok-fg` | `#D1FAE5` / `#065F46` | Aman |
| `color.danger` | `#B91C1C` | Jebol, bahaya |
| `color.chart.baseline` | `#9AA9A5` (garis putus-putus) | Pembanding di grafik |
| `radius` | 10 / 14 / 16 / 20 px | Input / kartu kecil / kartu / hero |
| `space` | kelipatan 4 px | |
| `touch-target` | ≥ 44 px | Semua kontrol |

**Catatan desain:**
- **Status tidak hanya dibedakan dengan warna.** Selalu ada label teks (Aman, Waspada, Jebol).
- **Grafik punya `aria-label`** dan tombol "Lihat sebagai tabel" (sudah ada di Simulasi desktop).
- **Dark mode** (minggu 7) cukup memetakan ulang token.
  - **Implementasi:** `app/globals.css` punya token terang (`:root`, `[data-theme=light]`) dan gelap (`[data-theme=dark]`). Skrip inline di `<head>` memasang `data-theme` sebelum paint dari pilihan di `localStorage` (Sistem/Terang/Gelap, tombol di sidebar & header HP). Token baru: `on-primary` (teks di atas primary; gelap di dark mode karena primary jadi lebih terang `#2DD4BF`) dan `inverse`/`on-inverse` (tooltip grafik). Landing tetap terang (`data-theme="light"` di pembungkusnya). Kontras dicek axe di setiap halaman dalam mode gelap.
- **Tidak memakai design system perusahaan mana pun.** Kira punya token dan komponennya sendiri karena ini proyek portfolio pribadi. Memakai brand atau aset milik perusahaan di portfolio publik berisiko soal hak kekayaan intelektual dan bisa terlihat seperti produk resmi.

---

## 12. Job terjadwal

| Job | Jadwal | Isi |
|---|---|---|
| `fx-daily` | Tiap hari kerja ±17.00 CET | Ambil kurs ECB, simpan USD/IDR (dan EUR/IDR untuk hitung silang), idempoten per `rate_date` |
| `news-hourly` | Tiap jam (atau sesuai limit plan) | Ambil RSS, upsert per `url`, beri tag kata kunci |
| `bi-rate` | Manual (skrip `task bi-rate:set`) | Setelah RDG BI; simpan tanggal berlaku + link sumber |
| `rules-monthly` *(setelah 8 minggu)* | Tanggal 1 tiap bulan | Jalankan aturan `month_start` (idempoten) |
| `invariants-nightly` | Tiap malam | Panggil cek invarian, kirim ke Sentry kalau gagal |

Semua job memanggil `POST /internal/jobs/*` di Go API dengan secret; Go API yang bekerja, jadi logikanya bisa dites.

**Implementasi (minggu 4):** Vercel Schedules hanya bisa memanggil *path* publik, sedangkan Go API privat (tanpa rewrite publik). Jadi jadwal di `vercel.json` memanggil `POST /api/jobs/{fx,news}` di web service; route itu memeriksa `CRON_SECRET` (dikirim Vercel), lalu meneruskan ke `/internal/jobs/*` lewat service binding dengan `JOBS_SECRET`. Tanpa secret, kedua endpoint membalas 404. Lokal/manual: `task jobs:run -- fx news` menulis langsung ke `DATABASE_URL`. USD/IDR disimpan sebagai hitung silang dari kurs EUR ECB dan ditandai begitu (ketentuan ECB). Feed RSS: Kontan (keuangan), detikFinance, ANTARA ekonomi-finansial; yang disimpan hanya judul, cuplikan ≤ 220 karakter tanpa HTML, dan link sumber.

---

## 13. Strategi testing

| Lapisan | Alat | Yang ditangkap |
|---|---|---|
| Engine (Go) | unit + golden + benchmark | Rumus salah, regresi performa |
| Paritas WASM | Node + `wasm_exec.js` di CI | WASM ≠ native |
| Ledger & alokasi | **property test (rapid)** + testcontainers | Jurnal tidak seimbang, invarian lintas buku rusak, reversal tidak mengembalikan saldo |
| API | integration test vs Postgres asli + validasi OpenAPI | Kontrak rusak, idempotensi gagal |
| Komponen | Vitest + Testing Library, Storybook interaction | Logika UI, format IDR/USD id/en |
| E2E | Playwright (alur demo: Beranda → Simulasi → AI) | Alur utama rusak |
| Visual | Playwright screenshot grafik (id/en, light/dark) | Grafik berubah tanpa sengaja |
| A11y | axe di Playwright | Pelanggaran aksesibilitas |
| AI | eval set (§8.4) | Angka karangan, rekomendasi produk, bahasa salah |
| Performa | Lighthouse CI + skrip INP slider | Melewati budget |

> **Implementasi (minggu 7):**
> - **Storybook 11** (`@storybook/nextjs-vite`, `apps/web/.storybook`): story di samping komponen, tema & bahasa dari toolbar. `@storybook/addon-vitest` menjalankan setiap story sebagai test di Chromium (render + `play` + axe, `a11y.test = "error"`): `task test:storybook`.
> - **Visual:** `apps/web/visual` memotret story grafik (terang & gelap) dari build Storybook statis. Baseline dibuat & dibandingkan di container `mcr.microsoft.com/playwright` (workflow `visual.yml`), karena render font beda per OS; baseline ditulis ulang lewat input `update` workflow itu. Story grafik memakai data contoh deterministik (`components/charts/fixtures.ts`), bukan API.
> - **Performa** (`apps/web/perf`, langkah di job e2e CI, ke build produksi): Lighthouse mobile (3 halaman × 3 run, median, throttling `devtools`). Bukan `simulate` (Lantern): hero Beranda di-stream dalam `<Suspense>`, dan kalau tiba setelah paint pertama Lantern menganggap semua chunk JS yang sudah diminta sebagai prasyarat LCP, sehingga LCP melonjak 0,9 → 3,8 s secara acak. Throttling sungguhan mengukur jeda stream apa adanya. Assertion yang gagal muncul sebagai anotasi run (`perf/annotate.mjs`) dengan budget skor ≥ 0,85, LCP ≤ 2,5 s, TBT ≤ 300 ms, CLS ≤ 0,1, JS ≤ 350 KB; INP slider simulator ≤ 200 ms dengan CPU 4× lebih lambat (Event Timing API). Hasil terakhir di README.

---

## 14. Keamanan & privasi
- **Isolasi data:** setiap query memakai `user_id` dari JWT, tidak pernah dari body request. Integration test memastikan user A tidak bisa membaca data user B. RLS = P2.
- **Akun demo:** read-only, di-reset tiap malam dari seed.
- **Rahasia** (API key gateway, secret job, DB URL) disimpan di env Vercel dan tidak pernah dikirim ke client.
- **AI:** butuh persetujuan; hanya ringkasan data yang dikirim; isi percakapan tidak disimpan di MVP.
- **Analytics & feedback:** tanpa cookie, tanpa email/nama/IP mentah; query string tidak pernah dikirim ke analytics maupun disimpan bersama feedback (§15).
- **UU PDP:** halaman privasi menjelaskan data apa yang disimpan, ada tombol ekspor JSON dan hapus akun (hard delete per user, termasuk ledger milik user itu: satu-satunya pengecualian aturan append-only, dijalankan oleh role khusus).
- **Backup:** branch Neon harian, terhapus otomatis setelah 7 hari (paket Free). Pemulihan lewat `ops/restore.sh`, yang menghapus ulang akun yang dihapus user sesudah cadangan dibuat. Panduan: `docs/BACKUP.md`.
- **Header keamanan:** CSP (izinkan `wasm-unsafe-eval` untuk WASM), HSTS, frame-ancestors none.
- **Rate limit** di Go API (per user + per IP) untuk endpoint tulis dan simulasi native.

## 15. Observability
- Log JSON (`slog`) dengan `request_id` yang diteruskan dari Next.js ke Go.
- Sentry untuk error frontend & backend.
  - **Implementasi (minggu 7):** DSN dari integrasi Sentry di Vercel Marketplace (tanpa DSN semua mati). Integrasi hanya mengisi `NEXT_PUBLIC_SENTRY_DSN`, jadi server Next.js dan Go API memakai `SENTRY_DSN` bila ada, lalu jatuh ke variabel itu. Server Next.js: `instrumentation.ts` (`onRequestError`). Browser: `instrumentation-client.ts` memuat SDK hanya saat error pertama (hemat ~60 KB JS per halaman). Go API: `sentry-go` di `cmd/api`, middleware `sentryhttp` untuk panic, dan error 5xx dari `writeErr` dengan tag `request_id` & pola route. Tanpa tracing/replay. `dataCollection` mematikan data user, cookie, header, query, body (isi chat), input/output AI, dan variabel stack (`lib/sentry.ts`). Pesan error disamarkan sebelum dikirim (nama yang dikutip, UUID, nominal; trigger ledger menulis saldo ke pesannya), breadcrumb dimatikan, dan path diganti pola route; pesan lengkap ada di log, dicocokkan lewat `request_id`. Dijaga test yang membaca event utuh: `lib/sentry.test.ts` dan `httpapi/sentry_test.go`.
- Metrik AI di `ai_usage_daily` per client per hari: pesan, jawaban, token, biaya, jawaban yang ditandai pemeriksa angka (`flagged`), latensi (jumlah & maksimum); ringkasan lewat `aiquota.DayStats`. Pass rate eval di `docs/evals.md` (minggu 6). Dashboard admin sederhana menyusul.
- Analytics tanpa cookie untuk sinyal validasi PoC.
  - **Implementasi (minggu 8):** Vercel Web Analytics (`components/analytics/PageViews.tsx`): tanpa cookie, tanpa identitas lintas hari, hanya page view. Query string & hash dibuang di `beforeSend` (`lib/analytics.ts`) karena URL simulator berisi angka pengunjung. Aktif setelah Web Analytics dinyalakan di dashboard project.
- **Feedback (minggu 8):** tombol "Kirim masukan" (sidebar di desktop, akhir halaman di HP) membuka `<dialog>`: penilaian membantu/tidak + pesan ≤ 1000 karakter. Server action → `POST /v1/feedback` → modul `feedback` (schema sendiri). Yang disimpan: path tanpa query, bahasa, penilaian, pesan, dan hash IP bergaram (hanya untuk batas 5/pengunjung/hari, 300 total/hari). Dibaca pemilik lewat `task feedback`.

## 16. ADR yang akan ditulis
1. Ledger double-entry append-only + invarian di database. **Ditulis:** `docs/adr/0001-ledger-double-entry.md`.
2. Amplop virtual sebagai buku kedua + invarian lintas buku. **Ditulis:** `docs/adr/0002-envelopes-and-payday-rules.md` (termasuk aturan gajian: rencana murni + alokasi idempoten).
3. Batas desimal vs float. **Ditulis:** `docs/adr/0003-decimal-boundary.md`.
4. Engine Go → WASM (TinyGo vs Go standar, ukuran terukur). **Ditulis:** `docs/adr/0004-engine-wasm.md` (Go standar tanpa `encoding/json` di WASM, 468 KB brotli).
4b. Component primitives: shadcn/Radix sebagai fondasi + React Aria untuk input nominal & tanggal (dibanding MUI, Ant Design, Mantine, Headless UI, Ark UI, Base UI).
5. Arsitektur AI: tool, bukan hitungan LLM; batasan "bukan nasihat investasi". **Ditulis:** `docs/adr/0005-ai-assistant-tools.md` (tool `{view, summary}`, cek angka pasca-jawaban, kuota di modul `aiquota`).
6. Lokasi tiap jenis state di frontend.
7. Auth: Better Auth + JWT ke Go (kunci publik lewat view `auth.v_jwks`).
8. Hosting: Vercel (Next.js + Go Functions) + Neon, region Singapura; API Go portabel via `http.Handler` + Dockerfile (dibanding Railway, Fly.io).
9. Desain kode: deep module + codebase ramah AI (kartu modul, AGENTS.md, kontrak eksplisit, feedback loop cepat).
10. Database per modul: satu schema Postgres per modul, view `v_*` sebagai antarmuka baca, FK searah dependensi (dibanding satu schema `app` dan database per service).

## 17. Risiko & pertanyaan terbuka

| Risiko | Mitigasi |
|---|---|
| Runtime Go di Vercel Functions kurang umum / ada batasan | Spike di minggu 1 hari pertama; fallback: Dockerfile yang sama dijalankan di Fly.io / Railway (atau Cloud Run) |
| TinyGo tidak mendukung sesuatu yang dipakai engine | Engine dibatasi ke fungsi murni; fallback ke Go standar (file lebih besar, dimuat lazy) |
| Cold start Neon membuat demo terasa lambat | Skeleton UI; job ringan berkala menjaga DB tetap hangat hanya kalau perlu |
| Biaya AI bocor | Batas harian per user + budget global + model kecil default |
| Feed RSS berubah/ditutup | Adapter per sumber; tampilkan "berita tidak tersedia" tanpa merusak Beranda |

**Pertanyaan untuk kamu:**
1. ~~Nama produk~~ → **Kira** ("Kira: Asisten Keuangan"). Persona asisten AI juga bernama Kira.
   - Pengecekan (10 Des 2026):
     - **Play Store & App Store (ID):** tidak ada aplikasi perencanaan keuangan pribadi Indonesia bernama Kira. Yang bersinggungan: KIRA.id (AI chat bisnis, Indonesia, domain `kira.id`), Kira AI (asisten umum), Kira Financial (broker UEA), Kira (pembayaran bisnis).
     - **PDKI (kelas 9/36/42):** hanya KIRA kelas 9 (Dynabook, kadaluarsa) dan KIRA STUDIO kelas 42 (arsitektur); tidak ada di kelas 36. Konsultasikan ke konsultan KI sebelum mendaftarkan merek.
     - **GitHub:** `github.com/kira` dipakai Kira Talent, tidak masalah karena repo ada di akun sendiri (`<username>/kira`).
   - Domain kandidat: `tanyakira.id`, `kira.my.id`, `kirafinance.app` (belum dicek).
2. ~~Akun demo~~ → **read-only** (hanya baca, dry-run, simulasi, dan AI).
3. ~~Desktop~~ → **cukup responsif** (layout 2 kolom dari komponen mobile yang sama; tidak ada desain desktop khusus).
