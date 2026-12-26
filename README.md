<p align="center">
  <a href="https://glvr.vercel.app/twitch-miner-go">
    <img src="docs/brag.jpg" alt="twitch-miner-go - Go to bed. It's mining." width="100%">
  </a>
</p>

<p align="center">
  <a href="https://glvr.vercel.app/twitch-miner-go"><b>▶️ Watch the 20-second launch film</b></a>
</p>

# twitch-miner-go // *Go to bed. It's mining.*

[![GitHub Stars](https://img.shields.io/github/stars/Guliveer/twitch-miner-go?style=for-the-badge&logo=github&color=gold)](https://github.com/Guliveer/twitch-miner-go/stargazers)
[![CI](https://img.shields.io/github/actions/workflow/status/Guliveer/twitch-miner-go/ci.yml?style=for-the-badge&logo=github&label=CI)](https://github.com/Guliveer/twitch-miner-go/actions/workflows/ci.yml)
[![Latest Release](https://img.shields.io/github/v/release/Guliveer/twitch-miner-go?style=for-the-badge&logo=semanticrelease&label=latest%20version)](https://github.com/Guliveer/twitch-miner-go/releases/latest)
[![Release Date](https://img.shields.io/github/release-date/Guliveer/twitch-miner-go?style=for-the-badge&logo=semanticrelease&label=latest%20release)](https://github.com/Guliveer/twitch-miner-go/releases/latest)
[![Go Version](https://img.shields.io/github/go-mod/go-version/Guliveer/twitch-miner-go?style=for-the-badge&logo=go)](https://go.dev/)
[![Created At](https://img.shields.io/github/created-at/Guliveer/twitch-miner-go?style=for-the-badge&logo=github)](https://github.com/Guliveer/twitch-miner-go)
[![License](https://img.shields.io/github/license/Guliveer/twitch-miner-go?style=for-the-badge)](https://github.com/Guliveer/twitch-miner-go/blob/main/LICENSE.txt)

Mines channel points, claims bonuses, places predictions, joins raids, claims drops, and more — all with a fraction of the resource usage.

Automatically claim:
- 🎁 Twitch Drops
- 💎 Channel Points
- 🎉 Bonuses
- 🔮 Predictions
- ⚔️ Raids
- 🎯 Community Goals
- 🎊 Community Moments

Built for low resource usage and long-running deployments.

**Quick start:** download a [release binary](https://github.com/Guliveer/twitch-miner-go/releases/latest) (Windows, macOS, Linux), or from a clone run `./_run.sh` on macOS/Linux or double-click `_run.bat` on Windows — no browser, no Docker required. See [Running Locally](#14-running-locally) and the [Quick Start config](#151-quick-start).

> ⭐ **[Star this repo](https://github.com/Guliveer/twitch-miner-go/stargazers)** to bookmark it to help others discover it — the project is young, actively developed, and the best time to jump in is now.

## Why twitch-miner-go?

A drop-in **alternative to [Twitch Channel Points Miner v2](https://github.com/rdavydov/Twitch-Channel-Points-Miner-v2), [TwitchDropsMiner](https://github.com/DevilXD/TwitchDropsMiner) and many others**, but better:

- **Fully cross-platform** — one compiled binary for Windows, macOS and Linux (amd64 and arm64), a multi-arch Docker image and native services (systemd/OpenRC, Windows service) — the same setup runs on a desktop, a Raspberry Pi or a VPS
- **No runtime dependencies** — no Python, no `pip install`, no dependency conflicts; just a single static binary
- **Lightweight** — ~80 MB RAM vs >250 MB and a ~12 MB Docker image vs 200–500 MB; see the [resource comparison](#13-resource-comparison)
- **Complete feature set** — channel points, watch streaks, bonuses, drops, predictions, raids, moments and goals
- **Multi-account** — run several Twitch accounts from a single process, each with its own config and notification channel
- **Headless & 24/7** — no GUI required, automatic restart on crash
- **Notifications** — Telegram, Discord, Webhook, Matrix, Pushover, Gotify
- **More on top** — hot-reload configs, PostgreSQL DB mode with REST API, analytics dashboard, config editor and auto-update

## Use cases

- **Leave-and-forget mining** — set up your account once and let the miner claim channel points, bonuses, drops, predictions and raids while you are away
- **Multi-account farming** — run several Twitch accounts from a single process, each with its own config and notification channel
- **Self-hosting** — a small, low-footprint service that fits on a Raspberry Pi, VPS, Docker or Fly.io
- **Programmatic management** — manage accounts via the REST API and PostgreSQL backend, or the [twitch-miner-go-dashboard](https://github.com/Guliveer/twitch-miner-go-dashboard) UI

## 1.1. Table of Contents

- [twitch-miner-go - Go to bed. It's mining.](#twitch-miner-go---go-to-bed-its-mining)
    - [Why twitch-miner-go?](#why-twitch-miner-go)
    - [Use cases](#use-cases)
    - [1.1. Table of Contents](#11-table-of-contents)
    - [1.2. Features](#12-features)
    - [1.3. Resource Comparison](#13-resource-comparison)
    - [1.4. Running Locally](#14-running-locally)
        - [1.4.1. Flags](#141-flags)
    - [1.5. Configuration](#15-configuration)
        - [1.5.1. Quick Start](#151-quick-start)
        - [1.5.2. Config Editor](#152-config-editor)
        - [1.5.3. Database Mode (optional)](#153-database-mode-optional)
    - [1.6. Environment Variables](#16-environment-variables)
        - [1.6.1. Global](#161-global)
        - [1.6.2. Per-Account Authentication](#162-per-account-authentication)
        - [1.6.3. Notification Secrets](#163-notification-secrets)
        - [1.6.4. `.env` File Support](#164-env-file-support)
        - [1.6.4.1. How To Obtain Twitch Runtime Identifiers](#1641-how-to-obtain-twitch-runtime-identifiers)
        - [1.6.5. Cookie Encryption (optional)](#165-cookie-encryption-optional)
    - [1.7. Notifications](#17-notifications)
        - [1.7.1. Supported Providers](#171-supported-providers)
        - [1.7.2. Example: Telegram](#172-example-telegram)
        - [1.7.3. Event Filtering](#173-event-filtering)
        - [1.7.4. Notification Batching](#174-notification-batching)
        - [1.7.5. Testing Notifications](#175-testing-notifications)
    - [1.8. Authentication](#18-authentication)
        - [1.8.1. When to use the env vars](#181-when-to-use-the-env-vars)
    - [1.9. Docker](#19-docker)
        - [1.9.1. Docker Compose](#191-docker-compose)
        - [1.9.2. GitHub Container Registry](#192-github-container-registry)
    - [1.10. Linux Service (systemd / OpenRC)](#110-linux-service-systemd--openrc)
        - [1.10.1. Managing the Service](#1101-managing-the-service)
        - [1.10.2. Uninstalling](#1102-uninstalling)
        - [1.10.3. Default File Locations](#1103-default-file-locations)
    - [1.11. Windows Service](#111-windows-service)
        - [1.11.1. Managing the Service](#1111-managing-the-service)
        - [1.11.2. Uninstalling](#1112-uninstalling)
    - [1.12. Deploy to Fly.io](#112-deploy-to-flyio)
        - [1.12.1. Setup](#1121-setup)
        - [1.12.2. CI/CD Auto-Deploy](#1122-cicd-auto-deploy)
        - [1.12.3. Manual Deploy](#1123-manual-deploy)
        - [1.12.4. Alternative Deployment](#1124-alternative-deployment)
    - [1.13. Development](#113-development)
    - [1.14. Auto-Update](#114-auto-update)
        - [1.14.1. Automatic updates](#1141-automatic-updates)
    - [1.15. License](#115-license)
    - [1.16. FAQ](#116-faq)
    - [1.17. Advanced Guide](#117-advanced-guide)

## 1.2. Features

- 👥 **Multi-account support** — run multiple Twitch accounts from a single binary; configs can be stored as YAML files or in a PostgreSQL database (hot-reloaded without restart)
- ⛏️ **Channel points mining** — automatic minute-watched events, bonus claims, watch streaks
- 🔮 **Predictions** — configurable betting strategies (SMART, HIGH_ODDS, MOST_VOTED, etc.)
- 📦 **Drops** — automatic campaign sync and drop claiming
- ⚔️ **Raids** — automatic raid joining
- 🎉 **Community moments** — automatic moment claiming
- 🎯 **Community goals** — automatic goal contributions
- 🎁 **Gift sub detection** — notifies when your account receives a gifted subscription
- 🏷️ **Category watcher** — auto-discover streamers by game category
- 🏅 **Badge watcher** — opt-in discovery of active watch-time chat badge Drops (community catalog)
- 🤝 **Team watcher** — auto-discover streamers by Twitch team membership
- ⭐ **Followers mode** — automatically watch all followed channels
- 🔔 **Notifications** — Telegram, Discord, Webhook, Matrix, Pushover, Gotify
- 🚨 **Lifecycle alerts** — start, stop, and crash notifications with version info
- 📊 **Analytics dashboard** — built-in web UI for monitoring; see also [twitch-miner-go-dashboard](https://github.com/Guliveer/twitch-miner-go-dashboard) for a full management UI (DB mode)
- 🚀 **Fly.io ready** — deploy with a single command; Docker Compose and systemd service also supported

## 1.3. Resource Comparison

| Resource        | 🐍 Python               | 🐹 Go                                   | Go advantage           |
|-----------------|-------------------------|------------------------------------------|------------------------|
| Memory          | >250 MB *(spikes)*      | **~80 MB** *(stable)*                    | **3× less**            |
| Docker image    | 200–500 MB              | **~12 MB**                               | **20–40× smaller**     |
| Startup time    | 5–10 s                  | **~2–3 s**                               | **2–4× faster**        |
| Streamer loading| ~4 500 ms / 5 streamers | **~260 ms / 5 streamers** *(concurrent)* | **~17× faster**        |
| OS threads      | 60+                     | **~4–5** / ~25 goroutines                | **12× fewer**          |

> Measurements are approximate and depend on configuration, number of accounts and active channels.

> Impressed by the difference? A [⭐ star](https://github.com/Guliveer/twitch-miner-go/stargazers) helps the next person find this instead of running the bloated Python image. Already using the miner? That one click keeps you in the loop for what ships next.

## 1.4. Running Locally

**Prerequisites:** [Go 1.25+](https://go.dev/dl/)

**Unix (macOS/Linux):**

```bash
./_run.sh
```

**Windows:** double-click `_run.bat` in File Explorer, or run it from Command Prompt or PowerShell:

```batch
_run.bat
```

**With custom flags:**

```bash
# macOS / Linux
./_run.sh -config configs -port 9090 -log-level debug
```

```bat
REM Windows
_run.bat -config configs -port 9090 -log-level debug
```

> The scripts build the binary and run it in one step. You can also build manually with `go build -o twitch-miner-go ./cmd/twitch-miner-go`. If the build fails after a double-click, the `_run.bat` window stays open with the error instead of closing.
>
> **Console window:** `_run.sh` / `_run.bat` pass `-no-console`, so on Windows the terminal window hides once the miner is running (bring it back with tray menu **Show Terminal**). Use `_run-localdev.sh` / `_run-localdev.bat` for local development — they keep the console visible and add dev-friendly flags (`-no-lifecycle-notify -skip-unauth -no-banner`).

### 1.4.1. Flags

| Flag                     | Default   | Description                                                     |
|--------------------------|-----------|-----------------------------------------------------------------|
| `-config`                | `configs` | Path to the configuration directory                             |
| `-port`                  | `8080`    | Port for the health/analytics server                            |
| `-log-level`             | `INFO`    | Log level: DEBUG, INFO, WARN, ERROR (effective default: `INFO`) |
| `-log-format`            | `text`    | Output format: `text` (colored logfmt) or `json` (structured, Stdout and files) |
| `-log-dir`               | _(none)_  | Enable file logging; write `.log` files named with startup timestamp to this directory |
| `-healthcheck-url`       | _(none)_  | Probe the given HTTP URL and exit 0 on HTTP 200                 |
| `-version`               | `false`   | Print version and exit                                          |
| `-auto-update`           | `false`   | Download and apply the latest release automatically on startup  |
| `-no-lifecycle-notify`   | `false`   | Suppress `MINER_STARTED`, `MINER_STOPPED`, `MINER_CRASHED` notifications for this run |
| `-skip-unauth`           | `false`   | Skip accounts with no valid credentials instead of prompting for device code login |
| `-no-banner`             | `false`   | Suppress the startup banner animation |
| `-log-no-time`           | `false`   | Omit timestamps in console logs (useful when the platform adds its own, e.g. Fly.io)   |
| `-config-editor-port`    | `8070`    | Port for the embedded config editor (bound to `localhost` only)                        |
| `-no-tray`               | `false`   | Disable the system tray icon (e.g. headless/service environments)                       |
| `-no-console`            | `false`   | Hide the console window on startup (Windows only; used by autostart entries and the `_run` scripts, which pass it by default)            |

## 1.5. Configuration

Create one YAML file per account in the `configs/` directory. **The filename (without extension) becomes the Twitch username** — no `username` field is needed in the YAML.

For example, to add an account for Twitch user `guliveer_`, create `configs/guliveer_.yaml`.

```bash
# macOS / Linux
cp configs/example.yaml.example configs/your_twitch_username.yaml
```

```bat
REM Windows (Command Prompt)
copy configs\example.yaml.example configs\your_twitch_username.yaml
```

See [`configs/example.yaml.example`](configs/example.yaml.example) for the full schema. Files with a `.yaml.example` extension are not loaded as configs — only `.yaml` and `.yml` files are loaded.

> **Prefer a GUI?** Run `tools\edit-config.bat` (Windows) or `./tools/edit-config.sh` (Linux/macOS) to open a visual config editor in your browser. No additional runtimes required — the editor is a self-contained Go binary. See [Config Editor](#152-config-editor) below for details.

> **After cloning:** The repository includes the maintainer's own account configs (e.g. `guliveer_.yaml`). These are skipped automatically unless `RUN_OWNER_ACCOUNTS=true` is set — so they will not run on your machine and you do not need to delete or disable them. Just create your own config from the example template.

### 1.5.1. Quick Start

```yaml
# configs/your_twitch_username.yaml
# The filename IS the username — no username field needed.

# Set 'false' to disable this account without deleting the config (default: true)
enabled: true

features:
  claim_drops_startup: false
  enable_analytics: true

max_watch_streams: 2

# While any live channel still owes a watch streak, the watch set narrows to
# this many streams so the streak actually lands (Twitch only credits about two
# concurrent streams; a wider set lets Twitch pick and no streak sticks).
# Each channel holds its slot until the streak arrives or watch_streak_minutes
# elapse, then the next pending channel takes over. Set to 0 to disable.
#
# Collected streaks are persisted to {DATA_DIR}/streaks/{account}.json, keyed by
# broadcast ID, so a restart does not spend slot time chasing streaks Twitch has
# already paid out. A channel that starts a new broadcast is chased again.
streak_watch_streams: 2
watch_streak_minutes: 10

# Channels the PREFERRED priority picks first, in this order.
preferred_streamers:
  - jimpanse
  - insym

priority:
  - BADGES
  - STREAK
  - PREFERRED
  - DROPS
  - ORDER

# Optional: discover active Drops whose reward matches a global Twitch chat badge.
# BADGES must be present in priority to guarantee a badge channel gets a watch slot.
# Optional: add URGENT_REWARDS above BADGES to prioritize one time-sensitive
# Drop or badge. See URGENT_REWARDS in the wiki Configuration Reference.
# The two catalogs are maintained by the Twitch-Channel-Points-Miner-v3 project,
# so discovery pauses safely if either catalog is unavailable or malformed.
badge_watcher:
  enabled: false
  poll_interval: 5m # catalogs are cached for fifteen minutes
  streamer_limit: 1

streamer_defaults:
  make_predictions: true
  follow_raid: true
  claim_drops: true
  claim_moments: true
  watch_streak: true
  community_goals: false
  chat: "ONLINE"
  bet:
    strategy: "SMART"
    percentage: 5
    max_points: 50000
    delay: 6
    delay_mode: "FROM_END"

streamers:
  - username: "streamer1"
  - username: "streamer2"
    settings:
      make_predictions: false

# Blacklisted streamers excluded even if followed
blacklist:
  - "unwanted_streamer"

# Follow mode — also watch all followed channels
followers:
  enabled: false
  order: "ASC"
```

### 1.5.2. Config Editor

The `twitch-miner-go` binary itself embeds the config editor. When the miner is
running in **file mode**, the editor is always available at
**http://localhost:8070** (bound to `localhost` only — no other device on your
network can reach it), so you can manage account configs while the miner is
running without a separate program. In **DB mode** the editor is not started
(port 8070 stays closed) — account configs are managed via the REST API and
[twitch-miner-go-dashboard](#153-database-mode-optional) instead.

The config schema exposed at `/api/config/schema` is generated from the model
constants that define the accepted enum values and defaults — the Go types are
the single source of truth, so any client (dashboard, editor) always sees
exactly the values the miner accepts.

On Windows, Linux and macOS desktops a **system tray icon** is shown with
quick links: left-click opens the dashboard, right-click shows a menu with
**Dashboard**, **Config Editor** (hidden in DB mode), a **Service** submenu (install/start/stop/
restart/status/uninstall, delegating to the platform installer script), a
**Startup** submenu (start on logon, start at boot via the service installer),
**Hide/Show Terminal** (Windows only, toggles the terminal window), and **Exit** (to stop the miner gracefully).
The tray is skipped automatically when running as a Windows service (session 0
has no desktop) or when `-no-tray` is set. The embedded editor's port can be
changed with `-config-editor-port`. Note that on macOS the tray requires cgo,
so the binary must be built with cgo enabled (release binaries build it on a
macOS runner; see [Auto-Update](#114-auto-update)).

The config editor is also available as a separate self-contained Go binary for
environments where the full miner isn't needed:

- **Web GUI** (default) — opens a browser-based editor at `http://localhost:3000`
- **TUI** — interactive terminal forms, no browser required

**Quick start:**

```bash
# Windows
tools\edit-config.bat

# Linux / macOS
./tools/edit-config.sh
```

The script builds the binary on first run (requires Go), then launches it. The web editor opens automatically in your browser and reads/writes YAML files directly in `configs/`.

**Options:**

| Flag | Default | Description |
| --- | --- | --- |
| `--config` | `configs/` | Path to the config directory |
| `--port` | `3000` | Port for the web server |
| `--tui` | _(off)_ | Launch TUI mode instead of the web server |
| `--no-browser` | _(off)_ | Web mode: don't auto-open the browser |

**TUI mode** provides an interactive terminal interface — useful in headless environments or when a browser isn't available:

```bash
./tools/edit-config.sh --tui
# or
config-editor --tui --config /path/to/configs
```

> **Note:** In file mode the miner hot-reloads YAML changes automatically — no restart needed. See [Database Mode](#153-database-mode-optional) for the PostgreSQL-backed alternative.

### 1.5.3. Database Mode (optional)

By default the miner loads account configs from YAML files. You can optionally store them in a PostgreSQL database instead — useful when managing accounts programmatically via REST API (e.g. from a dashboard) without file system access.

**Enable DB mode:**

```dotenv
DB_ENABLED=true
DB_DSN=postgresql://user:password@host:5432/dbname?sslmode=require
```

The schema and migrations run automatically on first connection (via [goose](https://github.com/pressly/goose)).

> **Note:** In DB mode the embedded config editor is **not** started (port 8070
> stays closed) and the tray menu does not offer **Config Editor** — account
> configs are managed exclusively through the database.

**Migrate existing YAML configs to DB:**

```bash
go run ./cmd/db-seed              # seed from configs/ (default)
go run ./cmd/db-seed --dry-run    # preview without writing
go run ./cmd/db-seed --config /path/to/configs
```

**How it works:** The `Poller` watches the `accounts` table using PostgreSQL `LISTEN/NOTIFY` (instant) and a periodic ticker (default 30s). When a row changes, the corresponding miner is started, restarted, or stopped automatically. Changes via the REST API (`POST/PUT/DELETE /api/accounts`) are picked up within milliseconds.

**REST API endpoints** (only available when `DB_ENABLED=true`):

| Method   | Endpoint                        | Description                              |
|----------|---------------------------------|------------------------------------------|
| `GET`    | `/api/accounts`                 | List all accounts (username, enabled, updated_at, last_started_at) |
| `POST`   | `/api/accounts`                 | Create account (body: full config JSON)  |
| `GET`    | `/api/accounts/{username}`      | Get single account with full config      |
| `PUT`    | `/api/accounts/{username}`      | Update account config                    |
| `DELETE` | `/api/accounts/{username}`      | Delete account                           |

All endpoints return `501 Not Implemented` when `DB_ENABLED=false`. Auth follows the same HTTP Basic Auth as the dashboard (`DASHBOARD_USER` / `DASHBOARD_PASSWORD_SHA256`).

**Config Generation API** (always available):

| Method   | Endpoint                    | Description                                           |
|----------|-----------------------------|-------------------------------------------------------|
| `GET`    | `/api/config/schema`        | Returns schema generated from model constants: enums, defaults, `notification_providers`, `outcome_keys`, and `rules` |
| `POST`   | `/api/config/validate`      | Validates config JSON without saving (body: AccountConfig JSON) |
| `POST`   | `/api/config/generate`      | Generates YAML from config JSON (body: AccountConfig JSON) |

These endpoints are used by [twitch-miner-go-dashboard](https://github.com/Guliveer/twitch-miner-go-dashboard) to generate config files server-side, ensuring format consistency with the Go parser. The `generate` endpoint returns:

```json
{
  "username": "alice",
  "filename": "alice.yaml",
  "yaml": "enabled: true\nfeatures:\n  claim_drops_startup: false\n...",
  "generated_at": "2025-01-15T10:30:00Z"
}
```

> **[twitch-miner-go-dashboard](https://github.com/Guliveer/twitch-miner-go-dashboard)** — a dedicated management UI for DB mode: add, edit, and disable accounts without touching YAML files or the API directly.

## 1.6. Environment Variables

Secrets and auth tokens are injected via environment variables. Per-account variables use a `_<USERNAME>` suffix (uppercase) to scope them to the correct account. Notification secrets also support a **global fallback** — if the per-account variable is not set, the miner checks for the key without the suffix (e.g. `TELEGRAM_TOKEN`), allowing all accounts to share one notification channel.

Use the `configs/` directory for per-account behavior such as watched streamers, betting strategy, and feature toggles. Use environment variables or `.env` for secrets and global runtime values that should not be duplicated per account.

For example, for user `guliveer_` the Telegram token variable is `TELEGRAM_TOKEN_GULIVEER_` and the auth token variable is `TWITCH_AUTH_TOKEN_GULIVEER_`.

> 📡 **Telemetry notice:** This project collects anonymous usage data by default — instance ID, version, OS, architecture, and running account count — to track adoption and prioritize development. No personal data, channel names, IP addresses, or identifying information is sent. **To disable, set `TELEMETRY_AGREE=false` in your environment.**  

> The instance ID is a random UUID v4 generated on first run and persisted in `DATA_DIR/.instance_id` — the same instance keeps the same ID across restarts. The file is created hidden and read-only, so it is never overwritten while the ID stays stable. When running in Docker or on Fly.io, ensure `DATA_DIR` is a mounted/persistent volume so the ID survives container rebuilds.  

> Source code for the telemetry server: [github.com/Guliveer/twitch-miner-go-telemetry](https://github.com/Guliveer/twitch-miner-go-telemetry)

### 1.6.1. Global

| Variable                    | Description                                                                                   | Default          |
|-----------------------------|-----------------------------------------------------------------------------------------------|------------------|
| `LOG_LEVEL`                 | Log level (`DEBUG`, `INFO`, `WARN`, `ERROR`)                                                  | `INFO`           |
| `LOG_FORMAT`                | Output format: `text` (colored logfmt) or `json` (structured, Stdout and files)               | `text`           |
| `LOG_NO_TIME`               | Set to `true` to omit timestamps in console logs (avoids duplication when the platform adds timestamps, e.g. Fly.io) | `false`          |
| `SKIP_UNAUTH`               | Set to `true` to skip accounts with no valid credentials instead of prompting for device code login | `false`          |
| `NO_BANNER`                 | Set to `true` to suppress the startup banner animation                                        | `false`          |
| `NO_TRAY`                   | Set to `true` to disable the system tray icon (headless/service/container environments)       | `false`          |
| `LOG_DIR`                   | Enable file logging; directory for `.log` files named with startup timestamp. In Docker use a path under the `/data` volume (e.g. `/data/logs`) — a relative path lands in the container layer and is lost on redeploy. Files are not rotated. | _(disabled)_     |
| `PORT`                      | HTTP server port for health/analytics                                                         | `8080`           |
| `DATA_DIR`                  | Persistent data directory (cookies, state)                                                    | `.`              |
| `TWITCH_CLIENT_ID_TV`       | Twitch TV client ID (falls back to built-in default if unset; override recommended)           | built-in default |
| `TWITCH_CLIENT_ID_BROWSER`  | Twitch browser client ID (falls back to built-in default if unset; override recommended)      | built-in default |
| `TWITCH_CLIENT_VERSION`     | Twitch browser client version (falls back to built-in default if unset; override recommended) | built-in default |
| `TWITCH_CLIENT_ID_MOBILE`   | Twitch mobile web client ID (falls back to built-in default if unset)                         | built-in default |
| `TWITCH_CLIENT_ID_ANDROID`  | Twitch Android client ID (falls back to built-in default if unset)                            | built-in default |
| `TWITCH_CLIENT_ID_IOS`      | Twitch iOS client ID (falls back to built-in default if unset)                                | built-in default |
| `DASHBOARD_USER`            | Username for analytics dashboard HTTP basic auth                                              | _(disabled)_     |
| `DASHBOARD_PASSWORD_SHA256` | SHA-256 hash of the dashboard password                                                        | _(none)_         |
| `DASHBOARD_TRUSTED_PROXIES` | Comma-separated trusted proxy IPs/CIDRs allowed to supply `X-Forwarded-For`                 | _(none)_         |
| `RUN_OWNER_ACCOUNTS`        | Set to `true` to also run the maintainer's own account configs included in the repository     | `false`          |
| `DB_ENABLED`                | Set to `true` to use PostgreSQL-backed account store instead of YAML files                    | `false`          |
| `DB_DSN`                    | PostgreSQL connection string (required when `DB_ENABLED=true`)                                | _(unset)_        |
| `DB_POLL_INTERVAL`          | How often the DB Poller syncs when no `NOTIFY` is received (e.g. `30s`, `2m`)                 | `30s`            |
| `FILE_POLL_INTERVAL`        | How often the file watcher checks `configs/` for YAML changes (file mode only)                | `5s`             |
| `TELEMETRY_AGREE`           | Set to `false` to disable anonymous telemetry heartbeats (enabled by default)                 | `true`           |
| `TELEMETRY_URL`             | Override the compiled-in telemetry server URL (forks running their own server)                | _(compiled-in)_  |
| `HEARTBEAT_API_KEY`         | API key for the telemetry server heartbeat endpoint (`X-API-Key` header)                      | _(none)_         |
| `TELEMETRY_INTERVAL`        | How often to send heartbeats (e.g. `30m`, `1h`, `2h`)                                         | `10m`            |
| `COOKIE_ENCRYPTION_KEY`     | Base64-encoded 32-byte AES-256 key for encrypting cookie values at rest (optional)             | _(disabled)_     |

> **Note:** Twitch client IDs and versions have compiled-in defaults (from `internal/constants`) that are used when the corresponding environment variables are unset. These defaults may become stale as Twitch updates their clients, so it is recommended to set these environment variables explicitly.

### 1.6.2. Per-Account Authentication

| Variable                       | Description                                         |
|--------------------------------|-----------------------------------------------------|
| `TWITCH_AUTH_TOKEN_<USERNAME>` | OAuth token (fallback for headless auth)            |
| `TWITCH_PASSWORD_<USERNAME>`   | Twitch password (last-resort auth, may require 2FA) |

### 1.6.3. Notification Secrets

Notification credentials support two levels: **global** (`KEY`) and **per-account** (`KEY_<USERNAME>`). Per-account takes precedence — if set, the global value is ignored for that account. Use global variables to send all accounts' notifications to a single channel.

| Global variable       | Per-account override             | Description           |
|-----------------------|----------------------------------|-----------------------|
| `TELEGRAM_TOKEN`      | `TELEGRAM_TOKEN_<USERNAME>`      | Telegram bot token    |
| `TELEGRAM_CHAT_ID`    | `TELEGRAM_CHAT_ID_<USERNAME>`    | Telegram chat ID      |
| `DISCORD_WEBHOOK`     | `DISCORD_WEBHOOK_<USERNAME>`     | Discord webhook URL   |
| `WEBHOOK_URL`         | `WEBHOOK_URL_<USERNAME>`         | Generic webhook URL   |
| `MATRIX_HOMESERVER`   | `MATRIX_HOMESERVER_<USERNAME>`   | Matrix homeserver URL |
| `MATRIX_ROOM_ID`      | `MATRIX_ROOM_ID_<USERNAME>`      | Matrix room ID        |
| `MATRIX_ACCESS_TOKEN` | `MATRIX_ACCESS_TOKEN_<USERNAME>` | Matrix access token   |
| `PUSHOVER_TOKEN`      | `PUSHOVER_TOKEN_<USERNAME>`      | Pushover API token    |
| `PUSHOVER_USER_KEY`   | `PUSHOVER_USER_KEY_<USERNAME>`   | Pushover user key     |
| `GOTIFY_URL`          | `GOTIFY_URL_<USERNAME>`          | Gotify server URL     |
| `GOTIFY_TOKEN`        | `GOTIFY_TOKEN_<USERNAME>`        | Gotify app token      |

### 1.6.4. `.env` File Support

The project supports loading environment variables from a `.env` file at startup using [`joho/godotenv`](https://github.com/joho/godotenv). This is **optional** — if no `.env` file is present, the app runs normally using YAML configs and/or standard environment variables.

Environment variables (whether from `.env` or the system) **override** the corresponding values from YAML config files for notification secrets only. This allows you to keep sensitive tokens out of version-controlled YAML files.

**Example `.env` file:**

```dotenv
# Global
LOG_LEVEL=DEBUG
PORT=9090

# Required Twitch runtime identifiers
TWITCH_CLIENT_ID_TV=your_tv_client_id
TWITCH_CLIENT_ID_BROWSER=your_browser_client_id
TWITCH_CLIENT_VERSION=your_client_version

# Optional Twitch client identifiers for future compatibility
TWITCH_CLIENT_ID_MOBILE=your_mobile_client_id
TWITCH_CLIENT_ID_ANDROID=your_android_client_id
TWITCH_CLIENT_ID_IOS=your_ios_client_id

# Global notification secrets (shared by all accounts)
TELEGRAM_TOKEN=123456:ABC-DEF1234ghIkl-zyx57W2v1u123ew11
TELEGRAM_CHAT_ID=987654321

# Per-account override (this account uses a different chat)
# TELEGRAM_CHAT_ID_GULIVEER_=111222333
# DISCORD_WEBHOOK_GULIVEER_=https://discord.com/api/webhooks/...
```

> See [`.env.example`](.env.example) for the starter template.

#### 1.6.4.1. How To Obtain Twitch Runtime Identifiers

The safest way to obtain these values is from real Twitch client requests that you control. Do not assume older values stay valid forever.

**Browser values**

1. Open `https://www.twitch.tv` in your browser.
2. Open DevTools and go to the `Network` tab.
3. Filter for `gql`.
4. Open a request to `https://gql.twitch.tv/gql`.
5. Copy these request headers:
    - `Client-Id` -> `TWITCH_CLIENT_ID_BROWSER`
    - `Client-Version` -> `TWITCH_CLIENT_VERSION`

**TV client ID without owning a TV**

You do not need a physical television. Practical options:

1. Use an Android TV emulator and inspect Twitch app traffic with a local proxy.
2. Use an Android phone emulator and the Twitch TV/device-login flow if you already proxy mobile traffic.
3. Reuse the TV client ID from a previously working setup and only replace it when Twitch invalidates it.

For this project today, the most important runtime values are:

- `TWITCH_CLIENT_ID_TV`
- `TWITCH_CLIENT_ID_BROWSER`
- `TWITCH_CLIENT_VERSION`

The mobile and platform-specific IDs are kept for future compatibility, but the current runtime path depends primarily on the TV and browser values.

### 1.6.5. Cookie Encryption (optional)

Cookie files store authentication tokens in plaintext by default. You can optionally encrypt cookie values at rest using AES-256-GCM.

**Setup:**

```bash
# Generate an encryption key
./tools/gen-cookie-key.sh

# Add the key to your .env file
echo 'COOKIE_ENCRYPTION_KEY=<generated_key>' >> .env
```

> Both helpers are POSIX shell scripts. On Windows, generate the key with `openssl rand -base64 32` (for example in Git Bash) and add the `COOKIE_ENCRYPTION_KEY=<generated_key>` line to `.env` manually.

**Behavior:**

- **Without `COOKIE_ENCRYPTION_KEY`** — cookies are stored and loaded as plaintext (default, unchanged behavior).
- **With `COOKIE_ENCRYPTION_KEY`** — cookie values are encrypted when saved and transparently decrypted when loaded. Existing plaintext cookie files are automatically migrated to encrypted on the first save after enabling encryption.

> **Note:** The encryption key is a Base64-encoded 32-byte AES-256 key. Generate it with `./tools/gen-cookie-key.sh` or `openssl rand -base64 32`. Keep this key safe — losing it means losing access to stored cookies (you will need to re-authenticate).

## 1.7. Notifications

The miner supports multiple notification providers. Configure them in your account YAML file under the `notifications` key. Sensitive credentials (tokens, API keys) are injected via environment variables — see [Notification Secrets](#163-notification-secrets) above.

### 1.7.1. Supported Providers

| Provider | Config key | Required env vars                                                  |
|----------|------------|--------------------------------------------------------------------|
| Telegram | `telegram` | `TELEGRAM_TOKEN_*`, `TELEGRAM_CHAT_ID_*`                           |
| Discord  | `discord`  | `DISCORD_WEBHOOK_*`                                                |
| Gotify   | `gotify`   | `GOTIFY_URL_*`, `GOTIFY_TOKEN_*`                                   |
| Pushover | `pushover` | `PUSHOVER_TOKEN_*`, `PUSHOVER_USER_KEY_*`                          |
| Matrix   | `matrix`   | `MATRIX_HOMESERVER_*`, `MATRIX_ROOM_ID_*`, `MATRIX_ACCESS_TOKEN_*` |
| Webhook  | `webhook`  | `WEBHOOK_URL_*`                                                    |

> `*` = `_<USERNAME>` suffix (uppercase) or global (without suffix). Per-account takes precedence. For example, `TELEGRAM_TOKEN_GULIVEER_` overrides `TELEGRAM_TOKEN`. See the full variable list in [Notification Secrets](#163-notification-secrets).

### 1.7.2. Example: Telegram

```yaml
notifications:
  telegram:
    enabled: true
    token: "YOUR_BOT_TOKEN"
    chat_id: "YOUR_CHAT_ID"
    events:
      - "DROP_CLAIM"
      - "DROP_STATUS"
      - "STREAMER_ONLINE"
      - "STREAMER_OFFLINE"
      - "BET_WIN"
      - "BET_LOSE"
    disable_notification: false
```

> **Tip:** The `token` and `chat_id` fields in YAML are optional — if omitted, the miner reads them from `TELEGRAM_TOKEN_<USERNAME>` and `TELEGRAM_CHAT_ID_<USERNAME>` environment variables instead. This is the recommended approach for production/headless deployments.

### 1.7.3. Event Filtering

The `events` list controls which events trigger a notification for a given provider. Events are configured per notification provider in the YAML config under `notifications > {provider} > events`.

- If the `events` list is **empty or omitted**, **all** events are sent to that provider.
- If specific events are listed, **only those events** trigger notifications for that provider.

**Available events:**

| Event                   | Emoji | Description                                                                        |
|-------------------------|-------|------------------------------------------------------------------------------------|
| `STREAMER_ONLINE`       | 🟢    | Streamer goes online                                                               |
| `STREAMER_OFFLINE`      | ⚫     | Streamer goes offline                                                              |
| `GAIN_FOR_RAID`         | 💵    | Points gained from a raid                                                          |
| `GAIN_FOR_CLAIM`        | 💵    | Points gained from claiming bonus                                                  |
| `GAIN_FOR_WATCH`        | 💵    | Points gained from watching                                                        |
| `GAIN_FOR_WATCH_STREAK` | 💵    | Points gained from watch streak                                                    |
| `BET_WIN`               | 🏆    | Prediction bet won                                                                 |
| `BET_LOSE`              | 💸    | Prediction bet lost                                                                |
| `BET_REFUND`            | ↩️    | Prediction bet refunded                                                            |
| `BET_FILTERS`           | 🎰    | Prediction filtered by settings                                                    |
| `BET_GENERAL`           | 🎰    | General prediction info                                                            |
| `BET_FAILED`            | 🎰    | Prediction bet failed                                                              |
| `BET_START`             | 🎰    | Prediction started                                                                 |
| `BONUS_CLAIM`           | 💵    | Bonus claimed                                                                      |
| `MOMENT_CLAIM`          | 🎉    | Community moment claimed                                                           |
| `JOIN_RAID`             | ⚔️    | Joined a raid                                                                      |
| `DROP_CLAIM`            | 📦    | Drop claimed                                                                       |
| `DROP_CLAIM_AVAILABLE`  | 📦    | Drop available to claim (one-time notification per drop)                           |
| `DROP_STATUS`           | 📦    | Drop progress status                                                               |
| `CHAT_MENTION`          | 💬    | Mentioned in chat                                                                  |
| `GIFTED_SUB`            | 🎁    | Received a gifted sub (via IRC)                                                    |
| `MINER_STARTED`              | 🚀    | Miner started (with version info)                                                  |
| `MINER_STOPPED`              | 🛑    | Miner stopped gracefully                                                           |
| `MINER_CRASHED`              | 💥    | Miner crashed (with error details); miner auto-restarts with exponential backoff   |
| `ACCOUNT_CONFIG_RELOADED`    | 🔄    | Account config changed in DB or YAML and miner was restarted (DB mode and file mode) |
| `TEST`                       | —     | Test notification (see below)                                                      |

> **Note:** Emojis are prepended to log messages and notifications automatically. The emoji mappings are defined in [`eventEmoji`](internal/logger/logger.go#L19). The event type constants are defined in [`internal/model/settings.go`](internal/model/settings.go#L7).
>
> **Note:** Lifecycle events (`MINER_STARTED`, `MINER_STOPPED`, `MINER_CRASHED`, `ACCOUNT_CONFIG_RELOADED`) are always sent immediately — they bypass notification batching entirely.
>
> **Note:** Use `--no-lifecycle-notify` flag to suppress `MINER_STARTED`, `MINER_STOPPED`, and `MINER_CRASHED` for a single run — useful when restarting the process frequently (e.g. during deploys).

**Example — send only specific events to Telegram:**

```yaml
notifications:
  telegram:
    enabled: true
    token: "..."
    chat_id: "..."
    events:
      - "GIFTED_SUB"
      - "BET_WIN"
      - "BET_LOSE"
      - "DROP_CLAIM"
```

### 1.7.4. Notification Batching

Instead of receiving a separate notification for every single event, you can enable **batching** to group events by streamer or category and deliver them as a single message at a configurable interval.

**Global defaults with per-provider overrides:**

```yaml
notifications:
  batch:
    enabled: true
    interval: 30m # flush buffered events every 30 minutes
    max_entries: 15 # max lines per message; splits into multiple if exceeded
    immediate_events: # these bypass batching (empty list = batch everything)
      - "BET_WIN"
      - "BET_LOSE"
      - "DROP_CLAIM"

  discord:
    enabled: true
    batch:
      interval: 15m # override: Discord flushes every 15 minutes
  telegram:
    enabled: true
    batch:
      enabled: false # override: Telegram sends instantly
```

**How it works:**

- Events are grouped by their notification title (e.g. `oliwer | xQc`, `oliwer | Valorant`).
- At each interval, all buffered events for a group are joined as newline-separated lines and sent as one message.
- If a single event arrives in a batch window, it is sent as a regular (unbatched) message.
- If the buffer exceeds `max_entries`, the message is split into multiple sends.
- On graceful shutdown, all pending batched events are flushed before the process exits.
- Events listed in `immediate_events` are always sent instantly, bypassing the buffer.
- If `immediate_events` is empty or omitted, **all** events are batched.
- Per-provider `batch` config overrides the global defaults. Omitted fields inherit from global.

### 1.7.5. Testing Notifications

The miner exposes a `POST /api/test-notification` endpoint on the analytics server to verify your notification setup. It sends a test message to **all** enabled notification providers, **bypassing event filters**.

```bash
curl -X POST http://localhost:8080/api/test-notification
```

> On Windows PowerShell, `curl` is an alias for `Invoke-WebRequest` and does not accept `-X`. Use `curl.exe -X POST http://localhost:8080/api/test-notification`, or `Invoke-RestMethod -Method Post -Uri http://localhost:8080/api/test-notification`.

A successful response looks like:

```json
{
  "status": "ok",
  "message": "Test notification sent to all enabled notifiers"
}
```

If some providers fail, you'll get a partial status with error details:

```json
{
  "status": "partial",
  "errors": ["telegram: 401 Unauthorized"]
}
```

> **Note:** Replace `8080` with your configured port (the `-port` flag or `PORT` env var). This endpoint is useful for verifying that tokens, chat IDs, and webhook URLs are correctly configured before relying on notifications in production.

## 1.8. Authentication

Authentication is automatic — on first run the miner walks through a priority chain until one method succeeds:

| Priority | Method                        | Description                                                                                                                                       |
|----------|-------------------------------|---------------------------------------------------------------------------------------------------------------------------------------------------|
| 1        | **Cookie file**               | Saved from a previous successful login. Reused automatically. If expired, a refresh token flow is attempted first.                                |
| 2        | **Auth token from config**    | Token set directly in the YAML config file (`auth_token` field).                                                                                  |
| 3        | **`TWITCH_AUTH_TOKEN_*` env** | Fallback — read via `os.Getenv()`.                                                                                                                |
| 4        | **`TWITCH_PASSWORD_*` env**   | Last resort — password login via `os.Getenv()`. May require 2FA.                                                                                  |
| 5        | **Device code flow**          | Interactive — displays a code in the terminal and waits for activation at [twitch.tv/activate](https://www.twitch.tv/activate). **(RECOMMENDED)** |

Once authenticated, the token is validated against the Twitch OAuth2 endpoint to confirm it belongs to the expected user (derived from the config filename). If there's a mismatch — for example, you completed the device code flow with the wrong Twitch account — the system will show a clear error like:

> `authenticated as "wrong_user" but config expects "your_username" — please log in with the correct account`

The validated token is then saved to a cookie file and reused on subsequent starts — so the device code flow is typically a one-time step.

> See [`internal/auth/auth.go`](internal/auth/auth.go) for the full authentication implementation.

> **Warning:** Password login (priority 4) may trigger Twitch's two-factor authentication (2FA) prompt, making it less reliable in fully headless environments. **Prefer `TWITCH_AUTH_TOKEN_<USERNAME>` over `TWITCH_PASSWORD_<USERNAME>` whenever possible.** Use the password method only as a last resort when you cannot obtain an OAuth token.

### 1.8.1. When to use the env vars

The `TWITCH_AUTH_TOKEN_<USERNAME>` env var is the **recommended** fallback when the interactive device code flow is impractical:

- **Headless deployments** — servers or containers without interactive terminal access (e.g., Fly.io, Docker hosts, cloud VMs)
- **Multi-account setups** — pre-seed tokens for several accounts without running the device flow for each
- **CI/CD environments** — automated pipelines where no human is present to complete the device flow

The variable name is `TWITCH_AUTH_TOKEN_` followed by the **uppercase** username with hyphens replaced by underscores. Examples:

| Username    | Env var                       |
|-------------|-------------------------------|
| `guliveer_` | `TWITCH_AUTH_TOKEN_GULIVEER_` |
| `my-user`   | `TWITCH_AUTH_TOKEN_MY_USER`   |

> **Note:** Both `TWITCH_AUTH_TOKEN_<USERNAME>` and `TWITCH_PASSWORD_<USERNAME>` are read directly in the auth flow (`os.Getenv()`), not through the config layer or `applyEnvOverrides()`.

## 1.9. Docker

The `docker run` commands below pass `--env-file .env`, so create that file from the template first — Docker fails if it is missing:

```bash
cp .env.example .env
```

```bat
REM Windows (Command Prompt)
copy .env.example .env
```

```bash
# Build
docker build -t twitch-miner-go .

# Run (DATA_DIR is required to persist cookies across container restarts)
docker run -d \
  -p 8080:8080 \
  -v miner_data:/data \
  -v $(pwd)/configs:/configs:ro \
  -e DATA_DIR=/data \
  --env-file .env \
  twitch-miner-go

# Run with auth token (recommended — for headless environments)
docker run -d \
  -p 8080:8080 \
  -v miner_data:/data \
  -v $(pwd)/configs:/configs:ro \
  -e DATA_DIR=/data \
  --env-file .env \
  -e TWITCH_AUTH_TOKEN_YOUR_USERNAME=your_oauth_token \
  twitch-miner-go

# Run with password (optional — last resort, may require 2FA)
docker run -d \
  -p 8080:8080 \
  -v miner_data:/data \
  -v $(pwd)/configs:/configs:ro \
  -e DATA_DIR=/data \
  --env-file .env \
  -e TWITCH_PASSWORD_YOUR_USERNAME=your_twitch_password \
  twitch-miner-go
```

> These commands are written for bash: run them as a single line on Windows, and replace `$(pwd)` with `%cd%` in Command Prompt or `${PWD}` in PowerShell. PowerShell continues a line with a backtick, not `\`.

### 1.9.1. Docker Compose

```bash
docker compose up -d
```

The included [`docker-compose.yml`](docker-compose.yml) uses the published GHCR image by default:

```text
ghcr.io/guliveer/twitch-miner-go:latest
```

Set `TWITCH_MINER_IMAGE` in `.env` if you want to pin a version or use a different registry/tag.

The compose setup mounts:

- `./configs` to `/configs` as read-only account configuration
- a named volume to `/data` for cookies and persisted session state
- `.env` for required Twitch client identifiers, dashboard auth, and account secrets

### 1.9.2. GitHub Container Registry

This repository publishes Docker images to GHCR with GitHub Actions.

- `main` pushes publish `latest` and a short SHA tag
- version tags such as `v1.2.3` publish `1.2.3` and `1.2`

Example image references:

- `ghcr.io/guliveer/twitch-miner-go:latest`
- `ghcr.io/guliveer/twitch-miner-go:1.2.3`
- `ghcr.io/guliveer/twitch-miner-go:sha-abcdef1`

## 1.10. Linux Service (systemd / OpenRC)

Run twitch-miner-go as a native Linux service with automatic restarts and boot startup. The interactive installer auto-detects the init system (systemd or OpenRC/Alpine).

```bash
# Build the binary first
./_run.sh   # Ctrl+C after build completes

# Run the installer wizard
sudo ./tools/install-service.sh install
```

The wizard will prompt for service name, paths, port, user, and optionally enable + start the service.

### 1.10.1. Managing the Service

```bash
# systemd
systemctl status twitch-miner-go
systemctl restart twitch-miner-go
journalctl -u twitch-miner-go -f     # follow logs

# OpenRC (Alpine)
rc-service twitch-miner-go status
rc-service twitch-miner-go restart
tail -f /var/log/twitch-miner-go.log  # follow logs
```

### 1.10.2. Uninstalling

```bash
sudo ./tools/install-service.sh uninstall
```

### 1.10.3. Default File Locations

| Item           | Path                             |
|----------------|----------------------------------|
| Binary         | `/usr/local/bin/twitch-miner-go` |
| Configs        | `/etc/twitch-miner-go/configs/`  |
| Environment    | `/etc/twitch-miner-go/.env`      |
| Data (cookies) | `/var/lib/twitch-miner-go/`      |

> See [DEPLOYMENT.md](DEPLOYMENT.md) for the full Linux service deployment guide.

## 1.11. Windows Service

Run twitch-miner-go as a Windows service with automatic restarts. The installer builds the binary once and the service runs it directly, so a downloaded auto-update is not overwritten when the service restarts; the `restart` command rebuilds from source when you changed code. Uses [NSSM](https://nssm.cc/) (auto-downloaded if not installed).

Double-click `tools\install-service.bat` and accept the UAC prompt — the script re-launches itself elevated. To pick a specific command, run it from Command Prompt or PowerShell (it asks for elevation the same way):

```bat
tools\install-service.bat install
```

The wizard will prompt for config directory, port, and log level.

### 1.11.1. Managing the Service

```bat
REM starts the service
tools\install-service.bat start
tools\install-service.bat stop
REM rebuilds from source, then restarts
tools\install-service.bat restart
tools\install-service.bat status
```

> Services installed by an older version of the installer run `_run.bat` and rebuild on every start. Re-run `tools\install-service.bat install` once to switch them to the direct wrapper — otherwise an auto-update is replaced by a rebuild on the next restart.

### 1.11.2. Uninstalling

```bat
tools\install-service.bat uninstall
```

> See [DEPLOYMENT.md](DEPLOYMENT.md) for the full Windows service deployment guide.

## 1.12. Deploy to Fly.io

The repo includes [`fly.toml`](fly.toml) — the Fly.io deployment config. Fly.io is a personal preference and comes pre-configured, but the miner is portable and runs on any platform that supports Go (AWS, GCP, Azure, DigitalOcean, etc.).

### 1.12.1. Setup

```bash
# 1. Copy the example account config and customize (filename = your Twitch username)
cp configs/example.yaml.example configs/your_twitch_username.yaml
#    Windows: use "copy" instead of "cp"

# 2. Install flyctl (macOS / Linux)
curl -L https://fly.io/install.sh | sh
#    Windows PowerShell:
#    iwr https://fly.io/install.ps1 -useb | iex

# 3. Login
fly auth login

# 4. Create the app (first time only)
fly launch --no-deploy

# 5. Create a volume for persistent data
fly volumes create miner_data --region fra --size 1

# 6. Set required Twitch runtime identifiers
fly secrets set TWITCH_CLIENT_ID_TV=your_tv_client_id
fly secrets set TWITCH_CLIENT_ID_BROWSER=your_browser_client_id
fly secrets set TWITCH_CLIENT_VERSION=your_client_version

# 7. (Optional) Set auth token for headless login — skips the interactive device code flow (recommended)
fly secrets set TWITCH_AUTH_TOKEN_YOUR_USERNAME=your_oauth_token

# 8. (Optional) Set password for last-resort login — less reliable than auth token, may require 2FA
fly secrets set TWITCH_PASSWORD_YOUR_USERNAME=your_twitch_password

# 9. Set notification secrets (replace YOUR_USERNAME with your Twitch username in uppercase)
fly secrets set TELEGRAM_TOKEN_YOUR_USERNAME=your_bot_token
fly secrets set TELEGRAM_CHAT_ID_YOUR_USERNAME=your_chat_id
```

### 1.12.2. CI/CD Auto-Deploy

Pushes to `main` are automatically deployed via the [CI workflow](.github/workflows/ci.yml) after build and version bump succeed. This requires a `FLY_API_TOKEN` GitHub secret:

```bash
# 1. Generate a deploy token scoped to your app
flyctl tokens create deploy -a twitch-miner-go

# 2. Set it as a GitHub repo secret
gh secret set FLY_API_TOKEN --repo <owner>/<repo>
# (paste the token when prompted)
```

> If `FLY_API_TOKEN` is not set, the deployment step is **skipped gracefully** — build and version bump still run normally.

### 1.12.3. Manual Deploy

```bash
fly deploy

# View logs
fly logs

# Check health
curl https://your-app-name.fly.dev/health
```

### 1.12.4. Alternative Deployment

For self-hosted deployments, Docker Compose is also supported — see the [Docker Compose](#191-docker-compose) section above and [DEPLOYMENT.md](DEPLOYMENT.md) for a comprehensive guide covering both Fly.io and Docker workflows.

## 1.13. Development

This project uses [Conventional Commits](https://www.conventionalcommits.org/) and automated versioning. See [`CONTRIBUTING.md`](.github/CONTRIBUTING.md) for the full commit convention, git hooks setup, and versioning workflow.

The landing page in [`docs/`](docs/) is published to GitHub Pages by the
[`Pages`](.github/workflows/pages.yml) workflow on every push to `main` that
touches that directory.

## 1.14. Auto-Update

On startup, the miner automatically checks for new releases in the background. If a newer version is available, a notification is printed to the terminal. This check is non-blocking and does not affect startup time.

### 1.14.1. Automatic updates

Pass `-auto-update` to have the miner download and apply the update itself:

```bash
# macOS / Linux
./_run.sh -auto-update
```

```bat
REM Windows
_run.bat -auto-update
```

When a new release is detected:
1. The platform-specific binary is downloaded from [GitHub Releases](https://github.com/Guliveer/twitch-miner-go/releases).
2. The download is written next to the running executable and renamed into place, so the swap never crosses a filesystem boundary.
3. The process exits with code 0 — your service manager (systemd, NSSM, OpenRC) restarts it automatically with the new binary.

If the download or replacement fails (e.g. no write permission, Docker read-only filesystem), the miner continues running and prints the usual update notification instead.

> **Windows:** a running executable cannot be overwritten, so the updater renames the current binary to `twitch-miner-go.exe.old`, puts the new one in place, and removes the leftover file on the next start. The `.old` file is expected until the process has restarted.

> **systemd:** the unit written by `tools/install-service.sh` uses `Restart=always`, so the clean exit after an update restarts the service. Units installed by older versions used `Restart=on-failure` and must be reinstalled (or edited) to pick up automatic restarts after an update.

> **Running by hand:** without a service manager the miner simply exits after applying the update. Start it again to use the new version.

**To enable in a systemd unit**, add `-auto-update` to `ExecStart`:
```ini
ExecStart=/usr/local/bin/twitch-miner-go -config /etc/twitch-miner-go/configs -auto-update
```

**To enable in a Windows NSSM service**, re-run the installer or edit the service arguments in NSSM GUI to include `-auto-update`.

> **Note:** Auto-update is opt-in and disabled by default. It is not useful for Docker or Fly.io deployments where the image is the unit of update.

## 1.15. License

This project is licensed under the GNU GPL v3.0 License. See the [LICENSE](LICENSE.txt) file for details.

## 1.16. FAQ

Quick answers to the questions users ask most. A more detailed version — with
longer walk-throughs and context — lives in the
[project wiki FAQ](https://github.com/Guliveer/twitch-miner-go/wiki/FAQ).

<details>
<summary>Can I use this without installing Go?</summary>

Yes. To *run* the miner, download the release binary for your OS from GitHub
Releases. Go is only required when you build from source (`_run.sh` / `_run.bat`)
or build the standalone config editor (`tools/edit-config.sh` / `.bat`).

</details>

<details>
<summary>Do I have to log in in the terminal on first run?</summary>

That is the device-code flow — it prints a code to activate at
`twitch.tv/activate` and only needs to be done once; the token is then saved to
a cookie and reused. On headless servers (Docker, Fly.io, VPS) set
`TWITCH_AUTH_TOKEN_<USERNAME>` instead — see [Authentication](#18-authentication).

</details>

<details>
<summary>What are `configs/guliveer_.yaml` and `guliveer_2.yaml`?</summary>

Those are the repo owner's own account configs. They are **skipped by default**
and will not run on your machine unless you set `RUN_OWNER_ACCOUNTS=true`. You
can leave them or delete them.

</details>

<details>
<summary>How do I add another account?</summary>

Create a file named `configs/<your_twitch_username>.yaml`. **The filename (minus
extension) *is* the username** — no `username` field needed. The file watcher
picks up the new file and starts the miner automatically; no restart required.

</details>

<details>
<summary>I edited my YAML and nothing happened.</summary>

Hot-reload is on by default. Make sure you actually saved the file — the log
shows `config changed, restarting miner` on change. If the config is **invalid**
or the account is **disabled** (`enabled: false`), the change is skipped or the
miner is stopped with a message in the log.

</details>

<details>
<summary>How do I disable an account without deleting its config?</summary>

Set `enabled: false` in that account's YAML. The watcher stops the miner and it
won't restart; keep the file for later.

</details>

<details>
<summary>How do I open the editor without the terminal?</summary>

While the miner is running in file mode, the editor is always at
**http://localhost:8070** (localhost only; not started in DB mode). Or right-click
the **system tray icon** → *Config Editor* (hidden in DB mode). A standalone
editor also exists: `tools/edit-config.sh` / `.bat` (web on `:3000`, or `--tui`).

</details>

<details>
<summary>Why don't I see the tray icon?</summary>

Several causes: running as a Windows service (session 0 has no desktop), running
headless/in a container (Docker, Fly.io), an explicit `-no-tray` / `NO_TRAY=true`,
or — on macOS — a binary built without cgo (release binaries build on a macOS
runner, so this is automatic). See [Config Editor](#152-config-editor).

</details>

<details>
<summary>Can I change the editor port?</summary>

Yes — pass `-config-editor-port <port>` (default `8070`). The tray links use the
same port automatically. There is no environment variable for it.

</details>

<details>
<summary>What is `.instance_id` and why don't I see it in the folder?</summary>

It is an anonymous telemetry instance ID. The file is created **hidden and
read-only** (on Unix the leading dot hides it; on Windows the *Hidden* attribute
is set), so it is easy to miss in a file browser. It lives in `DATA_DIR`
(defaults to `.`). Leave it alone if you want a stable ID across restarts. You
can disable telemetry entirely with `TELEMETRY_AGREE=false`.

</details>

<details>
<summary>Does the program send my data anywhere?</summary>

Anonymous telemetry is on by default: instance ID, version, OS, architecture,
and the number of running accounts — no usernames, channel names, IPs, or tokens.
Source is public. Disable with `TELEMETRY_AGREE=false`. See [Environment Variables](#16-environment-variables).

</details>

<details>
<summary>Why do I lose my configs/accounts after a Docker restart?</summary>

Your configs (`/configs`) and data (`/data`) are volumes. Cookies, state and the
instance ID must live on a **persistent volume** (`-v miner_data:/data`), or they
vanish on rebuild. See [Docker](#19-docker) and the
[wiki FAQ](https://github.com/Guliveer/twitch-miner-go/wiki/FAQ) for details.

</details>

<details>
<summary>Why does it peak at ~80 MB RAM when the Python miner needs >250 MB?</summary>

Go is compiled and memory-efficient; the miner runs on a handful of OS threads
instead of dozens. See the [comparison table](#13-resource-comparison).

</details>

## 1.17. Advanced Guide

Everything you need to go beyond the FAQ — how the strategies, connection limits,
background loops, recovery and storage actually work under the hood. The full,
code-accurate deep-dive lives in the
[project wiki: Advanced Guide](https://github.com/Guliveer/twitch-miner-go/wiki/Advanced-Guide).

<details>
<summary>How do prediction strategies like SMART, HIGH_ODDS and MOST_VOTED decide?</summary>

`MOST_VOTED` bets the outcome with the most voters, `HIGH_ODDS` the highest
odds, `PERCENTAGE` the highest odds percentage, and `SMART_MONEY` the highest
"top predictor" points. `SMART` (the default) is a hybrid — it picks high odds
only when the field is close, otherwise it plays the crowd. An unknown strategy
string falls back to `SMART`.

</details>

<details>
<summary>What do `delay` and `delay_mode` actually control?</summary>

The bet waits `delay` seconds before being placed, and `delay_mode` decides what
is measured from: `FROM_START` (N seconds after the window starts),
`FROM_END` (N seconds before it ends, default), or `PERCENTAGE` (delay as a
fraction of the window duration).

</details>

<details>
<summary>Can I filter which predictions I bet on?</summary>

Yes — `bet` accepts filter conditions that target an outcome field (e.g.
`outcomePercentage`, `totalVotes`) with a comparison operator and threshold.
Predictions that fail the filter are skipped (`BET_FILTERS`).

</details>

<details>
<summary>How does the miner "watch" a stream?</summary>

It does not play video. It sends minute-watched events on a fixed cadence
(20 s). Each tick it selects up to `max_watch_streams` streamers (applying your
`priority` list) and sends the watch event for each — so the watch credit keeps
flowing while branches run concurrently.

</details>

<details>
<summary>How often are streamers checked for being online?</summary>

A monitor loop checks each streamer on a randomised 20–60 s interval (jittered
to avoid hammering Twitch's API on a fixed cadence).

</details>

<details>
<summary>How often are drops synced and what happens each sync?</summary>

Every 10 minutes the miner claims everything claimable from inventory first,
then pulls the drop dashboard, keeps only in-window campaigns with unclaimed
drops, cross-references inventory for progress, and pre-populates campaign IDs
for streamers with drops enabled.

</details>

<details>
<summary>What are vanished, synthetic, and duplicate drops?</summary>

A **vanished** drop is missing from inventory across 3 polls — it is flagged so
claims are not retried against a transient API glitch. A **synthetic** drop is
one a campaign advertises but never lands in inventory — it is marked so the
miner stops treating it as claimable. **Duplicate** definitions across campaigns
are deduped; Twitch marks the rest claimed server-side.

</details>

<details>
<summary>Why do some drops fail with "PRECONDITIONS_NOT_MET"?</summary>

The drop needs an external account link first (e.g. a game account connected to
Twitch). It is not a bug — claim it after linking, and the miner logs a clear
hint.

</details>

<details>
<summary>How many streams can I watch before connections split?</summary>

Each PubSub WebSocket holds up to 50 topics; the pool opens more connections up
to a maximum of 10. With two topics per streamer (channel-points +
video-playback), a single connection covers ~25 streamers and the pool handles
far more.

</details>

<details>
<summary>What keeps PubSub alive and resurrects it?</summary>

A PING is sent every 4 minutes; missing a PONG for 5+ minutes tears the dead
connection down. A server `RECONNECT` closes and reopens it. Duplicate
messages (identical identifier + timestamp) are dropped on reconnect. On
`ERR_BADAUTH` the connection refreshes its token and re-subscribes.

</details>

<details>
<summary>What happens in detail when a miner crashes?</summary>

The manager restarts it with exponential backoff — 10 s, 20 s, 40 s … capped at
5 minutes — and dispatches `MINER_CRASHED`. A clean stop (config disabled)
unwinds without restarting; `ErrSkippedUnauth` also gives up (no point retrying
headless).

</details>

<details>
<summary>Why does editing config restart only that account?</summary>

The file watcher mtime-compares each YAML and calls `RestartChanged(username)`,
stopping only the changed account's miner and starting it fresh — other accounts
keep running.

</details>

<details>
<summary>How is my cookie/token stored, and can it be encrypted?</summary>

Tokens are stored in a cookie file reused on later starts, plaintext by default.
Set `COOKIE_ENCRYPTION_KEY` (Base64 32-byte AES-256 key) to encrypt at rest with
AES-256-GCM; existing cookies migrate on the first save. Losing the key loses
access to the cookies.

</details>

<details>
<summary>What is the difference between file mode and DB mode?</summary>

File mode watches YAML files for changes. DB mode (`DB_ENABLED=true`) stores
configs in PostgreSQL, reacting via `LISTEN/NOTIFY` plus a 30 s fallback ticker,
and exposes the REST `/api/accounts` endpoints (these return `501` in file
mode).

</details>

<details>
<summary>Why is the analytics port separate from the config editor port?</summary>

`-port` (default 8080) serves the analytics dashboard — optionally behind your
own HTTP basic auth. `-config-editor-port` (default 8070) serves the embedded
editor, bound to `localhost` only, never exposed to the network.

</details>

---

The hand-held explanations live in the
[wiki](https://github.com/Guliveer/twitch-miner-go/wiki). For the internal
package map and data flow, see
[Architecture](https://github.com/Guliveer/twitch-miner-go/wiki/Architecture).
