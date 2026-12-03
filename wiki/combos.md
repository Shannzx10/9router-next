---
title: Combos
order: 7
section: Using the Gateway
since: 1.0.0
---

# Combos

Combo adalah satu nama model yang mewakili **rantai beberapa model**. Klien memanggil nama combo-nya; gateway yang memutuskan model mana yang melayani, dan berpindah saat model itu gagal, kehabisan kuota, atau terlalu lambat.

## Strategi routing

| Strategi | Perilaku |
|---|---|
| Fallback | Coba anggota satu per satu dari atas; turun saat gagal |
| Round-robin | Giliran merata antar anggota |
| Sticky | Tetap di anggota yang sama selama masih sehat |
| Capacity | Utamakan anggota yang masih punya kapasitas |
| Fusion | Tanya beberapa anggota, gabungkan jawabannya |

Urutan anggota juga bisa disusun ulang otomatis berdasarkan kapabilitas (misalnya model yang mendukung vision didahulukan untuk request bergambar).

## Timeout respons per model

Di dialog Edit combo, **Model response timeout** (detik, desimal boleh, mis. `5.3`) membatasi waktu menunggu tiap kandidat **kecuali yang terakhir**: kalau batasnya lewat sebelum output terikat, kandidat itu dibatalkan dan gateway mencoba berikutnya. Kandidat terakhir tetap memakai tenggat normal gateway, jadi pengaturan ini tidak pernah membuat combo gagal lebih cepat daripada tanpa pengaturan. Stream yang sudah berjalan tidak dipotong.

Model yang timeout disisihkan dari combo selama masa tenggang (bawaan 5 menit, bisa diatur per combo; `0` = langsung masuk lagi di request berikutnya), lalu bergabung kembali. Kalau semua anggota sedang dalam masa tenggang, seluruh rantai dipakai seperti biasa. Masa tenggang disimpan di memori dan reset saat restart.

## Memakai combo

Panggil nama combo-nya persis seperti nama model:

```bash
-d '{"model":"auto","messages":[{"role":"user","content":"Halo"}]}'
```

Combo yang baik biasanya berlapis: langganan dulu, lalu murah, lalu gratis — kuota berbayar tidak hangus, dan pekerjaan tidak berhenti di tengah jalan. Lihat juga [Governance](governance.html) untuk batas per API key yang berlaku di atas combo.
