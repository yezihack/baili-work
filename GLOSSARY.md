# Glossary

Domain terms for this project. Populated lazily by the `/domain-modeling` skill as terms and decisions get resolved — don't pre-fill.

## Terms

### 榜单 (Board)
TrendShift 的一个榜单，由 `source` 键唯一标识（`daily` / `weekly` / `monthly` / `yearly` / `live-mentions` / `github-trending`）。每个榜单持有某快照日下的一列**仓库条目（Item）**，按名次排序。

### 仓库条目 (Item / Repo)
仓库在单个榜单上的一次出现。榜单内身份为 `repo` = `owner/name`。携带星标数、语言、英文与中文描述、中文「解决了什么」、标签、名次及历史上下文（是否新上榜、名次变化、累计上榜次数等）。

### 收藏 (Favorite)
用户对仓库的主动保存引用，**与来自哪个榜单无关**（同仓只存一条）。身份 = `repo` 名。落地在独立的 SQLite 存储（`internal/favorites`）。收藏时抓拍一份展示字段快照，保证即使该仓库日后跌出所有榜单卡片仍可渲染；可附加用户自由备注。

### 来源榜单 (Source)
收藏记录中「从哪个榜单收藏的」标记，仅作信息展示，**不参与身份**（身份只看 `repo`）。
