# P2 · DuckDB 接入与查询层（CGO）

- **Type:** task
- **Status:** done
- **Blocked by:** 01

## 问题 / 目标

用 Go 打开 DuckDB 文件（路径见 spec D4，配置项 `trendshift.duckdbPath`，默认 `<项目根>/trendshift.duckdb`），建表（移植 `store.py` 的 SCHEMA_SQL），并实现榜单/画像/历史比对查询。迁移期间保留 JSON 快照读取作兜底降级。

## 待办

1. `internal/duckdb`：open/connect（CGO 绑定），`initSchema()` 执行 spec 中的两张表 + 索引。
2. 查询（移植 `queries.py` 思路）：
   - 按 `(source, snapshot_date)` 取某日榜单（`List`）。
   - `DISTINCT snapshot_date` + 每榜当日是否有数据（**支撑日历**）。
   - 历史比对：同 `(repo, source)` 相邻日期 `rank` 差值 → `is_new` / `rank_change` / `prev_rank`。
   - `repo_profiles` 取 `description_zh` / `problem_solved_zh`。
3. `trendshift.Service` 增加 DuckDB 数据源：优先 DuckDB，失败/未初始化回退 JSON 快照（`snapshotPath`）。`Meta` 的历史天数等从 DuckDB 计算（或回退）。
4. 单测：用内存 DuckDB（`duckdb.connect(':memory:')`）fixture 验证建表与查询。

## 验收

- DuckDB 存在时 App 能从 DB 读榜单；DB 缺失/损坏时回退 JSON 不崩。
- 日历所需「某日是否有今日榜」查询可用。
- 单测绿。
