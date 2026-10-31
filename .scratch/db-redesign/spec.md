# Spec: 双数据库层重构（SQLite 配置/密钥库 + DuckDB 分析/榜单库）

- **Status:** draft（待评审）
- **Slug:** `db-redesign`
- **创建：** 2026-10-31
- **范围：** 用 SQLite 存储配置与（后续）日记本、密钥加密落库；用 DuckDB（Go 绑定）取代外部 Python 采集，App 直读 DuckDB。

---

## 背景与目标

当前架构：App（Go/Wails）只读 `trendshift.snapshot.json`（由 `trendshift-data` 项目的 Python 脚本 `run_sync.py` 采集 → 写 DuckDB → 导出 JSON）。配置散落在 `config.yaml`，AI 密钥明文存放；无数据库。

重构目标：

1. **配置/密钥库 = SQLite**（纯 Go 驱动 `modernc.org/sqlite`，无 CGO，保住跨平台）。仅承载 **AI 设置 + 后续日记本**；`app/trendshift/log` 等其余配置仍留 `config.yaml`。
2. **密钥加密**：API Key 等敏感字段以 **应用层 AES-GCM** 加密后落 SQLite，明文不进磁盘。
3. **分析/榜单库 = DuckDB**（Go 绑定，CGO），**彻底取代 Python 采集**：Go 自行抓取 trendshift.io、入库、App 直读 DuckDB；删除对 `trendshift-data/run_sync.py` 的依赖。
4. 顺带解决历史需求：DuckDB 的 `snapshots` 表按天存储，可直接支撑「日历看哪天有今日榜」。

---

## 决策记录（ADR）

- **D1 配置库驱动：** 选 `modernc.org/sqlite`（纯 Go、无 CGO）。理由：配置库是 App 启动必加载项，不能引入 CGO 破坏 Wails 跨平台构建。Scope = AI 设置 + 日记本。
- **D2 密钥加密方案：** 应用层 AES-GCM + **内置静态密钥**（用户选择）。明确为「混淆级、非真安全」，代码预留切换点（DPAPI / 启动主密码）。
- **D3 DuckDB 绑定：** 选官方 CGO 绑定 `github.com/duckdb/duckdb-go`（或 `marcboeker/go-duckdb`）。**隐式接受 CGO 构建**（各目标平台需 C 工具链），推翻原「避免 CGO」约定。
- **D4 DuckDB 文件路径：** 新增 `config.yaml` 配置项（见下），默认 = 当前项目根目录 `./trendshift.duckdb`。
- **D5 两库并存：** SQLite（配置/日记，无 CGO）+ DuckDB（分析/榜单，CGO），各司其职；构建需同时兼容两类依赖。

### config.yaml 新增项（D4）

```yaml
trendshift:
  # 现有字段保留 …
  snapshotPath: ""          # 仍作为 JSON 快照兜底路径
  duckdbPath: ""            # 新增：DuckDB 文件路径；为空 ⇒ 默认 <项目根>/trendshift.duckdb
```

`Config` 结构（Go）对应加 `TrendShift.DuckDBPath`，`ResolveDuckDBPath()` 解析：显式 > 环境变量 `WORKBENCH_TRENDSHIFT_DUCKDB` > 默认 `<root>/trendshift.duckdb`。

---

## 目标架构

```
┌────────────────────────── Wails 桌面应用 (Go) ──────────────────────────┐
│ UI(Vue) ──wails bind──► App 层                                         │
│   ├ internal/store    ← 纯Go SQLite(modernc)  无 CGO                    │
│   │    ├ settings 表   (AI 配置 JSON, 非密)                              │
│   │    ├ secrets  表   (apiKey 等, AES-GCM 密文)                        │
│   │    └ journal  表   (TODO 日记本)                                    │
│   ├ internal/duckdb   ← CGO DuckDB                                      │
│   │    ├ snapshots 表       (每日榜单, 按天)                             │
│   │    └ repo_profiles 表    (画像/中文解读)                             │
│   ├ internal/collector ← 取代 Python：net/http 抓 trendshift.io+解析     │
│   └ internal/ai          (已有, 复用做中文解读)                          │
└─────────────────────────────────────────────────────────────────────────┘
   不再依赖外部 Python / 不再依赖 JSON 快照文件（迁移完成后）
```

---

## 数据模型

### SQLite（`internal/store`，modernc.org/sqlite）

