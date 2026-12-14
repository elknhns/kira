# ADR 0003: Uang selalu desimal; float hanya di engine proyeksi dan geometri grafik

- Status: diterima (minggu 1, ditulis minggu 4)
- Konteks TD: §5 Aturan uang & presisi

## Konteks

`0.1 + 0.2 ≠ 0.3` di float. Untuk saldo dan pembagian gaji, selisih satu rupiah pun terlihat
(dan merusak invarian kedua buku). Di sisi lain, proyeksi 10–40 tahun dengan asumsi return dan
inflasi adalah perkiraan, dan grafik butuh angka untuk koordinat piksel.

## Keputusan

- Go: `shopspring/decimal`. Postgres: `numeric(19,4)` (kurs `numeric(20,10)`).
  JSON & TypeScript: **string** (skema OpenAPI `Money`). Rasio dan persen dihitung server.
- Dua pengecualian yang terdokumentasi:
  1. **Engine simulasi** (`packages/engine`) memakai float64: memodelkan masa depan yang tidak
     pasti, bukan saldo; hasil dibulatkan ke rupiah. CI melarang engine meng-import `decimal`.
  2. **`toPlotValue`** di `apps/web/lib/money`: satu-satunya tempat string uang menjadi number,
     dan hanya untuk geometri grafik. Teks yang dibaca pengguna selalu diformat dari string.
- Pembagian aturan gajian dibulatkan **ke bawah** ke rupiah utuh; sisanya tetap di Belum dialokasikan.

## Konsekuensi

- (+) Nominal yang ditampilkan sama persis dengan yang tersimpan, di dua bahasa dan dua format angka.
- (−) Penjumlahan di frontend tidak boleh dilakukan; server harus mengirim total yang dibutuhkan
  UI (mis. `envelopes_total`, `used`, `fraction`).
