# Global Command Palette, Shortcuts and Cross-Module Linkage

Baili Workbench is designed for high-frequency keyboard operation, supporting instant navigation and cross-module search through the global Command Palette, and closing the loop between information gathering (AI News / GitHub Boards) and knowledge capture (Notes / TODO).

## 1. Global Command Palette (Ctrl + K)

Press <kbd>Ctrl</kbd> + <kbd>K</kbd> on any screen (<kbd>⌘</kbd> + <kbd>K</kbd> on macOS), or click the "Quick Jump / Command…" button at the top of the left Sidebar, to open the global Command Palette.

![Global Command Palette Ctrl+K cross-module search and quick actions](/images/en/command-palette.webp)
*Global Command Palette: typing a keyword matches quick actions, page entries and local workbench content such as Notes / tasks / Favorites / holdings at once*

The Command Palette integrates four capabilities:

1. **Instant page search and navigation**: Fuzzy-matches all enabled pages by Chinese name, English name and pinyin alias (subject to the module toggles), and marks already-open tabs.
2. **Cross-module local content search**: Directly queries the Workbench DB local index, simultaneously searching your **Notes, TODO tasks, repo Favorites and investment holdings**; press Enter to jump to and locate the corresponding item.
3. **Quick command entry**: Type `todo <任务名>` or `待办 <任务名>` and press Enter to silently create a TODO task without leaving the current page.
4. **High-frequency system actions**: Create a blank Note, export a Workbench hot backup (excluding secrets), switch between Dark/Light/Auto themes, control music playback and Player Bar visibility, collapse the Sidebar, or open this user manual.

::: info Chinese IME Compatibility
The Command Palette and all input fields have built-in IME composition guards, so pressing Enter while selecting Chinese pinyin candidates will not accidentally trigger execution or submission.
:::

## 2. Sidebar Collapse and Hover Icon Rail

When you need more horizontal space on a small screen or for focused reading, press <kbd>Ctrl</kbd> + <kbd>B</kbd> (<kbd>⌘</kbd> + <kbd>B</kbd> on macOS) or click the collapse button at the top of the Sidebar to collapse the navigation into a compact 56px icon rail.

![Collapsed Sidebar and native Popover submenu](/images/en/sidebar-collapsed.webp)
*Left icon rail in collapsed state: clicking any group icon expands all of that group's sub-pages in a native Popover on the right*

- When expanded, drag the right edge of the Sidebar to freely adjust its width, which is remembered automatically;
- The navigation filter box filters the menu tree instantly by keyword, and a button on the right collapses all groups with one click;
- When collapsed, the active TODO focus card automatically hides its main interface, but the countdown alert remains active, and the bottom Status Bar still shows the current task and remaining time in real time.

## 3. Silent Cross-Module Linkage

The workbench streamlines high-frequency content flows so reading and recording connect seamlessly:

- **AI News → Note / TODO**: On the "Latest" and "Hot Events" cards, click "Convert to Note" or "Convert to TODO" to silently create a structured Markdown Note (including source, time and original link) or a TODO item in the background, with a light toast in the upper-right corner offering a "View Now" button — without interrupting your reading.
- **GitHub Boards → Note / TODO**: The action area of any Board item also supports one-click "Convert to Note" or "Convert to TODO", automatically carrying over the repo's stars, language, Chinese summary and "what it solves" digest.
- **Stock Market → Holding Management / Stock Research Desk**: Clicking any stock in the Market Barometer, sector rotation, news tags or screener list opens the full-width **Stock Research Desk**; clicking "Add to Holdings" jumps to "Holding Management" and pre-fills the ticker, name and reference current price — held stocks also support two-way navigation to the Research Desk from Holding Management.

## 4. Global Shortcut Reference

| Shortcut (Windows / Linux) | Shortcut (macOS) | Description |
| --- | --- | --- |
| <kbd>Ctrl</kbd> + <kbd>K</kbd> | <kbd>⌘</kbd> + <kbd>K</kbd> | Open / close the global Command Palette |
| <kbd>Ctrl</kbd> + <kbd>B</kbd> | <kbd>⌘</kbd> + <kbd>B</kbd> | Collapse / expand the left Sidebar |
| <kbd>Ctrl</kbd> + <kbd>,</kbd> | <kbd>⌘</kbd> + <kbd>,</kbd> | Quickly open "System Management → Basic Settings" |
| <kbd>Ctrl</kbd> + <kbd>S</kbd> (Basic Settings) | <kbd>⌘</kbd> + <kbd>S</kbd> | Save all unsaved changes in Basic Settings |
| <kbd>Ctrl</kbd> + <kbd>W</kbd> | <kbd>⌘</kbd> + <kbd>W</kbd> | Close the current tab (Dashboard is pinned and cannot be closed) |
| <kbd>Ctrl</kbd> + <kbd>Tab</kbd> | <kbd>Ctrl</kbd> + <kbd>Tab</kbd> | Switch to the next open tab |
| <kbd>Ctrl</kbd> + <kbd>1</kbd> ~ <kbd>9</kbd> | <kbd>⌘</kbd> + <kbd>1</kbd> ~ <kbd>9</kbd> | Quickly switch to tab 1 ~ 9 |
| Middle-click a tab | Middle-click a tab | Quickly close a specific tab |
| Right-click a tab | Right-click a tab | Open the "Close current / others / left / right / all" menu |
| <kbd>←</kbd> / <kbd>→</kbd> (Board pages) | <kbd>←</kbd> / <kbd>→</kbd> | Step forward / back between historical Board snapshot dates |
| <kbd>←</kbd> / <kbd>→</kbd> / <kbd>t</kbd> (TODO Calendar) | <kbd>←</kbd> / <kbd>→</kbd> / <kbd>t</kbd> | Switch to previous / next month / back to today |
| <kbd>/</kbd> / <kbd>n</kbd> (TODO Tasks page) | <kbd>/</kbd> / <kbd>n</kbd> | Focus the task search box / focus the top quick-entry bar |
