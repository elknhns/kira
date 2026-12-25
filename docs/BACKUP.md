# Backup & pemulihan database production

| | |
|---|---|
| Tempat | Branch Neon `backup-YYYY-MM-DD` di project yang sama |
| Jadwal | Tiap hari ±03.17 WIB, `.github/workflows/backup.yml` → `ops/neon-backup.sh` |
| Masa simpan | **7 hari**, dihapus otomatis oleh Neon. Dijanjikan di `/privacy` |
| Data yang bisa hilang | ≤ 6 jam terakhir: pulih ke menit mana pun (bawaan Neon Free). Lebih lama dari itu: sampai ±24 jam |
| Tidak melindungi dari | Project atau akun Neon hilang: semua cadangan ada di dalamnya |

## Batas paket Free
- 10 branch per project: `main` + 7–8 cadangan harian, jadi sisa sekitar satu untuk cadangan manual.
- 1 GB per project, dihitung dari **jumlah ukuran semua branch**. Dengan 8 branch, database harus di bawah ±125 MB. Workflow memberi peringatan di 70%.

## Pasang (sekali)
1. Neon: buat API key **khusus project ini** (project-scoped), bukan key seluruh akun.
2. GitHub › Settings › Secrets and variables › Actions: secret `NEON_API_KEY`, dan *variable* `NEON_PROJECT_ID` (Neon › Settings). Tanpa variabel itu jadwalnya tidak jalan.
3. Actions › Backup database › Run workflow, lalu pastikan branch muncul di Neon dengan kolom **Expires** terisi.

GitHub mematikan workflow terjadwal di repo publik yang 60 hari tanpa aktivitas; nyalakan lagi dari tab Actions.

## Sebelum migrasi production
Buat branch manual dari `main` (Current data, hapus otomatis **7 hari**). Jangan tanpa tanggal hapus: branch itu berisi data user.

## Memulihkan
**Jangan memakai "Restore from another branch" di Neon.** Itu menyisakan branch lama yang tidak bisa dihapus, padahal isinya data user, dan akun yang sudah dihapus user hidup lagi.

`ops/restore.sh` mengganti isi target dengan cadangan **dan menghapus ulang akun yang dihapus user setelah cadangan dibuat**, dalam satu transaksi. Gagal di mana pun berarti target tidak berubah.

1. Hentikan perubahan data dulu bila bisa; yang ditulis setelah script mulai akan hilang.
2. Buat branch manual dari `main` (7 hari), untuk membatalkan pemulihan.
3. Di Neon, buka branch cadangan dan tambahkan compute (cadangan dibuat tanpa compute). Kalau kerusakannya ≤ 6 jam lalu, buat branch baru dari `main` dengan **Past data** sebagai sumber; datanya lebih baru.
4. Dari terminal, dengan URL tanpa `-pooler`. `pg_dump` harus sama atau lebih baru dari versi Postgres di Neon.
   ```bash
   ( read -rs "SOURCE_URL?URL cadangan: "; echo; read -rs "TARGET_URL?URL main: "; echo; export SOURCE_URL TARGET_URL; ops/restore.sh )
   ```
5. Periksa ringkasannya sebelum mengetik konfirmasi. Daftar akun yang dihapus ulang diambil dari target, jadi kalau tabel user target ikut rusak, angkanya tidak wajar: batalkan.
6. Redeploy di Vercel supaya koneksi lama dibuang. Kalau versi migrasi hasilnya lebih lama dari kode, jalankan migrasi yang kurang.

Cadangan dari sebelum migrasi `00009` tidak punya `privacy.purge_user`; script gagal dengan aman kalau ada akun yang perlu dihapus ulang.

## Latihan
Pulihkan ke branch uji, bukan `main`: buat branch dari `main` (hapus otomatis 1 hari) dan pakai URL-nya sebagai target.

| Tanggal | Sumber → target | Hasil |
|---|---|---|
| 2026-12-26 | Postgres 17 lokal, database sementara | Lolos: isi sama dengan cadangan tanpa akun yang dihapus; gagal di tengah tidak mengubah target |
| *belum* | Neon | |
