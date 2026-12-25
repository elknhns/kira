# Kira — Rencana Requirements (v5)

> **Status:** v4.5 (semua keputusan besar sudah diambil), sekarang dalam bahasa Indonesia. Versi sebelumnya (v3, bahasa Inggris) ada di [archive/PLAN-v3-en.md](archive/PLAN-v3-en.md).
> Milestone 1–8 (§6) selesai. Fase sekarang: **beta tertutup** (§11): kode M9, M10 & M12 selesai, M11 kurang impor PDF, M13 sebagian (ekspor & hapus akun, kuota AI per user, halaman privasi).
> **Tech design:** [TECH_DESIGN.md](TECH_DESIGN.md) · **Prototype:** https://claude.ai/artifact/MFG2SCbtm7dyvfwJENkHSe

## Perubahan di v4
- **Pilar baru: Asisten Keuangan AI** (§3.7). AI ini membaca data user, menjalankan simulasi lewat engine yang sama dengan simulator, lalu **menyajikan hasilnya sebagai grafik interaktif di dalam chat**.
- **Limit kredit & utang** jadi fitur tersendiri (§3.2): kartu kredit, paylater, KTA, KPR, cicilan 0%. Ada **rasio cicilan** dan sisa limit, karena ini konteks yang AI butuhkan.
- **Berita keuangan + data pasar** di homepage (§3.8).
- **Bilingual Indonesia / Inggris** naik jadi **P0** dan disiapkan sejak minggu 1 (§3.9). Memasang i18n belakangan jauh lebih mahal.
- **Istilah & kasus lokal Indonesia** sekarang jadi dasar produk (§2): dana darurat, DP rumah, KPR, THR, BPJS, reksa dana, SBN ritel, emas, paylater, zakat, sandwich generation.
- **Timeline 8 minggu disusun ulang** (§6): AI masuk di minggu 5–6 dengan **Monte Carlo dasar** di minggu 6 (opsi tengah); PWA offline keluar.
- **Biaya:** hosting tetap gratis, tapi **AI butuh budget kecil** (§7).

## Keputusan

| Topik | Keputusan | Bagian |
|---|---|---|
| **Nama produk** | **Kira**: akronim **K**ekayaan · **I**mpian · **R**encana · **A**nggaran, sekaligus kata *kira-kira* (memperkirakan) dan nama persona asisten AI ("Tanya Kira"). Selalu dengan pembeda: "Kira: Asisten Keuangan" / "Kira: Your Money Planner". Domain **bukan** `kira.id` (sudah dipakai KIRA.id) | §2, §3.7 |
| Target role | Front-end + full-stack, sampai senior | §4 |
| Persona | Usia 25–35, Indonesia | §2 |
| Timeline | 8 minggu: MVP 4 minggu + improvement 4 minggu | §6 |
| Hosting | Free tier (Vercel + Neon) + domain ~Rp 15 rb/bulan (opsional) | §7 |
| Engine simulasi | Go → WASM di Web Worker; package yang sama jalan native di server (dan dipakai tool AI) | §5 |
| Representasi uang | Desimal: `shopspring/decimal` di Go, `NUMERIC` di Postgres, **string di JSON**. `float64` hanya di dalam engine proyeksi | §5 |
| Model anggaran | Amplop virtual: alokasi uang riil, dicatat di buku double-entry kedua | §3.4 |
| Mata uang | IDR utama + USD | §3.1 |
| Bahasa | **Indonesia + Inggris (P0)** | §3.9 |
| AI | **Asisten perencanaan, bukan penasihat investasi berlisensi**. Hanya membaca dan mengusulkan; tidak menulis data tanpa konfirmasi | §3.7 |
| Provider LLM | **Claude lewat AI gateway** (model bisa diganti lewat konfigurasi, tanpa ubah kode) | §5, §7 |
| Budget AI | **US$5–10/bulan, batas keras** | §7 |
| Data pasar | **Kurs USD/IDR + BI rate saja**; IHSG & emas → P2 | §3.8 |
| Bahasa README & case study | **Inggris** (dokumen perencanaan tetap bahasa Indonesia) | §6 |
| Mobile app (Play Store / App Store) | **Di luar 8 minggu.** Web ini proof of concept dulu; aplikasi store dipertimbangkan hanya kalau validasi PoC positif | §8 |
| AI vs Monte Carlo | **Opsi tengah**: AI di minggu 5–6, versi ramping di minggu 6 + **Monte Carlo dasar** (1 worker, fan chart) | §3.6, §6 |

---

## 1. Pitch

**Workspace perencanaan keuangan pribadi untuk anak muda Indonesia.** Catat semua aset, utang, dan pengeluaran dengan tepat. Anggaran bulanan berjalan otomatis. Simulasikan "bagaimana kalau…", lalu **tanya asisten AI yang menjawab berdasarkan data kamu sendiri** dan menunjukkan simulasinya langsung.

