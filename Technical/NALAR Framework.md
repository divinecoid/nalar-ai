---
title: NALAR Framework — Prompt Quality Rubric
tags: [nalar, technical, framework, evaluation]
status: draft
created: 2026-12-02
related: ["[[Technical Plan]]", "[[Business Plan]]"]
---

# NALAR Framework

Standar internal NALAR untuk menilai dan menyusun instruksi AI. Mengadopsi prinsip dari dokumentasi prompting resmi Anthropic: **clarity, explicit instructions, context, examples, XML structuring, dan output specification**.

> [!warning] Penamaan
> Jangan menyebut NALAR *bersertifikasi Claude Academy*. Gunakan: **"based on Anthropic prompting best practices"**. Skor adalah alat bantu evaluasi, **bukan jaminan kualitas output AI**.

## Dimensi & Bobot Awal

| # | Dimensi | Bobot | Pertanyaan penilaian |
|---|---|---|---|
| 1 | Role & Expertise | 10 | Peran dan keahlian AI sudah jelas? |
| 2 | Context & Background | 15 | Latar, audiens, dan situasi cukup? |
| 3 | Objective Clarity | 15 | Tujuan spesifik dan tidak ambigu? |
| 4 | Input Definition | 10 | Input/data yang tersedia didefinisikan? |
| 5 | Constraints & Boundaries | 10 | Batasan, scope, dan hal yang dilarang jelas? |
| 6 | Execution Guidance | 15 | Langkah atau pendekatan kerja terarah? |
| 7 | Output Specification | 10 | Format, panjang, struktur hasil ditentukan? |
| 8 | Validation Criteria | 10 | Ada kriteria untuk memeriksa hasil? |
| 9 | Safety & Error Handling | 5 | Penanganan kasus tak terduga dan risiko? |
| | **Total** | **100** | |

> [!note] Bobot adalah titik awal
> Kalibrasi bobot dengan golden set dan umpan balik pengguna. Bobot per organisasi bisa dikustomisasi di tier Enterprise.

## Band Skor

| Skor | Label | Arti |
|---|---|---|
| 90–100 | Enterprise Ready | Siap dijadikan standar/Skill |
| 75–89 | Good | Baik, ada perbaikan kecil |
| 50–74 | Needs Work | Banyak elemen hilang |
| < 50 | Weak | Perlu ditulis ulang |

Contoh: **Prompt Quality Score 92/100 — Enterprise Ready** *(ilustrasi)*.

## Output Evaluasi (kontrak JSON)

```json
{
  "total": 92,
  "label": "enterprise_ready",
  "dimensions": [
    { "key": "role", "score": 9, "max": 10, "feedback": "Role jelas." },
    { "key": "context", "score": 13, "max": 15, "feedback": "Tambahkan audiens." }
  ],
  "missing": ["audience"],
  "ambiguities": ["Periode laporan tidak disebut"],
  "suggestions": ["Tentukan format tabel untuk output"]
}
```

## Template Prompt Terstruktur

```xml
<role>…</role>
<context>…</context>
<objective>…</objective>
<inputs>…</inputs>
<constraints>…</constraints>
<instructions>
  1. …
</instructions>
<output_format>…</output_format>
<validation>…</validation>
<error_handling>…</error_handling>
```

## Contoh Sebelum → Sesudah

**Sebelum**
> Buatkan laporan penjualan dari Excel.

**Sesudah (ringkas)**
```xml
<role>Senior Sales Analyst</role>
<context>Laporan bulanan untuk manajemen; file Excel berisi transaksi penjualan.</context>
<objective>Ringkas performa penjualan dan tren utama.</objective>
<inputs>File .xlsx: kolom tanggal, produk, wilayah, qty, nilai.</inputs>
<constraints>Gunakan hanya data di file; tandai asumsi; Bahasa Indonesia.</constraints>
<instructions>1. Validasi kolom. 2. Agregasi per bulan/wilayah/produk. 3. Identifikasi tren dan anomali.</instructions>
<output_format>Ringkasan eksekutif (≤150 kata), tabel KPI, 3 insight, rekomendasi.</output_format>
<validation>Total per ringkasan = total data mentah; sebutkan baris yang dikecualikan.</validation>
<error_handling>Jika kolom hilang atau data kosong, minta klarifikasi sebelum lanjut.</error_handling>
```

## Cara Menjaga Kualitas Rubric
- [ ] Bangun **golden set** 50–100 prompt lintas domain dengan skor rujukan manusia
- [ ] Ukur kesepakatan evaluator LLM vs. penilai manusia
- [ ] Evaluator terpisah dari generator (pass independen)
- [ ] Versi rubric tersimpan; skor lama tidak berubah saat rubric diperbarui
