---
title: NALAR AI — Open Questions & Risks
tags: [nalar, risk, questions]
status: draft
created: 2026-12-02
related: ["[[00 - Home]]", "[[Business Plan]]", "[[Technical Plan]]"]
---

# Open Questions & Risks

## Pertanyaan Terbuka

### Bisnis
- [ ] Domain dan merek **NALAR AI** tersedia? (cek PDKI/WIPO dan registrar)
- [ ] Siapa pembeli utama enterprise: IT, HR/L&D, atau unit bisnis?
- [ ] Harga dan kuota paket yang masuk akal setelah hitung biaya token?
- [ ] Apakah pelanggan butuh deployment on-prem / data residency Indonesia?

### Produk
- [ ] Seberapa otomatis "auto-improve" yang diinginkan pengguna di dalam Claude?
- [ ] Apakah Skill hasil generate cukup bagus tanpa edit manual?
- [ ] Bagaimana menangani prompt berbahasa campur Indonesia–Inggris?

### Teknis
- [ ] Format plugin/marketplace Claude terkini dan syarat publikasi
- [ ] Perilaku trigger Skill: kapan Claude memakainya otomatis?
- [ ] sqlc vs. GORM
- [ ] Kebijakan retensi data prompt pelanggan

## Register Risiko

| # | Risiko | Dampak | Kemungkinan | Mitigasi |
|---|---|---|---|---|
| 1 | Fitur native Claude menggantikan nilai NALAR | Tinggi | Sedang | Fokus governance, standar organisasi, library, multi-model |
| 2 | Perubahan ekosistem plugin/Skill | Sedang | Tinggi | Abstraksi format ekspor, jalur Web/ZIP/CLI tetap ada |
| 3 | Biaya LLM menekan margin | Tinggi | Sedang | Cache, tiering model, kuota, batasi refinement loop |
| 4 | Skor kualitas tidak dipercaya | Sedang | Sedang | Rubric transparan, golden set, evaluator independen |
| 5 | Prompt injection / Skill berbahaya | Tinggi | Sedang | Validasi Go, tanpa auto-run script, review dan checksum |
| 6 | Kebocoran data prompt pelanggan | Tinggi | Rendah | Enkripsi, RBAC, audit, retention policy |
| 7 | Sengketa merek/nama | Sedang | Rendah | Cek merek sebelum peluncuran |
| 8 | Scope creep enterprise terlalu dini | Sedang | Tinggi | Disiplin MVP tiga alur utama |

## Keputusan yang Sudah Diambil
- Nama: **NALAR AI** · Tagline: *Better Instructions. Better Intelligence.*
- Stack: Go Fiber + SvelteKit, modular monolith
- Jalur utama non-teknikal: **Claude Plugin**, dengan **NALAR Web** sebagai pintu masuk
- Tidak mengklaim sertifikasi Claude Academy
