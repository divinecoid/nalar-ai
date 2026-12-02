---
title: NALAR AI — Home
aliases: [Home, MOC, Index]
tags: [nalar, moc]
status: draft
created: 2026-12-02
---

# NALAR AI
> **Better Instructions. Better Intelligence.**
> *Enterprise AI Instruction Engineering Platform* — a product of **DIVINE — Impact Driven IT Solutions**.

NALAR AI mengubah instruksi AI yang sederhana, tidak terstruktur, dan ambigu menjadi instruksi profesional berstandar enterprise, lalu mengemasnya menjadi **reusable AI Skills** yang bisa dipasang dan dipakai langsung di Claude.

> [!quote] Prinsip utama
> NALAR bukan sekadar membuat prompt lebih panjang. NALAR membuat instruksi AI **lebih jelas, terukur, konsisten, dan dapat dieksekusi**.

## Peta Dokumen

### Business
- [[Business Plan]] — masalah, target pasar, model bisnis, GTM, risiko
- [[Brand Guidelines]] — nama, tagline, warna, tone of voice
- [[Pricing & Packages]] — 2 paket (BYOK vs Managed), hitungan biaya token, margin

### Technical
- [[Technical Plan]] — arsitektur, stack, modul, pipeline, keamanan
- [[NALAR Framework]] — rubric skor 100 poin & standar prompt
- [[Database & API Design]] — skema PostgreSQL & REST/MCP endpoint
- [[Claude Integration & Distribution]] — Plugin, `.mcpb`, CLI, Remote MCP

### Eksekusi
- [[Roadmap]] — fase, milestone, estimasi, KPI
- [[Open Questions & Risks]] — hal yang harus divalidasi sebelum build

## Ringkasan 1 Halaman

| Aspek | Keputusan |
|---|---|
| Produk | NALAR AI |
| Kategori | AI Prompt Engineering & Skill Management |
| Target awal | Profesional individu → tim → enterprise |
| Pintu masuk | **NALAR Web** (tanpa instalasi) |
| Produk retensi | **NALAR Plugin** untuk Claude (install sekali) |
| Backend | Go (Fiber), modular monolith |
| Frontend | SvelteKit + TypeScript |
| Data | PostgreSQL, Redis, S3-compatible storage |
| AI | Anthropic API (provider abstraction untuk masa depan) |
| Distribusi | Claude Plugin Marketplace (utama), `.mcpb` Desktop Extension, Go CLI, Remote MCP |
| MVP | ± 6 minggu |

> [!tip] Strategi
> **NALAR Web** = akuisisi pengguna. **NALAR Plugin** = alasan pengguna kembali setiap hari. Tagline distribusi: *Install Once. Improve Every Prompt.*
