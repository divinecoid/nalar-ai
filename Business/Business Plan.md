---
title: NALAR AI — Business Plan
tags: [nalar, business, plan]
status: draft
created: 2026-12-02
related: ["[[00 - Home]]", "[[Brand Guidelines]]", "[[Technical Plan]]"]
---

# Business Plan — NALAR AI

> [!info] Status dokumen
> Draft v0.1. Angka harga, target, dan proyeksi di bawah adalah **hipotesis kerja** yang harus divalidasi lewat riset pasar dan wawancara pelanggan (lihat [[Open Questions & Risks]]). Bukan data pasar terverifikasi.

## 1. Ringkasan Eksekutif

**NALAR AI** adalah *AI Instruction Standardization Platform*. Pengguna menulis instruksi sederhana, misalnya *"Buatkan laporan penjualan dari Excel"*, lalu NALAR mengubahnya menjadi instruksi terstruktur: role, context, objective, input, constraints, execution steps, output format, validation criteria, dan error handling. Hasilnya bisa dikemas sebagai **Claude Skill** yang dipakai berulang kali, dan dipasang ke Claude.

Dua produk inti:
1. **Prompt Engineering Engine**: prompt mentah → prompt berkualitas enterprise, dengan skor kualitas.
2. **AI Skill Deployment Engine**: prompt → Skill valid → terpasang di Claude pengguna.

## 2. Masalah

| # | Masalah | Dampak |
|---|---|---|
| 1 | Karyawan menulis prompt asal-asalan dan ambigu | Output AI tidak konsisten, banyak revisi |
| 2 | Tidak ada standar prompt di organisasi | Kualitas bergantung pada "siapa yang menulis" |
| 3 | Prompt bagus tersimpan di chat/dokumen pribadi | Pengetahuan tidak bisa dipakai ulang atau diaudit |
| 4 | Memasang Skill/MCP terlalu teknis bagi non-developer | Adopsi AI tingkat lanjut terhambat |
| 5 | Perusahaan tidak punya kontrol atas cara karyawan berinstruksi ke AI | Risiko kualitas, kepatuhan, dan keamanan |

## 3. Solusi & Proposisi Nilai

> [!success] Value proposition
> **Turn simple prompts into enterprise-ready AI Skills.**
> Tulis seperti biasa. NALAR membuatnya jelas, terukur, konsisten, dan bisa dieksekusi.

- **Untuk individu**: prompt lebih baik dalam hitungan detik, tanpa belajar prompt engineering.
- **Untuk tim**: library Skill bersama, kualitas seragam.
- **Untuk enterprise**: standar prompt tingkat organisasi, RBAC, audit log, kontrol versi.

## 4. Target Pasar & Persona

| Segmen | Persona | Kebutuhan utama | Prioritas |
|---|---|---|---|
| Profesional individu | Analyst, marketer, sales, manager | Prompt cepat dan lebih baik, tanpa instalasi | **P0** (akuisisi) |
| Developer | Pengguna Claude Code | Skill coding/review yang reusable | P0 |
| Tim/UKM | Tim operasional, konsultan | Library Skill bersama | P1 |
| Enterprise | IT/Transformation lead, CoE AI | Standardisasi, governance, audit | P1 → P2 |

> [!question] Perlu validasi
> Ukuran pasar (TAM/SAM/SOM) belum dihitung. Lakukan sizing bottom-up: jumlah perusahaan target × seat × harga.

## 5. Positioning & Diferensiasi

**Posisi**: bukan prompt generator, melainkan **AI Instruction Engineering Platform**.

| Pembanding | Prompt enhancer biasa | NALAR AI |
|---|---|---|
| Output | Prompt lebih panjang | Prompt terstruktur + skor + Skill |
| Standar | Tidak ada | [[NALAR Framework]] (rubric 100 poin) |
| Reuse | Copy-paste | Skill versi-terkontrol, bisa dipasang ke Claude |
| Governance | Tidak ada | Standar per organisasi, RBAC, audit |
| Distribusi | Web saja | Web + Claude Plugin + MCP |

> [!warning] Klaim yang harus dijaga
> Jangan mengklaim NALAR "bersertifikasi Claude Academy". Gunakan: **"based on Anthropic prompting best practices"**. Skor kualitas adalah ilustrasi evaluasi, **bukan jaminan kualitas output AI**.

## 6. Produk & Tahapan

