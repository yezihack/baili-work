# GitHub Boards (TrendShift)

The **GitHub Boards** module has a built-in pure-Go collector that fetches TrendShift's six open-source Boards across different periods and persists the **Board Data** (historical snapshots and Chinese repo profiles) to the local **Workbench DB**, letting you track the real growth trends of the open-source ecosystem without repeatedly refreshing web pages.

---

## 1. Six Periodic Boards and Historical Snapshot Replay

Under "GitHub Boards" in the left navigation are six independent periodic **Board** pages, all supporting historical snapshot comparison, AI Chinese interpretations and cross-module linkage:

- **Daily Board**: The fastest-growing repos in the past 24 hours;
- **Weekly / Monthly / Yearly Boards**: Growth rankings over the past 7 days, 30 days and the year;
- **Live Mentions**: Instant discussion heat from technical communities such as Hacker News, Reddit and X;
- **GitHub Trending**: An evergreen project list built from historical listing heat.

![GitHub Daily Board view: rank changes, AI Chinese interpretations, historical snapshot stepper and Convert to Note / Favorite](/images/en/trend-daily.webp)
*GitHub Boards (Daily Board): intuitively shows stars gained in the interval, NEW / rank-change markers, AI Chinese summary and "what it solves", with historical snapshot replay by date*

### Main Interactions

- **One-click data update and automatic collection**: Click "Update Data" in the top bar to immediately trigger the built-in Go collector to fetch all six Boards with live collection progress; you can also enable delayed auto-update on startup in "Basic Settings" (once a successful update occurs on the same calendar day, no further fetch is made).
- **History calendar and snapshot stepper**:
  - Click the snapshot date at the top to open the **History Calendar**; dates with snapshot data are automatically colored and marked, and clicking any day takes you back to that day's Board;
  - Click the arrows on either side of the date or press <kbd>←</kbd> / <kbd>→</kbd> to step quickly between historical dates that have snapshots.
- **Historical context calculation**: The read layer automatically compares historical snapshots and annotates each **Repo / Item** with whether it is newly listed (`NEW`), its rank rise/fall since last time, cumulative listing count and first/last appearance dates, with a one-click "New Only" filter.
- **AI Chinese interpretations and zread.ai overview**:
  - Once an AI model is configured, you can generate Chinese descriptions and "what it solves" summaries for a single repo or in batches for repos missing them, cached in the Workbench DB;
  - Clicking the "AI Interpretation" external link on an item opens that repo's in-depth architecture guide on `zread.ai` in your system browser.
- **List / card views, starring Favorites and cross-module linkage**: Switch display density, sort by stars / stars gained / rank, search by keyword, copy the repo name with one click, star a **Favorite** (a "Favorited" stamp is applied on success) and one-click "Convert to Note / Convert to TODO".

---

## 2. Repo Atlas

"GitHub Boards → Repo Atlas" answers not "who grew fastest today" but "which open-source projects have actually accumulated in your Workbench DB". The system deduplicates across all six Boards and all historical snapshots by `owner/name`, then aggregates them into a visual constellation atlas by theme.

![GitHub Repo Atlas: interactive constellation atlas aggregated by theme with a repo list on the right](/images/en/trend-atlas.webp)
*Repo Atlas: the left visualizes all deduplicated repos as a galaxy (node size maps logarithmically to stars), while the right synchronously shows the filtered result list*

- **Deterministic galaxy layout**: Repos are grouped into thematic constellations such as **AI Agents, Models & Infrastructure, AI Coding, Multimodal Creation, Crawling & Automation, Skills & Resources, Engineering & Web, Games & Simulation**; even thousands of repos render in milliseconds, with free scroll zoom and drag exploration.
- **Theme slices and linked search**: Click a theme tag at the top to focus a single constellation; the right list and left atlas always share the same filter set.
- **Cross-Board detail drawer**: Clicking any repo node in the atlas or any item in the right list opens a cross-Board detail drawer showing that repo's historical appearances across all Boards, AI interpretation, zread summary and a direct Favorite action.

---

## 3. Repo Favorites

"GitHub Boards → Favorites" centrally manages all the open-source repos you have actively saved, focused on the knowledge-capture scenario of "why I kept it".

![GitHub repo Favorites: snapshot display, manual URL entry and free notes](/images/en/trend-favorites.webp)
*Favorites page: preserves the repo display snapshot from the time of favoriting, with filtering by Source, manual GitHub URL entry and free editing of personal notes*

- **Independent identity and failure-proof snapshots**: A **Favorite** uses the repo name `owner/name` as its sole identity, so only one entry per repo is stored; the **Source** is display-only. On favoriting, the backend automatically captures a display-field snapshot, so the card remains fully renderable even if the repo later drops off all Boards.
- **Manual favoriting by URL**: You can paste a full GitHub URL or `owner/name` (such as `openai/codex-cli`) directly; the backend automatically fetches repo metadata and, as needed, fills in the AI Chinese interpretation before adding the Favorite.
- **Free notes and search**: Every Favorite supports inline editing of personal research notes (such as selection conclusions or local test records) and quick filtering by keyword and Source.
