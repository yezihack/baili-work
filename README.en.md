<h1 align="center">
  <img src="./manual/public/logo.svg" alt="Baili Workbench" width="120"><br>
  Baili Workbench · Bailiwork
</h1>

<p align="center">
  <a href="https://github.com/yezihack/baili-work/actions/workflows/verify.yml"><img src="https://github.com/yezihack/baili-work/actions/workflows/verify.yml/badge.svg" alt="Verify"></a>
  <a href="./LICENSE"><img src="https://img.shields.io/badge/license-Apache--2.0-blue" alt="License: Apache-2.0"></a>
  <img src="https://img.shields.io/badge/Go-1.26%2B-00ADD8?logo=go" alt="Go 1.26+">
  <img src="https://img.shields.io/badge/Vue-3-4FC08D?logo=vue.js" alt="Vue 3">
  <img src="https://img.shields.io/badge/Wails-v2.16-e5352b" alt="Wails v2.16">
  <img src="https://img.shields.io/badge/Windows-0078D4?logo=windows&logoColor=white" alt="Windows">
  <img src="https://img.shields.io/badge/macOS-000000?logo=apple&logoColor=white" alt="macOS">
  <img src="https://img.shields.io/badge/Linux-FCC624?logo=linux&logoColor=black" alt="Linux">
</p>

<p align="center"><b>Local-first — your data stays on your machine. One workbench for your entire digital life.</b></p>

<p align="center">
  <img src="./manual/public/images/en/home-dashboard.webp" alt="Baili Workbench home dashboard" width="1100">
</p>

🌐 **Language / 语言 / 言語**：[简体中文](./README.md) · [English](./README.en.md) · [日本語](./README.ja.md)

