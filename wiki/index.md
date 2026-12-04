---
title: Home
order: 1
section: Getting Started
since: 1.0.0
---

# 9router-next

**Satu binary Go untuk semua model AI kamu.**

9router-next adalah gateway AI pribadi: satu file binary berisi proxy API **dan** dashboard web di dalamnya — tanpa Node.js saat runtime. Halaman ini adalah pintu masuk ke seluruh dokumentasi.

## Mulai dari sini

| Kamu mau… | Buka |
|---|---|
| Install dan menjalankan | [Installation](installation.html) |
| Memakai dari tool CLI (Claude Code, Codex, Cursor…) | [Client Setup](client-setup.html) |
| Melihat semua endpoint | [API](api.html) |
| Mengenal dashboard | [Dashboard](dashboard.html) |
| Menyambungkan provider AI | [Providers](providers.html) |
| Menyusun rantai fallback | [Combos](combos.html) |
| Menghemat pemakaian token | [Token Saver](token-saver.html) |
| Melihat RTK menghemat berapa | [Usage & Analytics](usage-analytics.html) |
| Membatasi siapa menghabiskan apa | [Governance](governance.html) |
| Melindungi kredensial dan prompt | [Security](security.html) |
| Memahami cara routing bekerja | [Architecture](architecture.html) |
| Melihat bagaimana data disimpan | [Database](database.html) |
| Menjalankan di produksi | [Operations](operations.html) |
| Mengatur semua dari dashboard | [Settings](settings.html) |
| Model tertentu sering gagal — tahan tanpa mengganggu saudaranya | [Architecture](architecture.html#circuit-breaker-per-model) |
| Semua perintah CLI dan env var | [CLI](cli.html) |
| Berkontribusi | [Contributing](contributing.html) |
| Siapa pemilik & kontributornya | [Owner & Contributors](team.html) |

## Jalan dalam 30 detik

```bash
9router-next
# Dashboard: http://localhost:20130 (password awal: 123456)
```

Di dashboard: **Providers → Connect Kiro AI** (±50 kredit gratis per bulan) atau **OpenCode Free** (tanpa auth), lalu arahkan tool CLI kamu ke `http://localhost:20130/v1`.

## Isi kemasannya

| Area | Yang kamu dapat |
|---|---|
| Proxy API | OpenAI Chat, Claude Messages, Responses, embeddings, gambar, video, audio, search |
| Routing | Combo dengan fallback, round-robin, sticky, capacity, dan fusion |
| Penghemat token | Kompresi RTK plus gaya output Caveman, Ponytail, dan ADHD |
| Tata kelola | Rate limit per key, budget USD/token, plans, daftar model yang diizinkan |
| Keamanan | Vault kredensial AES-GCM, hashing key Argon2id, guardrail PII & injeksi, proteksi SSRF |
| Provider | 150+ provider, OAuth untuk kebanyakan, node custom kompatibel OpenAI/Anthropic |
| Operasional | Docker, tunnel, self-update, proses background, metrik Prometheus |

## Kompatibilitas database

9router-next membaca file database yang sama dengan 9Router (`~/.9router/db/data.sqlite`) dan menjaga kontrak API `/v1/*` serta `/api/*` tetap kompatibel — koneksi yang kamu tambah di salah satu dashboard muncul di dashboard lainnya, tanpa impor, ekspor, atau migrasi. Detailnya di [Database](database.html).

## Versi

Rilis yang didokumentasikan halaman-halaman ini adalah **9router-next 1.0.0**. Cek versi binary kamu dengan `9router-next version`. Sebagian halaman membawa penanda `since` di frontmatter-nya: versi rilis ketika fitur atau perilaku itu pertama kali hadir.
