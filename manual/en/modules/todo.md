# TODO and the Cultivation System

The **TODO** group brings together task management, focus timing, standalone habit check-ins, monthly calendar scheduling, multi-dimensional statistical reports and a positive-reinforcement system in a cultivation context. All records are stored in the local **Workbench DB**, and each sub-page refreshes in real time through backend events.

---

## 1. Task Management: List View and Board View

"TODO → Tasks" combines **quick entry, a tree list and a priority board** into one; the same set of tasks supports two views with one-click switching, and the search keyword applies in both views.

### List View and Natural-Language Entry

![TODO task list view and natural-language quick entry bar](/images/en/todo-list.webp)
*Task list view: completion-rate ring at the top, natural-language quick entry bar, group filters, tree subtasks and a focus timer card in the lower-left corner*

- **Top status bar**: Shows the current completion-rate progress ring and key counts for to-do, in-progress, completed and Archived tasks.
- **Natural-language quick entry**: Parses structured information in real time as you type, and pressing Enter creates the task:
  - **Date recognition**: Accepts natural-language deadlines such as "today 18:00", "tomorrow", "Friday" and "next Wednesday";
  - **Tag recognition**: Use `#tagname` (for example `#Docs`, `#Release`) to tag a task and filter by **Tag**;
  - **Priority recognition**: Use `!Important` / `!Normal` / `!Minor` (or `!3` / `!2` / `!1`) to set the three-level **Priority**.
- **Tree hierarchy and cascading operations**: Split subtasks from a parent task and drag to reorder; completing or deleting a parent cascades to its descendants by rule, and you can expand the collapsed "Completed", "Failed" and "Archived (Frozen / Abandoned)" sections to restore items at any time.
- **Focus timing and in-progress card**: Click start on any in-progress task to begin timing (with a deadline, the remaining time is used automatically; otherwise it defaults to 25 minutes). Once started, a countdown and progress bar appear below the left navigation and in the bottom Status Bar; when the countdown ends, a dialog offers "Mark Complete", "Add Time" or "Mark **Failed**".

::: info Distinction: Archived vs. Failed
- **Archived**: The collective term for **Frozen** and **Abandoned** tasks; not counted toward completion and restorable at any time.
- **Failed**: An independent state for a task that started focus timing but was not finished when the planned time ran out and was judged failed by the user. The Tasks page has a separate "Failed" section, not merged into Archived.
:::

### Three-Column Priority Board View

Click the **"Board"** button in the toolbar to expand a three-column board by **Important / Normal / Minor** priority.

![TODO three-column priority board view](/images/en/todo-board.webp)
*Board view: three columns by priority, with cross-column drag to adjust priority and a "+" in the column header to pre-fill that priority in the entry bar*

- Clicking `+` in any column header pre-fills that column's priority into the top entry bar and focuses the input;
- Dragging a task card across columns changes its priority immediately;
- The board retains live search and the "Show Completed" toggle.

---

## 2. Standalone Habit Check-ins

"TODO → Check-ins" is a habit-building module **independent of TODO tasks** — a **Check-in Goal** does not reference, trigger or depend on any task, focusing solely on recording daily actions sustained over the long term.

![TODO standalone habit check-in card and annual contribution heatmap](/images/en/todo-checkin.webp)
*Check-ins page: new-goal bar at the top, goal progress cards (including streak days and Milestone Credit hints) and an annual contribution heatmap at the bottom*