| Pilar | Pertanyaan user | Skill yang ditunjukkan |
|---|---|---|
| **Catat** (ledger) | "Kekayaan bersihku berapa? Uangku habis ke mana?" | Data modeling, integritas transaksi |
| **Atur** (amplop & aturan) | "Tiap gajian, sisihkan 20% ke dana darurat otomatis." | Domain modeling, idempotensi |
| **Simulasi** | "Kapan aku bisa DP rumah? Kalau IHSG turun 30%?" | Performa frontend, WASM, visualisasi |
| **Asisten AI** | "Kalau aku nikah tahun depan, DP rumah mundur berapa lama?" | AI engineering, generative UI, guardrail, evaluasi |

---

## 2. Persona & istilah lokal

**Target user:** usia 25–35 di Indonesia, mengatur uang terutama dari HP. Karena itu **desainnya mobile-first**: semua grafik dan slider harus bisa dipakai di lebar 375 px dengan sentuhan.

**Persona demo MVP:** *"Raka", 29 tahun, software engineer di Jakarta.*
- Gaji IDR + THR, ikut BPJS Kesehatan & Ketenagakerjaan (JHT).
- Rekening bank, bank digital, e-wallet, kartu kredit, paylater, tabungan USD, tabungan emas, reksa dana pasar uang.
- Masih nge-kos, sebagian gaji dikirim ke orang tua (sandwich generation).
- Tujuan: dana darurat 6× pengeluaran bulanan; DP KPR dalam ~4 tahun; nikah dalam ~2 tahun.

**Glosarium produk** (dipakai di UI dan sebagai kunci terjemahan i18n):

| Istilah (ID) | Label EN | Catatan |
|---|---|---|
| Kekayaan bersih | Net worth | Aset − utang |
| Arus kas | Cash flow | |
| Dana darurat | Emergency fund | Patokan umum: 3–6× pengeluaran (lajang), lebih untuk yang berkeluarga |
| Amplop | Envelope | Kategori anggaran virtual |
| Belum dialokasikan | Unassigned | Sisa yang belum dimasukkan ke amplop |
| Gajian | Payday | Pemicu aturan otomatis |
| THR / gaji ke-13 | Holiday bonus / 13th salary | Pemasukan tahunan |
| KPR | Mortgage | Bunga fix beberapa tahun, lalu floating |
| DP | Down payment | |
| Cicilan / rasio cicilan | Installment / debt-to-income ratio | Bank umumnya membatasi cicilan sekitar 30–35% dari penghasilan |
| Limit kredit / sisa limit | Credit limit / available credit | |
| Paylater | Buy now, pay later | |
| KTA | Unsecured personal loan | |
| Reksa dana (pasar uang / pendapatan tetap / saham) | Mutual fund (money market / fixed income / equity) | |
| SBN ritel (ORI, SBR, ST, SR) | Retail government bonds | |
| Deposito | Time deposit | |
| Emas / tabungan emas | Gold / gold savings | |
| Saham | Stocks (IDX) | |
| JHT BPJS Ketenagakerjaan | Retirement savings (BPJS) | Aset yang tidak likuid |
| Zakat / sedekah | Zakat / charity | Opsional; bisa jadi aturan alokasi (mis. 2,5%) |
| Haji / umroh | Hajj / umrah | Tujuan jangka panjang |

**Pustaka skenario hidup:**

| Skenario | Kenapa relevan | Fase |
|---|---|---|
| Beli rumah (KPR) | DP + bunga fix lalu floating; tujuan nomor satu usia ini | MVP |
| Pasar turun (IHSG/reksa dana saham −X%) | Risiko urutan return | MVP |
| Menikah | Biaya besar sekali bayar, sering jadi tujuan tabungan tersendiri | Minggu 5–6 (lewat AI) |
| Menanggung orang tua | Pengeluaran rutin yang naik ikut inflasi | Minggu 5–6 |
| Punya anak / biaya pendidikan | Biaya rutin + uang pangkal sekolah | Setelah 8 minggu |
| Naik gaji / pindah kerja / resign | Penghasilan naik atau turun | MVP (slider kontribusi) |
| Haji / umroh | Tujuan jangka panjang dengan waktu tunggu | Setelah 8 minggu |

---

## 3. Requirements user

Prioritas: **P0** = MVP / wajib dalam 8 minggu, **P1** = kuat kalau sempat, **P2** = nanti.

