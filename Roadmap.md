---
title: NALAR AI — Roadmap
tags: [nalar, roadmap]
status: draft
created: 2026-12-02
related: ["[[00 - Home]]", "[[Technical Plan]]", "[[Business Plan]]"]
---

# Roadmap MVP (± 6 minggu)

> [!info] Asumsi
> Tim kecil yang sudah familiar dengan Go, SvelteKit, dan integrasi LLM. Estimasi akan bergeser bila ada ketergantungan pada proses listing marketplace.

| Fase | Scope | Estimasi |
|---|---|---|
| **Phase 0** | Cek domain/merek, wawancara pengguna, repo + CI + docker-compose | 3–5 hari |
| **Phase 1** | Auth, dashboard, Prompt Improver, Quality Scoring | 2 minggu |
| **Phase 2** | Skill Generator, Skill Editor, Export ZIP | 1 minggu |
| **Phase 3** | MCP Server, CLI Installer, Plugin Claude | 2 minggu |
| **Phase 4** | Organization, RBAC, Audit Log, hardening & testing | 1 minggu |

```mermaid
gantt
  dateFormat  YYYY-MM-DD
  title NALAR AI MVP
  section Fondasi
  Phase 0 Validasi & setup   :p0, 2026-12-07, 5d
  section Build
  Phase 1 Prompt Improver     :p1, after p0, 14d
  Phase 2 Skill Generator     :p2, after p1, 7d
  Phase 3 MCP/CLI/Plugin      :p3, after p2, 14d
  Phase 4 Org/RBAC/Audit      :p4, after p3, 7d
```
*(Tanggal ilustrasi; sesuaikan saat kick-off.)*

## Checklist per Fase

### Phase 0 — Validasi & Setup
- [ ] Domain dan merek NALAR AI
- [ ] 10–15 wawancara pengguna
- [ ] Monorepo, CI, Docker Compose
- [ ] Golden set awal untuk [[NALAR Framework]]

### Phase 1 — Prompt Improver
- [ ] Auth (JWT + OAuth), tenant dasar
- [ ] Pipeline: intent → ambiguity → architect → evaluator
- [ ] UI editor: sebelum/sesudah, skor per dimensi, copy
- [ ] Rate limit dan caching dasar

#### Progres 2 Desember 2026

- [x] Pemeriksaan pola data sensitif dan penyamaran manual di editor web sebelum pengiriman.
- [x] Perbandingan jumlah kata, karakter, dan skor kualitas, termasuk rincian skor per dimensi di editor dan detail riwayat.
- [x] Salin hasil, unduh perbandingan sebagai teks, dan buka hasil sebagai prompt baru di editor.
- [x] Akses langsung ke formulir registrasi publik dari tombol Mulai, serta pilihan API key Anthropic atau OpenAI di Settings.

Status rilis **tersedia di repositori lokal, belum dideploy**. Pemeriksaan tipe frontend, uji penyamaran dan penghitungan teks, serta build produksi lulus. Lihat [[Technical Plan#4.1 Prompt Improver (fitur utama)|catatan teknis Prompt Improver]].

### Phase 2 — Skill Generator
- [ ] Generator struktur Skill + validator Go
- [ ] Skill editor + versioning
- [ ] Export ZIP + manifest checksum

### Phase 3 — Integrasi Claude
- [ ] Remote MCP (`/mcp`) dengan tool inti
- [ ] Plugin `plugin/` + uji instal di Claude
- [ ] Go CLI `nalar install/status/update`
- [ ] Opsional: paket `.mcpb`

### Phase 4 — Enterprise Dasar
- [ ] Organisasi + RBAC
- [ ] Audit log
- [ ] Standar prompt per organisasi
- [ ] Uji keamanan (validasi file Skill, prompt injection)

## Definition of Done MVP
1. Prompt apa pun → prompt terstruktur + skor.
2. Prompt → Skill valid yang lolos validator.
3. Skill terpasang di Claude (Plugin/CLI) dan berfungsi.
4. Satu pilot internal DIVINE berjalan end-to-end.

## Pasca-MVP
- SSO, billing, dashboard analitik
- Integrasi Cursor, Gemini CLI, OpenAI/Codex
- Marketplace Skill internal organisasi

## KPI Rilis
| Metrik | Target awal (hipotesis) |
|---|---|
| Waktu ke improve pertama | < 5 menit |
| Rata-rata kenaikan skor | ≥ +25 poin |
| Skill lolos validator | ≥ 95% |
| Pengguna yang memasang plugin | Dipantau, target ditetapkan setelah pilot |
