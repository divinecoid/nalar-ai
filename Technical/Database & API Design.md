---
title: NALAR AI — Database & API Design
tags: [nalar, technical, database, api]
status: draft
created: 2026-12-02
related: ["[[Technical Plan]]", "[[Claude Integration & Distribution]]"]
---

# Database & API Design

## 1. Konvensi
- Primary key **UUID** (v7 bila memungkinkan, agar terurut waktu).
- Semua tabel tenant memiliki `organization_id`; setiap query wajib difilter.
- `created_at`, `updated_at`, `deleted_at` (soft delete bila perlu).
- Migrasi versi-terkontrol di `backend/migrations/`.

## 2. Tabel Awal

| Tabel | Fungsi |
|---|---|
| `users` | Data pengguna |
| `organizations` | Data perusahaan |
| `organization_members` | Relasi user–organisasi + role |
| `workspaces` | Workspace pengguna/tim |
| `prompts` | Prompt original |
| `prompt_versions` | Riwayat prompt hasil improve |
| `prompt_evaluations` | Skor dan feedback per dimensi |
| `skills` | Master Skill |
| `skill_versions` | Riwayat versi Skill + manifest |
| `skill_files` | File dalam Skill (path, checksum, storage key) |
| `installations` | Status instalasi Skill per user/perangkat |
| `mcp_connections` | Registrasi koneksi MCP |
| `standards` | Standar prompt (global dan per organisasi) |
| `ai_provider_configs` | Konfigurasi provider AI (key terenkripsi) |
| `audit_logs` | Jejak aktivitas |

## 3. ERD Ringkas

```mermaid
erDiagram
  organizations ||--o{ organization_members : has
  users ||--o{ organization_members : joins
  organizations ||--o{ workspaces : owns
  workspaces ||--o{ prompts : contains
  prompts ||--o{ prompt_versions : versions
  prompt_versions ||--o{ prompt_evaluations : scored_by
  workspaces ||--o{ skills : contains
  prompts ||--o{ skills : generates
  skills ||--o{ skill_versions : versions
  skill_versions ||--o{ skill_files : includes
  skill_versions ||--o{ installations : installed_as
  users ||--o{ installations : performs
  organizations ||--o{ standards : defines
  organizations ||--o{ audit_logs : records
```

## 4. Manifest Skill

```json
{
  "name": "enterprise-prompt-engineer",
  "version": "1.0.0",
  "source": "nalar-official",
  "compatibility": ["claude-code", "claude-desktop", "claude-web"],
  "files": [
    { "path": "SKILL.md", "sha256": "…" },
    { "path": "references/standards.md", "sha256": "…" }
  ],
  "contains_scripts": false,
  "created_at": "2026-12-02T00:00:00Z"
}
```

## 5. REST API (`/api/v1`)

### Prompts
```
POST   /prompts/analyze
POST   /prompts/improve
POST   /prompts/evaluate
GET    /prompts
GET    /prompts/:id
POST   /prompts/:id/generate-skill
```

### Skills
```
GET    /skills
GET    /skills/:id
POST   /skills
POST   /skills/:id/versions
GET    /skills/:id/export
```

### Installations
```
POST   /installations
GET    /installations
POST   /installations/:id/sync
```

### Standards
```
GET    /standards
PUT    /standards/:id
```

Tambahan yang disarankan: `POST /auth/login`, `POST /auth/refresh`, `GET /me`, `GET/POST /organizations`, `GET /audit-logs`.

## 6. MCP Endpoint
```
POST /mcp      # Streamable HTTP, auth per-user, otorisasi per-workspace
```
Daftar tool: lihat [[Technical Plan]] bagian 4.5.

## 7. Konvensi Respons

```json
{ "data": { }, "error": null, "meta": { "request_id": "…" } }
```

Error: `{ "error": { "code": "validation_failed", "message": "…", "details": [] } }`

## 8. Rate Limit (usulan awal)

| Paket | Improve/hari | Skill generate/hari |
|---|---|---|
| Free | TBD | TBD |
| Pro | TBD | TBD |
| Team/Enterprise | Kuota organisasi | Kuota organisasi |

Angka final ditentukan setelah menghitung biaya token per request.
