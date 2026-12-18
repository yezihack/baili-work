# Installation and Quick Start

**Baili Workbench (Bailiwork)** is a cross-platform, local-first desktop workbench built with Go + Wails v2 + Vue 3. All your personal data is stored in your local user directory `~/.bailiwork/`, with no account registration and no reliance on cloud storage.

## 1. Download and Install

Go to [GitHub Releases](https://github.com/yezihack/baili-work/releases) and download the installer for your operating system and processor architecture:

| Platform | Architecture | Recommended Installer | Portable / Archive |
| --- | --- | --- | --- |
| **Windows** | x64 (`amd64`) | `bailiwork-windows-amd64-Setup.exe` | `bailiwork-windows-amd64.zip` |
| **Windows** | ARM64 (`arm64`) | `bailiwork-windows-arm64-Setup.exe` | `bailiwork-windows-arm64.zip` |
| **macOS** | Apple Silicon M1–M4 (`arm64`) | `bailiwork-macos-arm64.dmg` | `bailiwork-macos-arm64.zip` |
| **macOS** | Intel (`amd64`) | `bailiwork-macos-amd64.dmg` | `bailiwork-macos-amd64.zip` |
| **Linux** | x86_64 (`amd64`) | — | `bailiwork-linux-amd64.tar.gz` |
| **Linux** | ARM64 / aarch64 (`arm64`) | — | `bailiwork-linux-arm64.tar.gz` |

### First-Launch Notes by Platform

- **Windows**: Requires the WebView2 Runtime to be installed (included by default on Windows 11). The installer and portable version share `%USERPROFILE%\.bailiwork\`, and personal data is preserved on uninstall.
- **macOS**: Open the `.dmg` and drag `bailiwork.app` into the `Applications` folder. Because the app is not notarized and signed by Apple, the first launch may trigger a Gatekeeper prompt saying the app "cannot be verified" or "is damaged". Run the following command once in Terminal, or right-click and choose "Open":
  ```bash
  xattr -cr /Applications/bailiwork.app
  ```
- **Linux**: Before running, make sure the GTK3 and WebKit2GTK 4.1 runtime libraries are installed:
  ```bash
  # Ubuntu / Debian
  sudo apt install libgtk-3-0t64 libwebkit2gtk-4.1-0
  # Fedora
  sudo dnf install gtk3 webkit2gtk4.1
  # Arch Linux
  sudo pacman -S gtk3 webkit2gtk-4.1
  ```

## 2. Getting to Know the Workbench Interface

On first launch, the app automatically initializes `~/.bailiwork/config.yaml` and the local **Workbench DB** (`baili-work.db`), then opens the home Dashboard.

![Baili Workbench dark theme full view](/images/en/home-dashboard.webp)
*Baili Workbench dark theme overview: left Sidebar, top multi-tab bar, main content area, bottom Player Bar and global Status Bar*

The interface is divided into five persistent areas, from left to right and top to bottom:

1. **Left Sidebar**:
   - The top provides the brand mark and a collapse button (<kbd>Ctrl</kbd> + <kbd>B</kbd>);
   - Embedded at the top are the "Quick Jump / Command" entry (<kbd>Ctrl</kbd> + <kbd>K</kbd>) and a live navigation keyword filter box;
   - The middle shows a two-level business navigation tree (any module can be toggled on or off in "System Management → Basic Settings");
   - The lower area persistently shows the active **TODO Focus Timer Card** (appears automatically when a task is being timed);
   - The bottom offers a three-state **Dark / Light / Auto** theme switcher.
2. **Top Multi-Tab Bar (TabBar)**:
   - The "Dashboard" is pinned by default and cannot be closed; all other pages can be opened in multiple tabs, reordered by dragging, closed with the middle mouse button, or batch-managed via right-click;
   - The workbench has a built-in LRU view cache (keeping the 6 most recently active views), automatically pausing background polling when you switch away from a tab and protecting unsaved drafts.
3. **Main Content Area (ViewContainer)**: Hosts the currently active feature page.
4. **Bottom Player Bar (PlayerBar)**: A persistent music control bar across tabs; it can be hidden with one click in the bottom Status Bar. Hiding only collapses the interface — audio playback continues uninterrupted.
5. **Bottom Status Bar (StatusBar)**: Shows backend connection status, current view name, number of open tabs, the active focus task countdown, the **Health Reminder mini countdown**, whole-machine CPU / **Working Set** memory / GPU memory / **real-time traffic (↓/↑)** readings, music shortcuts, a **direct link to the user manual**, minimize-to-tray and exit buttons.

## 3. Dark, Light, and Automatic Sunrise/Sunset Themes

The workbench offers three theme modes; switch instantly by clicking the three-state toggle at the bottom of the left Sidebar or through the Command Palette:

- **Dark**: Neutral charcoal and graphite layers with restrained amber-gold accents, ideal for long coding sessions and night reading;
- **Light**: A high-contrast pure-white paper scheme, suited to bright daytime office environments;
- **Auto**: Automatically calculates local sunrise and sunset from your latitude and longitude, switching to Light during the day and back to Dark at night.

![Baili Workbench light theme interface](/images/en/theme-light.webp)
*Home Dashboard in light theme: a pure-white paper background with clear card boundaries and chart colors*

## 4. Recommended First-Time Setup

After installation, spend 2 minutes on the following three steps to unlock all intelligent features:

1. Go to **System Management → Basic Settings → AI Model**, enable **AI Model Integration**, enter an API Key for any OpenAI-compatible / Anthropic / Gemini model and click "Check All Now" (used for GitHub Board Chinese interpretations, process name annotation, investment **Holding Analysis Reports** and stock **Stock AI Research Records / Policy Digests**).
2. Switch to the **Modules & Interface** group, toggle the eight business modules to match your daily habits (you can hide unused modules), and adjust start-on-boot plus the bottom Status Bar / taskbar progress display items.
3. Go to **Health Management → Health Reminder / Reminder Settings** to confirm the sedentary, hydration and eye-care intervals, and enable forced breaks or chimes as needed; go to **GitHub Boards → Daily Board** and click "Update Data" to fetch the day's Board snapshot, and browse **AI News → Latest** for the day's updates.

::: tip Open the Manual Anytime
From any page in the workbench, you can reach this user manual in three ways:
- Click the **book icon (Open User Manual)** on the right side of the bottom Status Bar;
- Press <kbd>Ctrl</kbd> + <kbd>K</kbd>, type `手册` or `help`, and select **Open Workbench User Manual**;
- Go to **System Management → About** and click the **User Manual** button.
:::
