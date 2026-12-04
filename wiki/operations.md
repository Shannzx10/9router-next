---
title: Operations
order: 15
section: Using the Gateway
since: 1.0.0
---

# Operations

Menjalankan 9router-next untuk dipakai beneran, bukan sekadar coba-coba.

## Postur jaringan

- Bawaan mendengarkan di semua interface. Untuk pemakaian lokal murni, ikat ke `HOST=127.0.0.1`.
- Di belakang reverse proxy, atur `TRUST_PROXY` / `TRUSTED_PROXIES` agar header IP klien hanya dipercaya dari proxy kamu — lihat [Security](security.html).
- Mau akses dari luar tanpa membuka port? Halaman **Endpoint** di dashboard menyediakan kartu **Tunnel** dan **Tailscale**; aktif di sana, dan pastikan peringatan keamanannya (login + API key wajib) sudah beres lewat lonceng notifikasi.

## Daemon & diagnosa

```bash
9router-next service install   # autostart mengikuti OS
9router-next status            # hidup? pid, dashboard, log
9router-next doctor            # kenapa tidak menjawab: port, pid, data dir, db
9router-next logs -n 100       # ekor log background
```

`doctor` adalah alat untuk gateway yang diam: ia memeriksa port yang ter-resolve, klaim pid, pemilik socket, keterulisan folder data, file database, dan penanda gagal-bind di log — setiap baris yang gagal menyebut perintah perbaikannya.

## Backup

Database adalah satu file (plus WAL) — salin folder `db` utuh saat daemon berhenti. Prosedur lengkap: [Database](database.html#backup).

## Pembaruan

- `9router-next update` memeriksa dan memasang rilis terbaru.
- `AUTO_UPDATE=false` adalah bawaan; nyalakan hanya bila kamu memang mau pembaruan berjalan sendiri di background.
- Versi yang berjalan: `9router-next version` atau `GET /api/version`.

## Observabilitas

- **Console Log** di dashboard: stream log live dengan filter level dan pencarian, plus pemeriksa payload per request.
- **Usage stream**: `GET /api/usage/stream` (SSE) untuk konsumsi mesin.
- **Metrik Prometheus** tersedia untuk di-scrape oleh stack monitoring kamu.
- **Heartbeat uptime** (push monitor ala Uptime Kuma) bisa diaktifkan agar layanan pemantau eksternal tahu gateway masih hidup.
