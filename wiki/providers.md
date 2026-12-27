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
- **9router-next** — provider yang hanya ada di edisi ini: **Hoonify**, **SubQ**, **Inferway**, dan **ML AI** (login code.ml.ai; gateway menyimpan device token dan memperbarui run token 12 jam otomatis saat mendekati kedaluwarsa atau saat run habis / ditolak upstream). SubQ dan Inferway adalah layanan OpenAI-compatible dengan katalog live di `/v1/models`; Hoonify menjual langganan per model (satu key satu model).
- **OAuth** — akun langganan (Claude Code, Codex, GitHub Copilot, …) yang disambungkan lewat alur sign-in — termasuk **ML AI** (login sekali di code.ml.ai; gateway menyimpan device token dan memperbarui run token 12 jam secara otomatis sebelum kedaluwarsa maupun saat upstream menolaknya).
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
- **Sakelar di kartu** mengaktifkan/menonaktifkan **semua** koneksi provider itu sekaligus; kartu meredup saat nonaktif.
- Kartu seksi bisa **dilipat** lewat chevron di headernya — yang tersisa hanya ikon, judul, jumlah, dan deskripsi.

## Halaman detail provider

- **Connections** — koneksi dikelompokkan ke tab **Active / Error / Banned**; koneksi yang kuotanya habis masuk tab Error. Barisnya ringkas: badge status dan cooldown berdampingan, nomor prioritas di sebelah nama, dan aktif/nonaktif serta penugasan proxy ada di menu (•••) baris itu. Menu (•••) di header kartu berisi uji koneksi satu per satu, Round Robin, custom headers, dan Apply Proxy; Select All dan uji massal hanya berlaku untuk tab yang sedang dibuka.
- **Models** — satu kartu yang sama untuk semua provider, termasuk node custom: tile seragam, panel Filters dengan filter kemampuan (Thinking, Vision, Web search, Free tier, Jailbreak) di dalam dropdown urutan, dan tombol × pada node menonaktifkan model ke seksi *Disabled models* (bukan menghapus — hapus permanen lewat *Delete selected*).
- **Kemampuan model: Auto atau Manual** — di Edit Model dan editor capabilities, setiap kemampuan (Vision, Reasoning, Jailbreak, …) bisa *Auto* mengikuti deteksi, atau dipin *On/Off* secara manual; pin manual selalu menang atas deteksi.

## Menyambungkan provider

1. Temukan kartunya, klik **Open**.
2. Ikuti alurnya di halaman detail: sign-in OAuth, tempel API key, atau — untuk provider custom — nama, base URL, dan key.
3. Titik status di kartu terbarui begitu koneksi aktif.

Provider langganan per-model seperti **Hoonify** sedikit berbeda: satu API key membuka tepat satu model, jadi tambahkan satu koneksi per key — gateway membaca model tiap key dari jawaban `/v1/models`-nya, menerbitkan gabungan semuanya, dan meneruskan sebuah model hanya ke key yang menyediakannya.

Mulai paling gampang: sambungkan **Kiro AI** (±50 kredit gratis/bulan) atau **OpenCode Free** (tanpa auth), lalu arahkan tool kamu — lihat [Client Setup](client-setup.html).