- **Flexible durations**: When creating a Check-in Goal, choose a preset duration (3 days / 7 days / 1 month) or any custom number of days.
- **Daily check-in, backfill and undo**: At most one check-in per calendar day; if you forget a day, you can backfill a past date within the cycle, or undo a mistaken record (undo reverses the corresponding Spirit Stones and Cultivation through a **Reversal** ledger entry).
- **Renewal and archiving**: After a cycle ends, renew with one click to start a new round, or archive a goal you no longer track.
- **Check-in Credit and Milestone Credit**: Each valid check-in earns a base **Check-in Credit** (Spirit Stones + Cultivation); reaching 3 consecutive days, 7 consecutive days or the **Check-in Goal Halfway** (half the cycle's calendar days, rounded up), as well as full attendance for **Check-in Goal Completion** within the cycle, automatically triggers an extra **Milestone Credit**.
- **Annual contribution heatmap**: A GitHub-style calendar heatmap at the bottom of the page summarizes the daily check-in density of all goals over the past year.

---

## 3. Calendar Overview

"TODO → Calendar" uses a standard Monday-start, 6-row month view to lay out all tasks **with a deadline** by day, so you can see at a glance "what is due when, and how urgent".

![TODO Calendar overview month view](/images/en/todo-calendar.webp)
*Calendar overview: shows only tasks with deadlines, color bars indicate priority, and clicking a task block toggles its completion status directly*

- Tasks without a deadline do not appear in the month view, keeping the schedule uncluttered by long-term backlog;
- Each task block is marked on the left with its **Priority** color, and clicking the block toggles complete/incomplete with one click;
- Switch months in the toolbar, use <kbd>←</kbd> / <kbd>→</kbd> to page through months, or press <kbd>t</kbd> to jump back to today instantly.

---

## 4. Statistical Reports

"TODO → Stats" provides a fully charted personal-productivity review dashboard covering three perspectives: base KPIs, task structure and execution rhythm health.

![TODO multi-dimensional statistical reports page](/images/en/todo-stats.webp)
*Statistical reports: 6 KPI progress cards, task status ring, priority stacked bars, deadline health, pending-duration distribution, 14-day trend and completion heatmap*

- **Base KPIs**: Total tasks, completed, in-progress, completed yesterday, 7-day completion trend comparison, **Completion Streak** days and Archived count;
- **Structure breakdown**: Status donut chart, completion stacked bars by priority, deadline health (overdue / today / within 3 days / within 7 days / later / no deadline) and distribution of pending duration for unfinished tasks;
- **Rhythm and health**: A three-gauge set for completion rate, on-time delivery rate and backlog freshness, plus a "created vs. completed" dual-line chart for the last 14 days and a completion heatmap for the last 12 weeks.

---

## 5. Cultivation, Badge Wall and Reward Redemption

"TODO → Cultivation" provides restrained, auditable positive feedback for daily tasks and habit check-ins through a cultivation-growth system.

![TODO Cultivation Realm and Badge Wall](/images/en/todo-game.webp)
*Upper Cultivation page: current Realm progress ring, Spirit Stone and Cultivation balances, Completion Streak days and a switchable Badge Wall*

![TODO Cultivation reward shop, redemption records and Spirit Stone Ledger](/images/en/todo-game-rewards.webp)
*Lower Cultivation page: Spirit Stone / Cultivation rules, default and custom reward shop, pending / redeemed records and the immutable Ledger*

### Core Rules and Domain Definitions

- **Realm and Cultivation**: Completing tasks, focus timing and valid check-ins all accumulate **Cultivation** (only increasing, never decreasing except for **Reversal** corrections), which determines your growth **Realm** ladder:
  - `Qi Refining` (0) → `Foundation Establishment` (100) → `Core Formation` (400) → `Nascent Soul` (3200) → `Spirit Severing` (51200)
- **Spirit Stones and Ledger**: **Spirit Stones** are consumable currency awarded by task priority (Minor / Normal / Important give 10 / 25 / 60 Spirit Stones respectively, with an extra `×1.2` on-time bonus for on-time completion). Each task is awarded idempotently by ID for life, so repeatedly unchecking and rechecking cannot farm points. Every transaction is recorded in the immutable **Ledger**, and the balance is derived from the ledger in real time.
- **Badge Wall**: Records your milestone achievements in tasks and check-ins (such as "First Flourish", "Hard-Bone Specialist" and "Seven Days Unbroken"), with card and list views; **Badges** are independent of Spirit Stones and Realm, and earned Badges are kept permanently.
- **Reward shop and redemption**: The system ships with a default **Reward** list (you can also freely add, edit or archive custom rewards). Spending Spirit Stones to start a **Redemption** creates a "Pending" record, which you mark "Redeemed" only after actually enjoying the reward.
- **Reset progress**: "Reset Progress" in the top bar is the only entry that allows a full ledger clear — it only restarts the Spirit Stone / Cultivation ledger, redemption records, Completion Streak and check-in history and reissues starting Spirit Stones, **preserving all your TODO tasks, Check-in Goal configurations, reward shop and earned Badges**.
