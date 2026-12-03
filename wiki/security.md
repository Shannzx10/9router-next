---
title: Security
order: 8
section: Using the Gateway
since: 1.0.0
---

# Security

Gateway memegang kredensial provider, API key klien, dan prompt yang lewat — halaman ini merangkum bagaimana semuanya dijaga, dan apa yang harus kamu atur sendiri.

## Kredensial & kunci

- Kredensial provider disimpan di vault kredensial terenkripsi **AES-GCM** di dalam database.
- API key klien di-hash dengan **Argon2id** — yang tersimpan bukan key mentahnya.
- Beri `ROUTER_MASTER_KEY` di environment agar kredensial di database terenkripsi dengan kunci itu; jaga file database-nya seperti kamu menjaga kredensial itu sendiri.

## Login dashboard

- Password bawaan `123456` hanya berlaku dari **localhost**. Dari jaringan luar, install baru **wajib** memakai `INITIAL_PASSWORD` — perlindungan agar install publik tidak diambil alih dengan password bawaan yang diketahui semua orang.
- Ganti password di **Settings → Profile** setelah login pertama.
- Percobaan login dibatasi per IP klien. Header IP terusan (`X-Forwarded-For`) hanya dibaca bila peer TCP-nya termasuk yang dipercaya: `TRUST_PROXY=true` memercayai loopback dan range privat; `TRUSTED_PROXIES` (daftar CIDR) menggantikan bawaan itu. Di belakang proxy yang tidak dipercaya, semua pengguna proxy berbagi satu ember batas login — atur `TRUSTED_PROXIES` untuk memisahkannya.

## Peringatan yang aktif menjaga

Halaman **Endpoint** menilai postur keamanan instalasimu dan menerbitkannya ke **lonceng notifikasi** di header, misalnya:

- Login belum diwajibkan padahal tunnel/Tailscale menyala.
- API key belum diwajibkan padahal gateway terekspos keluar.

Setiap peringatan membawa tombol aksinya sendiri (mengaktifkan persyaratan, atau membuka Settings).

## Guardrail prompt

- **Deteksi injeksi prompt** — halaman Prompt Injection di dashboard mengelola engine deteksinya, termasuk kompatibilitas API key ter-hash ala edisi Pro.
- **Redaksi rahasia & PII** — pola rahasia berlabel (API key, token, dsb.) disaring dari request sebelum diteruskan.
- **Proteksi SSRF** — base URL provider custom divalidasi agar gateway tidak dipakai menjangkau alamat internal yang tidak semestinya.

## Sikap bawaan yang aman

- Server mendengarkan di semua interface secara bawaan — ikat ke localhost (`HOST=127.0.0.1`) atau lindungi port-nya di luar mesin tepercaya.
- `PPROF_ENABLED` biarkan mati di jaringan yang tidak tepercaya.
- Operasi destruktif (shutdown, update, impor DB) selalu butuh sesi dashboard atau token CLI, tidak pernah cukup dengan API key biasa.
