# ADR 0001: Ledger double-entry append-only, invarian dijaga database

- Status: diterima (minggu 1, ditulis minggu 4)
- Konteks TD: §4 Desain database, §5 Aturan uang

## Konteks

Semua angka di Kira (kekayaan bersih, arus kas, baseline simulasi, nanti jawaban AI) diturunkan
dari catatan transaksi. Kalau catatan itu bisa diam-diam tidak seimbang atau diubah, setiap layar
bisa salah tanpa ada yang tahu. Pilihan umum di aplikasi anggaran: satu tabel `transactions`
dengan nominal bertanda dan kolom yang bisa di-UPDATE.

## Keputusan

- Pembukuan **double-entry**: satu jurnal punya ≥ 2 posting, dan jumlah posting per mata uang = 0.
- **Append-only**: jurnal dan posting tidak pernah di-UPDATE/DELETE. Koreksi = jurnal balik
  (`Reverse`), dan satu jurnal hanya bisa dibalik sekali.
- Invarian ditegakkan **database**, bukan hanya kode Go: constraint trigger DEFERRED untuk
  keseimbangan (dicek saat commit), trigger yang menolak UPDATE/DELETE, idempotency key unik
  per user. Modul `ledger` satu-satunya penulis schema `ledger`.

## Konsekuensi

- (+) Jalur kode apa pun (handler, seed, skrip manual, bug) tidak bisa menulis jurnal yang
  tidak seimbang atau menulis ulang sejarah. Test DB membuktikannya terhadap Postgres sungguhan.
- (+) Riwayat koreksi terlihat di UI (entri yang dibalik), seperti pembukuan sungguhan.
- (−) Lebih banyak tabel dan posting per transaksi; pengeluaran sederhana jadi 2 baris.
- (−) Kesalahan data tidak bisa "dihapus"; `task db:reset` adalah satu-satunya cara mengulang seed.
