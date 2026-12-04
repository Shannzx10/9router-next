---
title: Architecture
order: 10
section: Under the Hood
since: 1.0.0
---

# Architecture

Satu proses Go melayani semuanya: proxy API, dashboard, dan pekerjaan background-nya.

```text
┌─────────────┐
│  Tool CLI   │  Claude Code, Codex, Cursor, Cline, ...
└──────┬──────┘
       │ http://localhost:20130/v1
       ↓
┌─────────────────────────────────────────────┐
│            9router-next (satu proses)       │
│  • Translator: OpenAI ↔ Claude ↔ Gemini     │
│  • Resolver: combo, alias, rotasi akun      │
│  • Token Saver (RTK)                        │
│  • Executor per provider + refresh OAuth    │
│  • Dashboard Svelte tertanam                │
└──────┬──────────────────────────────────────┘
       ↓
  Provider tujuan (150+)
```

## Alur satu request

1. **Masuk** — request diterima di route dialeknya (`/v1/chat/completions`, `/v1/messages`, `/v1/responses`, …) dan diautentikasi dengan API key klien.
2. **Terjemah** — payload diubah ke format provider tujuan oleh translator; respons diterjemahkan balik saat keluar.
3. **Putuskan** — resolver mengembang nama model: alias → combo (dengan strateginya) → provider + akun, sambil menegakkan rate limit, budget, dan akses model milik API key itu.
4. **Kirim** — executor provider memanggil upstream; stream SSE mengalir langsung lewat `io.Reader`/`io.Writer` dan **tidak pernah ditampung utuh** di memori.
5. **Catat** — usage ditulis ke ledger untuk halaman Usage dan Quota Tracker.

## Prinsip yang dijaga

- **Provider terisolasi.** Setiap provider punya executor, kredensial, katalog, dan status sendiri. Request untuk provider A tidak pernah dialihkan diam-diam ke provider B; keputusan routing datang dari katalog dan alias yang eksplisit, bukan tebakan dari nama model.
- **Streaming, bukan buffering.** Respons LLM diteruskan per potongan; gateway dirancang untuk kotak kecil (1 vCPU, memori sempit) — cache dibatasi ukuran/TTL, dan pembacaan database dibaca per halaman secara batch, bukan satu query per baris.
- **Satu penulis aktif.** SQLite (WAL) adalah bawaan; menulis dari dua proses ke entri yang sama bukan model yang didukung. PostgreSQL tersedia sebagai mesin alternatif dengan skema logis yang sama.

## Circuit breaker per model

Model yang berulang kali gagal **disisihkan sementara** (cooldown), sementara model lain dari provider yang sama tetap melayani. Pemadaman satu provider tidak memarkir seluruh daftar modelnya, dan satu akun yang kena throttle tidak memarkir model yang dilayani akun lain dengan baik. Statusnya terlihat di halaman **Model Breakers** di dashboard.

## Tata letak kode

| Path | Isi |
|---|---|
| `cmd/9router-next/` | CLI dan lifecycle daemon |
| `internal/translator/` | Konversi format antar dialek |
| `internal/proxy/`, `internal/proxy/executor/` | Penerusan ke provider |
| `internal/providers/` | Definisi & katalog provider |
| `internal/handlers/chat/` | Routing chat, combo, kuota |
| `internal/handlers/dashboard/` | API dashboard |
| `internal/db/` | Lapisan SQLite/PostgreSQL |
| `internal/tokensaver/` | RTK dan gaya output |
| `web/src/` | Dashboard Svelte 5 (dikompilasi ke `web/dist`, ditanam ke binary) |

Detail kontrak penyimpanan ada di [Database](database.html); dokumen rekayasa lengkapnya di [`ARCHITECTURE.md`](https://github.com/Shannzx10/9router-next/blob/main/ARCHITECTURE.md) di repo.
