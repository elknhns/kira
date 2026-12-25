# Kira: peta repo untuk agen AI dan kontributor

Kira adalah simulator keuangan pribadi (proyek portofolio). Desain lengkap: `docs/TECH_DESIGN.md` (TD), rencana: `docs/PLAN.md`.

## Struktur
- `services/api/`: Go API (chi). Satu folder di `internal/` = satu modul dengan kartu di `doc.go` atau komentar package. Baca kartunya dulu, bukan seluruh isi modul.
  - `ledger`: satu-satunya penulis buku jurnal & buku amplop. Transaksi user lewat `Record` (pengeluaran/pemasukan/transfer/valas); kategori = akun income/expense.
  - `budget`: budget bulanan, aturan gajian (dry-run `Preview` = `Run` lewat `MakePlan`; `Run`/`Skip` hanya setelah user konfirmasi, tidak otomatis; `Undo` = jurnal balik amplop, lalu gaji boleh dijalankan lagi), buat & arsip amplop (arsip ditolak bila dipakai aturan). Tidak menulis uang sendiri; memanggil `ledger`.
  - `market`: kurs ECB, BI-Rate, berita RSS. `credit`: limit & cicilan. `reports`: ringkasan baca-saja.
  - `profile`: pengaturan user + onboarding (`POST /v1/onboarding` sekali di akhir wizard, aman diulang: get-or-create per nama). Memanggil `ledger` & `budget`.
  - `importer`: impor mutasi CSV (`Parse` murni; `Preview` tandai sudah diimpor/mungkin dobel + saran kategori; `Commit` lewat `ledger.Record`, key `import:<akun>:<hash>`). Simpan pemetaan kolom per akun, bukan file.
  - `aiquota`: kuota pesan & budget asisten AI (per klien hash-IP, per hari, per bulan).
  - `privacy`: ekspor JSON & hapus akun (UU PDP) lewat fungsi SQL `privacy.export_user` / `purge_user`; satu-satunya pengecualian ledger append-only. Pemakaian AI dianonimkan, bukan dihapus. Tabel baru ber-`user_id` wajib masuk `purge_user` (test memeriksa katalog).
  - `feedback`: masukan pengunjung (tanpa data pribadi, batas harian per hash-IP). `task feedback` untuk membacanya.
  - `auth`: verifikasi JWT dari Better Auth (kunci publik lewat view `auth.v_jwks`). Tabel `auth.*` lain milik Next.js.
  - `httpapi`: handler tipis + pemetaan error. `platform`: config, DB, transaksi.
  - `db/migrations` (goose), `db/queries/<modul>` (sqlc → `internal/<modul>/store`).
