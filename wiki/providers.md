---
title: Providers
order: 6
section: Using the Gateway
since: 1.0.0
---

# Providers

Provider adalah layanan AI tujuan gateway meneruskan request. Ada **150+ provider dan 1000+ model**, dan setiap provider terisolasi penuh: kredensial, katalog model, dan statusnya tidak pernah tercampur dengan provider lain.

## Kategori di halaman Providers

- **Custom** — endpoint kompatibel OpenAI/Anthropic milikmu sendiri. Tambah lewat **Add Custom Provider**, atau **Import** untuk memasukkan banyak sekaligus.
- **OAuth** — akun langganan (Claude Code, Codex, GitHub Copilot, …) yang disambungkan lewat alur sign-in.
- **Free Tier** — provider dengan jatah gratis, termasuk yang tanpa auth sama sekali seperti OpenCode Free.
- **API Key** — provider berbasis kunci klasik; grid menampilkan 20 pertama, sisanya lewat tombol *Show all*.

## Membaca status

Kartu provider tidak pernah menampilkan teks error mentah. Baris statusnya berupa titik + hitungan:

- 🔴 **N error** — koneksi yang sedang dalam keadaan error
- 🟢 **N connected** — koneksi yang siap melayani

…atau salah satu cadangan: *Disabled*, *Ready — no auth needed*, *No connections*. Pesan error lengkapnya ada di halaman detail provider.

## Alat di halaman overview

- **Pencarian** menyaring berdasarkan nama di semua seksi.
- **Chip status** menyaring satu halaman penuh: All / Connected / Error / Disabled / Not Connected.
- **Header total** — Providers / Connections / Errors dihitung dari semua data, bukan dari hasil saringan.
- **Test All** per seksi menguji koneksi-koneksi di seksi itu.
- **Sakelar di kartu** mengaktifkan/menonaktifkan **semua** koneksi provider itu sekaligus; kartu meredup saat nonaktif.
- Kartu seksi bisa **dilipat** lewat chevron di headernya — yang tersisa hanya ikon, judul, jumlah, dan deskripsi.

## Menyambungkan provider

1. Temukan kartunya, klik **Open**.
2. Ikuti alurnya di halaman detail: sign-in OAuth, tempel API key, atau — untuk provider custom — nama, base URL, dan key.
3. Titik status di kartu terbarui begitu koneksi aktif.

Mulai paling gampang: sambungkan **Kiro AI** (±50 kredit gratis/bulan) atau **OpenCode Free** (tanpa auth), lalu arahkan tool kamu — lihat [Client Setup](client-setup.html).
