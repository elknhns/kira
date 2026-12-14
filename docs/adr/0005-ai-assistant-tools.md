# ADR 0005: Asisten AI memanggil tool, tidak menghitung sendiri

- Status: diterima (minggu 5)
- Konteks TD: §8 Asisten AI, §14 Keamanan & privasi; PLAN §3.7

## Konteks

"Kapan aku bisa DP rumah?" adalah pertanyaan angka. LLM pandai merangkai kalimat tapi tidak
bisa diandalkan untuk berhitung, dan di Indonesia memberi nasihat investasi adalah profesi yang
diatur OJK. Biayanya juga harus tetap di dalam budget proyek portofolio (US$5–10/bulan) walau
halaman demo terbuka untuk siapa saja tanpa login.

## Keputusan

1. **Semua angka datang dari tool.** Tujuh tool read-only memanggil Go API: kekayaan bersih, arus
   kas, tujuan, utang & rasio cicilan, amplop, pasar, dan `run_projection`. Proyeksi dijalankan
   oleh engine yang sama dengan simulator (ADR 0004), lewat endpoint native baru
   `POST /v1/simulation/run`. Input-nya dirakit di web dengan `buildInputs` dan preset skenario
   yang sama dengan slider, jadi kartu di chat dan grafik di simulator tidak bisa berbeda.
2. **`view` untuk UI, `summary` untuk model.** Tiap tool mengembalikan data lengkap untuk kartu
   (titik grafik, daftar amplop) dan ringkasan agregat untuk LLM (`toModelOutput`). Ringkasan
   tidak berisi ID, nomor rekening, atau deskripsi transaksi mentah. Prompt tetap kecil (murah)
   dan data yang keluar dari Kira minimal.
3. **Pemeriksa angka setelah jawaban.** Setiap nominal bermata uang/bersatuan, persen, dan angka
   ≥ 1.000 di jawaban dicocokkan dengan `summary` tool dan pesan user, dengan toleransi sesuai
   pembulatan yang ditulis ("Rp 1,3 M" boleh mewakili 1,25 M; "Rp 200 juta" tidak boleh mewakili
   191 juta). Angka asing tidak dihapus: UI menampilkan peringatan dan server mencatatnya
   (bahan eval minggu 6).
4. **Batas biaya berlapis.** Modul Go `aiquota` mencatat pesan, token, dan biaya per hari per
   client (hash IP bergaram, bukan IP mentah): 20 pesan/client/hari, 500 pesan/hari total, dan
   budget US$8/bulan. Di atasnya, budget keras AI Gateway US$10/bulan untuk seluruh tim, supaya
   pengunjung melihat pesan ramah "kuota habis" dulu, bukan error Gateway.
5. **Model kecil, string di config.** Default `anthropic/claude-haiku-5.5` (US$0,10 / 0,50 per
   juta token input/output saat ditulis); bisa diganti lewat `AI_MODEL` tanpa ubah kode.
6. **Persetujuan dan privasi.** Chat baru bisa dipakai setelah layar persetujuan (apa yang
   dikirim, siapa yang memproses, apa yang dicatat). Isi percakapan tidak disimpan di server;
   history hanya ada di tab browser dan 10 pesan terakhir yang dikirim tiap giliran.

## Alternatif yang ditolak

- **Biarkan LLM menghitung dari data mentah.** Lebih sedikit kode, tapi angka tidak bisa
  dipercaya dan prompt membengkak. Bertentangan dengan inti produk ("dari angkamu sendiri").
- **Jalankan engine WASM di route Next.js.** Mungkin, tapi menambah runtime kedua di server.
  Go API sudah punya engine native dengan encoder yang sama (paritas byte).
- **Batas pemakaian di memori route.** Tidak bekerja di serverless (instance berganti-ganti).
  Postgres sudah ada dan tabel `aiquota.ai_usage_daily` sudah dirancang sejak minggu 1.
- **Simpan percakapan untuk analitik.** Ditunda (P2): butuh kebijakan retensi dan hapus data.

## Konsekuensi

- Pertanyaan yang tidak bisa dijawab tool ("kalau cicilan HP 2 juta?") dijawab jujur sebagai
  "belum bisa dihitung"; tool baru (skenario kustom, Monte Carlo) menyusul di minggu 6.
- Pemeriksa angka bisa memberi alarm palsu untuk angka yang diturunkan dengan benar (mis. selisih
  dua tanggal). Itu disengaja: lebih baik ditandai daripada lolos; eval minggu 6 mengukurnya.
- **Minggu 6:** `get_financial_health` dan `run_monte_carlo` ditambahkan; skenario menikah & tanggung
  orang tua bisa diatur lewat parameter tool. Eval 15 kasus (`docs/evals.md`) menunjukkan pemeriksa
  angka menangkap hitungan buatan model sendiri (mis. menjumlah kategori). Selisih waktu kini
  dihitung server (`delay_vs_baseline`) dan angka preset skenario dianggap angka yang dikenal.
- Biaya per giliran bisa diamati dari `ai_usage_daily` dan log AI Gateway (tag `kira-chat`).
