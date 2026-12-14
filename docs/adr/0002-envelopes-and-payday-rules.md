# ADR 0002: Amplop sebagai buku kedua; aturan gajian = rencana murni + alokasi idempoten

- Status: diterima (minggu 4)
- Konteks TD: §2.2 Peta modul (ledger, budget), §4 (envelopes, allocation_*, budget.*), §10.3

## Konteks

Anggaran amplop ("setiap rupiah punya tugas") butuh dua hal yang sering bertabrakan: uang di
amplop harus selalu sama dengan uang di rekening, dan aturan gajian ("isi tagihan bulan depan,
Rp 4 jt investasi, sisanya 40/40/20 ke tujuan") harus bisa dicoba (dry-run) dan dijalankan tanpa
pernah membagi gaji yang sama dua kali.

## Keputusan

- Amplop adalah **buku double-entry kedua** (`allocation_entries` + `allocation_postings`),
  dimiliki `ledger`. Jurnal yang menyentuh rekening on-budget otomatis ditulis cerminnya di
  transaksi yang sama. Constraint trigger lintas buku menjaga
  `Belum dialokasikan + Σ amplop = Σ saldo rekening on-budget`.
- Modul `budget` hanya memiliki **rencana**: budget bulanan, aturan, riwayat run. Ia tidak menulis
  uang sendiri; ia memanggil `ledger.AllocateFromUnassigned`.
- Pembagian dihitung oleh satu **fungsi murni** `MakePlan` (aksi berurutan, dibulatkan ke bawah ke
  rupiah utuh, tidak pernah melebihi sisa gaji). `Preview` dan `Run` sama-sama memakainya, jadi
  dry-run tidak mungkin berbeda dari hasil run untuk gaji yang sama.
- **Exactly-once per gaji**: `rule_runs` UNIQUE (rule_id, trigger_ref = id jurnal gaji), dan
  entri alokasi memakai idempotency key `rule:<rule>:<jurnal>`. Run yang terputus di antara dua
  penulisan aman diulang; run kedua mengembalikan run lama (`replayed`).
- Akun demo boleh dry-run, tapi `POST /rules/{id}/run` mengembalikan 403 `DEMO_READ_ONLY`.

## Alternatif yang ditolak

- Budget sebagai kolom kategori di transaksi: tidak bisa memindah uang antar amplop tanpa
  transaksi palsu, dan "uang belum bertugas" tidak punya tempat.
- Satu transaksi DB lintas modul (budget menulis ledger langsung): melanggar "satu penulis per
  schema"; idempotency key memberi jaminan yang sama tanpa itu.

## Konsekuensi

- (+) Seed Raka menjalankan aturan yang sama untuk 11 gaji; riwayatnya terlihat di halaman Anggaran.
- (+) Kekurangan gaji terlihat eksplisit di dry-run (`short`), tidak ada amplop yang dipaksa minus.
- (−) Saldo amplop boleh negatif (belanja melebihi amplop = "jebol"); itu disengaja dan ditampilkan.
