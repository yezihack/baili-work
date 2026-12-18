# Health Management and Forced Breaks

The **Health Management** group is built for developers and knowledge workers who face screens for long hours. Countdowns and scheduling are driven independently by the Go backend — even when the main window is minimized to the system tray, sedentary, hydration, eye-care and custom reminders still fire on time, and multi-monitor forced screen lock, global keyboard interception and lock-screen media control truly ensure that breaks happen.

---

## 1. Health Reminder Overview and Schedule Management

"Health Management → Health Reminder" centrally presents the current guard status, a summary of core policies, today's break statistics, all reminder task cards and the 7-day break and active-focus trends.

![Health Reminder overview: running status, today's KPIs, multi-task countdown cards and 7-day break trends](/images/en/health-overview.webp)
*Health Reminder main view: live status and quick actions at the top, policy status bar, today's KPIs and multi-task countdown cards in the middle, and 7-day break and focus trends with recent records at the bottom*

### Core Features at a Glance

- **Global run control**:
  - The top status capsule distinguishes five states in real time: "Guard Running", "Idle Paused", "System Lock Frozen", "Globally Paused" and "Lock-Screen Break";
  - Supports one-click **global pause / resume timing**, **reset all**, **try lock screen (12s)** (a safe preview of the current lock-screen visuals and policy) and **new reminder**.
- **Core policy status bar**: Confirm at a glance the current "Forced Break Mode", "Lock-Screen Media Policy", "Max Snooze Count" and "Chime Tone" without leaving the page; click "Adjust Policy →" on the right to go to Settings.
- **Dynamic alarm real-time linkage**: When 2 or more reminders are enabled, multi-alarm dynamic staggering activates automatically; task cards show a "Dynamic" indicator badge and the current delay applied, with a hover preview of the next expected stagger; the top status capsule also shows the number of linked items and avoidances made.
- **Today's KPIs**: Counts today's sedentary breaks, glasses of water, eye-care relaxations and active focus minutes, plus the cumulative break count.
- **Built-in and custom reminder schedules**:
  - Built-in sedentary, hydration and eye-care reminders cover three common guards; click "New Reminder" to add any custom reminder (such as neck/shoulder stretches, a lunch nap or a foot soak);
  - Each task supports two scheduling modes: **repeat by interval** (1–720 minutes) and **daily at a fixed time** (multiple `HH:mm` points can be configured);
  - Each task can independently configure its lock duration (5–600 seconds, with 10s / 20s / 30s / 60s quick presets), advance notice seconds, per-snooze minutes, and whether to auto-reset on idle or system lock;
  - Each task card has its own toggle, per-task pause/resume, reset, **Break Now** and edit entry (custom tasks can be deleted).
- **7-day trends and recent records**: The bottom dual-axis chart compares break counts (bars) with active focus minutes (line) over the last 7 days; the right side records recent "break completed", "reminder snoozed" and "ended early" ledger entries with durations.

---

## 2. Reminder Settings: Forced Breaks, Media Handling and Multiple Chimes

"Health Management → Reminder Settings" holds the core constraint policies and native system capabilities for health guarding; all changes take effect immediately and are persisted to the **Workbench DB**.

![Health Management reminder settings: forced break mode, lock-screen media handling, max snoozes, 3 built-in chimes and idle detection](/images/en/health-settings.webp)
*Reminder Settings page: configure forced-break full-keyboard blocking, three tiers of lock-screen media handling, max snoozes with near-task merging, 3 built-in chimes / custom audio and smart idle detection*

### Four Core Guard Policies

1. **Forced Break Mode and Full-Screen Lock**:
   - In a multi-monitor environment, overlay an eye-care lock screen pinned on top of every display simultaneously;
   - With **Forced Break Mode** enabled, the backend disables and hides the "hold 3 seconds for emergency unlock" option and enables a low-level keyboard hook (`WH_KEYBOARD_LL`) on Windows, blocking all keys — including `Alt+Tab`, `Win`, `Alt+F4`, `Ctrl+Shift+Esc`, `Esc` and every character key — during the lock countdown until it reaches zero and releases automatically;
   - You can independently control **allow snooze during forced breaks** (still limited by the max snooze count), **auto-unlock when countdown ends** (when off, you must click "Break Completed" to confirm) and a **custom lock-screen background image**.
2. **Lock-Screen Media Handling (3 tiers)**:
   - Before entering a break lock, handle playing audio/video according to the policy (strictly limited to 800ms, never delaying the lock pop-up):
     - **Do not pause media**: Keep all external players and the workbench's built-in music playing;
     - **Pause recognized videos only**: Pause only media sessions that Windows explicitly reports as video (such as web/local videos), without interrupting music;
     - **Pause all media**: Pause all playing system media sessions, local players and the workbench's built-in music.
3. **Max Snooze Count and Smart Merging**:
   - **Max Snooze Count**: Limits how many consecutive times a single task can be snoozed in one trigger cycle (0–10; `0` disables snoozing entirely; the count resets after a break is completed);
   - **Merge near tasks**: Automatically folds other tasks whose remaining time is below the merge threshold (10–600 seconds) into the current break, avoiding back-to-back lock screens right after you sit down;
   - **Advance desktop notification**: Sends a system notification the configured number of seconds before locking so you can save code and documents in advance.
4. **Chimes (3 built-in offline tones + custom audio)**:
   - Natively synthesized offline by the Go backend and played through the system audio channel, clearly audible even when minimized to the tray;
   - Three finely tuned built-in tones, each with a volume slider and instant preview:
     - **Clear Spring Chimes**: A crisp, warm major-triad chime, soothing and never harsh;
     - **Ethereal Singing Bowl**: A soft, long overtone singing bowl, ideal for closing your eyes and relaxing;
     - **Bright Dual Tone**: A clean, crisp modern two-tone strike with high recognizability;
   - You can also mount a local `.wav / .mp3 / .m4a / .ogg` custom audio file (if the file is missing or fails to play, it automatically falls back to the selected built-in tone).

### Multi-Alarm Dynamic Staggering (Dynamic Alarms)

Once **2 or more** reminders are enabled, multi-alarm dynamic staggering in the "Max Snooze, Smart Merge and Dynamic Staggering" section activates automatically (and can be turned off manually): after any break completes, the system considers the shortest cycle of active tasks, the length of this break and gaps on the timeline to compute a "safe focus interval", then automatically extends nearby alarms whose remaining time falls below that interval and spreads their landing points evenly along the timeline, eliminating "another lock screen a few minutes after a break" at the root.

- **Three tiers** (default "Smart Balance"):
  - **Compact Frequency**: Gentle avoidance with smaller per-delay steps, staying closer to the original reminder frequency;
  - **Smart Balance**: Dynamically centers staggering by active cycles, break length and gaps, balancing focus and health rhythms;
  - **Deep Focus**: Reserves a more generous interruption-free window after each break, minimizing short consecutive interruptions.
- **Real-time visibility**: The Settings page shows the current dynamic safe focus interval and number of linked items ("Standby" when fewer than 2); the Health Reminder page banner shows how many avoidances have been made, and before locking it previews which nearby alarms this break will delay.

> Daily fixed-time reminders do not participate in dynamic staggering; each task has a per-cycle delay quota to prevent endless postponement.

### Smart Idle Detection and Native System Capabilities

- **Idle auto-reset and pause**: When no keyboard/mouse input exceeds the idle threshold (1–60 minutes) or the system locks (`Win+L`), all countdowns freeze automatically; on your return, tasks checked for "Idle Reset" are reset, and a recovery banner at the top of the Health Reminder page shows how long you were away;
- **System capability readiness**: The bottom of the page detects and shows in real time the readiness of four native capabilities: `WH_KEYBOARD_LL global key lock`, `multi-monitor full-screen overlay`, `system media session pause` and `system lock freeze`.

---

## 3. Linkage with the Dashboard, Status Bar and Module Toggle

- **Home Dashboard**: When the Health Management module is enabled, the home page shows a compact "Health Guard" card for an at-a-glance view of the next reminder countdown and today's break statistics;
- **Bottom Status Bar**: A Health Reminder mini countdown capsule stays on the left; click it to go directly to the "Health Reminder" page;
- **On-demand toggle**: If you do not need health reminders for now, turn off the "Health Management" module in "System Management → Basic Settings → Modules & Interface"; the navigation and backend scheduling service are fully unloaded (local history remains safely stored in the **Workbench DB**).
