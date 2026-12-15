// Package ledger adalah satu-satunya penulis kedua buku Kira: buku jurnal
// (double-entry, per mata uang) dan buku alokasi amplop (IDR). Modul lain
// tidak boleh menulis ke schema `ledger`.
//
// Antarmuka publik:
//   - CreateAccount, Accounts: daftar akun beserta saldonya.
//   - OpenAccount / PostOpening: akun aset/utang + jurnal pembuka lawan ekuitas "Saldo awal"
//     per mata uang (idempoten per akun).
//   - RenameAccount, ArchiveAccount: ubah nama; arsip hanya untuk saldo nol (ErrAccountNotEmpty),
//     riwayat tetap ada dan akun arsip tidak bisa diposting lagi.
//   - Post: catat satu jurnal. Kalau jurnal menyentuh akun on-budget, cerminnya
//     di buku amplop ikut ditulis dalam transaksi yang sama.
//   - CreateEnvelope, Envelopes, Move: amplop dan perpindahan dana antar amplop.
//   - AllocateFromUnassigned: bagi dana Belum dialokasikan ke beberapa amplop dalam satu
//     entri (dipakai aturan gajian modul budget), idempoten per key.
//   - EnvelopeActivity: arus uang riil per amplop dalam rentang tanggal.
//   - Entries: riwayat jurnal (cursor), opsional per akun.
//   - Record: transaksi user (pengeluaran, pemasukan, transfer, tukar valas lewat ekuitas
//     "Selisih kurs" per mata uang) → jurnal seimbang lewat Post. Categories/CreateCategory:
//     kategori = akun income/expense, plus amplop terakhir per kategori untuk isian otomatis.
//   - Reverse: jurnal balik untuk koreksi; cermin amplop ikut dibalik ke amplop asal.
//   - BalancesAt: saldo akun aset & utang pada beberapa tanggal (seri kekayaan bersih).
//   - Flows: total pendapatan & beban per akun dalam rentang tanggal (arus kas).
//
// Invarian (ditegakkan oleh database, lihat db/migrations/00001_init.sql):
//  1. Setiap jurnal seimbang per mata uang (ErrUnbalanced).
//  2. Setiap entri alokasi berjumlah nol.
//  3. Σ amplop (kecuali pool) = −pool = Σ saldo akun on-budget.
//  4. Append-only: koreksi lewat jurnal balik, tidak pernah UPDATE/DELETE.
//
// Konvensi tanda: posting + = debit, − = kredit. Accounts mengembalikan saldo
// "natural": aset positif, utang positif (jumlah yang masih harus dibayar).
//
// Dilarang: float64 untuk nominal; error Postgres mentah keluar dari modul.
//
// Test: task test:api -- ./internal/ledger/... (butuh TEST_DATABASE_URL)
package ledger
