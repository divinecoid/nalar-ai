---
title: NALAR AI — Claude Integration & Distribution
tags: [nalar, technical, claude, plugin, mcp, distribution]
status: draft
created: 2026-12-02
related: ["[[Technical Plan]]", "[[Business Plan]]", "[[Database & API Design]]"]
---

# Claude Integration & Distribution

> [!question] Bisa "sekali klik" inject Skill ke Claude?
> **Bisa mendekati**, tetapi tidak sepenuhnya diam-diam. Browser tidak boleh menulis ke filesystem pengguna, dan pengguna tetap harus **menyetujui penambahan plugin** di Claude. Target UX: *login → klik Install for Claude → setujui di Claude → selesai.*

## 1. Perbedaan Konsep

| Konsep | Peran |
|---|---|
| **Skill** | Instruksi, workflow, dan pengetahuan yang dipakai ulang oleh Claude |
| **MCP** | Menghubungkan Claude ke tools/resources NALAR |
| **Plugin** | Paket distribusi: Skills + MCP config + hooks + commands |
| **Installer** | Menempatkan Skill/konfigurasi ke lokasi yang dikenali Claude |

MCP server biasa **tidak otomatis** bisa menulis file Skill ke komputer pengguna. Karena itu dibutuhkan jalur deployment yang sesuai environment Claude.

## 2. Jalur Instalasi

| Jalur | Target | Peran | Prioritas |
|---|---|---|---|
| **A. Claude Plugin Marketplace** | Non-teknikal & umum | Distribusi Skill, satu kali klik tambah | **Primary** |
| **B. Desktop Extension (`.mcpb`)** | Pengguna Claude Desktop | Pasang MCP lokal lewat UI, tanpa edit JSON | Secondary |
| **C. NALAR CLI (`nalar install`)** | Developer/advanced | Cek Claude Code, unduh Skill, pasang, daftarkan MCP, verifikasi | Alternatif |
| **D. Remote MCP** | Semua | Koneksi berkelanjutan ke layanan NALAR | Fitur lanjutan |
| **E. Export ZIP / perintah instal** | Fallback | Pasang manual | Selalu tersedia |

> [!tip] Rekomendasi
> Plugin = distribusi Skill. CLI = instalasi lokal praktis. MCP = koneksi berkelanjutan. Untuk versi awal, **Skill bekerja mandiri tanpa MCP** agar instalasi sesederhana mungkin.

## 3. Alur UX Non-Teknikal

```mermaid
sequenceDiagram
  actor U as User
  participant W as NALAR Web
  participant C as Claude (Plugin Marketplace)
  U->>W: Login
  U->>W: Klik "Install NALAR for Claude"
  W->>C: Arahkan ke halaman plugin
  U->>C: Klik Add / setujui
  C-->>U: Skill tersedia
  U->>C: Pakai Skill (otomatis sesuai konteks / slash command)
```

Dashboard menampilkan status: **Installed · Update available · Not installed**.

## 4. Dua Mode Penggunaan

| Mode | Instalasi | Untuk siapa |
|---|---|---|
| **NALAR Web** | Tidak perlu | Karyawan non-teknikal, manager, marketing, sales |
| **NALAR Inside Claude** | Sekali (plugin) | Pengguna harian yang ingin standar otomatis |

## 5. Isi Plugin

```
plugin/
├── .claude-plugin/
│   └── plugin.json
├── skills/
│   └── enterprise-prompt-engineer/
│       └── SKILL.md
└── .mcp.json        # opsional pada versi awal
```

## 6. NALAR CLI (Go)

```powershell
nalar install            # pasang Skill + daftar MCP
nalar status             # versi terpasang vs. terbaru
nalar update             # perbarui Skill
nalar uninstall <skill>
```

Langkah `nalar install`:
1. Deteksi instalasi Claude Code.
2. Unduh paket Skill dari NALAR (verifikasi **checksum** dari manifest).
3. Tempatkan Skill di direktori Claude.
4. Daftarkan MCP server NALAR.
5. Verifikasi hasil.

## 7. Keamanan Distribusi
- Semua paket **ditandatangani/di-checksum**; CLI menolak paket yang tidak cocok.
- Skill dengan `scripts/` ditandai jelas dan butuh persetujuan pengguna.
- Token CLI/MCP per user, dapat dicabut dari dashboard.
- Jangan pernah menulis ke direktori Claude tanpa perintah eksplisit pengguna.

## 8. Hal yang Harus Diverifikasi Sebelum Build

> [!warning] Verifikasi terhadap dokumentasi Claude terkini
> Ekosistem plugin/Skill/`.mcpb` berubah cepat. Sebelum implementasi, cek di dokumentasi resmi:
> - [ ] Format `plugin.json`, struktur marketplace, dan cara publikasi
> - [ ] Ketersediaan plugin lintas Claude Web / Desktop / Cowork / Claude Code per jenis akun
> - [ ] Spesifikasi `.mcpb` dan proses instal di Claude Desktop
> - [ ] Lokasi direktori Skill dan perilaku trigger
> - [ ] Kebijakan enterprise/admin untuk plugin pihak ketiga
>
> Perintah instal di dashboard bersifat **ilustrasi** sampai repository dan marketplace NALAR benar-benar disiapkan.

## 9. Referensi
- Claude Code: Skills, MCP & Plugins
- Claude Code: Settings & Configuration
- Anthropic: Prompt Engineering Best Practices
- Claude Desktop Extensions
