# Local Data Directory and Privacy Security

Baili Workbench adheres to a **Local-First** architecture: all app data and Board snapshots are stored in the current user's separate data directory, and uninstalling or updating the program never overwrites or deletes user data.

## 1. User Data Directory Structure

All distribution forms across Windows, macOS and Linux (installer, portable, DMG, tar.gz) uniformly read and write `~/.bailiwork/` (on Windows, `%USERPROFILE%\.bailiwork\`):

```text
~/.bailiwork/
├── baili-work.db              # Workbench DB: settings/keys, Notes, TODO, Cultivation Ledger, check-ins, holdings, stock quotes/research records, health reminders, Favorites, Board snapshots
├── config.yaml                # Local config file (auto-generated from an embedded template on first launch)
├── process-names.zh.json      # AI-completed cache of Chinese process names
├── notes/
│   └── assets/                # Local Note Assets pasted or dragged into Notes
├── backups/                   # Exported Workbench hot-backup ZIPs and rollback copies auto-generated before restore
├── logs/
│   ├── baili-work.log         # Main runtime log
│   ├── startup.log            # Startup bootstrap log
│   └── crash.log              # Fatal error log during startup
└── .migration.json            # Auto-migration marker for legacy directory layouts
```

## 2. Configuration Load Order and Environment Variables

Workbench configuration is merged in the following order from lowest to highest priority (later values override earlier ones):

1. **Built-in program defaults**;
2. **Configuration file**: explicitly specified via `--config`, otherwise searched in order: `~/.bailiwork/config.yaml` → `./config.yaml` → `./configs/config.yaml`;
3. **Environment variables**: prefixed with `BAILI_WORK_`, with levels joined by `_` (for example `BAILI_WORK_DB_SQLITEPATH`).

Runtime preferences (Dark/Light/Auto theme, pluggable module toggles, multi-model AI configuration and encryption keys) are stored uniformly in the **Workbench DB** `settings` and `secrets` tables and can be changed in real time through the settings pages.

## 3. Privacy and Credential Security Mechanisms

- **Zero telemetry, no forced account binding**: The workbench itself has no central server; your Notes, TODOs, holdings and monitoring data are never uploaded to any third-party backend.
- **Local encryption of sensitive credentials**: AI API Keys and the **Music Credential** are encrypted with local AES-GCM before being written to the SQLite `secrets` table, and the two kinds of credentials are strictly isolated by purpose; the front-end interface never returns the Music Credential in plain text.
- **On-demand external access boundaries**: Direct requests are made only when you actively use or explicitly enable the corresponding capability:
  - **AI News**: Anonymous, read-only requests to the `aihot.news` public API;
  - **GitHub Boards**: Fetches public Boards from `trendshift.io` and opens `zread.ai` on demand;
  - **Investment Management / Stock Market**: On-demand fetching of public fund NAVs, A-share quotes, sector capital flows, 7×24 financial news and F10 financial report snapshots;
  - **Music module**: Connects to the Music Catalog Service for Playlists/lyrics and forwards audio streams locally;
  - **AI model capabilities**: Only after you enable and configure your own API Key are the corresponding model endpoints called on your instructions.
- **Backups are masked by default**: An exported hot-backup ZIP does not include the `secrets` key table by default, making sharing or cross-environment archiving safer; if you really need a machine migration with the keys included, check the include-keys option before exporting.

## 4. Common Command-Line Arguments

You can also launch the workbench with arguments or query its version information from a terminal:

```bash
bailiwork --help                 # List all subcommands and options
bailiwork --config ./my.yaml     # Specify a custom config file path
bailiwork --debug                # Enable debug mode (log level set to debug)
bailiwork version                # Print version, commit hash and build time
```
