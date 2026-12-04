---
title: Installation
order: 2
section: Getting Started
since: 1.0.0
---

# Installation

9router-next dibangun dari source menjadi **satu binary Go**. Dashboard dikompilasi lebih dulu lalu ditanam ke dalam binary, jadi yang kamu butuhkan hanya Go dan Bun saat build — setelah itu tidak ada runtime apa pun.

## Build

```bash
git clone https://github.com/Shannzx10/9router-next.git
cd 9router-next
make web-build   # bun install --frozen-lockfile && bun run build
make build       # menanam VERSION ke binary
```

Syarat: **Go 1.27** dan **Bun 1.x**. Binary hasil build bernama `9router-next` dan murni Go tanpa cgo, jadi bisa di-cross-compile untuk semua target di `Makefile` (`make cross`).

## Menjalankan

```bash
./9router-next
# Dashboard: http://localhost:20130
```

Bawaan: port `20130`, data di `~/.9router`. Timpa hanya yang perlu — tidak ada flag `--port`:

```bash
PORT=20129 ./9router-next                        # port lain
DATA_DIR=/srv/9router ./9router-next             # folder data lain
DB_PATH=/srv/9router/data.sqlite ./9router-next  # file SQLite eksplisit
HOST=127.0.0.1 ./9router-next                    # hanya localhost (di belakang reverse proxy)
```

## Background & autostart

```bash
9router-next start            # lepas ke background
9router-next status           # pid, alamat dashboard, lokasi log
9router-next restart          # ganti daemon yang berjalan
9router-next logs -n 100      # ekor log background
9router-next doctor           # diagnosa gateway yang tidak merespons
9router-next stop             # berhenti

9router-next service install    # autostart: systemd (user), launchd, OpenRC/runit,
                              # cron @reboot, atau Windows logon task
9router-next service status
9router-next service uninstall
```

Proses background mencatat dirinya di `DATA_DIR/run/gateway.pid` dan menulis log ke `DATA_DIR/run/gateway.log`. Menjalankan `start` kedua saat satu daemon hidup akan ditolak, bukan berebut port.

## Login pertama

- **Localhost**: password bawaan `123456`, segera ganti di **Settings → Profile**.
- **Remote / VPS / LAN**: password bawaan sengaja **diblokir** dari jaringan luar. Pilih salah satu:
  - Jalankan pertama kali dengan `INITIAL_PASSWORD="password-kamu"`, atau
  - Masuk lewat tunnel SSH dulu: `ssh -L 20130:127.0.0.1:20130 user@host`, lalu login sebagai localhost.

## OpenWrt

Binary yang sama berjalan di router: 9router-next mendukung OpenWrt 18.06+ termasuk halaman LuCI. Detail pemasangan paket dan backup database ada di [`docs/OPENWRT.md`](https://github.com/Shannzx10/9router-next/blob/main/docs/OPENWRT.md) di repo. Target 32-bit MIPS tidak didukung (driver SQLite murni Go tidak punya port mips); x86_64, i386, arm64, dan armv7 didukung.