### 3.1 Akun, aset & pencatatan (ledger)
- **P0** Jenis akun: kas & rekening, e-wallet, investasi (reksa dana, saham, SBN, deposito, emas), properti, JHT; utang (kartu kredit, paylater, KTA, KPR, cicilan); pemasukan, pengeluaran, ekuitas.
- **P0** Ledger double-entry: tiap transaksi seimbang **per mata uang**, aturan ini di-enforce oleh database, dan koreksi dibuat lewat **jurnal balik**, tidak pernah dengan mengedit.
- **P0** Kekayaan bersih pada tanggal berapa pun, ditampilkan dalam IDR.
- **P0** **IDR + USD**: kurs harian (ECB, gratis dan sudah termasuk IDR), konversi lewat akun laba/rugi selisih kurs.
- **P1** Update nilai manual untuk aset tidak likuid (rumah, emas, JHT) sebagai laba/rugi yang belum terealisasi.
- **P2** Lot investasi & harga perolehan.

### 3.2 Limit kredit & utang *(baru di v4)*
Input manual; tidak ada integrasi ke bank atau paylater.
- **P0** Akun utang punya **limit**, **tanggal cetak tagihan**, **jatuh tempo**, dan **bunga**. Sisa limit = limit − saldo.
- **P0** **Cicilan** (termasuk cicilan 0% kartu kredit & paylater): pokok, tenor, sisa bulan. Otomatis masuk ke proyeksi.
- **P0** **Rasio cicilan** (total cicilan ÷ penghasilan) dengan zona aman / waspada / bahaya. Ini penting untuk simulasi KPR.
- **P1** Rasio pemakaian limit kartu kredit, pengingat jatuh tempo.
- **P1** Strategi pelunasan: avalanche (bunga tertinggi dulu) vs snowball (saldo terkecil dulu).
- **P2** Simulasi "apakah aku layak KPR?" (perkiraan plafon dari rasio cicilan). Tampilkan sebagai perkiraan, bukan kepastian.

### 3.3 Pengeluaran & arus kas
- **P0** Kategori dengan default lokal: makan, ojol & transportasi, kos/sewa, belanja online, pulsa & internet, kirim ke orang tua, arisan, zakat/sedekah, langganan, kesehatan.
- **P0** Grafik kekayaan bersih (aset vs utang) + **diagram Sankey arus kas** (pemasukan → kategori → tabungan).
- **P1** Rasio tabungan, burn rate, "dana darurat cukup untuk berapa bulan".
- **P1** Import mutasi rekening, CSV + e-statement PDF (masuk beta tertutup, M11; lihat §11).

### 3.4 Anggaran amplop & aturan otomatis
- **P0** Amplop virtual dicatat di buku kedua (jurnal alokasi). Aturan yang selalu berlaku: `Belum dialokasikan + Σ amplop = Σ saldo rekening on-budget`. Database meng-enforce-nya dan property test memeriksanya.
- **P0** Aturan saat gajian: "20% → Dana Darurat, 10% → DP Rumah, 2,5% → Zakat". Ada **preview dry-run** dan run per bulan yang dijamin tidak dobel (idempoten).
- **P0** Pembulatan IDR: alokasi dibulatkan ke bawah ke rupiah penuh, sisanya tetap di "Belum dialokasikan".
- **P1** THR sebagai pemicu aturan tersendiri; rollover sisa amplop; peringatan amplop jebol.
- **P2** Run terjadwal otomatis tiap awal bulan; deteksi konflik antar aturan.

### 3.5 Tujuan keuangan
- **P0** Tujuan = amplop dengan target nominal + tanggal (dana darurat, DP rumah, nikah, haji). Statusnya: "sesuai jalur / kurang Rp X / tercapai di bulan Y".
- **P1** Prioritas antar tujuan: kalau dana terbatas, tujuan mana yang diisi dulu.

### 3.6 Simulasi
- **P0** Proyeksi dari saldo sekarang, arus kas rutin, cicilan, dan asumsi.
- **P0** **Slider inflasi, return, dan tabungan bulanan**; grafik ikut berubah *selama* digeser.
- **P0** Skenario bercabang dari baseline (KPR, pasar turun) dan **dibandingkan berdampingan**; skenario tersimpan di URL sehingga bisa dibagikan.
- **P0** Toggle nilai nominal vs **riil (setelah inflasi)**.
- **P1** Asumsi default dari sumber Indonesia (mis. target inflasi Bank Indonesia), dengan sumbernya dicantumkan di UI.
- **P0** **Monte Carlo dasar** (minggu 6): ±1.000 jalur dengan return tahunan yang diacak, **seed tetap** (hasil bisa diulang dan dibagikan lewat URL), persentil 10/50/90, **fan chart**, dan "peluang tujuan tercapai: X%". Jalan di **1 Web Worker** memakai engine WASM yang sama.
- **P2** Monte Carlo lanjutan: banyak worker paralel, 10.000 jalur, render canvas, langkah bulanan.

### 3.7 Asisten Keuangan AI *(baru di v4)*

