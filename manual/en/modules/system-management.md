# System Management, Backup and About

The **System Management** group is fixed at the bottom of the left navigation and cannot be hidden by module toggles (to avoid being unable to restore other modules after hiding it). It centrally hosts grouped basic settings (AI Model, Modules & Interface, Boards & Reminders, Backup & Music), plus product information and troubleshooting diagnostics.

::: tip Group Switching and Unsaved Indicator
At the top of "System Management → Basic Settings" are five group tabs: **"AI Model", "Modules & Interface", "Boards & Reminders", "Backup & Music", "All"**. After changing any item, an amber unsaved dot appears on the corresponding group tab and the persistent save bar at the bottom also indicates unsaved groups; press <kbd>Ctrl</kbd> + <kbd>S</kbd> (<kbd>⌘</kbd> + <kbd>S</kbd> on macOS) at any time to save, without scrolling to the very bottom.
:::

---

## 1. Basic Settings: AI Model

Enable **AI Model Integration** in "System Management → Basic Settings → AI Model" to power intelligent capabilities such as batch Chinese interpretations of GitHub Boards, automatic Chinese process-name completion, investment **Holding Analysis Reports** and stock **AI Research Records / Policy Digests**.

![Basic Settings AI Model group: tri-state health ring, automatic availability check and collapsible candidate model list](/images/en/settings-ai.webp)
*AI Model group: an honest tri-state health ring at the top (verified / pending / cooldown-failed), an automatic availability-check control bar, a collapsible multi-candidate list and batch completion of Chinese interpretations*

- **Honest tri-state health overview**: The ring strictly distinguishes **Verified (green)**, **Pending (gray)** and **Cooldown/Failed (amber)**; it never falsely reports full availability before a real probe has run;
- **Automatic availability check**: With "Auto Check Availability" on, about 10 seconds after app launch the backend really probes each candidate model's connectivity in the background and silently rechecks at the configured frequency (startup only / 15 min / 30 min / 60 min / 3 hours / 6 hours), automatically skipping candidates in cooldown to save free quota;
- **Highly distinguishable collapsible candidate list**: Configured models collapse by default into compact summary rows showing at a glance the priority number (`#1` primary), provider color mark, live health status and latency in milliseconds, model ID and the masked Key-tail fingerprint (to help spot the same account Key entered by mistake); click a row to expand and edit, with up/down priority adjustment, per-item "Test", one-click "Check All Now" and "Clear Cooldown";
- **Multi-protocol failover and local encryption**: Supports OpenAI-compatible (OpenAI / DeepSeek / Qwen / Zhipu / Kimi, etc.), Anthropic Claude and Google Gemini protocols; on `429` rate limits or failures, backs off for 2/4/8/16/32 minutes and automatically switches to the next candidate; all API Keys are encrypted with local AES-GCM into the **Workbench DB** `secrets` table and never written in plain text to `config.yaml`;
- **Batch completion of Chinese interpretations**: At the bottom, specify a count (1–200) to batch-generate "intro / what it solves" for GitHub Board repos in the DB that still lack Chinese interpretations.

---

## 2. Basic Settings: Modules & Interface

Switch to the **"Modules & Interface"** group to configure start-on-boot, the eight pluggable business modules, and the resource display preferences of the bottom Status Bar and Windows taskbar.

![Basic Settings Modules & Interface group: start-on-boot, eight pluggable module toggles, Status Bar and taskbar progress bar](/images/en/settings-workspace.webp)
*Modules & Interface group: one-stop management of start-on-boot, on-demand toggling of eight business modules, Status Bar display items, exit confirmation behavior and the Windows taskbar resource progress bar*

- **Start on boot**: Enabled by default, writing to the current user's login startup entry on Windows (`HKCU\...\Run`, no admin rights needed) and auto-syncing the path when the program is moved; can also be toggled quickly from the system-tray right-click menu.
- **Eight pluggable module toggles**: Independently toggle **TODO, Investment Management, Music, Notes, GitHub Boards, AI News, Health Management and System Tools**. When turned off, the left navigation and all jump entries hide immediately and open tabs close; on the next app restart, the corresponding backend services and background tasks are skipped entirely (existing data remains safely in the **Workbench DB** and can be re-enabled at any time).
- **Status Bar and taskbar customization**:
  - Freely check which live metrics to show on the right of the Status Bar: **CPU usage, physical memory (Working Set), dedicated GPU memory, real-time traffic (download/upload)** and the **"Minimize to Tray"** button;
  - **Exit behavior**: Controls whether clicking the Status Bar exit button prompts for confirmation (after checking "Remember my choice, exit directly next time" in the exit dialog, you can return here to re-enable confirmation);
  - **Windows taskbar progress bar**: Project CPU, physical memory, dedicated GPU memory or **real-time traffic** onto the Windows taskbar button progress bar and abbreviated window title (turns yellow at ≥70%, red at ≥85%); when "Real-time Traffic" is selected, you can also specify a full-scale reference bandwidth (automatic by active NIC negotiated speed, or the 100M / 300M / 500M / 1000M / 2.5G presets).

