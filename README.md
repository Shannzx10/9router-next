<div align="center">

# 9router-next

### FREE AI Router & Token Saver with Single Binary

**Never stop coding. Save 20-40% tokens with RTK + auto-fallback to FREE & cheap AI models.**

**Connect Claude Code, Cursor, Antigravity, Codex, Gemini, OpenCode, Cline, OpenClaw... to 150+ AI providers & 1000+ models — no Node.js needed at runtime.**

[![License](https://img.shields.io/github/license/Shannzx10/9router-next)](https://github.com/Shannzx10/9router-next/blob/main/LICENSE)
[![GitHub stars](https://img.shields.io/github/stars/Shannzx10/9router-next)](https://github.com/Shannzx10/9router-next/stargazers)

[🚀 Quick Start](#-quick-start) • [💡 Features](#-key-features) • [⚙️ Setup](#-setup-guide) • [📚 Wiki](https://github.com/Shannzx10/9router-next/wiki)

</div>

---

## 🤔 Why 9router-next?

**One Go binary** serves the proxy APIs + an embedded Svelte dashboard. No Node.js runtime, no separate frontend to deploy.

**Stop wasting money, tokens and hitting limits:**

- ❌ Subscription quota expires unused every month
- ❌ Rate limits stop you mid-coding
- ❌ Tool outputs (git diff, grep, ls...) burn tokens fast
- ❌ Manual switching between providers

**9router-next solves this:**

- ✅ **RTK Token Saver** — auto-compress tool_result content, save 20-40% tokens
- ✅ **Auto fallback** — Subscription → Cheap → Free, zero downtime
- ✅ **Extended combo routing** — per-combo strategy: fallback, round-robin, sticky, capacity, or fusion
- ✅ **Multi-account** — round-robin between accounts per provider
- ✅ **Proxy per API key** — bind a proxy pool to each provider API key (connection), one-by-one or via **Apply Proxy** across many at once
- ✅ **Custom headers** — add your own request headers to custom compatible providers
- ✅ **Unified custom provider add** — one shared dialog adds OpenAI-/Anthropic-compatible endpoints
- ✅ **Custom usage ranges** — analyze any window (`14d`, `12h`), not just fixed presets
- ✅ **Extended logging** — live console log with level filters & search, plus per-request payload inspector
- ✅ **Single binary** — Go + embedded dashboard, works with Claude Code, Codex, Cursor, Cline, any CLI tool

---

## ✨ What's new in 9router-next 1.0

The dashboard was rebuilt into its own design — different layout and composition, not just a recolor:

- 🎨 **Theme families** — pick an appearance in **Settings → Display**: Material You (default), Classic, Night Owl, or Sakura. Each family is one complete dark appearance; there is no separate light/dark toggle.
- 🧭 **Endpoint page, redesigned** — connection cards (Local / Tunnel / Tailscale), API Keys with Active / Requests / Paused / Unused stat boxes, a full key detail panel (limits, budget, model access, activity), and security warnings delivered to the header notification bell.
- 💬 **Playground as a chat workspace** — session setup rail + conversation stage, starter prompts, and the same model picker modal the Combos page uses.
- 🔌 **Providers overview, redesigned** — totals header, status filter chips, collapsible section cards, and provider cards that report status as dot counts (errors / connected) instead of raw error text.
- 🔖 **Search bookmarks & recents** — star a page in the search palette to bookmark it; the empty palette shows your last 5 visited pages and up to 5 bookmarks.
- 🎀 **Ribbon loader** — a new animated loading ribbon replaces the old connecting screen and spinners.

---

## 🔄 How It Works

```text
┌─────────────┐
│  Your CLI   │  (Claude Code, Codex, OpenClaw, Cursor, Cline...)
│   Tool      │
└──────┬──────┘
       │ http://localhost:20130/v1
       ↓
┌─────────────────────────────────────────────┐
│        9router-next (Smart Router)          │
│  • RTK Token Saver (cut tool_result tokens) │
│  • Format translation (OpenAI ↔ Claude)     │
│  • Quota tracking                           │
│  • Auto token refresh                       │
└──────┬──────────────────────────────────────┘
       │
       ├─→ [Tier 1: SUBSCRIPTION] Claude Code, Codex, GitHub Copilot
       │   ↓ quota exhausted
       ├─→ [Tier 2: CHEAP] GLM ($0.6/1M), MiniMax ($0.2/1M)
       │   ↓ budget limit
       └─→ [Tier 3: FREE] Kiro, OpenCode Free, Vertex ($300 credits)

Result: Never stop coding, minimal cost + 20-40% token savings via RTK
```

---

## ⚡ Quick Start

**1. Build from source:**

Prerequisites: Go 1.27 and Bun 1.x (the dashboard is embedded into the binary, so build the web assets first):

```bash
git clone https://github.com/Shannzx10/9router-next.git
cd 9router-next
make web-build   # bun install --frozen-lockfile && bun run build
make build       # embeds VERSION into the Go binary
```

**2. Run it** (defaults: port `20130`, data `~/.9router` — no flags needed):

```bash
./9router-go
# Dashboard: http://localhost:20130 (Default password: 123456)
```

**Keep the terminal free (background mode):**

```bash
9router-go start          # same as: 9router-go --background   (or -d)
9router-go status         # is it running? (pid, dashboard, log)
9router-go restart        # replace the running daemon
9router-go logs -n 100    # tail the background log
9router-go doctor         # why is it not reachable? port, pid, data dir, db
9router-go stop           # stop it
```

**Start on boot (autostart):**

```bash
9router-go service install     # systemd user unit, launchd agent, OpenRC/runit service, cron @reboot, or a Windows logon task
9router-go service status      # which backend owns the entry, and whether it is enabled/active
9router-go service start       # start the supervised service now (falls back to the background daemon)
9router-go service restart     # restart it
9router-go service stop        # stop it now but keep it enabled for boot
9router-go service uninstall   # remove the autostart entry
```

**3. Connect a FREE provider (no signup needed):**

Dashboard → Providers → Connect **Kiro AI** (~50 credits/month free) or **OpenCode Free** (no auth) → Done!

**4. Use in your CLI tool:**

```text
Claude Code / Codex / OpenClaw / Cursor / Cline Settings:
  Endpoint: http://localhost:20130/v1
  API Key:  [Settings → API Keys in the dashboard]
  Model:    kr/claude-sonnet-4.5
```

**That's it!** Start coding with FREE AI models.

> **Coming from 9Router (the Next.js version)?** 9router-next reads the **same `DATA_DIR/db/data.sqlite`**. Your providers, connections, combos, API keys, and usage history carry over as-is — no import step, no migration. See [Sharing a database with 9Router](#-sharing-a-database-with-9router).

---

## 💡 Key Features

- 🖥️ Native Svelte 5 dashboard: providers, OAuth, combos, proxy pools, API keys, usage, quota, settings, plans
- 🎨 Theme families (Material You, Classic, Night Owl, Sakura) chosen in Settings
- 💱 Cost display in USD, IDR, EUR and ten more currencies — editable rate table, dual display, one-click refresh from a public provider
- 🔌 OpenAI Chat, Claude Messages, Gemini, Ollama-compatible, Responses, embeddings, media, search, web tools, rerank
- 🔁 Combos with fallback, round-robin, sticky routing, fusion, capability-aware reordering
- 👥 Per-provider executors, OAuth refresh, reactive 401 retry
- 📡 Live usage + console-log SSE streams, stall detection
- 🩺 Per-model circuit breakers: a model that keeps failing sits out its cooldown while the rest of its provider keeps serving
- 💾 SQLite WAL persistence (PostgreSQL optional), outbound proxy support, self-update, Docker, cross-compilation
- 💰 Per-key budget enforcement (USD + tokens, four periods, hard cutoff) and `/api/usage/export`
- 🧪 Dashboard Playground: a streaming, multi-turn conversation through the engine's own dispatch
- 🚦 Rate ceilings per key — RPM/TPM/RPH/RPD/concurrency with a FIFO queue — plus a per-client-IP gate
- 🧭 Connection strategies: failover, round-robin, sticky and least-busy, plus per-custom-provider capacity limits
- 📅 Usage periods from one hour to sixty days and month-to-date

---

## 🔄 Sharing a database with 9Router

Both projects default to the same file and speak the same schema:

| | Path |
|---|---|
| macOS / Linux | `~/.9router/db/data.sqlite` |
| Windows | `%APPDATA%\9router\db\data.sqlite` |
| Docker | `/data/db/data.sqlite` inside the container |

Stop 9Router, start 9router-next, and log in with your existing password. Your provider connections, proxy pools, combos, API keys, model aliases, and usage history are all there.

You can also run both side by side on different ports against the same `DATA_DIR`:

```bash
# 9Router on :20128 (Next.js)  ·  9router-next on :20130 (Go, same DB)
PORT=20130 DATA_DIR=/home/you/.9router ./9router-go
```

SQLite serialises the writes; the supported setup is one active writer, so avoid editing the same combo or settings entry in both dashboards at the same moment. Full schema and operator contract: [`DATABASE.md`](DATABASE.md). Routing internals: [`ARCHITECTURE.md`](ARCHITECTURE.md).

Take a backup first if the database matters:

```bash
cp -r ~/.9router/db ~/9router-db-backup   # stop the daemon first — see DATABASE.md
```

---

## 📸 Screenshots

![9router-next dashboard — Providers view](docs/screenshots/providers.png)

![9router-next dashboard — Endpoint & API key setup](docs/screenshots/endpoint.png)

---

## ⚙️ Setup Guide

### Run

Only override the defaults when you need something different (`PORT`, `DATA_DIR`/`DB_PATH` — there are no `--port` flags):

```bash
PORT=20129 ./9router-go                        # different port
DATA_DIR=/srv/9router ./9router-go             # different data dir
DB_PATH=/srv/9router/data.sqlite ./9router-go  # explicit SQLite file
HOST=127.0.0.1 ./9router-go                    # localhost only, behind a reverse proxy
```

### 🔑 Dashboard Login & Fresh Install

- **Localhost (`localhost` / `127.0.0.1`)**: First login uses the default compatibility password `123456`. Once logged in, change your password in **Settings → Profile**.
- **Remote / VPS / Docker / LAN**: For security, remote access blocks the default `123456` password. You **must** either:
  1. **Set `INITIAL_PASSWORD` on launch (recommended)**:
     ```bash
     INITIAL_PASSWORD="your-secure-password" ./9router-go
     ```
  2. **Or access via SSH port-forwarding first**:
     ```bash
     ssh -L 20130:127.0.0.1:20130 user@remote-host
     # Open http://localhost:20130, login with 123456, then change password in Settings
     ```

### Client example

```bash
curl http://localhost:20130/v1/chat/completions \
  -H 'Content-Type: application/json' \
  -H 'Authorization: Bearer sk-your-api-key' \
  -d '{"model":"ag/gemini-3.8-flash-high","messages":[{"role":"user","content":"Hello"}],"stream":true}'
```

For Claude Messages clients: `ANTHROPIC_BASE_URL=http://localhost:20130/v1`.

<details>
<summary><b>Advanced: environment variables, API surface, auth, database</b></summary>

### Environment

| Variable | Default | Purpose |
| --- | --- | --- |
| `PORT` | `20130` | HTTP port |
| `HOST` / `BIND_ADDR` | all interfaces | Listener address |
| `DATA_DIR` | `~/.9router` (`%APPDATA%/9router` on Windows) | Data root |
| `DB_PATH` | `$DATA_DIR/db/data.sqlite` | SQLite file |
| `DATABASE_URL` | unset | Database engine: a `postgres://` DSN selects PostgreSQL; anything else (or unset) is SQLite and `DB_PATH` applies. Takes precedence over `DB_PATH` |
| `INITIAL_PASSWORD` | unset (fallback `123456` locally) | First dashboard password |
| `RTK_ENABLED` | `true` | RTK input compression |
| `CAVEMAN_ENABLED` / `PONYTAIL_ENABLED` | `false` | Style savers |
| `AUTO_UPDATE` | `false` | Background self-update |
| `HTTP_PROXY` / `HTTPS_PROXY` | Go defaults | Upstream egress proxy |
| `PPROF_ENABLED` | `false` | Expose `/debug/pprof/*` (keep off on untrusted networks) |
| `TRUST_PROXY` / `TRUST_CLOUDFLARE` | unset | Trust forwarded client-IP headers |
| `TRUSTED_PROXIES` | unset | CIDR list of the reverse proxies whose forwarded client-IP headers are trusted |
| `MAX_JSON_BODY_SIZE_MB` | `10` | Request body ceiling for JSON APIs, whole MiB from `1` to `1024` |

`.env.example` documents the security-sensitive subset and OAuth overrides.

### API surface

```text
POST /v1/chat/completions       OpenAI Chat Completions
POST /v1/messages               Claude Messages
POST /v1/responses              Responses API
POST /v1/embeddings             Embeddings
POST /api/chat                  Ollama-compatible chat
GET  /v1/models                 Model catalog
GET  /v1/models/{id}            One model's detail
GET  /v1beta/models             Gemini-native model list
POST /v1beta/models/{model}     Gemini-native GenerateContent
POST /v1/images/generations     Image generation
POST /v1/images/edits           Image editing
POST /v1/videos/generations     Video generation
POST /v1/audio/speech           Text to speech
POST /v1/audio/transcriptions   Speech to text
POST /v1/audio/translations     Speech translation
POST /v1/search                 Web search
GET  /api/usage/stream          Live usage SSE
GET  /health                    Liveness
GET  /api/version               Version metadata
```

### Authentication

- Public: `/health`, dashboard HTML/assets, `/login`, OAuth callbacks.
- Proxy routes need an active client API key (`Authorization: Bearer` / `X-API-Key`).
- Dashboard APIs need a session cookie, CLI token, or API key; destructive ops (shutdown, update, DB import) need a session or CLI token.
- The API server defaults to all interfaces — bind localhost or protect the port outside trusted machines.

</details>

---

## 🤝 Contributing

Issues and pull requests are welcome. Pick the right issue template rather than opening a blank report:

- **Bug report** — something behaves incorrectly. Include a reproduction, `9router-go version`, OS, and the log excerpt around the failure.
- **Feature request** — the problem you cannot solve today, and the surface it touches.
- **Question** — configuration and usage help.

PRs follow the checks CI runs: `go vet ./...`, `go test -count=1 ./...`, `make test-integration`, plus `cd web && bun test` and `make vet-svelte` for anything touching the dashboard. Before writing code, skim [`AGENTS.md`](AGENTS.md) — provider isolation and the Go/Svelte conventions there are enforced by review.

## 📚 Docs

**Full documentation:** [**9router-next Wiki**](https://github.com/Shannzx10/9router-next/wiki) — installation, usage, API reference, dashboard, providers, architecture, database, CLI.

Repository references:

- [`ARCHITECTURE.md`](ARCHITECTURE.md) — routing, providers, runtime layout
- [`DATABASE.md`](DATABASE.md) — SQLite/PostgreSQL schema & operator contract
- [`ROADMAP.md`](ROADMAP.md) — proposals only, not current behavior
- [`CHANGELOG.md`](CHANGELOG.md) — release history. Work merged since the last release lives in [`.changes/`](.changes/) and is folded in at the next release; the dashboard's changelog modal shows both.

## Credits

9router-next is maintained by **Shannzx10**. It builds on the open-source work of:

- [9router-go](https://github.com/luqman-v1/9router-go) by Luqmanul Hakim — the Go gateway this project continues from
- [9Router](https://github.com/decolua/9router) — the original Next.js gateway & dashboard whose database and API contracts are preserved
- [9Router Pro](https://github.com/giienew/9router-pro) — community edition; source of several operator-facing features

## 📄 License

MIT License — see [`LICENSE`](https://github.com/Shannzx10/9router-next/blob/main/LICENSE).