**Batasan penting (posisi produk):** di Indonesia, memberi **nasihat investasi** adalah profesi yang diatur OJK. Jadi AI ini diposisikan sebagai **asisten perencanaan & edukasi keuangan**:
- Boleh: menjelaskan kondisi keuangan user dari datanya, menjalankan dan menjelaskan simulasi, membandingkan skenario, menjelaskan konsep ("apa bedanya reksa dana pasar uang dan deposito?"), memberi saran umum (dana darurat, rasio cicilan).
- Tidak boleh: merekomendasikan produk, saham, atau reksa dana tertentu untuk dibeli/dijual, atau menjanjikan return.
- Setiap jawaban yang berisi angka menampilkan **asumsi yang dipakai** dan disclaimer singkat. Ini juga jadi bahan cerita yang bagus di case study ("saya mendesain batasan produk, bukan cuma fitur").

**Kemampuan:**
- **P0** Chat dua bahasa (mengikuti bahasa UI atau bahasa user) dengan respons streaming.
- **P0** **AI tidak menghitung sendiri.** Semua angka datang dari **tool** yang memanggil API dan engine:
  - Baca data: `get_net_worth`, `get_cashflow(period)`, `list_goals`, `get_debts_and_limits`, `get_budget_status`
  - Hitung: `run_projection(scenario)`, `compare_scenarios(a, b)`, `run_monte_carlo(scenario)` *(P1, setelah Monte Carlo jadi di minggu 6)*
  - Konteks: `get_market_snapshot` (kurs USD/IDR + BI rate; lihat §3.8)
- **P0** **Generative UI**: hasil tool ditampilkan sebagai **kartu grafik interaktif di dalam chat** (proyeksi, perbandingan skenario, status tujuan), memakai komponen yang sama dengan halaman simulator. Tiap kartu punya tombol **"Buka di Simulator"** yang membuka skenario itu lewat URL state.
- **P0** **Cek kesehatan keuangan** sekali klik: dana darurat, rasio cicilan, rasio tabungan, pemakaian limit, dan progres tujuan, dengan penjelasan dalam bahasa sederhana.
- **P1** AI **mengusulkan** perubahan (buat tujuan baru, ubah aturan amplop) sebagai kartu yang harus dikonfirmasi user. AI tidak pernah menulis data sendiri.
- **P1** Prompt awal siap pakai: "Kapan aku bisa DP rumah?", "Aman nggak ambil cicilan HP 12 bulan?", "Kalau nikah tahun depan, apa dampaknya?"
- **P2** Ingatan percakapan antar sesi; ringkasan bulanan otomatis.

**Privasi data ke LLM:**
- Kirim **ringkasan dan agregat**, bukan mutasi mentah, dan jangan pernah mengirim nomor rekening atau kartu.
- Ada toggle persetujuan yang jelas sebelum AI dipakai pertama kali. Akun demo memakai data fiktif.

### 3.8 Homepage: berita & data pasar *(baru di v4)*
- **P0** Ticker **kurs USD/IDR + BI rate** (v4.3):
  - Kurs: ECB reference rates harian lewat job terjadwal (gratis, sudah termasuk IDR). Tampilkan tanggal kursnya, karena ECB tidak terbit di akhir pekan dan hari libur.
  - BI rate: berubah paling sering sekali sebulan setelah Rapat Dewan Gubernur BI, jadi **cukup disimpan di tabel dan di-update manual** (atau lewat script kecil), dengan tanggal berlaku dan link sumber ke situs BI. Lebih andal daripada scraping.
- **P2** IHSG dan harga emas (sumber gratisnya kurang stabil). Harga emas untuk aset user tetap diisi lewat update nilai manual (§3.1).
- **P0** Berita keuangan dari **RSS media Indonesia** (mis. CNBC Indonesia, Kontan, Bisnis.com, Kompas Money). **Tampilkan judul + cuplikan + link ke sumber saja**, jangan salin isi artikel (hak cipta). Cek ketentuan masing-masing feed.
- **P1** **Berita yang relevan dengan kondisi user**: punya KPR floating → tampilkan berita BI rate; punya tabungan USD → berita kurs. Tag sederhana berdasarkan kata kunci.
- **P1** AI bisa menjawab "berita ini pengaruhnya apa ke aku?" memakai judul/cuplikan + data user. Jawabannya tetap mengikuti batasan di §3.7.
- **P2** Ringkasan berita mingguan.

### 3.9 Bilingual Indonesia / Inggris *(naik ke P0)*
- **P0** Semua teks UI lewat i18n sejak minggu 1 (mis. `next-intl`), dengan glosarium di §2 sebagai sumber istilah.
- **P0** Format angka & tanggal mengikuti locale lewat `Intl`: `Rp 1.500.000` (id) vs `IDR 1,500,000` (en). Sumbu grafik ringkas: `Rp 12,5 jt` / `Rp 1,2 M` (id) vs `IDR 12.5M` / `IDR 1.2B` (en).
- **P0** URL per bahasa (`/id/...`, `/en/...`); default mengikuti browser.
- **P1** Prompt dan jawaban AI dua bahasa, diuji di kedua bahasa (lihat evaluasi AI di §4).

