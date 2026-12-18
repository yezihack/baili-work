# FAQ and Troubleshooting Guide

## 1. Installation and Startup

### macOS shows "Developer Cannot Be Verified" or "Damaged" on double-click?

Because the open-source release is not notarized and signed by Apple Developer, macOS Gatekeeper blocks the first open by default. After dragging `bailiwork.app` into "Applications", run the following command once in Terminal to launch normally:
```bash
xattr -cr /Applications/bailiwork.app
```
Or hold the `Control` key in Finder, right-click the app and choose "Open".

### Linux says it is missing `libwebkit2gtk-4.1` or `libgtk-3` at runtime?

Install the GTK3 and WebKit2GTK 4.1 runtime libraries for your distribution:
- **Ubuntu / Debian**: `sudo apt install libgtk-3-0t64 libwebkit2gtk-4.1-0`
- **Fedora**: `sudo dnf install gtk3 webkit2gtk4.1`
- **Arch Linux**: `sudo pacman -S gtk3 webkit2gtk-4.1`

### Will the Windows portable and installer versions conflict?

No. Both distribution forms uniformly read and write `%USERPROFILE%\.bailiwork\`, and the program has a built-in single-instance lock to prevent two processes competing for the **Workbench DB**.

---

## 2. AI Models and Rate-Limit Cooldown

### Why does one of my configured AI models show "Cooling Down"?

The workbench has built-in multi-candidate rotation and failover: when a model endpoint returns a `429` rate limit or fails consecutive tests, the system temporarily removes it from the available pool (backing off for 2/4/8/16/32 minutes) and automatically switches requests to the next candidate.
- You can go to **System Management → Basic Settings → AI Model** to see the tri-state health ring and each candidate's live status and latency;
- After changing the Key or when quota recovers, click **"Clear Cooldown"** to put all candidates back into rotation immediately; if using a free account such as OpenRouter, set "Auto Check Availability" to "Check at Startup Only" or ≥60 minutes.

### What is the difference between a single-item "AI Interpretation" and "Batch Complete Interpretations" on GitHub Boards?

- **Batch / auto-complete interpretations**: Calls your own configured LLM from the settings page to generate a Chinese summary and "what it solves", with results permanently cached in the local **Workbench DB**;
- **Single-repo "AI Interpretation" link**: Opens that project's architecture guide on `zread.ai` directly in your system browser, **without consuming your local AI API quota**.

---

## 3. Music Module and DLNA Casting

### Why do music search or Playlists prompt me to log in?

Personal Playlists, cloud sync of liked Tracks and full playback permission in the Music Catalog Service require a logged-in account's **Music Credential**. Go to **System Management → Basic Settings → Backup & Music** to find the music login panel and scan the QR code with your phone client to log in.

### Why can't I find my Xiaomi Speaker or other DLNA devices on the LAN?

Check the following in order:
1. Are your computer and speaker on the same router/subnet? (Cross-network segments or guest Wi-Fi block SSDP multicast discovery packets);
2. Is the **DLNA Casting / Local LAN Discovery** switch enabled in the Mi Home app or the speaker's settings;
3. Does the Windows Firewall allow LAN communication for `bailiwork.exe` (UDP 1900 discovery and the local random audio-forwarding port).

---

## 4. Investment Management and the Stock Market

### Why do shares get changed incorrectly after refreshing quotes following multiple regular fund purchases?

Check that holding's **Share Basis**:
- For a **lump-sum purchase**, use "NAV basis (`nav`)", which allows correcting shares when refreshing historical NAVs;
- For **regular / staged purchases**, edit the holding and enter shares via "Cost Back-Calculation (cost basis `cost`)". Once shares are locked, daily quote refreshes update only the NAV and the day's return, never rewriting your total shares.

### What is the difference between a Stock AI Research Record and a Holding Analysis Report?

- **Holding Analysis Report**: For a specific position you actually hold in "Holding Management", based on **Analysis Material** (local data audit + compressed snapshot + cross-holding concentration), focusing on personal holding P&L and risk review;
- **Stock AI Research Record**: For any public A-share instrument in the "Stock Market", supporting quick single-run and 3-step bull/bear debate modes with multi-turn follow-ups, freezing the analysis-time price and later auto-calculating "return since analysis" for verification. The two are fully independent in data structure and semantics.

---

## 5. Health Management and Forced Breaks

### What do I do if the keyboard is completely unresponsive after enabling "Forced Break Mode"?

This is expected behavior of Forced Break Mode: on Windows, the workbench uses a low-level keyboard hook (`WH_KEYBOARD_LL`) to intercept all keyboard input during the break countdown until it reaches zero and releases automatically.
- Set a reasonable lock duration for each task (15–60 seconds) and keep **"Auto-Unlock When Countdown Ends"** enabled;
- To try it out first, click **"Try Lock Screen (12s)"** in "Health Management → Health Reminder" for a safe test.

### Why is the video paused but music still playing during a lock screen?

Because you selected **"Pause Recognized Videos Only"** in "Health Management → Reminder Settings → Lock-Screen Media Handling". To pause music players and the workbench's built-in music as well, switch to **"Pause All Media"**.

---

## 6. Backup Restore and Feedback

### How do I roll back if data is abnormal after a restore?

Before performing a staged restore at startup, the workbench always fully backs up the live data being replaced to `~/.bailiwork/backups/`. You can re-import that rollback ZIP at any time in "System Management → Basic Settings → Backup & Music" to return to the pre-operation state.

### How do I efficiently report a bug?

1. Open **System Management → About** and click **"Copy Diagnostic Information"** to get a summary of the version number, build commit and runtime environment;
2. Click the folder icon next to **"Runtime Log"** to locate `baili-work.log` in File Explorer (if it involves a startup crash, also check `crash.log` in the same directory);
3. Go to [GitHub Issues](https://github.com/yezihack/baili-work/issues) and paste the diagnostic information and reproduction steps.
