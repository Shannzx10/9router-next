---
title: Database
order: 11
section: Under the Hood
since: 1.0.0
---

# Database

Semua keadaan gateway — provider, koneksi, combo, API key, usage — tinggal di **satu file SQLite**. Tidak ada server database yang perlu dipasang.

| | Path |
|---|---|
| macOS / Linux | `~/.9router/db/data.sqlite` |
| Windows | `%APPDATA%\9router\db\data.sqlite` |
| Docker | `/data/db/data.sqlite` di dalam container |

Lokasi bisa digeser dengan `DATA_DIR` atau ditunjuk langsung dengan `DB_PATH`.

## Bootstrap yang hanya menambah

Saat start, gateway memastikan skemanya lengkap: membuat tabel yang belum ada, menambahkan kolom yang kurang, mengisi baris settings awal. Ia **tidak pernah** membuang, mengganti nama, atau mengubah tipe data yang sudah ada — database lama selalu aman dibawa naik versi.

## Kompatibilitas dengan 9Router

9router-next membaca file yang sama persis dengan 9Router (versi Next.js): format tabel dan JSON-nya sama, jadi berhenti di satu sisi dan mulai di sisi lain langsung bekerja — login dengan password yang sama, semua koneksi dan riwayat ikut. Keduanya juga bisa berjalan berdampingan di port berbeda terhadap `DATA_DIR` yang sama, dengan satu catatan: **satu penulis aktif** adalah model yang didukung, jadi jangan mengedit entri yang sama di dua dashboard pada saat bersamaan.

Yang tidak dilakukan gateway:

- **Mengimpor ekspor JSON lama.** Data yang masih berupa file JSON harus dibuka sekali oleh 9Router untuk dikonversi, baru beralih.
- **Migrasi destruktif atau backup pra-migrasi otomatis.** Backup adalah urusan operator (lihat di bawah).

## PostgreSQL (opsional)

Isi `DATABASE_URL` dengan DSN `postgres://…` dan gateway memakai PostgreSQL dengan skema logis yang sama. Setiap perubahan skema wajib berlaku di kedua mesin; placeholder query diterjemahkan terpusat, bukan per call site.

## Backup

```bash
# hentikan daemon dulu, lalu salin seluruh folder db (termasuk -wal/-shm bila ada)
cp -r ~/.9router/db ~/9router-db-backup
```

Menyalin hanya file utama saat WAL masih memegang halaman ter-commit bisa menghasilkan salinan yang tidak konsisten — salin foldernya utuh, atau pakai prosedur backup online yang sadar SQLite. Kontrak lengkapnya ada di [`DATABASE.md`](https://github.com/Shannzx10/9router-next/blob/main/DATABASE.md) di repo, termasuk perintah `9router-next db export` / `db import` untuk berpindah mesin.