- `ops/`: backup harian Neon & pemulihan database (`docs/BACKUP.md`). Masa simpan 7 hari dijanjikan di `/privacy`. Log GitHub Actions publik: jangan cetak respons API Neon.
- `packages/engine/`: engine simulasi Go murni (kartu di `doc.go`); `cmd/wasm` → `apps/web/public/engine/engine.wasm` (di-commit). Di web: `apps/web/lib/engine` (worker + `useProjection`).
- `packages/api-spec/openapi.yaml`: kontrak API, sumber kebenaran Go & TS.
- `packages/api-client`: client TS hasil generate.
- `apps/web`: Next.js (App Router) + next-intl (`/id`, `/en`).
  - Login: Better Auth di `lib/auth` (route `app/api/auth`, halaman `/login`). `api()` menyisipkan JWT (sesi user, atau user demo bila tanpa sesi).
  - Transaksi: `features/transactions` (`/transactions`, `/transactions/new`, tombol + Tambah cepat di AppShell untuk user bersesi). `POST /v1/entries` wajib header `Idempotency-Key` (dibuat browser sekali per isian form).
  - Anggaran: `features/budget` (`/budget?month=YYYY-MM`). Untuk user bersesi: editor amplop (budget per bulan, pindah dana dengan `Idempotency-Key`, ganti nama, urutan, arsip), editor aturan, kartu "Gaji masuk" (gaji ≤35 hari yang belum dijalankan) dengan Jalankan/Lewati, dan Batalkan di run terakhir.
  - Impor: `features/import` (`/transactions/import`). File dibaca di Go lewat server action (batas body 2 MB di `next.config.ts`), disimpan per 100 baris.
  - Onboarding: `features/onboarding` (wizard `/onboarding`); `OnboardingGate` di layout `(app)` mengarahkan user bersesi yang belum onboarding. Tulis-baca akun (tambah/ganti nama/arsip) hanya tampil untuk user bersesi; demo hanya-baca di Go.
  - Pengaturan & privasi: `features/privacy` (`/settings`: unduh data lewat `/api/me/export`, hapus akun dengan konfirmasi ketik kata, hanya user bersesi; `/privacy`: kebijakan privasi UU PDP). Teks kebijakan harus cocok dengan kode: data yang disimpan, pemroses pihak ketiga, atau perilaku hapus akun berubah → perbarui namespace `Privacy` + tanggalnya.
  - `features/kira`: asisten AI (route `app/api/chat`). Semua angka dari tool; LLM tidak menghitung (ADR 0005). Eval di `features/kira/evals` (`task eval`, hasil `docs/evals.md`).

## Perintah
- `task --list`: semua perintah.
- `task gen`: setelah mengubah SQL atau `openapi.yaml`.
- `task engine:build`: setelah mengubah `packages/engine`; commit `engine.wasm` + `wasm_exec.js`. `task test:engine`: test Go + paritas WASM (`go test -update` bila golden memang berubah).
- `task test:api -- ./internal/ledger/...`: test satu modul Go (butuh Postgres di :5433).
- `task db:reset`: database lokal dari nol + seed persona Raka. `task jobs:run -- fx news`: isi kurs & berita asli.
- `task invite -- -note …`: buat kode undangan beta (sekali pakai).
- `task bi-rate:set -- -pct … -date … -url …`: setelah RDG BI (BI-Rate diisi manual, bukan scraping).
- `task test:e2e`: smoke test Playwright + axe ke app yang sedang jalan (lokal: `PLAYWRIGHT_CHANNEL=chrome`).
- `task check`: semua yang dicek CI.
- `task test:storybook`: setiap story jadi test (render, `play`, a11y). Story ditulis di samping komponennya (`*.stories.tsx`); data grafik contoh di `components/charts/fixtures.ts`.
- Grafik berubah dengan sengaja: jalankan workflow GitHub "Visual" dengan input `update` untuk menulis ulang baseline screenshot (jangan buat baseline di macOS).
- Warna lewat token (`app/globals.css`), tidak hard-code: dark mode hanya memetakan ulang token. Teks di atas `bg-primary` memakai `text-on-primary`.
- `task eval`: eval asisten Kira ke API lokal (butuh `AI_GATEWAY_API_KEY`, ada biaya); jalankan setelah mengubah prompt atau tool.

## Aturan yang tidak boleh dilanggar
- Uang: `decimal.Decimal` di Go, string di JSON & TS. Tidak pernah `float64`/`Number()` (kecuali engine simulasi dan `toPlotValue` di `apps/web/lib/money` untuk geometri grafik). Rasio & persen dihitung server.
- Ledger append-only; koreksi lewat jurnal balik. Invarian dijaga database (lihat `00001_init.sql`).
- Modul hanya membaca schema modul lain lewat antarmuka Go atau view `v_*`.
- `user_id` selalu dari JWT (`userFrom(r)`), tidak pernah dari body/query. Endpoint baru masuk ke `internal/httpapi/isolation_test.go`.
- Kode generated (`store/`, `api.gen.go`) tidak diedit manual.
- Identifier dalam bahasa Inggris; teks UI lewat i18n.
