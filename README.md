# 9router-next

**Satu binary Go untuk semua model AI kamu.**

9router-next adalah gateway AI pribadi: satu file binary berisi proxy API **dan** dashboard web di dalamnya. Arahkan Claude Code, Codex, Cursor, Cline, atau tool CLI lain ke satu endpoint lokal, dan biarkan gateway yang mengurus sisanya — memilih provider, berpindah saat kuota habis, dan menghemat token di perjalanan.

Tidak ada Node.js, tidak ada layanan terpisah, tidak ada database server. Satu binary, satu file SQLite, selesai.

```text
Tool CLI kamu ──► http://localhost:20130/v1 ──► 9router-next ──► 150+ provider
                                                  │
                                                  ├─ langganan (Claude, Codex, Copilot)
                                                  ├─ murah (GLM, MiniMax, ...)
                                                  └─ gratis (Kiro, OpenCode Free, ...)
```

## Kenapa pakai ini?

- **Kuota langganan tidak hangus.** Saat jatah provider utama habis, request otomatis turun ke tier berikutnya — murah, lalu gratis — tanpa kamu ganti konfigurasi apa pun.
- **Token lebih hemat 20–40%.** RTK memampatkan isi `tool_result` (diff, hasil grep, listing file) sebelum dikirim ke model. Output tool yang biasanya memakan konteks jadi jauh lebih ramping.
- **Satu kunci untuk semua tool.** Setiap tool cukup tahu satu endpoint dan satu API key dari dashboard. Provider, akun, dan strategi routing diatur di satu tempat.
- **Anggaran terkendali.** Setiap API key bisa diberi batas biaya (USD) dan token per hari/minggu/bulan/total, lengkap dengan peringatan dan hard cutoff.
- **Ringan.** Binary Go murni tanpa cgo — jalan di VPS 1 vCPU, Raspberry Pi, sampai router OpenWrt.

## Yang baru di versi 1.0

Versi 1.0 adalah rilis pertama dengan nama **9router-next**, dan dashboard-nya ditulis ulang tampilannya dari nol — bukan sekadar ganti warna:

- **Tema per keluarga** — Material You, Classic, Night Owl, Sakura. Dipilih di Settings → Display; tidak ada lagi toggle light/dark.
- **Halaman Endpoint baru** — kartu koneksi Local/Tunnel/Tailscale, statistik kunci (Active/Requests/Paused/Unused) yang bisa menyaring daftar, dan panel detail kunci lengkap saat dibuka.
- **Playground jadi ruang chat** — panel setup sesi + panggung percakapan, starter prompt, dan pemilih model yang sama seperti halaman Combos.
- **Providers lebih ringkas** — kartu seksi bisa dilipat, status provider ditampilkan sebagai titik + hitungan (error/connected), teks error mentah hanya ada di halaman detail.
- **Bookmark & recent di pencarian** — beri bintang pada halaman untuk mem-bookmark; palette kosong menampilkan 5 halaman terakhir dan bookmark kamu.
- **Lonceng notifikasi** di header untuk peringatan penting (mis. keamanan Endpoint) beserta tombol aksinya.

## Mulai dalam 3 langkah

### 1. Build

Butuh Go 1.27 dan Bun 1.x (dashboard dikompilasi lalu ditanam ke binary):

```bash
git clone https://github.com/Shannzx10/9router-next.git
cd 9router-next
make web-build
make build
```

### 2. Jalankan

```bash
./9router-next
```

Dashboard terbuka di **http://localhost:20130**. Login pertama dari localhost memakai password bawaan `123456` — segera ganti di **Settings → Profile**.

Mau jalan di latar belakang atau ikut menyala saat boot?

```bash
9router-next start              # lepas ke background
9router-next status             # cek pid, alamat dashboard, lokasi log
9router-next logs -n 100        # intip log
9router-next doctor             # gateway tidak merespons? ini diagnosanya
9router-next service install    # autostart: systemd / launchd / cron / Windows logon
9router-next stop
```

### 3. Sambungkan provider & pakai

Di dashboard: **Providers → Connect Kiro AI** (gratis ±50 kredit/bulan) atau **OpenCode Free** (tanpa auth sama sekali). Lalu atur tool kamu:

```text
Endpoint : http://localhost:20130/v1
API Key  : buat di dashboard, menu API Keys
Model    : kr/claude-sonnet-4.5   (format: provider/model)
```

Selesai. Request pertama kamu sudah lewat gateway.

## Konfigurasi

Semua lewat environment variable — tidak ada flag `--port` dan sejenisnya:

| Variable | Bawaan | Fungsi |
|---|---|---|
| `PORT` | `20130` | Port HTTP |
| `HOST` | semua interface | Batasi listener, mis. `127.0.0.1` |
| `DATA_DIR` | `~/.9router` | Folder data (DB, log, pid) |
| `DB_PATH` | `$DATA_DIR/db/data.sqlite` | Lokasi file SQLite |
| `DATABASE_URL` | — | Isi DSN `postgres://…` untuk memakai PostgreSQL |
| `INITIAL_PASSWORD` | — | Password awal untuk install remote/VPS (wajib di sana) |
| `RTK_ENABLED` | `true` | Kompresi token RTK |
| `AUTO_UPDATE` | `false` | Pembaruan otomatis di background |

Daftar lengkap ada di [wiki](wiki/index.md) dan `.env.example`.

> **Install remote (VPS/Docker/LAN):** password bawaan `123456` sengaja diblokir dari jaringan luar. Jalankan pertama kali dengan `INITIAL_PASSWORD="password-kamu"`, atau masuk lewat tunnel SSH dulu (`ssh -L 20130:127.0.0.1:20130 user@host`) lalu login sebagai localhost.

## API sekilas

| Method & path | Keterangan |
|---|---|
| `POST /v1/chat/completions` | OpenAI Chat Completions |
| `POST /v1/messages` | Claude Messages (klien Anthropic: `ANTHROPIC_BASE_URL=http://localhost:20130/v1`) |
| `POST /v1/responses` | Responses API |
| `POST /v1/embeddings` | Embeddings |
| `GET /v1/models` | Katalog model |
| `POST /v1/images/generations`, `/v1/videos/generations` | Media |
| `POST /v1/audio/speech`, `/v1/audio/transcriptions` | Audio |
| `POST /v1/search` | Web search |
| `GET /health` | Liveness (publik) |

Semua route proxy butuh API key aktif (`Authorization: Bearer …`). Contoh:

```bash
curl http://localhost:20130/v1/chat/completions \
  -H 'Content-Type: application/json' \
  -H 'Authorization: Bearer sk-kunci-kamu' \
  -d '{"model":"ag/gemini-3.8-flash-high","messages":[{"role":"user","content":"Halo"}],"stream":true}'
```

## Berbagi database dengan 9Router

Sudah memakai 9Router (versi Next.js)? 9router-next membaca file database yang sama persis (`$DATA_DIR/db/data.sqlite`) — provider, koneksi, combo, API key, dan riwayat usage langsung terbawa tanpa impor/migrasi. Keduanya juga bisa jalan berdampingan di port berbeda terhadap `DATA_DIR` yang sama; cukup jangan mengedit entri yang sama di dua dashboard pada saat bersamaan. Detail kontraknya ada di [`DATABASE.md`](DATABASE.md).

## Dokumentasi

- [`wiki/`](wiki/index.md) — panduan lengkap: instalasi, dashboard, provider, API, arsitektur, keamanan
- [`ARCHITECTURE.md`](ARCHITECTURE.md) — cara routing dan runtime bekerja
- [`DATABASE.md`](DATABASE.md) — skema SQLite/PostgreSQL & kontrak operator
- [`CHANGELOG.md`](CHANGELOG.md) — riwayat rilis (kerja yang belum rilis ada di [`.changes/`](.changes/))

## Kredit

9router-next dikembangkan dan dirawat oleh **Shannzx10**, melanjutkan basis kode terbuka:

- [9router-go](https://github.com/luqman-v1/9router-go) — gateway Go tempat proyek ini berangkat
- [9Router](https://github.com/decolua/9router) — gateway Next.js asal, yang kontrak API dan skema databasenya tetap dijaga kompatibel
- [9Router Pro](https://github.com/giienew/9router-pro) — sumber beberapa fitur operator

## Lisensi

MIT — lihat [`LICENSE`](LICENSE).
