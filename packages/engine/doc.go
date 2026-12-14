// Package engine adalah engine simulasi keuangan Kira: fungsi murni tanpa I/O.
//
// Kartu modul
//
//   - Project(Input) Result: proyeksi bulanan satu skenario (dana likuid nominal & riil,
//     kapan tiap tujuan tercapai, cicilan KPR bila ada).
//   - MonteCarlo(MCInput) MCResult: skenario yang sama di banyak jalur dengan return acak
//     (seed tetap, PCG): persentil 10/50/90 per bulan, peluang tiap tujuan tercapai tepat
//     waktu, peluang KPR terbeli, peluang kekurangan dana.
//   - Event: kpr, market_dip, lump_sum (uang masuk/keluar sekali, mis. pernikahan),
//     monthly_change (tabungan per bulan berubah, mis. menanggung orang tua).
//   - Satu-satunya tempat di Kira yang boleh memakai float64 untuk uang: ini simulasi,
//     bukan pembukuan. Hasilnya dibulatkan ke rupiah saat diserialisasi.
//   - Dipakai dua sisi: native (API, tool AI) dan WASM di browser (cmd/wasm). Keduanya
//     harus menghasilkan JSON yang identik (test paritas).
//   - Dilarang import net/*, os, database/sql, atau decimal (dicek CI).
//
// Model (sengaja sederhana dan dijelaskan di UI):
//   - Satu "kantong" dana likuid yang tumbuh dengan return tahunan (dimajemukkan bulanan).
//   - Tiap bulan ditambah tabungan bulanan. Cicilan yang lunas membebaskan nominalnya
//     menjadi tabungan tambahan; KPR mengurangi tabungan sebesar angsurannya.
//   - Nilai riil = nominal dibagi indeks inflasi sejak bulan awal.
//   - Tujuan diurutkan: tujuan ke-n tercapai saat saldo ≥ jumlah target tujuan 1..n
//     (mis. DP rumah baru dianggap siap bila dana darurat tetap utuh).
package engine
