---
title: Client Setup
order: 3
section: Getting Started
since: 1.0.0
---

# Client Setup

Semua tool menunjuk ke satu tempat. Kamu hanya butuh tiga hal:

```text
Endpoint : http://localhost:20130/v1
API Key  : buat di dashboard → API Keys
Model    : provider/model, misalnya kr/claude-sonnet-4.5
```

## 1. Buat API key

Di dashboard, buka **Endpoint → API Keys → Create**. Satu formulir mengatur semuanya: preset, rate limit (RPM/TPM/RPH/RPD/concurrency), budget USD dan token, akses model, dan masa berlaku. Simpan key yang ditampilkan — key itulah yang dipakai tool kamu.

## 2. Arahkan tool kamu

**Claude Code** (dan klien Anthropic lain):

```bash
export ANTHROPIC_BASE_URL=http://localhost:20130/v1
export ANTHROPIC_API_KEY=sk-kunci-kamu
```

**Codex, Cursor, Cline, OpenCode, dan klien bergaya OpenAI lain** — isi di pengaturan provider/model mereka:

```text
Base URL : http://localhost:20130/v1
API Key  : sk-kunci-kamu
Model    : kr/claude-sonnet-4.5
```

**Cek cepat dengan curl:**

```bash
curl http://localhost:20130/v1/chat/completions \
  -H 'Content-Type: application/json' \
  -H 'Authorization: Bearer sk-kunci-kamu' \
  -d '{"model":"ag/gemini-3.8-flash-high","messages":[{"role":"user","content":"Halo"}],"stream":true}'
```

## Format model

- `provider/model` — satu model dari satu provider, misalnya `ag/gemini-3.8-flash-high`.
- Nama **combo** — rantai model dengan strategi routing; tulis namanya apa adanya, misalnya `auto`.
- **Alias** — nama pendek yang kamu definisikan sendiri di dashboard.

Daftar model yang tersedia saat ini selalu bisa dilihat di `GET /v1/models` atau di halaman Providers. Kalau provider belum tersambung, mulai dari yang gratis: [Providers](providers.html).