### 3.10 Privasi & kepercayaan
- **P0** Auth; user hanya bisa melihat datanya sendiri. Tombol **"Coba demo"** untuk masuk sebagai persona demo, karena reviewer tidak akan mau daftar.
- **P0** Disclaimer: "simulasi & edukasi, bukan nasihat investasi".
- **P1** Ekspor dan hapus semua data. Dengan menyebut prinsip **UU PDP (UU 27/2022)** di halaman privasi, terlihat bahwa kamu paham konteks regulasi lokal.

---

## 4. Showcase skill (bobot untuk front-end / full-stack senior)

| Prioritas | Area | Bukti yang terlihat |
|---|---|---|
| **Utama** | **Frontend craft** | Slider yang tetap mulus (respons < 100 ms diukur di profil HP menengah), WASM di Web Worker, grafik visx yang aksesibel (ada tabel alternatif), mobile-first, i18n |
| **Utama** | **AI engineering** *(baru)* | Tool calling ke engine nyata, **generative UI** (kartu grafik di chat), guardrail yang didokumentasikan, **evaluasi otomatis** (lihat di bawah), kontrol biaya |
| **Pendukung kuat** | Arsitektur full-stack | OpenAPI → client TS hasil generate, aturan saldo di DB + property test, amplop virtual sebagai buku kedua, ADR |
| **Pendukung** | Kualitas | Storybook, Playwright E2E + visual regression, axe di CI, `TESTING.md` |
| **Dikurangi** | Kedalaman backend | Fuzzing, benchmark 1 juta baris, OpenTelemetry, RLS → P2 |

**Evaluasi AI** (pembeda besar untuk level senior):
- Satu set pertanyaan (ID + EN), **±15 di minggu 6** lalu dikembangkan ke ~30, dengan pengecekan otomatis di CI:
  - **Setiap angka di jawaban harus berasal dari output tool**, tidak ada angka karangan.
  - Pertanyaan yang meminta rekomendasi produk **harus ditolak dengan sopan**.
  - Jawaban memakai bahasa yang sama dengan pertanyaannya.
- Hasilnya (pass rate, biaya per percakapan, latensi) dipajang di README.

**ADR yang direncanakan:** batas desimal vs float; desain ledger; amplop virtual; runtime WASM (TinyGo vs Go standar, dengan ukuran file yang diukur); **arsitektur AI (tool, bukan hitungan LLM) & batasan nasihat**; lokasi tiap jenis state.

---

## 5. Arsitektur ringkas

```
Browser (Next.js, id/en)
 ├─ UI + visx charts ── TanStack Query ──► Go API (chi) ──► Postgres (Neon)
 ├─ Web Worker: engine.wasm (simulasi instan saat slider digeser)
 └─ Chat AI ──► Next.js route (AI SDK, streaming)
                   ├─ LLM (lewat AI gateway, budget dibatasi)
                   └─ tools ──► Go API ──► engine (native Go, kode yang sama dengan WASM)
Job terjadwal: kurs harian, data pasar, RSS berita, (nanti) aturan bulanan
```

- **Satu engine, tiga pemakai:** slider (WASM), tool AI (native), dan skenario tersimpan (native). Ada test paritas yang memastikan WASM dan native menghasilkan angka yang sama persis.
- **Kenapa route AI di Next.js (TypeScript) dan bukan di Go:** streaming + generative UI paling matang di ekosistem AI SDK, dan cocok untuk portfolio front-end / full-stack. Go tetap jadi satu-satunya sumber kebenaran untuk data dan hitungan.

---

## 6. Timeline 8 minggu (disusun ulang)

**Asumsi:** ~15–20 jam fokus per minggu. **Deploy di minggu 1**, dan situs live harus tetap jalan sejak itu.

