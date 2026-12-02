---
title: NALAR AI — Pricing & Packages
tags: [nalar, business, pricing]
status: draft
created: 2026-12-02
related: ["[[Business Plan]]", "[[Technical Plan]]", "[[Open Questions & Risks]]"]
---

# Pricing & Packages

> [!warning] Status
> **Update:** metering token dan tiering model sudah ada di kode (lihat README). Angka di bawah belum diganti data nyata: jalankan beberapa puluh improve dengan API key sungguhan, lalu baca halaman `/usage` untuk mengganti estimasi bagian 3.
>
> Angka di bawah adalah **hipotesis berhitung**, bukan keputusan final. Harga token Anthropic diambil dari hasil pencarian (konfirmasi di [halaman harga resmi](https://platform.claude.com/docs/en/about-claude/pricing)). Jumlah token per improve adalah **estimasi dari desain pipeline**; sistem belum mencatat pemakaian token sungguhan. Kurs, biaya payment gateway, dan pajak adalah asumsi.

## 1. Dua cara user memakai NALAR (flow)

| Jalur | Flow |
|---|---|
| **Web app** | User login, tulis prompt mentah di editor, klik Improve. Di belakang layar pipeline (analisis → architect → evaluator independen → refinement) memanggil LLM, lalu user menerima prompt enterprise + skor. Bukan form isian konteks; kekurangan konteks dideteksi sebagai ambiguitas dan asumsi di hasil. |
| **Plugin / MCP / CLI di Claude** | User pasang sekali, lalu Claude memanggil `improve_prompt` atau memakai Skill NALAR secara otomatis. Backend yang sama dipakai. |

Dua jalur itu memakai mesin yang sama; yang berbeda hanya **siapa membayar LLM**. Itulah dasar dua paket.

## 2. Dua paket

| | **Paket A — NALAR Platform (Bawa API Key Sendiri)** | **Paket B — NALAR Managed (Kredit)** |
|---|---|---|
| Ide | "Sewa aplikasi". Kontrak dan tagihan token langsung antara customer dan Anthropic. | "Beli hasil". Tidak perlu punya akun Anthropic; kita yang menyediakan AI dan menagih per improve. |
| Yang dibayar ke kita | Langganan per user per bulan | Kredit prabayar (1 kredit = 1 improve) |
| Yang dibayar ke Anthropic | Customer sendiri, via key-nya | Kita (biaya masuk COGS) |
| Cocok untuk | Perusahaan yang sudah punya kontrak Anthropic / kebijakan data ketat; developer | Individu, UKM, tim yang tidak mau urus API key |
| Status teknis | **Sudah jalan** (key per organisasi, terenkripsi) | **Belum**: butuh metering, ledger kredit, key platform, pembayaran |
| Risiko hukum | Rendah | **Perlu klarifikasi** (lihat bagian 6) |

### Harga usulan (hipotesis, belum termasuk PPN)

**Paket A — Platform (BYOK)**
- **Rp 99.000 / user / bulan** (diskon tahunan, mis. bayar 10 bulan untuk 12).
- Fair-use 500 improve/user/bulan (mencegah penyalahgunaan; bukan pembatas biaya karena biaya token ditanggung customer).
- Customer tetap membayar Anthropic sendiri. Contoh: 200 improve/bulan ≈ Rp 140.000 (cost Sonnet-only) atau ≈ Rp 62.000 (cost tiering), lihat bagian 3. Jadi **total biaya customer** ≈ Rp 160–240 ribu/bulan; komunikasikan ini secara terbuka.
- Biaya kita ≈ hosting; margin kotor tinggi, tapi nilai jual bergantung pada library Skill, riwayat, plugin, dan standar organisasi.

**Paket B — Managed (Kredit prabayar)**

| Bundle | Kredit | Harga | Per kredit |
|---|---|---|---|
| Starter | 100 | Rp 149.000 | Rp 1.490 |
| Pro | 500 | Rp 599.000 | Rp 1.198 |
| Team | 2.000 | Rp 1.999.000 | Rp 1.000 |

- 1 kredit = 1 improve (pipeline standar, refinement maks 2x kami serap). Input ≤ 2.000 karakter = 1 kredit; 2.000–8.000 karakter = 2 kredit.
- Kredit kedaluwarsa 12 bulan (cek aspek akuntansi/pajak). Prabayar saja; tidak ada utang pemakaian.
- Bonus yang dijual: "token Claude + prompt jadi enterprise standard, tanpa urus API key".

## 3. Hitungan biaya per improve

Asumsi harga ([sumber](https://platform.claude.com/docs/en/about-claude/pricing), per 1 juta token): **Sonnet 5.5 $2 input / $10 output**; **Haiku 5.5 $0,10 / $0,50** (untuk prompt ≤100K token).

Estimasi token pipeline saat ini untuk prompt pendek (~100 kata):

| Tahap | Input | Output |
|---|---|---|
| Analisis | 450 | 250 |
| Evaluasi awal | 550 | 600 |
| Architect | 700 | 800 |
| Evaluasi akhir | 1.250 | 600 |
| **Total tanpa refinement** | **2.950** | **2.250** |
| Tiap putaran refinement (+revisi +evaluasi) | +3.150 | +1.400 |

Biaya (USD):

| Skenario | Semua Sonnet 5.5 | **Tiering** (Sonnet hanya architect/refine, Haiku untuk analisis & evaluator) |
|---|---|---|
| Tanpa refinement | ≈ $0,0285 | ≈ $0,0104 |
| Rata-rata (0,7 putaran refinement) | ≈ **$0,043** | ≈ **$0,019** |
| Rp @ 16.500/USD (asumsi kurs) | ≈ **Rp 700** | ≈ **Rp 310** |

> [!tip] Rumus untuk menghitung ulang
> `biaya = (token_in × harga_in + token_out × harga_out) / 1.000.000`, per panggilan, dijumlahkan semua panggilan dalam satu improve.

> [!important] Tiering menentukan kelayakan Paket B
> Tiering memangkas biaya ±55–65%, tetapi evaluator Haiku harus divalidasi dengan golden set agar skornya tetap bisa dipercaya sebelum dipakai.

## 4. Margin Paket B

Asumsi: biaya payment gateway 3%, harga di tabel **belum** PPN (PPN ditagihkan terpisah; konfirmasi tarif dan mekanisme dengan konsultan pajak).

| Bundle | Margin kotor, cost Rp 700 (Sonnet-only) | Margin kotor, cost Rp 310 (tiering) |
|---|---|---|
| Starter (Rp 1.490/kredit) | ≈ 50% | ≈ 76% |
| Pro (Rp 1.198/kredit) | ≈ 39% | ≈ 71% |
| Team (Rp 1.000/kredit) | ≈ 27% | ≈ 66% |

Kesimpulan: tanpa tiering, bundle besar nyaris tidak untung setelah gateway dan fluktuasi kurs. **Jangan luncurkan Paket B sebelum tiering dan metering jalan.**

## 5. Rekomendasi urutan

1. **Luncurkan Paket A dulu.** Sudah bisa dijual, risiko hukum paling rendah, tidak butuh modal kerja untuk token.
2. **Bangun metering** (catat token tiap panggilan) agar angka bagian 3 diganti data nyata. Ini juga dipakai Paket A untuk dashboard pemakaian.
3. **Validasi tiering** dengan golden set.
4. **Klarifikasi dengan Anthropic**, baru bangun dan luncurkan Paket B.
5. Setelah ada data, uji harga ke 10–15 calon pelanggan (willingness-to-pay), jangan mengunci harga dari tabel ini.

## 6. Risiko dan hal yang harus dipastikan

> [!danger] Resale token
> [Commercial Terms Anthropic](https://www.anthropic.com/legal/commercial-terms) memperbolehkan pemakaian layanan untuk menjalankan produk yang ditawarkan ke pelanggan sendiri, tetapi hasil pencarian saya juga menunjukkan larangan **me-resell layanan** tanpa persetujuan tertulis. Menjual "kredit improve" sebagai fitur produk berbeda dari menjual token mentah, namun batasnya belum jelas dari potongan yang saya baca (saya tidak membaca dokumen penuh). **Minta kepastian tertulis dari Anthropic** atau cek program partner sebelum Paket B. Ini bukan nasihat hukum.

| Risiko | Mitigasi |
|---|---|
| Kurs USD naik, biaya token naik | Review harga per kuartal; buffer kurs 5–10% di harga; harga kredit bisa dinaikkan untuk pembelian baru |
| Biaya token melonjak (prompt panjang, refinement) | Batas 8.000 karakter, refinement maks 2, tarif 2 kredit untuk input panjang, rate limit per user |
| Saldo kredit disalahgunakan / key platform bocor | Key platform di secret manager, limit pengeluaran bulanan di sisi Anthropic, alert anomali |
| Customer Paket A khawatir key mereka ada di sistem kita | Sudah dienkripsi AES-GCM, tidak pernah ditampilkan; sediakan opsi self-host/enterprise di masa depan |
| Pajak dan pembukuan kredit prabayar | Konsultasi pajak; catat sebagai pendapatan diterima di muka |
| Harga Anthropic berubah | Parameter harga di konfigurasi, bukan hardcode |

## 7. Perubahan teknis yang dibutuhkan

| Item | Paket | Catatan |
|---|---|---|
| ✅ Catat `usage` token dari respons Anthropic per panggilan | A + B | Tabel `usage_events` (org, user, prompt_id, model, in/out token, biaya USD) |
| ✅ Dashboard pemakaian per organisasi | A | Transparansi biaya Anthropic customer |
| ✅ Model tiering (`ANTHROPIC_MODEL_FAST` + `ANTHROPIC_MODEL`), perlu validasi evaluator | B (juga hemat di A) | Validasi evaluator dengan golden set |
| Mode organisasi `byok` / `managed` | B | Pilih key org vs key platform |
| Ledger kredit append-only + reservasi atomik, refund saat gagal | B | Potong 1 kredit sebelum proses, kembalikan bila error |
| Pembayaran (Midtrans/Xendit) + webhook top-up, invoice langganan | A + B | Awal: invoice manual bisa dipakai untuk Paket A |
| Hard stop saat saldo habis + notifikasi | B | |
| Batas pengeluaran dan alert pada key platform | B | |

## 8. Pertanyaan terbuka
- [ ] Apakah Anthropic mengizinkan model Paket B (klarifikasi tertulis)?
- [ ] Harga Paket A: sensitivitas ke Rp 99 ribu vs. bundling dengan workshop DIVINE?
- [ ] Apakah enterprise menginginkan paket ketiga (kontrak tahunan, SSO, self-host)? Ditunda sesuai arahan "2 paket saja".
- [ ] Apakah kredit Paket B boleh dipakai bersama (pool tim) atau per user?