> Author: **Baili (yezihack)** · Homepage: [7778880.xyz](https://7778880.xyz) · Email: [findhtop@163.com](mailto:findhtop@163.com) · License: [Apache-2.0](./LICENSE) (including [NOTICE](./NOTICE)) · [Disclaimer](./DISCLAIMER.md)

A local-first desktop workbench built on **Go + Wails v2 + Vue 3**: it brings **AI news, GitHub Boards, TODO / Cultivation / check-ins / Countdowns, Health Management, Notes, Investment Management and stock research, music and DLNA casting, and local system monitoring (processes / GPU / ports / traffic)** together in one place, with a global `Ctrl+K` Command Palette and one-click hot backup / startup restore. All personal data stays on your machine.

📖 **Online user manual (GitHub Pages)**: [https://yezihack.github.io/baili-work/](https://yezihack.github.io/baili-work/) (covers every module, a shortcut cheat sheet and high-resolution real-app screenshots; the workbench Status Bar, `Ctrl+K` Command Palette and "About" page all provide direct links)

---

## 1. Core Modules and Features

The left navigation supports toggling each module independently (hides its entry immediately and fully unloads its backend service on the next launch; see [ADR-0009](./docs/adr/0009-pluggable-modules.md)):

| Group | Pages and capabilities |
| --- | --- |
| **Home Dashboard** | Daily poem, today's TODOs, check-in progress, AI news brief, Now Playing Card, and whole-machine plus workbench resource usage (Working Set memory / CPU / GPU) |
| **AI News** | Latest AI news, today's AI daily, hot AI event tracking, and model / quota reset monitoring (desktop push notifications supported; connects directly to the AIHOT public API with caching) |
| **TODO and Cultivation** | Hierarchical tasks and focus timing, statistics reports, standalone habit check-ins (make-up check-ins / milestone credits), cultivation Realms / Spirit Stones / Cultivation Ledger, Reward redemption and Badge Wall |
| **Notes** | Freeform Markdown notes, Tag search, local Note Asset management (`notes/assets/`), Recycle Bin, and cross-module "Convert to Note" integration |
| **Investment Management** | Holdings management and return tracking, historical NAV snapshots, AI in-depth analysis reports, and a market-wide read-only A-share Stock Market with industry graph (Stock Market / Watchlist) |
| **Health Management** | Multi-task scheduling for sedentary / hydration / eye-care and custom reminders (interval cycles / daily fixed times), staggered multiple alarms to prevent chained breaks, forced multi-monitor screen lock and global keyboard interception, lock-screen media handling, 3 built-in chimes and custom audio, smart idle-detection reset, and last-7-day break statistics |
| **Music Module** | Music discovery, player page (Word Lyrics), Playlists, search, Liked Tracks, persistent bottom Player Bar, Playback Resume across restarts, and LAN DLNA casting |
| **GitHub Boards** | TrendShift's six Boards (daily / weekly / monthly / yearly / live mentions / GitHub trending) + Repo Atlas + repo Favorites; built-in Go collector, multi-model AI Chinese interpretations and historical ranking context |
| **System Tools** | Process monitoring (AI Chinese software-name annotation), port usage, GPU monitoring and hardware specs |
| **System Management** | Basic settings (multi-model AI candidates and rate-limit failover, module toggling, automatic sunrise/sunset theme switching, AI news notifications, workbench hot backup and restore), About |

Global interaction highlights:

- **`Ctrl+K` global Command Palette**: jump between pages, create a Note / quick TODO, and search across Notes / TODOs / Favorites / AI News.
- **Cross-module integration**: AI News and GitHub Boards support one-click "Convert to Note / Convert to TODO" with automatic navigation to the target.
- **Hot backup and safe restore**: uses SQLite `VACUUM INTO` to hot-export a complete ZIP (workbench DB + `config.yaml` + `notes/assets/`); restore uses a startup staging-and-replace mechanism and keeps a safe rollback copy.

---

## 2. Tech Stack

The desktop side is **Go + Wails v2** (`github.com/wailsapp/wails/v2` v2.16); CLI / config / logging use `spf13/cobra`, `spf13/viper` and `rs/zerolog`, and the local store is pure-Go, CGO-free `modernc.org/sqlite` (with `samber/lo`). The frontend is **Vue 3** (`<script setup lang="ts">`) + Pinia + Vite, with Element Plus (registered on demand in `src/plugins/element-plus.ts`), TailwindCSS and ECharts for UI and visualization.

---

## 3. Quick Start

### Prerequisites

- **Go 1.26+** (matching `go 1.26.0` in `go.mod`)
- **Node.js 18+** (CI uses Node 22)
- **Wails CLI v2.16.0** (must match `go.mod` exactly):
  ```bash
  go install github.com/wailsapp/wails/v2/cmd/wails@v2.16.0
  ```
- **Platform system dependencies**:
  - **Windows**: WebView2 Runtime (included with Windows 11)
  - **macOS**: Xcode Command Line Tools (`xcode-select --install`); supports Apple Silicon (`arm64`) and Intel (`amd64`)
  - **Linux**: GTK3 and WebKit2GTK 4.1 development libraries (Ubuntu 24.04 / Debian: `sudo apt install pkg-config build-essential libgtk-3-dev libwebkit2gtk-4.1-dev`); build with `-tags webkit2_41`

### Development and Build

```bash
# Development mode (hot reload; on Windows you can also double-click dev.cmd)
wails dev

# Build the production app (on Windows you can double-click build.cmd)
# Windows / macOS:
wails build
# macOS: specify the Apple Silicon / Intel architecture:
wails build -platform darwin/arm64
CGO_CFLAGS="-arch x86_64" CGO_LDFLAGS="-arch x86_64" wails build -platform darwin/amd64
# Linux (WebKit2GTK 4.1):
wails build -tags webkit2_41

# Full local self-check (convention gates + go vet/test + vue-tsc + vitest + vite build)
./scripts/check.ps1
```

### Frontend-Only Build and Browser Preview

```bash
cd frontend
npm install
npm run build      # output goes to ../internal/web/dist for Go embed
npm run dev        # pure browser preview mode (automatically enables api/preview-*.ts fallback data)
```

> The frontend Vite `outDir` points to `../internal/web/dist` because `go:embed` does not support `..` paths.

### Online Manual

The manual source lives in `manual/` (VitePress) and is auto-deployed to GitHub Pages by [pages.yml](./.github/workflows/pages.yml) on every push to `main`.

### Packaging and Release

Official packaging is automated with GitHub Actions ([.github/workflows/build.yml](./.github/workflows/build.yml)), covering **Windows / macOS / Linux × two architectures (6 targets, 10 artifacts in total)**:

| Platform | Architecture | Artifacts |
| --- | --- | --- |
| **Windows** | `amd64` (x64) / `arm64` | Inno Setup installer `bailiwork-windows-<arch>-Setup.exe` + portable archive `bailiwork-windows-<arch>.zip` |
| **macOS** | `arm64` (Apple Silicon M series) / `amd64` (Intel) | disk image `bailiwork-macos-<arch>.dmg` + app bundle `bailiwork-macos-<arch>.zip` |
| **Linux** | `amd64` (x86_64) / `arm64` (aarch64) | archive `bailiwork-linux-<arch>.tar.gz` (executable, `bailiwork.desktop` and icons) |

- **Tag-based release**: `git tag v1.1.0 && git push origin v1.1.0` automatically builds all 6 targets and creates a GitHub Release with all 10 assets uploaded.
- **Automatic updates**: enabled by default; checks GitHub for the latest stable release ~10s after launch and every 6 hours. After confirmation it downloads, verifies with the release's `SHA256SUMS.txt`, installs for the current platform, and restarts. The check can be disabled under General Settings → Workspace & UI.
- **macOS first-launch prompt**: if Gatekeeper blocks the unsigned and unnotarized app, run `xattr -cr /Applications/bailiwork.app` once in Terminal, or right-click and choose "Open".
- **Linux runtime dependencies**: requires system-installed `libgtk-3` and `libwebkit2gtk-4.1` (Ubuntu/Debian: `sudo apt install libwebkit2gtk-4.1-0`).
- **Generate a Windows installer locally**: run `dev.cmd build installer` (or `make package`); requires Inno Setup 6 (`iscc`), with the script located at `build/installer.iss`. Each build output directory also gets a `SHA256SUMS.txt` (`build/bin/` for the app, `build/Output/` for the installer).
- **Data directory**: every distribution format on all three platforms reads and writes `~/.bailiwork/` (on Windows, `%USERPROFILE%\.bailiwork\`); user data is preserved on uninstall.

### Command-Line Arguments

```bash
bailiwork --help                 # show available commands
bailiwork --config ./my.yaml     # specify a config file
bailiwork --debug                # debug mode (log level lowered to debug)
bailiwork version                # print version information
```

---

## 4. Interface Structure and Shortcuts

```text
┌──────────────────┬──────────────────────────────────────────────────────────────────────────────┐
│                  │ TabBar  multi-tabs + right-click menu + drag-to-reorder                      │
├ AppSidebar       ┼──────────────────────────────────────────────────────────────────────────────┤
│ brand row +      │ ViewContainer  content area (<KeepAlive :max="6">)                           │
│ two-level nav +  │                                                                              │
│ focus timer card │ [Ctrl+K] CommandPalette overlay                                              │
├                  ┼──────────────────────────────────────────────────────────────────────────────┤
│                  │ PlayerBar  global bottom bar (can be hidden without stopping playback)       │
├─────────────────────────────────────────────────────────────────────────────────────────────────┤
│ AppStatusBar  current view / machine resources / player toggle / tray & quit                    │
└─────────────────────────────────────────────────────────────────────────────────────────────────┘
```

### Common Shortcuts and Tab Interactions

| Action / Shortcut | Behavior |
| --- | --- |
| `Ctrl + K` / `⌘K` | Open the global Command Palette (jump to pages, create a Note / TODO, cross-module search) |
| `Ctrl + B` / `⌘B` | Collapse / expand the left navigation sidebar (native popover submenus on hover when collapsed) |
| `Ctrl + W` / `⌘W` / middle mouse button | Close the current or a specified tab (the Dashboard is pinned and cannot be closed) |
| `Ctrl + ,` / `⌘,` | Quickly open "System Management → Settings" |
| `Ctrl + Tab` / `Ctrl + 1..9` | Switch to the previous / next tab or to a tab by index |
| Right-click a tab / drag | Close current / others / all / left / right; drag to reorder |
| State retention | `<KeepAlive :max="6">` caches the 6 most recently used views by LRU; `useTabActive` pauses polling when you switch away; unsaved drafts are protected by `stores/drafts.ts` |

---

## 5. Extension Guide

- **Adding a page**: create a component in `frontend/src/views/` → register it for lazy loading in `frontend/src/views/registry.ts` via `defineAsyncComponent` → declare a page node with the same `viewKey` in `internal/navigation/defaults.go` or the corresponding module's `Nodes()` (if adding a top-level module, also register it in `internal/modules`; see [ADR-0009](./docs/adr/0009-pluggable-modules.md)). An unregistered `viewKey` falls back to `PlaceholderView` instead of a blank screen; add any newly used Element Plus components / icons to `frontend/src/plugins/element-plus.ts`.
- **Adding a Go API**: add an exported method to `*App` under `internal/app/` → run `wails generate module` to sync `frontend/wailsjs/` → call the binding from a wrapper in `frontend/src/api/`. **Do not** use `fetch` to connect directly to the local service.

---

## 6. User Data Directory and Configuration

All mutable data lives in the current user's home directory `~/.bailiwork/` (on Windows, `%USERPROFILE%\.bailiwork\`), never in the installation directory:

```text
~/.bailiwork/
├── baili-work.db              # workbench DB: settings / secrets / Notes / TODO / Cultivation / check-ins / investments / Favorites / Boards
├── config.yaml                # local config (the Settings page writes back the trendshift and db sections)
├── process-names.zh.json      # cache of Chinese process names
├── notes/assets/              # local image assets referenced by Notes
├── backups/                   # exported workbench hot backups and staging area for restore
├── logs/                      # baili-work.log / crash.log / startup.log
└── .migration.json            # marker for automatic legacy-layout migration
```

Configuration load order (later entries override earlier ones):

1. Built-in defaults;
2. Config file: explicitly specified with `--config`; otherwise searched in order at `~/.bailiwork/config.yaml` → `./config.yaml` → `./configs/config.yaml`;
3. Environment variables (prefix `BAILI_WORK_`, levels joined with `_`, for example `BAILI_WORK_DB_SQLITEPATH`).

On first launch, if `~/.bailiwork/config.yaml` is missing or empty, the app generates it from the embedded template `internal/config/config.example.yaml`. Runtime preferences such as the interface theme, module toggles, AI candidates and encryption keys are persisted uniformly in the workbench DB's `settings` / `secrets` tables.

---

## 7. GitHub Boards (TrendShift) Module

There are 8 pages under the "GitHub Boards" group in the sidebar:

- **6 periodic Boards** (all sharing `TrendListView.vue`): daily (`trend-daily`), weekly (`trend-weekly`), monthly (`trend-monthly`), yearly (`trend-yearly`), live mentions (`trend-live-mentions`) and GitHub trending (`trend-github-trending`);
- **Repo Atlas** (`trend-atlas`) and **Favorites** (`trend-favorites`).

Data pipeline: the built-in Go collector `internal/collector` scrapes TrendShift's six Boards into the workbench DB's `snapshots` table, AI interpretations go into the `repo_profiles` table, and `internal/trendshift` reads the workbench DB directly to compute historical context (`is_new`, `times_listed`, `prev_rank`, `rank_change`, `last_seen_date`).

---

## 8. Specifications and Reference Documents

Domain terminology is in [GLOSSARY.md](./GLOSSARY.md), architecture decisions in [docs/adr/](./docs/adr/), and engineering conventions in [AGENTS.md](./AGENTS.md).

## 9. References, Data Sources and Open-Source Licenses

The project's self-developed source code is open-sourced under the **[Apache License 2.0](./LICENSE)** (`Copyright 2026 Baili (yezihack)`); redistributions or derivative works must retain the **[NOTICE](./NOTICE)** attribution statement in accordance with Section 4(d) of the license. For complete third-party copyright notices, excerpts of upstream `NOTICE` files and the boundaries of interface terms, see **[THIRD_PARTY_NOTICES.md](./THIRD_PARTY_NOTICES.md)**.

### 1. Projects Referenced and Used for Inspiration

| Project | License | Notes |
| --- | --- | --- |
| [Health Reminder (Health Office Assistant)](https://github.com/kaima2022/Health-reminder) | MIT (`Copyright (c) 2025 健康办公助手项目组`) | The product ideas and interaction design of this project's Health Management module — multi-task scheduling, full-screen forced breaks, strict mode, idle-detection reset and media handling — were informed by this project. The code was independently rewritten in Go + Wails + Vue 3; no original source code or audio assets were copied. |
| [NeteaseCloudMusicApiEnhanced](https://github.com/NeteaseCloudMusicApiEnhanced/api-enhanced) | MIT | Used only as a selection reference for the music module in [ADR-0003](./docs/adr/0003-go-direct-netease-api.md); neither its code nor a Node.js runtime was introduced. |

### 2. External Data Sources and Third-Party Services

All external services below are only requested on demand from the user's local machine at runtime. This repository does not host, mirror or redistribute any third-party raw data:

| Source / Service | Corresponding Module | License and Usage Boundaries |
| --- | --- | --- |
| [AIHOT](https://aihot.news/) ([Usage Rules](https://aihot.news/terms)) | AI News, daily / weekly / monthly reports, hot events and quota resets | Follows the AIHOT Public Usage Rules (non-open-source data): **free for personal / public-welfare non-commercial use and internal organizational use**; **any external commercial product, paid service, public mirror or model training requires prior written authorization** (source attribution alone does not constitute commercial authorization). The client complies with gzip, ETag/304, Cache-Control and rate-limit rules, and preserves the original source attributions and the AIHOT specification link. |
| [TrendShift](https://trendshift.io/) ([Terms of Service](https://trendshift.io/tos)) | GitHub Boards (six Board snapshots and Repo Atlas) | Board rankings, trend analyses and curation are TrendShift's intellectual property; use is limited to low-frequency local refreshes and local storage for personal browsing and research, and **public mirroring, resale or redistribution of raw Board data is prohibited**. The copyright of each open-source repository belongs to its respective maintainers. |
| [zread.ai](https://zread.ai/) | Repo AI interpretation briefs and outbound links | Follows `robots.txt` (`use=reference, ai-train=no`); on-demand live previews only, with no local persistence and no use for model training, and full-text links to the original site are preserved. |
| [Shiquan / chinese-poetry-api](https://github.com/palemoky/chinese-poetry-api) ([poetry.palemoky.com](https://poetry.palemoky.com/)) | Dashboard "Daily Poem" card | Only low-frequency HTTP GET requests are made to the online random-poem API; its GPL-3.0 server source code is neither embedded nor linked. The underlying classical poetry data comes from [chinese-poetry](https://github.com/chinese-poetry/chinese-poetry). |
| [GitHub REST API](https://api.github.com/) | Fallback metadata when manually Favoriting a repo by URL | Complies with the GitHub Terms of Service and unauthenticated rate limits (60 requests per hour). |
| Eastmoney / Tiantian Fund / Sina Finance / Tencent Finance | Investment Management, A-share Stock Market and financial news | Public web quote and news endpoints; original data copyright belongs to the respective data providers and exchanges; **for personal viewing and research only, commercial redistribution is prohibited; the data is provided for reference only and does not constitute any investment advice**. |
| NetEase Cloud Music (via [chaunsin/netease-cloud-music](https://github.com/chaunsin/netease-cloud-music)) | Online music playback and LAN DLNA casting | The dependency library is MIT-licensed, but its author explicitly states **"for personal study only, and never for commercial or illegal purposes"**; only users logging in to their own accounts are supported for online playback, with no offline downloads and no bypassing of copyright / VIP restrictions. |
| [ipwho.is](https://ipwho.is/) / [ipapi.co](https://ipapi.co/) + the NOAA solar position algorithm | Automatic sunrise/sunset theme switching | Only coarse latitude/longitude is queried and cached locally, within the free-tier limits; the NOAA solar position formula is in the public domain. |

### 3. Open-Source Licenses and Brand Statement

- **License boundary**: the [Apache License 2.0](./LICENSE) covers only this project's original source code and **does not apply to** the third-party online data, website content, audio streams or external services described above. All Go / frontend open-source dependencies compiled into the binary are under MIT / Apache-2.0 / BSD permissive licenses (see [THIRD_PARTY_NOTICES.md](./THIRD_PARTY_NOTICES.md)).
- **Trademarks and personal IP protection**: under Section 6 of Apache-2.0, the names "Baili", "Baili Workbench" and "Bailiwork" and the original icons are owned by the author **Baili (yezihack)**. Modified redistributions must retain [NOTICE](./NOTICE) and must not be released or promoted in the name of the official project.

---

## 10. Disclaimer

For the full terms, please read **[DISCLAIMER.md](./DISCLAIMER.md)** (the complete text is also available offline at any time on the "System Management → About" page inside the app). Using this software means you understand and agree to the following core principles:

1. **Provided "AS IS"**: this software is free, open source and provided "AS IS", without any express or implied warranty; any direct or indirect loss arising from the use of or inability to use this software is the sole responsibility of the user.
2. **Third-party interfaces and non-commercial boundaries**: the open-source license does not constitute commercial authorization for third-party data interfaces. The integrated AIHOT, TrendShift, financial quote and NetEase Cloud Music services are all governed by their own terms; if you intend to use them commercially or redistribute them publicly, first obtain written authorization from the corresponding service provider or remove the relevant modules.
3. **No investment or medical advice**: stock / fund quotes, technical indicators and AI research analysis may be delayed or inaccurate and **absolutely do not constitute any investment advice**; Health Management reminders are daily aids only and **do not constitute any medical diagnosis or treatment advice**.
4. **Risks of high-privilege system operations**: Health Management's strict screen lock (the global keyboard hook `WH_KEYBOARD_LL`) and System Tools' process termination both involve system-level operations; use them carefully in non-critical workflows and confirm the consequences yourself.
5. **Local data and privacy**: all personal data, API keys and login credentials are stored only on your machine in `~/.bailiwork/`; this project does not collect or upload user data. Please protect your local machine and perform regular hot backups.
6. **Infringement feedback and contact**: if any rights holder considers a reference or interface call in this project inappropriate, please contact **[findhtop@163.com](mailto:findhtop@163.com)** or file a [GitHub Issue](https://github.com/yezihack/baili-work/issues). We will correct it or take it down as soon as possible after verification.

