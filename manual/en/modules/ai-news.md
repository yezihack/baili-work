# AI News and Quota Reset Monitoring

The **AI News** module connects directly from the Go backend to the public [AIHOT](https://aihot.news) REST API. It is anonymous and read-only, requires no API Key configuration, and has built-in gzip compression, ETag conditional caching and rate-limit degradation protection, letting you efficiently track frontline AI industry developments and quota reset notices for mainstream development tools right from your desktop.

---

## 1. Latest

"AI News → Latest" aggregates editor's picks and the full set of public AI updates, with multi-dimensional filtering and one-click knowledge capture.

![AI News latest feed and filter bar](/images/en/ainews-feed.webp)
*Latest page: supports editor's picks / all updates switching, category filtering, time window, sorting, Chinese/English switching and Convert to Note / Convert to TODO*

- **Multi-dimensional filter bar**:
  - **Mode switch**: Freely switch between "Editor's Picks" and "All Updates";
  - **Category slices**: Precise filtering by `All / Models / Products / Industry / Papers / Tutorials / Opinions`;
  - **Time and sorting**: Supports a last-24-hours / last-7-days window, and sorting by ingestion timeline or original publish time;
  - **Language and search**: Supports switching between Chinese and English summaries, plus full-text keyword search of 2–200 characters and cursor-based pagination to load more.
- **Cache status bar**: Clearly shows cache hit status, fetch time and a manual force-refresh button at the top.
- **One-click linkage**: Every news card offers **"Convert to Note"**, **"Convert to TODO"**, copy link and open original actions, making it easy to capture high-value updates inside the workbench.

---

## 2. Hot Events and Event Timelines

"AI News → Hot Events" presents the current **Top 10 AI hot events** cross-verified by multiple sources, helping you grasp the ins and outs of major industry events in the shortest time.

![AI News Top 10 hot events and right-side event timeline drawer](/images/en/ainews-hot.webp)
*Hot Events page: the left shows the Top 10 hotness ranking and covering media count; click any event to expand its timeline and AI summary on the right*

- Each hot card is labeled with its rank, number of participating sources, signal strength and representative reporting media;
- Clicking any hot item opens the **Event Timeline drawer**:
  - The top gives an **AI Event Summary** distilled from multiple sources and the latest developments;
  - The middle lists official first-party sources and summaries of multi-party media reports along a timeline;
  - The bottom provides links to related earlier events, and likewise supports one-click "Convert to Note" or "Convert to TODO" of the whole summary.

---

## 3. Periodic Briefings (Daily / Weekly / Monthly)

"AI News → Periodic Briefings" presents AIHOT Chinese/English **daily, weekly and monthly reports** in a newspaper-style reading layout, ideal for a daily morning or weekend wrap-up.

![AI News periodic briefing newspaper-style reading interface](/images/en/ainews-reports.webp)
*Periodic Briefings page: an archive list of past issues on the left and headline intro, highlights of the day, category summaries and the news feed on the right*

- One-click switching at the top between **Daily / Weekly / Monthly** reports and between Chinese and English versions;
- The left archive column automatically fetches the latest 30 daily issues or 12 weekly/monthly issues, and clicking one switches the reading view instantly;
- The right reading area is laid out as "headline intro → highlights of the day → in-depth category summaries → news list", with every item linking directly to its original source.

---

## 4. Quota Reset Monitoring

"AI News → Quota Reset" specifically tracks official quota resets and reset-card issuance events for mainstream AI coding subscription services, currently covering four platforms: **Codex, Antigravity, Claude and Grok Bot**.

![AI News quota reset monitoring panel](/images/en/ainews-resets.webp)
*Quota Reset page: switch providers to view reset events from the last 7 days or the full history, impact scope, translations of official posts and side-by-side English originals*

- **Lightweight and full switching**: By default fetches lightweight records from the last 7 days; switch to the full history when you need to check past patterns;
- **Status checks and original comparison**: Clearly shows each event's confirmation status, applicable user scope, effective time window and monitoring service health; every official post shows a Chinese translation by default and can be expanded to check the English original;
- **Background desktop notifications**: Go to **System Management → Basic Settings** to enable "AI Quota Reset Desktop Notification", customize the inspection interval (5–60 minutes) and the provider watch list, and the workbench will proactively pop up a desktop alert when a provider announces a new reset event.
