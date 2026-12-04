---
title: CLI
order: 18
section: Using the Gateway
since: 1.0.0
---

# CLI

Satu binary, banyak peran. Tanpa argumen, `9router-next` berjalan di foreground (dan di terminal interaktif membuka menu).

## Server & daemon

```bash
9router-next              # foreground (port 20130, data ~/.9router)
9router-next start        # background — sama dengan --background / -d
9router-next status       # hidup? pid, dashboard, log
9router-next restart      # ganti daemon yang berjalan
9router-next stop         # berhenti
9router-next logs -n 100  # ekor log background (bawaan 40 baris)
9router-next doctor       # diagnosa gateway yang tidak menjawab
9router-next version      # versi + cek pembaruan
9router-next update       # periksa & pasang rilis terbaru
```

Berhenti dari Task Manager (Windows) memakai `TerminateProcess`, jadi drain stream yang sedang berjalan terlewat — pakai tombol Shutdown di dashboard atau `9router-next restart` bila stream aktif perlu diselesaikan dulu.

## Autostart

```bash
9router-next service install     # backend mengikuti OS: systemd user unit,
                               # launchd, OpenRC/runit, cron @reboot, Windows logon
9router-next service status      # backend mana yang aktif & keadaannya
9router-next service start       # jalankan layanan sekarang
9router-next service restart
9router-next service stop        # berhenti sekarang, tetap aktif untuk boot berikut
9router-next service uninstall
```

Paksa backend tertentu dengan `--backend systemd|launchd|openrc|runit|cron|windows-run|windows-task`. OpenRC adalah layanan sistem dan butuh root; backend lain masuk ruang lingkup user.

## Alat lain

```bash
9router-next bench                 # uji beban /api/health lokal (c=50 n=1000)
9router-next bench -c 100 -n 5000  # lebih banyak worker & request
9router-next db export --from ~/.9router/db/data.sqlite --out ./db-dump
9router-next db import --to "postgres://user:pass@host:5432/9router" --from ./db-dump
9router-next mitm enable           # redirect DNS + intersepsi TLS di :443
9router-next mitm status
9router-next mitm disable
```

## Environment variable

| Variable | Bawaan | Fungsi |
|---|---|---|
| `PORT` | `20130` | Port HTTP |
| `HOST` / `BIND_ADDR` | semua interface | Alamat listener |
| `DATA_DIR` | `~/.9router` | Akar data |
| `DB_PATH` | `$DATA_DIR/db/data.sqlite` | File SQLite |
| `DATABASE_URL` | — | DSN `postgres://…` memilih PostgreSQL |
| `INITIAL_PASSWORD` | — | Password awal (wajib untuk install remote) |
| `RTK_ENABLED` | `true` | Kompresi RTK |
| `CAVEMAN_ENABLED` / `PONYTAIL_ENABLED` | `false` | Gaya penghemat |
| `AUTO_UPDATE` | `false` | Pembaruan otomatis background |
| `HTTP_PROXY` / `HTTPS_PROXY` | bawaan Go | Proxy keluar menuju provider |
| `TRUST_PROXY` / `TRUST_CLOUDFLARE` | — | Percaya header IP terusan |
| `TRUSTED_PROXIES` | — | Daftar CIDR proxy tepercaya |
| `MAX_JSON_BODY_SIZE_MB` | `10` | Plafon body JSON (1–1024) |
| `PPROF_ENABLED` | `false` | Ekspos `/debug/pprof/*` — matikan di jaringan tak tepercaya |

`.env.example` di repo mendokumentasikan subset yang sensitif soal keamanan beserta override OAuth.
