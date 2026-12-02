# NALAR AI

> Better Instructions. Better Intelligence.

Monorepo scaffold. Rencana lengkap ada di note Obsidian: lihat [00 - Home.md](00%20-%20Home.md).

```
backend/    Go Fiber API (cmd/api), keygen, MCP (stub), CLI (stub)
frontend/   SvelteKit + TypeScript
plugin/     Claude Plugin (skill enterprise-prompt-engineer)
Business/, Technical/, Roadmap.md ...   vault dokumen
```

## Menjalankan (dev)

1. Buat secret (sekali):
```powershell
cd backend; go run ./cmd/keygen
```
2. Set env di terminal yang menjalankan API (nilai dari langkah 1):
```powershell
$env:NALAR_ENCRYPTION_KEY = "<hasil keygen>"; $env:NALAR_JWT_SECRET = "<hasil keygen>"
```
3. Jalankan:
```powershell
docker compose up -d          # Postgres + Redis
cd backend; go run ./cmd/api  # API di :8080, migrasi otomatis saat start
cd frontend; npm install; npm run dev   # UI di :5173 (proxy /api -> :8080)
```
4. Buka UI, pilih **Mulai** untuk mendaftar, lalu pilih **Anthropic** atau **OpenAI** di **Settings** dan simpan API key Anda.

`DATABASE_URL` default: `postgres://nalar:nalar@localhost:5432/nalar?sslmode=disable`. `NALAR_MOCK=true` menjalankan improve offline tanpa key (dev).

Tes: `cd backend; go test ./...`

## API key Anthropic (dinamis, per organisasi)
- Diinput lewat web (`PUT /api/v1/settings/ai-provider`), **diverifikasi** ke Anthropic (panggilan 1 token), lalu disimpan di `ai_provider_configs` terenkripsi **AES-256-GCM** dengan AAD = id organisasi. Master key: `NALAR_ENCRYPTION_KEY` (env, bukan di DB).
- Tidak pernah dikembalikan ke klien; hanya `hint` 4 karakter terakhir. Tidak masuk log. Set/hapus dicatat di `audit_logs`.
- Hanya role owner/admin (dicek dari DB tiap request) yang bisa mengubah. Setiap improve memakai key organisasi pemanggil.
- Kehilangan `NALAR_ENCRYPTION_KEY` = semua key tersimpan tidak bisa didekripsi (user harus input ulang). Simpan di secret manager.

## Status
- Jalan: CLI, MCP, register/login (bcrypt + JWT), manajemen API key, improve (pipeline Anthropic 4 tahap) yang otomatis tersimpan ke riwayat, library Skill (versi, ekspor ZIP), UI login/improve/riwayat/settings.
- Belum: kredit Paket Managed, OAuth untuk MCP, tanda tangan paket Skill, refresh token / httpOnly cookie, Tailwind/shadcn-svelte, uji dengan API Anthropic sungguhan. Lihat [Roadmap.md](Roadmap.md).

## MCP (Claude Code / Desktop)
- Endpoint: `POST /mcp` (Streamable HTTP, JSON-RPC 2.0, stateless; GET dijawab 405). Satu proses dengan API.
- Auth: **personal access token** (`nalar_…`) dari Settings → Akses MCP. Disimpan hanya sebagai hash SHA-256, tampil sekali, berlaku 90 hari, bisa dicabut. Token sesi web tidak diterima di `/mcp`. Header `Origin` dari situs lain ditolak (403).
- Tools: `improve_prompt`, `evaluate_prompt`, `generate_skill`, `list_my_skills`, `get_skill`, `sync_skills`. (`analyze_prompt` dari rencana awal belum dibuat; `improve_prompt` sudah memuat analisis.)
- Pasang: `claude mcp add --transport http nalar http://localhost:8080/mcp --header "Authorization: Bearer <token>"`
- Plugin: `plugin/.mcp.json` membaca token dari env `NALAR_MCP_TOKEN`. Sintaks `.mcp.json` plugin dan ekspansi env perlu diverifikasi terhadap dokumentasi Claude terbaru.
- Catatan: ini bukan OAuth MCP; untuk listing marketplace/enterprise perlu OAuth 2.1 sesuai spesifikasi otorisasi MCP.

