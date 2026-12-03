---
title: Dashboard
order: 5
section: Using the Gateway
since: 1.0.0
---

# Dashboard

Dashboard 9router-next adalah aplikasi Svelte 5 yang tertanam di dalam binary — tidak ada proses Node.js terpisah saat runtime. Di versi 1.0 tampilannya ditulis ulang: tata letak dan susunannya sendiri, bukan sekadar ganti warna.

## Header

Bar atas tidak lagi memuat ikon dan judul halaman. Isinya sekarang:

- **Breadcrumb Providers** — muncul saat kamu membuka detail provider, sebagai navigasi kembali.
- **Tombol pencarian bulat** — membuka command palette (lihat [Pencarian, bookmark & recent](#pencarian-bookmark--recent)).
- **Lonceng notifikasi** — mengumpulkan peringatan yang butuh tindakan, dengan badge hitungan. Peringatan keamanan dari halaman Endpoint (login belum diwajibkan, API key belum diwajibkan padahal gateway terekspos) muncul di sini beserta tombol aksinya.
- **Menu akun** — Donate, Change Log, Logout.

## Halaman-halaman

| Halaman | Fungsi |
|---|---|
| Endpoint | Kartu koneksi Local / Tunnel / Tailscale, endpoint API publik, dan API Keys |
| Providers | Sambungkan provider, telusuri model, kelola node custom |
| Combos | Rantai fallback, round-robin, sticky, fusion, capacity |
| Playground | Ruang chat untuk mencoba model lewat dispatch gateway sendiri |
| Usage | Pemakaian live, riwayat, rincian per request |
| Quota Tracker | Kuota per provider dan jadwal resetnya |
| Token Saver | RTK, Caveman, Ponytail, ADHD, dan bench pengujiannya |
| CLI Tools | Tool CLI terpasang yang konfigurasinya sudah ditulis gateway |
| Media Providers | Embedding, Text to Image, Text to Speech, Speech to Text, Video, Web Fetch & Search |
| Proxy Pools | Ikat proxy ke tiap koneksi API key |
| Skills | Blok skill operator per scope |
| Security | Vault kredensial, guardrail, jejak audit |
| Persona | Preset prompt agen, terikat per model |
| Plans | Template kebijakan yang bisa dipakai ulang |
| Console Log | Log live dengan filter level dan pencarian |
| Settings | Profil, tampilan, penghemat, branding, tata letak sidebar |

## Yang baru di 1.0

- **Endpoint** — API Keys dan API Endpoint berbentuk kartu (radius 10px). Empat kotak statistik terpisah — **Active, Requests, Paused, Unused** — menyaring dan mengurutkan daftar kunci; membuka satu kunci menampilkan panel detail lengkapnya (limit, budget, akses model, aktivitas). Membuat dan mengedit kunci memakai satu formulir kebijakan penuh yang sama.
- **Playground** — ruang chat dua panel: rel *Session setup* (model, scope API key, tampilan balasan) dan panggung percakapan. Model dipilih lewat modal pemilih yang sama seperti di Combos; starter prompt hanya mengisi composer, tidak langsung mengirim.
- **Providers** — header berisi total Providers / Connections / Errors, filter status berbentuk chip, dan kartu seksi yang bisa dilipat. Status provider ditampilkan sebagai titik + hitungan (● error · ● connected); teks error mentah hanya ada di halaman detail.
- **Loader ribbon** — animasi pita baru menggantikan layar "connecting" lama dan spinner di modal changelog.

## Tema

**Settings → Display → Theme** memilih keluarga tema: **Material You** (bawaan), **Classic**, **Night Owl**, atau **Sakura**. Setiap keluarga adalah satu tampilan gelap yang utuh — tidak ada toggle light/dark terpisah. Pilihan langsung diterapkan dan disimpan per browser.

## Pencarian, bookmark & recent

Command palette membuka lewat tombol pencarian di header. Ketik untuk mencari halaman, lalu Enter atau tombol Search untuk menjalankan pencarian bertahapnya. **Bintang** pada hasil pencarian mem-bookmark halaman itu. Saat kolom kosong, palette menampilkan **Recent** (5 halaman terakhir yang kamu kunjungi) dan **Bookmarks** (maksimal 5).

## Sidebar bisa diatur

Sidebar tidak terkunci. Tiga kontrol, semuanya di Settings:

- **Visibilitas per entri** — tampilkan atau sembunyikan baris mana pun tanpa menyentuh kode. Settings sendiri tidak bisa disembunyikan.
- **Susunan** — urutkan ulang baris di dalam wadahnya, naik/turun atau drag-and-drop.
- **Preset** — satu klik mengisi daftar sembunyi untuk tampilan ringkas.
