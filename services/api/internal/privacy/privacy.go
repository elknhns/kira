// Package privacy menjalankan hak user atas datanya (UU PDP): ekspor dan hapus semua data.
//
// Kartu modul
//
//   - Export(user): semua data user sebagai satu dokumen JSON (format "kira-export" versi 1):
//     login (tanpa rahasia), pengaturan, akun + limit + cicilan, jurnal + posting, amplop +
//     budget + goal, buku amplop, aturan + run, skenario, pemetaan impor, pemakaian AI per hari.
//     Nominal berupa string. Dibangun di SQL (privacy.export_user) dalam satu snapshot.
//   - Delete(user): hard delete semua schema milik user, termasuk login di auth.*, dalam satu
//     statement (privacy.purge_user). Satu-satunya pengecualian ledger append-only (TD §14):
//     trigger ledger hanya mengizinkan DELETE baris milik user yang sedang di-purge.
//   - Pengecualian hapus: pemakaian AI dilebur ke user nol (client kosong), bukan dihapus,
//     supaya batas global aiquota tidak "lupa" biaya yang sudah keluar. Undangan tetap tercatat
//     terpakai dengan used_email '(dihapus)'.
//   - Belum ditangani: jawaban AI yang masih di-stream saat purge bisa mencatat ulang satu baris
//     pemakaian dengan user_id lama (aiquota.Record dipanggil setelah jawaban selesai).
//   - Melintasi batas modul dengan sengaja: hapus akun harus atomik. Tabel baru yang punya
//     user_id wajib ditambahkan ke purge_user; privacy_test memeriksa semua kolom user_id.
//   - Pemanggil wajib menolak user demo (httpapi.writable).
//
// Test: task test:api -- ./internal/privacy/...
package privacy

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Privacy struct{ db *pgxpool.Pool }

func New(db *pgxpool.Pool) *Privacy { return &Privacy{db: db} }

// Export mengembalikan JSON siap diunduh. User tanpa data apa pun tetap mendapat dokumen
// dengan daftar kosong (bukan error), supaya hasilnya bisa diperiksa.
func (p *Privacy) Export(ctx context.Context, user uuid.UUID) (json.RawMessage, error) {
	var doc []byte
	if err := p.db.QueryRow(ctx, `SELECT privacy.export_user($1)`, user).Scan(&doc); err != nil {
		return nil, fmt.Errorf("privacy: ekspor: %w", err)
	}
	return doc, nil
}

// Delete menghapus semua data user. Aman diulang: user yang sudah terhapus tidak membuat error.
func (p *Privacy) Delete(ctx context.Context, user uuid.UUID) error {
	if _, err := p.db.Exec(ctx, `SELECT privacy.purge_user($1)`, user); err != nil {
		return fmt.Errorf("privacy: hapus: %w", err)
	}
	return nil
}
