# Glossary

Domain terms for this project. Populated lazily by the `/domain-modeling` skill as terms and decisions get resolved — don't pre-fill.

## Terms

### 工作台库 (Workbench DB)
本工作台唯一的本地数据库，单个文件 `data/workbench.db`。全部数据都落在其中，各模块共享同一连接；不存在第二个物理库。
_Avoid_: 统一 SQLite 库、统一库、主库、榜单库

### 榜单数据 (Board Data)
工作台库内由快照（`snapshots`）与仓库画像（`repo_profiles`）构成的榜单事实与中文解读，由内部采集器写入、榜单视图直读。
_Avoid_: 榜单库、榜单数据源、分析库、DuckDB 榜单库

### 业务数据 (App Data)
工作台库内除榜单数据外的用户数据：设置与密钥、日记本、TODO、收藏。
_Avoid_: 本地数据、用户数据、业务库

### 榜单 (Board)
TrendShift 的一个榜单，由 `source` 键唯一标识（`daily` / `weekly` / `monthly` / `yearly` / `live-mentions` / `github-trending`）。每个榜单持有某快照日下的一列**仓库条目（Item）**，按名次排序。

### 仓库条目 (Item / Repo)
仓库在单个榜单上的一次出现。榜单内身份为 `repo` = `owner/name`。携带星标数、语言、英文与中文描述、中文「解决了什么」、标签、名次及历史上下文（是否新上榜、名次变化、累计上榜次数等）。

### 收藏 (Favorite)
用户对仓库的主动保存引用，**与来自哪个榜单无关**（同仓只存一条）。身份 = `repo` 名。与业务数据同落在**工作台库**（`internal/favorites` 复用共享连接）。收藏时抓拍一份展示字段快照，保证即使该仓库日后跌出所有榜单卡片仍可渲染；可附加用户自由备注。

### 来源榜单 (Source)
收藏记录中「从哪个榜单收藏的」标记，仅作信息展示，**不参与身份**（身份只看 `repo`）。

## Relationships

- 一个**工作台库**承载**榜单数据**与**业务数据**，二者共用同一连接。
- **榜单数据**由多日快照（`snapshots`）构成；每个快照按**榜单**分组，组内是一列**仓库条目**。
- 仓库画像（`repo_profiles`）按 `repo` 唯一，存放与日期无关的中文解读，供**收藏**等榜单之外的视图复用。
- 一条**收藏**引用一个 `repo`，与**来源榜单**无关。

## 已消解的歧义

- 「榜单库」曾用于指代榜单数据。去 DuckDB 后物理上只剩**工作台库**一个库，该词会让人误以为仍有独立数据库 → 停用，统一改用**榜单数据**。写入 `repo_profiles` 失败时的提示为「榜单数据不可用」，而非「榜单库不可用」。
- 「统一 SQLite 库」「统一库」「榜单数据源」曾混用 → 统一为**工作台库** / **榜单数据**。
- 「收藏」曾定义为「落地在独立的 SQLite 存储」，与代码（`NewWithDB` 复用共享连接）矛盾 → 已修正为同落在**工作台库**。
