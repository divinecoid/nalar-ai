---
title: NALAR AI — Technical Plan
tags: [nalar, technical, architecture]
status: draft
created: 2026-12-02
related: ["[[00 - Home]]", "[[Business Plan]]", "[[NALAR Framework]]", "[[Database & API Design]]", "[[Claude Integration & Distribution]]", "[[Roadmap]]"]
---

# Technical Plan — NALAR AI

> [!abstract] Ringkasan
> **Go Fiber + SvelteKit + PostgreSQL + Redis + Anthropic API**, dalam **modular monolith**. Distribusi lewat **Claude Plugin**, **Desktop Extension (.mcpb)**, **Go CLI**, dan **Remote MCP**.

## 1. Tujuan Teknis
1. Prompt apa pun bisa diubah menjadi prompt berkualitas enterprise.
2. Prompt bisa dikonversi menjadi **Claude Skill yang valid**.
3. Skill bisa dipasang, diperbarui, dan dipakai langsung di Claude.

> [!important] Aturan MVP
> Jangan membangun fitur enterprise berlebihan sebelum ketiga alur di atas terbukti berjalan **end-to-end**.

## 2. Arsitektur

```mermaid
flowchart TB
  subgraph Client
    FE[SvelteKit Frontend<br/>Dashboard · Editor · Skill Builder · Deployment]
    CL[Claude<br/>Web · Desktop · Code]
  end
  subgraph Backend[Go Fiber — Modular Monolith]
    GW[API Gateway<br/>REST · Auth · RBAC · Tenant]
    PE[Prompt Engine<br/>Analyze · Rewrite · Evaluate]
    SE[Skill Engine<br/>Generate · Validate · Version]
    QE[Quality Engine<br/>Scoring · Guardrails]
    MCP[MCP Server<br/>Streamable HTTP]
    DEP[Deployment<br/>Manifest · Package]
  end
  PG[(PostgreSQL)]
  RD[(Redis)]
  S3[(S3 Storage)]
  AI[Anthropic API<br/>via provider abstraction]

  FE --> GW
  CL -->|Plugin / .mcpb / MCP| MCP
  GW --> PE & SE & DEP
  MCP --> PE & SE
  PE --> QE
  SE --> QE
  PE & QE --> AI
  GW & PE & SE --> PG
  GW --> RD
  DEP --> S3
```

**Prinsip**: modular monolith dulu. Tidak ada microservices untuk MVP. Modul dipisah rapi di `internal/` agar bisa dipecah kemudian.

## 3. Tech Stack

| Komponen | Pilihan | Catatan |
|---|---|---|
| Backend | Go + Fiber | Satu binary per `cmd/` |
| Frontend | SvelteKit + TypeScript | Tailwind CSS + shadcn-svelte |
| Database | PostgreSQL | UUID PK, `organization_id` untuk tenant |
| Query layer | **sqlc** (rekomendasi) atau GORM | sqlc: type-safe, SQL eksplisit |
| Cache/Queue | Redis | Cache, rate limit, job queue |
| AI | Anthropic API | Provider abstraction untuk model lain |
| MCP | Go MCP SDK | Transport Streamable HTTP |
| Auth | JWT + OAuth | SSO belakangan (enterprise) |
| Storage | S3-compatible | Paket Skill, ekspor ZIP |
| Deploy | Docker + VPS | `docker-compose` untuk dev dan MVP |

## 4. Modul Inti

### 4.1 Prompt Improver (fitur utama)
Input mentah → analisis → prompt terstruktur.

Contoh: `Buatkan aplikasi inventory pakai golang.`

| Elemen | Hasil |
|---|---|
| Role | Senior Software Architect |
| Context | Business inventory management |
| Objective | Design inventory application |
| Requirements | Product, stock, warehouse, transaction |
| Constraints | Go Fiber, PostgreSQL |
| Execution | Architecture, schema, API, implementation |
| Output | Technical specification |
| Validation | Security, scalability, testing |

Fitur: enhancement otomatis, deteksi ambiguitas, deteksi requirement hilang, context enrichment, identifikasi constraint, spesifikasi format output, perbandingan sebelum/sesudah, copy/export.

