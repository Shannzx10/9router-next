---
title: Settings
order: 14
section: Using the Gateway
since: 1.0.0
---

# Settings

Halaman Settings adalah pusat kendali dashboard. Yang paling sering disentuh:

## Profile

- **Password dashboard** — ganti password login di sini. Password bawaan `123456` (localhost) harus diganti pada login pertama.
- **Nama aplikasi** — nama yang tampil di sidebar; kosongkan untuk nama bawaan.

## Display

- **Theme** — keluarga tema dashboard: **Material You** (bawaan), **Classic**, **Night Owl**, **Sakura**. Setiap keluarga satu tampilan gelap utuh; tidak ada mode light/dark terpisah. Pilihan langsung berlaku dan tersimpan per browser.
- **Mata uang** — biaya ditampilkan dalam USD, IDR, EUR, dan sepuluh mata uang lain; tabel kurs bisa diedit, ditampilkan ganda, dan disegarkan sekali klik dari penyedia publik.

## Sidebar

- **Visibilitas per entri** — sembunyikan/tampilkan halaman mana pun dari sidebar. Settings tidak bisa disembunyikan.
- **Susunan** — urutkan ulang entri di dalam kelompoknya (naik/turun atau drag-and-drop).
- **Preset** — satu klik untuk tampilan ringkas.

## Kebijakan & rencana

- **Plans** — template kebijakan (limit, budget, akses model) yang bisa ditempelkan ke banyak API key sekaligus; perubahan di plan merambat ke key yang memakainya.
- **Proxy Pools** — kumpulan proxy keluar yang bisa diikat ke koneksi provider per API key, satu-satu atau massal lewat *Apply Proxy*.

Pengaturan per API key (rate limit, budget, masa berlaku) diatur di tempat key itu dibuat — lihat [Governance](governance.html). Penghemat token diatur di halaman [Token Saver](token-saver.html).
