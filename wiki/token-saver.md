---
title: Token Saver
order: 9
section: Using the Gateway
since: 1.0.0
---

# Token Saver

Sebagian besar token dalam sesi coding bukan habis untuk jawaban — tapi untuk **output tool**: diff git, hasil grep, listing direktori, log. Token Saver memangkas bagian itu sebelum sampai ke model.

## RTK

RTK memampatkan isi `tool_result` secara otomatis: mengecilkan diff, merangkum listing, membuang baris yang tidak membawa informasi. Hasilnya penghematan **20–40% token** pada sesi khas, tanpa mengubah arti yang dibaca model.

- Bawaan menyala. Matikan global lewat `RTK_ENABLED=false`, atau atur per kebutuhan di halaman **Token Saver** di dashboard.
- Halaman yang sama menyediakan bench untuk membandingkan hasil kompresi pada contoh nyata sebelum kamu memercayainya.

## Gaya output

Tiga preset gaya menekan token dari sisi jawaban:

| Gaya | Efek |
|---|---|
| Caveman | Jawaban dipadatkan ke inti, basa-basi dibuang |
| Ponytail | Penjelasan dipersingkat, tetap terstruktur |
| ADHD | Poin-poin pendek, langsung ke yang penting |

Aktifkan lewat environment (`CAVEMAN_ENABLED` / `PONYTAIL_ENABLED`) atau dari dashboard. Gaya-gaya ini mengubah *cara model menjawab*, bukan isi request kamu.

## Mengukur hasilnya

Penghematan RTK tercatat di ledger usage seperti pemakaian biasa — buka [Usage & Analytics](usage-analytics.html) untuk melihat perbandingannya per periode, per provider, dan per API key.