---

## 3. Basic Settings: Boards & Reminders

Switch to the **"Boards & Reminders"** group to configure unattended daily Board fetching and AI coding quota reset desktop notifications.

![Basic Settings Boards & Reminders group: GitHub Board delayed auto-update on startup and AI News quota reset desktop notification](/images/en/settings-automation.webp)
*Boards & Reminders group: configure delayed auto-update of GitHub Boards on startup with a post-fetch Chinese interpretation pass, and the product scope and inspection frequency of AI News quota reset desktop reminders*

- **GitHub Board auto-update**: Choose off or a delayed 1 / 3 / 5 / 10 / 30 minutes after startup to run one Go-native collection; on the same calendar day (including manual updates), once a successful update occurs it does not repeat; with **"Complete Chinese Interpretations Once After Fetching"** checked, a successful auto-fetch immediately fills in any missing Chinese interpretations in that Board (silently skipped if AI is off or fails, without affecting collection results).
- **AI News quota reset reminder**: When enabled, at the configured interval (5–60 minutes, 10 minutes recommended) uses ETag conditional requests to inspect the selected products (Codex / Antigravity / Claude / Grok Bot) for official reset updates, with `304` zero-body transfers protecting your access quota; a desktop notification is pushed only when a new reset announcement is found or first confirmed, and the first sync does not falsely pop historical records.

---

## 4. Basic Settings: Backup & Music

Switch to the **"Backup & Music"** group to use full hot-backup restore and music account QR login (the backup export, restore and music QR login within this group take effect immediately, without clicking the bottom save button).

![Basic Settings Backup & Music group: Workbench data hot backup/restore and music account QR management](/images/en/settings-backup.webp)
*Backup & Music group: view statistics for the Workbench DB, Note Assets and local security snapshots, one-click hot-export a ZIP backup or import, verify and stage a restore, with a music account QR login panel below*

- **Hot-export of a consistent snapshot**: Uses SQLite's native hot snapshot to package the **Workbench DB (`baili-work.db`), `config.yaml` and all Note Assets (`notes/assets/`)** into a ZIP archive with a SHA-256 manifest; by default **excludes encryption keys** — when you need a private machine migration, you can opt to export AI Keys and the **Music Credential** as well.
- **Two-step startup-time safe restore**:
  1. Click "Restore from Backup Package…" and select a ZIP; the system first verifies the manifest and SHA-256 integrity, then pops up a preview of the backup time, source version, file and Note Asset counts and key status;
  2. After you confirm staging, the system first keeps a safe snapshot of the live data under `~/.bailiwork/backups/`, then **atomically replaces it at the next app launch**, completely eliminating runtime file-lock corruption; before launch you can click "Cancel This Restore" or "Exit Now (takes effect when reopened)" at any time.
- **Music Credential management**: Scan here to authorize your NetEase Cloud Music account and obtain a **Music Credential**, check the current login status or clear an old credential with one click to log in again (the credential is encrypted with a separate purpose and strictly isolated from the AI API Key).

---

## 5. About and One-Click Diagnostics

"System Management → About" serves as the product card and troubleshooting entry, centrally presenting version environment, key file path locations and direct links.

![System Management About page: user manual entry, one-click diagnostic copy and local file path location](/images/en/about.webp)
*About page: a direct "User Manual" button, one-click copy of plain-text diagnostic information, runtime environment checks, plus local key-path copy and file-explorer location*

- **Quick entries**: The top card directly offers **"User Manual"**, **"Copy Diagnostic Information"**, the GitHub repository and issue-feedback entries;
- **Data and file locations**: Lists exact absolute paths of the application binary, **Workbench DB**, runtime logs (including `crash.log` in the same directory) and configuration file; each row supports one-click path copy or direct location in the system file manager;
- **Open-source license list**: The bottom fully lists the core open-source components the workbench depends on and their licenses.
