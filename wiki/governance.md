---
title: Governance
order: 16
section: Using the Gateway
since: 1.0.0
---

# Governance

Siapa boleh menghabiskan apa — diatur di satu tempat. Rate limit, budget, plans, dan akses model per API key semuanya dibaca dari kebijakan key itu, jadi tidak ada logika batas yang tercecer.

## Rate limit per key

Setiap API key bisa diberi langit-langit:

- **RPM / TPM** — request dan token per menit
- **RPH / RPD** — request per jam dan per hari
- **Concurrency** — request serentak maksimum
- **Queue timeout** — request yang menunggu di antrean FIFO menyerah setelah sekian lama

Di atas semua key ada gerbang per IP klien yang dicek sebelum jendela key mana pun — pemegang banyak key tidak bisa lolos dari langit-langit host.

## Budget

- **Budget biaya (USD)** dan **budget token**, per periode: harian, mingguan, bulanan, atau total seumur key.
- **Lifetime token quota** — jatah token keseluruhan key.
- **Alert at %** — peringatan saat pemakaian menyentuh persentase tertentu.
- **Hard cutoff** — key berhenti melayani begitu budget habis; tanpa cutoff, key tetap jalan dan hanya ditandai.
- **Context limit** — batas konteks per key bila perlu lebih ketat dari bawaan model.

Status pengeluaran periode berjalan tampil langsung di formulir edit key dan di panel detail key di halaman Endpoint.

## Akses model

Key bisa dibatasi ke pola model tertentu (misalnya hanya `ag/*` atau beberapa model spesifik), atau dibiarkan mengakses semua model. Pola yang tidak cocok ditolak sebelum request diteruskan.

## Plans

Kebijakan yang sama berulang kali? Buat **Plan** di Settings, lalu tempelkan ke banyak key. Key mewarisi limit, budget, dan akses model dari plan-nya; mengubah plan mengubah semua key pemakainya.

## Provider juga punya batas

Provider custom bisa diberi kapasitas sendiri (RPM/TPM/concurrency, timeout antrean, kuota token seumur, tanggal kedaluwarsa kontrak) — ditegakkan di sisi koneksi, terpisah dari batas key. Lihat [Providers](providers.html).