**Alur editor web.** Editor menampilkan jumlah kata dan karakter saat pengguna mengetik. Pemeriksaan berbasis pola berjalan di browser dan menandai alamat email, pola kunci API OpenAI atau Anthropic, token GitHub, ID kunci akses AWS, dan kunci privat PEM. Saat ada temuan, pengguna bisa menyamarkannya atau memilih tetap mengirim teks asli. Prompt yang dikirim diproses oleh penyedia AI dan dapat tersimpan di riwayat.

**Hasil dan riwayat.** Editor dan halaman detail riwayat memakai komponen perbandingan yang sama untuk menampilkan teks awal dan hasil, selisih jumlah kata dan karakter, serta skor evaluator sebelum dan sesudah. Pengguna dapat membuka rincian per dimensi, menyalin hasil, dan mengunduh perbandingan dalam format teks. Di editor, hasil juga bisa dipakai sebagai draf prompt baru. Jumlah kata dan karakter mengukur panjang teks, sementara pemakaian token tetap mengikuti data penggunaan API.

**Registrasi dan penyedia AI.** Pengunjung dapat membuat akun dengan email dan password melalui formulir publik. Organisasi baru memiliki ruang kerja sendiri. Owner atau admin dapat menyimpan key Anthropic atau OpenAI di Settings. NALAR memvalidasi akses model sebelum menyimpan key secara terenkripsi. Key yang terakhir disimpan dipakai untuk web dan MCP. Jika key aktif dihapus, NALAR memakai key lain yang tersimpan. Model bawaan OpenAI adalah GPT‑4o mini.

### 4.2 Enterprise Prompt Standard
Rubric 100 poin. Lihat [[NALAR Framework]].

### 4.3 Skill Generator
Prompt yang sudah di-improve → paket Skill.

```
my-enterprise-skill/
├── SKILL.md
├── references/
│   ├── standards.md
│   └── examples.md
├── templates/
│   └── output-template.md
└── scripts/
    └── validate.sh
```

Contoh `SKILL.md`:

```markdown
---
name: enterprise-prompt-engineer
description: >
  Improve user instructions into structured,
  precise, enterprise-grade AI prompts.
---

# Enterprise Prompt Engineering

## Purpose
Transform vague instructions into actionable and structured prompts.

## Standards
- Define the role and expertise.
- Establish sufficient context.
- Clarify objectives.
- Define constraints.
- Specify output formats.
- Include validation criteria.

## Workflow
1. Analyze the original prompt.
2. Detect ambiguity.
3. Identify missing context.
4. Rewrite the prompt.
5. Validate the final instructions.
6. Return the improved prompt.
```

Output tambahan: metadata Skill, deskripsi dan trigger conditions, referensi, contoh input/output, versioning, compatibility validation.

### 4.4 Skill Deployment
Daftar Skill pengguna dengan status:

| Skill | Versi | Status |
|---|---|---|
| Enterprise Prompt Engineer | v1.0 | Installed |
| SQL Query Optimizer | v1.2 | Update available |
| Business Analyst | v1.0 | Not installed |
| Code Reviewer | v2.0 | Installed |

Aksi: Install, Update, Uninstall, Export ZIP, Generate installation command.
**Manifest** mencatat: versi, checksum, compatibility, sumber Skill.

### 4.5 NALAR MCP Server

| Tool | Fungsi |
|---|---|
| `improve_prompt` | Improve prompt langsung |
| `analyze_prompt` | Analisis kelemahan |
| `evaluate_prompt` | Skor kualitas |
| `generate_skill` | Generate Claude Skill |
| `list_my_skills` | Daftar Skill |
| `get_skill` | Ambil Skill tertentu |
| `sync_skills` | Cek versi dan update |

Endpoint: `POST /mcp` (Streamable HTTP), autentikasi per-user, otorisasi per-workspace.

## 5. AI Processing Pipeline

```mermaid
flowchart LR
  A[Prompt Input] --> B[Intent Analyzer]
  B --> C[Context & Ambiguity Analyzer]
  C --> D[Prompt Architect]
  D --> E[Quality Evaluator]
  E -->|skor < target| F[Refinement Loop]
  F --> D
  E -->|skor ≥ target| G[Final Output<br/>Prompt / Skill]
```