1. **NALAR Web Prompt Improver**: tanpa instalasi, pintu akuisisi.
2. **NALAR Claude Plugin**: satu kali instal, perbaikan prompt otomatis lewat Skill.
3. **Skill Generator & Library**: ubah prompt jadi Skill, versi, ekspor ZIP.
4. **Remote MCP**: akses NALAR dari dalam Claude untuk fitur lanjutan.
5. **Enterprise Skill Management**: admin mengatur standar prompt seluruh organisasi.

Detail teknis: [[Technical Plan]]. Distribusi: [[Claude Integration & Distribution]].

## 7. Model Bisnis (Hipotesis)

| Paket | Target | Isi | Harga* |
|---|---|---|---|
| **Free** | Individu | Improve prompt terbatas/hari, skor, copy | Rp 0 |
| **Pro** | Profesional | Kuota lebih besar, Skill Generator, ekspor ZIP, plugin | TBD |
| **Team** | Tim kecil | Library bersama, workspace, standar tim | TBD / seat |
| **Enterprise** | Perusahaan | Standar organisasi, RBAC, audit log, SSO, SLA, deployment privat | Kontrak tahunan |

\*Harga ditentukan setelah uji willingness-to-pay dan perhitungan biaya token (COGS).

Detail paket dan hitungan margin: [[Pricing & Packages]].

**Struktur biaya utama**: biaya API LLM (per improve/evaluate), infrastruktur (VPS, DB, storage), tim engineering, GTM.

> [!tip] Unit economics yang harus dipantau
> Biaya LLM per prompt yang diproses (pipeline 2-pass) vs. harga per seat. Gunakan caching dan batas pemakaian per paket.

## 8. Go-To-Market

**Fase 1 — Akuisisi (NALAR Web)**
- Landing page + demo interaktif "sebelum/sesudah".
- Konten edukasi Bahasa Indonesia: contoh prompt buruk → prompt NALAR.
- Komunitas: LinkedIn, grup AI Indonesia, kampus, komunitas developer.

**Fase 2 — Retensi (Plugin)**
- Tombol *Install NALAR for Claude* di dashboard.
- Listing di Claude Plugin Marketplace.

**Fase 3 — Enterprise**
- Pilot dengan klien DIVINE yang sudah ada.
- Paket workshop "AI Instruction Standard" + platform.
- Studi kasus terukur (waktu revisi turun, skor kualitas naik).

**Channel**: konten organik, partnership, jaringan DIVINE, outbound ke IT/Transformation lead.

## 9. Keunggulan DIVINE sebagai Induk

- Jaringan klien enterprise dan pengalaman solusi IT.
- Kemampuan implementasi dan pelatihan, bukan hanya software.
- Peluang bundling: platform + konsultasi + training.

## 10. KPI

| Tahap | KPI |
|---|---|
| Akuisisi | Visitor → sign-up, prompt diproses/minggu |
| Aktivasi | % user yang melakukan improve pertama < 5 menit |
| Retensi | WAU/MAU, % user yang memasang Plugin |
| Kualitas | Rata-rata kenaikan skor, % hasil di-copy/di-install |
| Monetisasi | Free→Pro conversion, MRR, ARPA |
| Enterprise | Jumlah pilot, org dengan standar kustom, seat aktif |

## 11. Risiko Bisnis (ringkas)

| Risiko | Mitigasi |
|---|---|
| Anthropic/Claude menambah fitur improve prompt native | Fokus pada governance, standar organisasi, dan library; arsitektur multi-model |
| Ketergantungan pada ekosistem Plugin Claude | Jalur Web dan CLI tetap hidup; siapkan integrasi lain (Cursor, dsb.) |
| Biaya LLM menekan margin | Caching, tiering model, kuota per paket |
| Nama/merek bentrok | Cek merek dan domain sebelum finalisasi |
| Kualitas skor dipertanyakan | Rubric transparan, evaluasi independen, validasi dengan sampel nyata |

Selengkapnya: [[Open Questions & Risks]].

## 12. Langkah Berikutnya

- [ ] Cek ketersediaan domain dan merek **NALAR AI**
- [ ] 10–15 wawancara calon pengguna (non-teknikal dan developer)
- [ ] Sizing pasar bottom-up
- [ ] Uji harga dan paket
- [ ] Siapkan demo end-to-end untuk pilot DIVINE (lihat [[Roadmap]])