| Minggu | Fokus | Isi | Selesai kalau… |
|---|---|---|---|
| **1** | Fondasi | Monorepo (`web/`, `api/`, `engine/`), skema ledger + kurs + jurnal alokasi + utang/limit, aturan saldo di DB, OpenAPI → client TS, **setup i18n id/en**, seed persona Raka, CI, **deploy pertama** | URL live menampilkan akun Raka dari API sungguhan, dalam dua bahasa |
| **2** | Catat | Halaman akun & transaksi, **limit kredit & cicilan + rasio cicilan**, grafik kekayaan bersih, Sankey arus kas, format IDR/USD, layout mobile, design token | Semua halaman ini enak dipakai di layar HP |
| **3** | Simulasi | `engine/` → WASM di Web Worker, slider inflasi/return/tabungan, tujuan, 2 skenario (KPR, pasar turun), perbandingan berdampingan, nominal vs riil, test paritas | Slider mulus di HP menengah |
| **4** | Atur + Homepage → **MVP live** | Amplop virtual + aturan gajian dengan dry-run, homepage berisi ticker pasar + berita RSS, axe + Playwright smoke test, README + ADR awal | Orang asing bisa buka link dan paham dalam 60 detik |
| **5** | AI v1 | Chat streaming dua bahasa, tool baca data + `run_projection`, **kartu grafik di chat**, tombol "Buka di Simulator", guardrail + disclaimer, batas pemakaian & budget | "Kapan aku bisa DP rumah?" dijawab dengan grafik dari data Raka |
| **6** | AI v2 (ramping) + **Monte Carlo dasar** | AI: **cek kesehatan keuangan**, skenario nikah & tanggung orang tua, **eval set kecil (±15 pertanyaan) di CI** + guardrail. Monte Carlo: 1 worker, seed tetap, fan chart, "peluang tercapai X%", lalu disambungkan ke AI lewat tool `run_monte_carlo` kalau sempat | Eval lulus ≥ 90%; fan chart muncul di simulator |
| **7** | Bukti craft | Storybook + interaction test, visual regression grafik, budget performa di CI (Lighthouse + INP slider), dark mode, Sentry | Storybook ter-deploy, angka performa ada di README |
| **8** | Cerita + buffer | **Case study** (masalah → keputusan → angka → langkah selanjutnya), demo GIF/video, tes di HP sungguhan, **analytics yang menghormati privasi + tombol feedback** (bahan validasi PoC, lihat §8); **±separuh minggu disisakan sebagai buffer** | Kamu nyaman mengirim link-nya ke hiring manager |

**Minggu 6 paling padat.** Kalau molor, potong dengan urutan ini: tool `run_monte_carlo` untuk AI → skenario tanggung orang tua → sisa eval dilanjutkan di buffer minggu 8. Jangan potong fan chart dasar dan eval inti (tidak mengarang angka, menolak rekomendasi produk).

**Dikeluarkan dari 8 minggu** (masuk bagian "langkah selanjutnya" di case study):
- Monte Carlo lanjutan (banyak worker, canvas, 10.000 jalur).
- AI mengusulkan perubahan data (kartu konfirmasi) dan berita yang relevan dengan user, yang pindah ke P1 setelah 8 minggu.
- PWA offline.
- Import CSV (kini masuk M11, §11).
- Run aturan terjadwal + rollover.
- Pindah antar persona.
- Strategi pelunasan utang.
- Ingatan AI antar sesi.

**Opsi tengah (sudah dipilih):** AI tetap jadi fitur utama, dan Monte Carlo dasar masuk dengan biaya kecil karena memakai ulang engine dari minggu 3. Nanti AI bisa menjawab "peluangmu mencapai DP rumah 72%".

**Estimasi lingkup penuh:** semua P0–P2 ≈ **18–20 minggu**. 8 minggu ini mencakup sekitar **45–50%**, tapi hampir semua bagian yang paling dinilai reviewer front-end / full-stack.

---

## 7. Hosting & biaya

Harga dan limit di bawah ini perkiraan dari ingatanku (pertengahan 2026). **Cek halaman pricing tiap layanan sebelum dipakai.**

| Bagian | Layanan | Biaya |
|---|---|---|
| Frontend + route AI | Vercel Hobby (untuk proyek pribadi/non-komersial) | Gratis |
| Go API | Vercel Functions (runtime Go); alternatifnya Google Cloud Run | Gratis |
| Postgres | Neon free tier (bisa lewat Vercel Marketplace) | Gratis. Query pertama setelah idle sedikit lambat |
| Job terjadwal (kurs, pasar, RSS) | Vercel Schedules | Gratis (job harian/per jam cukup) |
| Kurs | ECB reference rates | Gratis |
| Berita | RSS media | Gratis (patuhi ketentuan feed) |
| CI | GitHub Actions (repo publik) | Gratis |
| Error tracking | Sentry developer plan | Gratis |
| **LLM** | **Claude lewat AI gateway**: model kecil/cepat (kelas Haiku) sebagai default, model yang lebih kuat (kelas Sonnet) hanya untuk cek kesehatan keuangan dan analisis panjang. Pilihan model final ditentukan di minggu 5 setelah mengukur biaya per percakapan | **Berbayar.** Pasang **batas keras ±US$5–10/bulan** |
| Domain | `.my.id` / `.web.id` (murah) atau `.dev` | ±Rp 15–200 rb/tahun |

**Kontrol biaya AI (sekaligus bahan showcase):**
- Batas pesan per user per hari (akun demo lebih ketat).
- Kirim ringkasan data, bukan data mentah, supaya prompt tetap kecil.
- Cache jawaban untuk prompt awal yang siap pakai di akun demo.
- Tampilkan biaya per percakapan di dashboard admin sederhana.

Estimasi total: **±US$5–10/bulan (±Rp 80–160 rb)** selama 8 minggu, hampir semuanya untuk AI. Angka pastinya tergantung model dan trafik, dan bisa diukur sejak minggu 5.