| Tahap | Tugas |
|---|---|
| Intent Analyzer | Tujuan, domain, kompleksitas, jenis pekerjaan |
| Context & Ambiguity | Info kurang, asumsi berisiko, kebutuhan klarifikasi |
| Prompt Architect | Susun ulang berdasarkan [[NALAR Framework]] |
| Quality Evaluator | Nilai dengan rubric 100 poin (pass terpisah) |
| Refinement Loop | Revisi bila skor di bawah target (batasi iterasi, mis. maks 2) |

**Dua tahap LLM**: (1) generation, (2) independent evaluation + refinement.

> [!warning] Jangan pakai LLM untuk semua hal
> Validasi format YAML, metadata, struktur direktori, ukuran file, dan keamanan file dilakukan **dengan kode Go**, deterministik.

**Pertimbangan biaya**: cache hasil untuk input identik, tiering model (model kecil untuk analisis, model kuat untuk architect), batas refinement, kuota per paket.

## 6. Keamanan & Enterprise Readiness

| Area | Kontrol |
|---|---|
| Multi-tenancy | `organization_id` di semua tabel tenant, row-level filter di repository |
| RBAC | Owner, Admin, Editor, Viewer |
| Secrets | Enkripsi API key, simpan terenkripsi, jangan log |
| Audit | `audit_logs` untuk aksi penting |
| Abuse | Rate limiting per user/org (Redis) |
| Prompt injection | Pisahkan instruksi sistem dan input user, delimiter/XML, sanitasi output |
| Skill files | Validasi struktur, ekstensi, ukuran, path traversal, checksum |
| Scripts di Skill | **Tidak dijalankan otomatis**; wajib validasi dan persetujuan pengguna |
| Data | Version history, rollback, retention policy |
| Enterprise lanjut | Standar per organisasi, SSO |

> [!danger] Skill adalah instruksi yang akan dijalankan AI
> Perlakukan Skill seperti kode. File `scripts/` harus ditandai jelas, dapat dinonaktifkan, dan tidak pernah dieksekusi tanpa persetujuan eksplisit.

## 7. Struktur Repository (monorepo)

```
nalar-ai/
├── backend/
│   ├── cmd/
│   │   ├── api/        # REST API
│   │   ├── mcp/        # MCP server
│   │   └── cli/        # nalar CLI
│   ├── internal/
│   │   ├── auth/
│   │   ├── organization/
│   │   ├── prompt/
│   │   ├── evaluator/
│   │   ├── skill/
│   │   ├── deployment/
│   │   ├── mcp/
│   │   └── ai/         # provider abstraction
│   └── migrations/
├── frontend/
│   └── src/{routes,lib,components}
├── plugin/
│   ├── .claude-plugin/plugin.json
│   ├── skills/enterprise-prompt-engineer/SKILL.md
│   └── .mcp.json
├── cli/{install,config}
├── docs/{architecture.md, api-spec.yaml}
└── docker-compose.yml
```

## 8. Strategi Pengujian
- **Unit**: validator Skill, parser, scoring aggregator (Go).
- **Golden set**: kumpulan prompt mentah + ekspektasi skor untuk regresi kualitas pipeline.
- **Integrasi**: API ↔ PostgreSQL/Redis (testcontainers).
- **E2E**: alur web (login → improve → generate Skill → export) dengan Playwright.
- **Instalasi**: uji plugin/`.mcpb`/CLI di Claude Code dan Desktop pada OS target.

## 9. Observability & Operasi
- Structured logging, request ID, metrik latensi dan biaya token per request.
- Health check, backup PostgreSQL terjadwal, migrasi versi-terkontrol.
- CI: lint, test, build image, deploy ke VPS.

## 10. Kesiapan Multi-Platform

| Integrasi | Prioritas |
|---|---|
| Claude Code Skills | P0 |
| Claude MCP | P0 |
| Claude Plugin Marketplace | P0 |
| Claude Desktop | P1 |
| Cursor | P1 |
| OpenAI / Codex | P2 |
| Gemini CLI | P2 |

Arsitektur tidak boleh terkunci ke Claude: pisahkan **Skill model internal** dari **format ekspor** per platform.

## 11. Dokumen Turunan
- [[NALAR Framework]]
- [[Database & API Design]]
- [[Claude Integration & Distribution]]
- [[Roadmap]]
- [[Open Questions & Risks]]
