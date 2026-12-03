---
title: Contributing
order: 20
section: Contributing
since: 1.0.0
---

# Contributing

Kontribusi diterima — issue dan pull request di [repo GitHub](https://github.com/Shannzx10/9router-next). Pilih template issue yang sesuai (bug report, feature request, pertanyaan) daripada laporan kosong.

## Sebelum menulis kode

Baca [`AGENTS.md`](https://github.com/Shannzx10/9router-next/blob/main/AGENTS.md) di repo. Dua disiplin yang ditegakkan saat review:

- **Isolasi provider** — provider tidak pernah dicampur, di-alias silang, atau dibajak satu sama lain; routing diputuskan dari katalog dan alias eksplisit.
- **Konvensi Go & Svelte** — Go idiomatik (streaming, tanpa transliterasi JS), dashboard Svelte 5 runes dengan token desain dari `web/src/index.css`.

## Pemeriksaan yang dijalankan CI

```bash
go vet ./...
go test -count=1 ./...
make test-integration          # suite integrasi dengan tag `integration`
cd web && bun test             # tes frontend
make vet-svelte                # svelte-check dengan ratchet — error baru = gagal
```

Perubahan dashboard wajib menjalankan `svelte-check` dan melaporkan berat bundle (`bun run build`, lalu `du -sh dist`) — dashboard tertanam di binary dan disajikan ke ponsel, jadi beratnya adalah kriteria review.

## Changelog: fragment, bukan edit langsung

Setiap PR menambahkan **satu file** di [`.changes/`](https://github.com/Shannzx10/9router-next/tree/main/.changes) bernama `<nomor-pr>-<slug>.md`, berisi entri persis seperti yang akan tampil di `## [Unreleased]`. Jangan mengedit `CHANGELOG.md` langsung — fragment dilipat masuk saat rilis, dan cara ini membuat dua PR yang mendarat bersamaan tidak pernah berebut baris yang sama.

## Kredit

Semua yang commit-nya mendarat di repo tercatat di [Owner & Contributors](team.html).
