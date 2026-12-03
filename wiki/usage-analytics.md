---
title: Usage & Analytics
order: 17
section: Using the Gateway
since: 1.0.0
---

# Usage & Analytics

Setiap request yang lewat gateway tercatat di ledger usage — halaman **Usage** dan **Quota Tracker** adalah dua cara melihat catatan yang sama.

## Halaman Usage

- **Ringkasan KPI** — total request, token, dan biaya untuk periode terpilih.
- **Grafik** — pemakaian sepanjang waktu, bisa dipecah per provider, model, atau API key.
- **Tabel rincian** — baris per request: model yang benar-benar melayani, token masuk/keluar, biaya, durasi, status.
- **Topologi & kesehatan node** — provider mana yang melayani apa, dan mana yang sedang bermasalah.
- **Heatmap aktivitas** — kapan gateway kamu sibuk.

Periode bebas: dari **1 jam sampai 60 hari**, jendela custom seperti `14d` atau `12h`, dan **month-to-date**. Biaya ditampilkan dalam 13 mata uang (kurs bisa diedit di Settings).

## Quota Tracker

Fokus ke sisa jatah: kuota per provider beserta jadwal resetnya, termasuk tier kursi Claude dan Codex dan tanggal kedaluwarsanya. Ini halaman yang dibuka sebelum bertanya "kenapa model ini berhenti?" — biasanya jawabannya kuota, dan di sini terlihat kapan pulihnya.

## Live & ekspor

- Stream live: `GET /api/usage/stream` (SSE) — request muncul saat terjadi.
- Ekspor: `GET /api/usage/export` untuk diolah di luar (spreadsheet, laporan biaya, dsb.).
- Penghematan RTK ikut tercatat, jadi klaim 20–40% di [Token Saver](token-saver.html) bisa kamu verifikasi dari datamu sendiri.
