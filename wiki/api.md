---
title: API
order: 4
section: Getting Started
since: 1.0.0
---

# API

Base URL: `http://localhost:20130` (ganti dengan host kamu). 9router-next berbicara dalam dialek OpenAI, Claude, Gemini, dan Ollama, jadi klien yang sudah kamu punya bisa langsung memakainya.

## Autentikasi

- Route proxy butuh **API key aktif**: `Authorization: Bearer <key>` atau `X-API-Key: <key>`.
- Route dashboard butuh cookie sesi, token CLI, atau API key; operasi destruktif (shutdown, update, impor DB) butuh sesi atau token CLI.
- Publik: `/health`, aset dashboard, `/login`, callback OAuth.

## Proxy API

| Method & path | Keterangan |
|---|---|
| `POST /v1/chat/completions` | OpenAI Chat Completions |
| `POST /v1/messages` | Claude Messages |
| `POST /v1/responses` | Responses API |
| `POST /v1/embeddings` | Embeddings |
| `POST /api/chat` | Chat kompatibel Ollama |
| `GET /v1/models` | Katalog model |
| `GET /v1/models/{id}` | Detail satu model |
| `GET /v1beta/models` | Daftar model native Gemini |
| `POST /v1beta/models/{model}` | GenerateContent native Gemini |
| `POST /v1/images/generations` | Buat gambar |
| `POST /v1/images/edits` | Edit gambar |
| `POST /v1/videos/generations` | Buat video |
| `POST /v1/audio/speech` | Text to speech |
| `POST /v1/audio/transcriptions` | Speech to text |
| `POST /v1/audio/translations` | Terjemahan audio |
| `POST /v1/search` | Web search |

## Sistem

| Method & path | Keterangan |
|---|---|
| `GET /health` | Liveness (publik) |
| `GET /api/version` | Metadata versi |
| `GET /api/usage/stream` | Stream usage live (SSE) |
| `GET /api/usage/export` | Ekspor usage |
| `GET /api/changelog` | Changelog untuk modal di dashboard |

## Model id

Model dialamatkan sebagai `provider/model`, nama combo, atau alias buatanmu. Combo mengembang ke model-model anggotanya mengikuti strategi routing combo itu. Lihat [Client Setup](client-setup.html) untuk contoh pemakaian dan [Combos](combos.html) untuk strategi routingnya.

## Batas yang perlu tahu

- Body JSON dibatasi `MAX_JSON_BODY_SIZE_MB` (bawaan 10 MiB, sah 1–1024). Naikkan untuk sesi panjang dengan gambar atau output tool besar — setiap request yang berjalan bisa menahan sebesar itu di memori.
- Rate limit, budget, dan akses model ditegakkan **per API key** — lihat [Governance](governance.html).