---

## 8. Di luar lingkup
- Integrasi bank / paylater / open banking (Brick, Brankas, dll.); semua data diinput manual atau di-seed.
- Rekomendasi produk investasi tertentu, atau eksekusi transaksi investasi.
- Perhitungan pajak sungguhan (PPh 21, SPT).
- **Aplikasi Play Store / App Store** (web responsif mobile-first tetap masuk lingkup). Lihat "Setelah PoC" di bawah.
- Mengecek SLIK OJK / skor kredit sungguhan.

---

### Setelah PoC: jalur ke aplikasi mobile *(v4.4)*
Web 8 minggu ini adalah **proof of concept**. Aplikasi store baru dipertimbangkan kalau **gunanya terbukti dan pasarnya ada**.

**Sinyal validasi** (diukur dari analytics + feedback sejak minggu 8; targetnya ditentukan nanti):
- Ada user di luar lingkaran teman sendiri yang mendaftar dan **memasukkan datanya sendiri**, bukan hanya mencoba akun demo.
- **Retensi:** user kembali tiap bulan (misalnya saat gajian untuk menjalankan aturan amplop).
- Fitur yang paling sering dipakai: simulasi, AI, atau pencatatan? Ini menentukan apa yang dibawa ke aplikasi mobile.
- Permintaan eksplisit: "ada aplikasinya nggak?" di feedback.

**Jalur bertahap kalau validasinya positif** (estimasi dari diskusi sebelumnya):
| Tahap | Opsi | Usaha | Biaya |
|---|---|---|---|
| 1 | PWA installable ("Add to Home Screen") | ±2–3 hari | Gratis |
| 2 | Play Store lewat TWA (PWA yang dibungkus) | +1–2 hari + review | US$25 sekali bayar |
| 3 | iOS + Android lewat Capacitor, dengan fitur native (notifikasi jatuh tempo, login biometrik) supaya lolos review Apple | ±1–2 minggu | + US$99/tahun |
| 4 | Aplikasi native penuh (React Native / Expo) | ±4–8 minggu | Sama dengan tahap 3 |

Persiapan yang sudah ikut terbayar di 8 minggu ini: desain mobile-first, engine WASM (jalan di WebView), halaman privasi + hapus akun (wajib di kedua store), dan disclaimer keuangan.

---

## 9. Ringkasan teknis yang tetap dari v1–v3
(Detail lengkapnya ada di [archive/PLAN-v3-en.md](archive/PLAN-v3-en.md).)
- `chi` untuk router Go; visx + d3-sankey untuk grafik; sqlc + goose untuk akses DB & migrasi.
- Engine adalah package Go murni tanpa import DB, jaringan, atau desimal; batas import ini dicek di CI.
- Nominal disimpan sebagai `NUMERIC(19,4)`, kurs `NUMERIC(20,10)`, dan dikirim sebagai string di JSON.
- Idempotency key untuk endpoint tulis dan run aturan.
- Property test untuk aturan saldo ledger dan aturan lintas buku; golden test untuk rumus KPR dan bunga majemuk.

---

## 10. Pertanyaan terbuka
1. ~~Provider LLM~~ → **Claude lewat AI gateway** (v4.2).
2. ~~Budget AI~~ → **US$5–10/bulan, batas keras** (v4.2).
3. ~~Tukar fitur~~ → **opsi tengah**: AI + Monte Carlo dasar (v4.1).
4. ~~Data pasar~~ → **kurs + BI rate** (v4.3).
5. ~~Bahasa README~~ → **Inggris**, versi Indonesia opsional (v4.3).

**Semua pertanyaan terbuka sudah terjawab.** Langkah berikutnya: mulai minggu 1 (§6).

---

## 11. Fase beta tertutup *(v5)*

**Tujuan:** 10–30 orang undangan memakai Kira untuk **uang mereka sendiri**, bukan akun demo. Ini sinyal validasi pertama di "Setelah PoC" (§8). Akun demo Raka tetap ada untuk reviewer.

**Keputusan (Desember 2026):**
| Topik | Pilihan | Catatan |
|---|---|---|
| Target | **Beta tertutup, lewat undangan** | Pendaftaran publik dibuka setelah stabil |
| Login | **Google OAuth + email & password + passkey** (Better Auth, sesuai TD §3) | Reset password dan verifikasi email butuh penyedia email + domain pengirim (belum diputuskan) |
| Input data v1 | **Akun & saldo awal, catat transaksi, amplop & aturan gajian** | Utang, limit kredit & tujuan tetap dari seed/belakangan |
| Integrasi bank | **Tidak di beta; diganti impor mutasi (CSV + e-statement PDF)** | Agregator (Brankas, Brick, Ayoconnect) butuh badan usaha, kontrak & biaya per panggilan; payment gateway (Midtrans, Xendit) hanya untuk menerima pembayaran |

