# ADR 0004: Engine simulasi Go → WASM dengan Go standar, tanpa encoding/json di WASM

- Status: diterima (minggu 3)
- Konteks TD: §7 Engine simulasi, §3 (baris WASM: "TinyGo, fallback Go standar; diputuskan setelah diukur")

## Konteks

Simulator harus bereaksi saat slider digeser (target < 100 ms di HP menengah) dan memakai
engine yang sama dengan sisi server (tool AI minggu 5). Engine ditulis sekali di Go murni
(`packages/engine`) lalu dikompilasi ke WebAssembly dan dijalankan di Web Worker.

Yang perlu diputuskan: toolchain WASM dan cara mengirim data antara JS dan Go.

## Pengukuran (Go 1.27.1, `-trimpath -ldflags="-s -w"`)

| Varian | Mentah | gzip -9 | brotli |
|---|---|---|---|
| Go standar + `encoding/json` | 4,45 MB | 1,22 MB | 908 KB |
| Go standar, tanpa `encoding/json` (dipilih) | 2,09 MB | 610 KB | 468 KB |
| Batas bawah: runtime Go + `syscall/js` saja | 1,99 MB | 584 KB | 449 KB |
| TinyGo | belum diukur | | |

`encoding/json` menarik `reflect`, `fmt`, dan `os`, dan menggandakan ukuran file.

Waktu `Project` native: ±1,3 µs per skenario 10 tahun (`go test -bench Project`).
Latensi slider → angka di layar (build produksi, Chrome di Mac, 60 geseran): p50 3,7 ms,
p95 8,8 ms, maks 14,4 ms. Belum diukur di HP sungguhan (dijadwalkan minggu 7/8).

## Keputusan

1. **Go standar** (`GOOS=js GOARCH=wasm`), bukan TinyGo. Tidak menambah toolchain di
   lokal dan CI, selalu mengikuti versi Go terbaru, dan semua stdlib didukung.
2. **Tanpa `encoding/json` di WASM.** Input dibaca langsung dari objek JS
   (`cmd/wasm/decode.go`). Hasil ditulis oleh encoder kecil `Result.AppendJSON` yang
   dipakai juga oleh sisi native, jadi keluarannya byte-identik. Test
   `TestAppendJSONMatchesEncodingJSON` memastikan encoder itu sama persis dengan
   `encoding/json`.
3. **Artefak di-commit**: `apps/web/public/engine/engine.wasm` dan
   `apps/web/lib/engine/wasm_exec.js` (dibundel ke worker). Build Vercel untuk web tidak
   butuh Go. Toolchain di-pin (`toolchain go1.27.1` di `packages/engine/go.mod`) supaya
   build bisa diulang byte-identik. CI membangun ulang dan gagal bila berbeda.
4. **Test paritas** (`packages/engine/scripts/parity.mjs`): fixture di
   `testdata/fixtures` dijalankan di WASM (Node) dan dibandingkan byte-per-byte dengan
   golden dari Go native.
5. Engine dimuat **lazy** hanya oleh halaman yang memakainya, dalam satu worker per tab
   (`lib/engine/useProjection.ts`); saat slider digeser cepat, permintaan usang dibuang.

## Konsekuensi

- 468 KB brotli tetap jauh di atas budget JS awal 200 KB, tapi tidak memblokir render:
  halaman dan data baseline tampil dulu, engine menyusul di worker.
- Menambah field di `Result` berarti memperbarui `AppendJSON` (test di atas akan gagal
  kalau lupa) dan `decode.go` untuk field input baru (test paritas akan gagal).
- API (`services/api`) belum meng-import engine: service api di Vercel dibangun dari
  `services/api` saja, jadi `go.work` di root tidak terbaca. Untuk tool AI
  `run_projection` (minggu 5) perlu jalan keluar: `replace` + vendoring, atau
  memindahkan engine ke dalam module api.
- Pertimbangkan TinyGo lagi kalau ukuran jadi masalah nyata di HP (target ±150–300 KB),
  setelah dukungan versi Go-nya menyusul.
