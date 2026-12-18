# Home Dashboard

The **Dashboard** is the default home page of Baili Workbench (pinned in the tab bar and cannot be closed). It aggregates on a single screen the daily poem, TODO tasks, AI news updates, daily check-ins, the Now Playing Card, a Market Barometer snapshot and health guard, along with GitHub Board charts, monitored ports, GPU and local machine status.

## 1. Upper Area: Daily Workflow and Core Cards

The upper area of the Dashboard is laid out in the rhythm of "top status band → daily poem (compact classic verse) → tasks and AI news side by side → daily check-ins and Now Playing Card → Market Barometer snapshot → health guard", ensuring high-frequency tasks and AI news land in the golden area of the first screen by default. When any module is turned off via "Module Toggle" or its collector degrades, the corresponding card collapses or degrades independently, never affecting the whole page.

![Home Dashboard upper area: status band, daily poem, tasks and AI news, check-ins and Now Playing Card](/images/en/home-dashboard.webp)
*Home Dashboard upper area: an all-in-one view of the status band, compact daily poem, unfinished tasks, AI news snapshot, today's check-in progress and the Now Playing Card*

- **Top toolbar and status band**: Shows running health, a per-second live clock and lunar date, app uptime, the latest GitHub Board snapshot date and its freshness, with an "Auto Refresh" toggle and a manual "Refresh" button on the right (polling pauses automatically for 10 seconds when you leave the Dashboard tab and resumes immediately when you return).
- **Daily Poem Card**: By default shows 1–2 classic verses in compact form; click to expand the full poem, and use "Another Poem" in the upper-right corner at any time. It does not refresh with the 10-second polling.
- **First-screen dual core (TODO tasks + AI News)**:
  - **Unfinished Tasks Card**: Reads in-progress TODOs directly from the **Workbench DB**, with one-click access to the TODO Tasks page;
  - **AI News Snapshot Card**: Aggregates recent editor's-pick updates; click to go straight to the AI News module (if the "AI News" module is turned off, this slot automatically falls back to a "Tasks + Check-ins" two-column layout).
- **Daily Check-ins and Now Playing Card**:
  - **Daily Check-ins Card**: Shows today's progress for active **Check-in Goals**, with quick completion of the day's check-in from the home page;
  - **Now Playing Card**: A read-only snapshot of the **Music module** playback state, showing the current **Track**'s cover, title, artist and basic playback controls; click to open the full player page.
- **Market Barometer snapshot and Health Guard Card**: When the "Investment Management" or "Health Management" module is enabled, a compact **Market Barometer** summary (core indices, sentiment temperature and advancing/declining counts) and the **Health Guard** live countdown with today's break overview appear below as needed.

## 2. Lower Area: Data Insights and Local Machine Overview

Scroll down the Dashboard to see GitHub Board history and language distribution, monitored ports and live GPU readings, plus a summary of the local runtime environment.

![Home Dashboard lower area: four Board readings, calendar heatmap, trends and language Top10, ports and GPU status](/images/en/home-dashboard-charts.webp)
*Home Dashboard lower area: four core Board readings, a calendar heatmap of the past year, the trend of listed items over the past 30 days, the Top10 programming languages and compact port/GPU status tiles*

- **Four core readings**: Intuitively show the total number of deduplicated "Board repos" in the **Workbench DB**, "New Today" items, the count and coverage of "Chinese Interpretations", and the "snapshot span" in days with the latest snapshot date.
- **Board visualization charts**:
  - **Board Calendar Heatmap**: A full-width grid of daily listing activity over the past year;
  - **Daily Listed Items Trend**: A curve of the six Boards combined over the past 30 days, with peak days labeled automatically;
  - **Top10 Programming Languages**: A horizontal gradient bar chart comparing the most active open-source languages.
- **Runtime tiles and footer summary**: Shows the total number of monitored ports (with TCP/UDP split and process count), live GPU utilization and graphics card model; a footer line summarizes the workbench version, platform, its own PID and the number of ready local data files.
- **Global bottom Status Bar**: No matter which page you switch to, the bottom Status Bar continuously shows:
  - Left: Go backend connection status, current view name, number of open tabs, the active **TODO focus countdown** and the **Health Reminder mini countdown** (click to go directly to the corresponding page);
  - Right: whole-machine CPU, **Working Set** memory, dedicated GPU memory and **real-time download/upload traffic** (click the traffic reading to go to "Traffic Monitoring"), music play mode / queue / Player Bar visibility toggles, the **Open User Manual** button, minimize-to-system-tray and exit buttons (display items, exit confirmation behavior and the Windows taskbar progress indicator can be customized in "Basic Settings → Modules & Interface").