```sql
-- 通用 KV：存放 AI 设置（非密部分）等 JSON 串
CREATE TABLE IF NOT EXISTS settings (
    k           TEXT PRIMARY KEY,
    v           TEXT NOT NULL,
    updated_at  TIMESTAMP NOT NULL
);

-- 加密密钥存储：明文不落盘
CREATE TABLE IF NOT EXISTS secrets (
    name        TEXT PRIMARY KEY,   -- 如 "ai.apiKey"
    ciphertext  BLOB NOT NULL,
    nonce       BLOB NOT NULL,
    updated_at  TIMESTAMP NOT NULL
);

-- 后续日记本（TODO，预留 schema）
CREATE TABLE IF NOT EXISTS journal (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    title       TEXT,
    body        TEXT,
    tags        TEXT,
    created_at  TIMESTAMP NOT NULL,
    updated_at  TIMESTAMP NOT NULL
);
```

加密模块 `internal/store/crypto.go`：AES-GCM，`deriveKey()` 目前返回内置 32 字节静态密钥；预留 `Provider` 接口（Future: DPAPI / 主密码）。密钥经 HKDF/SHA-256 派生为 32 字节。

### DuckDB（`internal/duckdb`，移植自 `store.py` 的 SCHEMA_SQL）

```sql
CREATE TABLE IF NOT EXISTS snapshots (
    source            VARCHAR NOT NULL,
    snapshot_date     DATE    NOT NULL,
    rank              INTEGER NOT NULL,
    repo              VARCHAR NOT NULL,
    repo_url          VARCHAR NOT NULL,
    score             BIGINT,
    stars             BIGINT,
    forks             BIGINT,
    watchers          BIGINT,
    stars_gained      BIGINT,
    forks_gained      BIGINT,
    language          VARCHAR,
    description       VARCHAR,
    repo_created_at   TIMESTAMP,
    tags              VARCHAR[],
    period_label      VARCHAR,
    best_ranking      INTEGER,
    featured_count    INTEGER,
    contributors      INTEGER,
    license_name      VARCHAR,
    mention_platforms VARCHAR[],
    like_count        INTEGER,
    bookmark_count    INTEGER,
    trendshift_repo_id BIGINT,
    captured_at       TIMESTAMP,
    PRIMARY KEY (source, snapshot_date, repo)
);

CREATE TABLE IF NOT EXISTS repo_profiles (
    repo              VARCHAR PRIMARY KEY,
    repo_url          VARCHAR NOT NULL,
    description_zh    VARCHAR,
    problem_solved_zh VARCHAR,
    first_seen_at     DATE,
    first_seen_source VARCHAR,
    profile_updated_at DATE,
    raw_description   VARCHAR
);

CREATE INDEX IF NOT EXISTS idx_snap_repo   ON snapshots (repo);
CREATE INDEX IF NOT EXISTS idx_snap_source ON snapshots (source, snapshot_date);
```

历史比对查询（昨日名次、是否首次等）从 `queries.py` 移植为 Go（基于 `snapshots` 同 `(repo, source)` 相邻日期 `rank` 差值）。

---

## 分阶段实施（tickets）

| # | Ticket | 内容 | 阻塞 |
|---|--------|------|------|
| P0 | `issues/01-build-toolchain.md` | 引入依赖 + 改造构建/CGO | — |
| P1 | `issues/02-sqlite-config-secret.md` | SQLite 配置/密钥库（零 CGO） | P0 |
| P2 | `issues/03-duckdb-integration.md` | DuckDB 接入 + 查询层（CGO） | P0 |
| P3 | `issues/04-go-collector.md` | Go 采集器取代 Python | P1, P2 |
| P4 | `issues/05-feature-wiring.md` | 日历 + 日记本 + 股票(TODO) 衔接 | P2, P1 |
| P5 | `issues/06-cleanup.md` | 清理 config.yaml ai 段/JSON 路径 | P3, P4 |

依赖边：`P0 → {P1,P2}`；`{P1,P2} → P3`；`P2 → 日历`；`P1 → 日记`。

---

## 风险

1. **CGO 构建**（D3）：DuckDB 强制 CGO，`wails build` 跨平台需各平台 C 工具链；与「无 CGO」历史约定冲突，已接受。
2. **静态密钥 = 混淆级**（D2）：本机管理员仍可能提取明文；仅挡住「直接看配置文件」。预留切换点。
3. **采集器脆弱性**：依赖 trendshift.io 前端 Flight 负载（`initialData`/`repositories`/`data`）与 JSON-LD 兜底；对方改版即失效。用 fixture 单测 + 抓取失败告警兜住。
4. **两库并存**：构建需同时兼容 SQLite（无 CGO）与 DuckDB（CGO）。
5. **迁移兼容性**：P1/P2 期间 `config.yaml` 与 SQLite、JSON 快照与 DuckDB 并存过渡；需保证「旧数据可加载、新写入落新库」。

---

## 不做（Out of Scope，本阶段）

- 股票分析模块：仅预留 `internal/analytics` 接入点，具体实现另开。
- 日记本 UI：P4 仅建表 + 最小 CRUD API，完整 UI 后续。
- 真安全密钥方案（DPAPI/主密码）：预留接口，不在本重构实现。