## CLI `nalar` (pasang Skill ke Claude Code)
```powershell
cd backend; go build -o nalar.exe ./cmd/cli
.\nalar.exe login --server http://localhost:8080   # tempel token dari Settings → Akses MCP
.\nalar.exe list
.\nalar.exe install sales-report                   # → ~/.claude/skills/sales-report (--project untuk ./.claude/skills)
.\nalar.exe status; .\nalar.exe update; .\nalar.exe uninstall sales-report
```
- Memakai token yang sama dengan MCP, tetapi hanya akses **baca** ke library (`/api/v1/cli/skills`). Token tersimpan di file config user (0600), atau lewat env `NALAR_SERVER`/`NALAR_TOKEN`.
- Keamanan: `http://` hanya untuk localhost (token tidak dikirim tanpa TLS); redirect tidak diikuti; checksum SHA-256 tiap file diverifikasi terhadap manifest dan paket divalidasi ulang secara lokal; instalasi atomik (temp dir lalu rename); direktori yang bukan dikelola NALAR (tanpa `.nalar.json`) tidak ditimpa/dihapus tanpa `--force`; Skill berisi `scripts/` ditolak kecuali `--allow-scripts`, dan file tidak pernah dibuat executable.
- Checksum berasal dari manifest server yang sama, jadi melindungi dari paket rusak/tidak konsisten, bukan dari server yang berbahaya. Tanda tangan paket belum ada.
- Lokasi `~/.claude/skills` mengikuti konvensi Claude Code; verifikasi terhadap dokumentasi terbaru. CLI belum mendaftarkan MCP otomatis (gunakan perintah `claude mcp add` di bagian MCP).

## Landing page
- `/` = landing publik (prerender statis, SEO), `/app` = aplikasi improve (butuh login). Sumber: `frontend/src/routes/+page.svelte`.
- Harga dan estimasi biaya ada di `frontend/src/lib/site.ts` (sinkronkan dengan `Business/Pricing & Packages.md`). Tombol Paket Managed nonaktif ("Segera hadir") sampai `MANAGED_CONTACT_URL` diisi.

## Metering pemakaian token
- Setiap panggilan LLM dicatat di `usage_events` (org, user, `request_id` per improve, stage, model, token masuk/keluar, biaya USD, `price_version`, `channel` web/mcp, `source` byok/managed). Improve yang gagal tetap tercatat (`succeeded=false`) karena tokennya sudah terpakai.
- Token diambil dari field `usage` respons Anthropic, bukan dihitung ulang. Biaya dari `internal/pricing` (harga per 1 juta token, bisa ditimpa via `NALAR_PRICING_JSON`, contoh `{"claude-sonnet-5-5":{"In":2,"Out":10}}`). Model yang tidak ada di tabel harga **tidak ditebak**: biaya NULL dan ditandai `unpriced_calls`.
- Laporan: `GET /api/v1/usage?days=30` dan halaman `/usage`. Owner/admin melihat seluruh organisasi; anggota lain hanya miliknya sendiri. Respons improve juga memuat `usage` (token dan biaya).
- **Tiering**: set `ANTHROPIC_MODEL_FAST` (mis. `claude-haiku-5-5`) agar analisis dan evaluator memakai model murah, sementara architect/refinement tetap `ANTHROPIC_MODEL`. Default mati. Validasi kualitas evaluator dengan golden set sebelum diaktifkan untuk pelanggan.
- Belum ada: batas/kuota pemakaian, kredit prabayar (Paket Managed), ekspor CSV.

## Validasi evaluator untuk tiering (golden set)
Sebelum mengaktifkan `ANTHROPIC_MODEL_FAST`, ukur apakah model murah menilai prompt sama seperti model kuat:
```powershell
cd backend
go run ./cmd/evalcmp -dry-run                       # estimasi panggilan dan biaya, tanpa memanggil API
go run ./cmd/evalcmp -email anda@perusahaan.com -strong claude-sonnet-5-5 -fast claude-haiku-5-5 -runs 2
```
- Golden set: `backend/eval/golden.json` (32 prompt = 8 tugas × 4 tingkat mutu, Indonesia dan Inggris). **Tingkat referensi ditulis asisten AI, bukan penilai manusia**: tinjau dan koreksi dulu. Tambah prompt dari kasus nyata Anda untuk hasil yang lebih bermakna.
- **Key Anthropic tidak pernah dari environment atau flag.** `evalcmp` memakai key yang organisasi akun tersebut simpan lewat web (Settings), dibaca dari database dan didekripsi di memori. Jalankan dengan `DATABASE_URL` dan `NALAR_ENCRYPTION_KEY` yang sama dengan server; `-email` wajib untuk run sungguhan (tidak untuk `-dry-run`).
- Estimasi untuk 32 prompt × 2 run × 2 model ≈ 128 panggilan ≈ $0,5 (batas aman `-max-cost`, default $3; run dihentikan bila terlampaui atau key ditolak).
- Output `eval-report/report.md` (Obsidian) dan `results.json`. Pemeriksaan: korelasi peringkat fast vs strong, kesamaan band mutu, MAE dan bias skor, ketepatan urutan tier, noise antar-run. Ambang awal bisa diubah lewat flag (`-min-spearman`, `-max-bias`, dst.). Ambang adalah heuristik, bukan standar.
- Alur ini sudah diuji dengan server Anthropic tiruan (plumbing). **Belum pernah dijalankan dengan model sungguhan**, jadi belum ada verdict nyata untuk Haiku.