**Desain alur:** baris "Beta tertutup" di [prototype](https://claude.ai/artifact/MFG2SCbtm7dyvfwJENkHSe): diagram alur, lalu layar Masuk/Daftar, Beranda kosong, Impor mutasi, Tambah cepat, Jalankan gajian, Data & privasi.

**Prinsip:** setiap milestone tetap live di produksi, dan fitur yang belum siap disembunyikan untuk user beta (bukan cabang panjang).

| Milestone | Fokus | Isi | Selesai kalau… |
|---|---|---|---|
| **9** | Auth & isolasi data | Better Auth (Google, email & password, passkey), schema `auth`, plugin JWT → Go memverifikasi lewat JWKS; `user_id` dari token menggantikan `DEMO_USER_ID`; "Coba demo" = token demo hanya-baca; **gerbang undangan** (kode/allowlist); test lintas-user untuk setiap endpoint | User A tidak bisa membaca atau menulis data user B, dibuktikan test; demo tetap jalan tanpa daftar |
| **10** | Onboarding & akun | Empty state di semua halaman, wizard awal (akun + saldo awal lewat jurnal pembuka), tambah/ubah/arsipkan akun | User baru sampai ke Beranda berisi datanya sendiri dalam < 3 menit |
| **11** | Catat transaksi + impor mutasi | Pemasukan, pengeluaran, transfer; koreksi = jurnal balik; kategori; idempotency key; tambah cepat di HP; daftar + filter. **Impor mutasi** dari dua sumber yang menghasilkan baris mentah yang sama: **CSV** (pemetaan kolom disimpan per sumber) dan **e-statement PDF** (PDF teks, parser per bank dengan golden test dari contoh yang disamarkan; mulai dari bank yang dipakai user beta). Lalu satu jalur bersama: pratinjau sebelum masuk, idempotency key dari hash tanggal + nominal + keterangan supaya unggah ulang tidak dobel; file tidak disimpan | Mencatat satu pengeluaran di HP ≤ 10 detik; e-statement sebulan dari BCA (PDF) dan BRI (CSV) masuk tanpa duplikat |
| **12** | Amplop & aturan gajian | Buat/ubah amplop dan aturan; **Run sungguhan** (bukan hanya dry-run) untuk user non-demo; budget bulanan | Gajian pertama user beta teralokasi lewat aturan |
| **13** | Siap beta | Halaman privasi (UU PDP), **ekspor & hapus semua data**, kuota AI per user, backup/branch Neon, Sentry tanpa PII, undang gelombang pertama, metrik validasi (§8) | 10 user beta aktif; hapus akun terbukti menghapus semua schema |

**Status per 18 Desember 2026** (dari kode di `main`, commit `577ffd7`):

| Milestone | Status | Yang belum |
|---|---|---|
| **9** | Kode selesai | Verifikasi email & reset password (menunggu penyedia email + domain) |
| **10** | Kode selesai | Target "< 3 menit" belum diukur |
| **11** | **Sebagian**: transaksi & impor CSV selesai | Parser e-statement PDF (mulai dari BCA) |
| **12** | Kode selesai | Kriteria "gajian pertama user beta" menunggu undangan |
| **13** | **Sebagian**: ekspor JSON & hapus akun selesai (`/settings`, pemakaian AI dianonimkan); kuota AI per user (30 pesan/hari, US$1/bulan; demo tetap per hash IP); halaman `/privacy` (id/en, kontak WhatsApp pengelola). Sentry tanpa PII terverifikasi lewat test payload (kebocoran di pesan error, query, dan breadcrumb ditutup) | Tinjau teks privasi (sebaiknya oleh yang paham hukum; janji: notifikasi kebocoran, pemberitahuan perubahan), pasang secret backup harian & latihan pemulihan di Neon (`docs/BACKUP.md`), metrik validasi, undangan gelombang pertama. Belum ditangani: jawaban AI yang masih di-stream saat hapus akun bisa mencatat satu baris pemakaian lagi |

**Estimasi:** ±6,5 minggu (impor CSV + PDF menambah ±1 minggu di M11) dengan asumsi jam kerja yang sama (§6).

**Format ekspor yang diketahui (Desember 2026, dari artikel media; cek ulang di aplikasi):** BRI (BRImo) PDF/CSV; BCA (myBCA, KlikBCA) PDF; SeaBank PDF; BNI belum pasti; GoPay & ShopeePay tanpa ekspor resmi, jadi dicatat manual.

**Belum diputuskan:** penyedia email + domain (dibutuhkan email & password) dan apakah RLS Postgres (P2) dinaikkan sebelum beta. Kuota AI per user beta: 30 pesan/hari + US$1/bulan (Desember 2026); "akun baru = kuota baru" direm kode undangan, perlu identitas terverifikasi sebelum pendaftaran publik.
