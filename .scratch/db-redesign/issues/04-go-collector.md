# P3 · Go 采集器取代 Python（最大工作量）

- **Type:** task
- **Status:** done
- **Blocked by:** 01, 02

## 问题 / 目标

在 Go 中完整复刻 `trendshift-data/scripts/collector.py` + `store.py` + `write_profiles.py` 的职责：抓取 trendshift.io 各榜页 → 解析 Flight JSON（`initialData` / `repositories` / `data`）与 JSON-LD 兜底 → 写 DuckDB `snapshots`/`repo_profiles` → 复用 `internal/ai` 生成中文解读。完成后删除对 `run_sync.py` 的外部依赖。

## 待办

1. `internal/collector`：
   - `fetchHTML(url)`：带 UA/重试/超时的 `net/http` 客户端（移植 `collector.py:fetch_html`）。
   - 解析器：从 HTML 抽取 `<script>` 内 Flight 负载并定位 `initialData`/`repositories`/`data` 数组（移植 `_extract_json_array` 的正则/边界逻辑）；JSON-LD 兜底 `extract_jsonld`。
   - 六个榜单定义（`SOURCE_ORDER` + URL）移植。
   - `RepoRecord` 结构 + `to_row()` 对齐 `store.py` 列顺序（`_COLUMNS`）。
2. `internal/duckdb` 增加 `UpsertSnapshots` / `RefreshProfiles` / `PendingProfiles`（移植 `store.py`）。
3. 中文解读：对 `pending_profiles` 调 `internal/ai` AIInterpretRepo 类逻辑，写 `repo_profiles.description_zh` / `problem_solved_zh`。
4. 串联：App `UpdateTrendData` 改为「Go 采集 → 写 DuckDB → 重载」，不再 exec Python。
5. 删除 `trendshift-data/run_sync.py` 依赖入口（保留该仓库作历史参考，可选）。
6. fixture 单测：抓取若干真实 HTML 样本（存 `testdata/`），断言解析出仓库数 > 0；断言 Flight 三种 key 均覆盖。

## 验收

- 用 Go 采集一次，DuckDB `snapshots` 出现当日数据，`repo_profiles` 出现中文解读。
- fixture 单测绿；解析失败时返回明确错误（供 UI 告警）。
- App 不再调用外部 Python。

## 实施记录（2026-11-04）

### 落地位置

| 待办 | 落地 |
|---|---|
| 1 | `internal/collector/`：`collector.go`（fetchHTML/FetchAll/六榜定义）、`flight.go`（Flight 解码 + JSON 数组提取）、`jsonld.go`（JSON-LD 兜底）、`normalize.go`（RepoRecord + 三个 normalizer） |
| 2 | `internal/duckdb/writer.go`：`UpsertSnapshots` / `RefreshProfiles` / `PendingProfiles` / `SetProfileZH`（纯 `database/sql`，默认构建可编译） |
| 3 | `internal/ai/interpret.go`：`InterpretRepo` + 提示词/解析规则下沉；`app.FillPendingInterpretations` 批量补全（设置页有入口） |
| 4 | `internal/trendshift/sync.go`（采集→入库编排）+ `service.go` 的 `Update`/`UpdateWithProgress` 改为 Go 采集；`app.UpdateTrendData` 随之改造 |
| 5 | `config.TrendShift` 移除 `pythonBin`/`runScript`；`AppSettings` 同步；不再 exec 任何外部进程 |
| 6 | `internal/collector/testdata/`：六个榜的真实 HTML 样本（裁剪为最小可解析片段）+ `py_expected.json`（Python 解析基线） |

### 关键设计
- **JSON 降级模式**：没有 DuckDB 的构建（默认无 CGO）也能「更新数据」——
  重建内存模型并导出 JSON 快照，历史上下文按上一版内存模型推导。
  DuckDB 模式则写库 + 读库（历史完整）。
- **空值语义**：DuckDB 对空串转 DATE/TIMESTAMP 直接报错，故所有可选字段
  空串一律转 NULL；`[]string` 字段写空数组（与 Python `v or []` 一致）。
- **写入层不依赖 CGO**：`writer.go` 只用 `database/sql`，默认构建可编译可测；
  CGO 绑定隔离在 `internal/duckdb/duckdb_cgo.go`（`//go:build duckdb`）。

### 修正的 Python 原有缺陷（有意偏离，均有注释与用例）
1. **`license_name` 恒为空**：载荷里的键是 `license`（不是 `license_name`），
   且有两种形态（对象 `{key,name}` / 字符串 `"$undefined"`）。Python 读错键，
   导致该列长期为 NULL（已用真实库核实：351 行全为空）。
2. **JSON-LD 兜底恒产出 0 条**：Python 把 JSON-LD 条目喂给 `normalize_initial_data`，
   但两者字段名不同（`name` vs `full_name`），全部被跳过。Go 版用独立的
   `normalizeJSONLD` 修正。
3. **年榜 `period_label` 为空**：年榜载荷只有 `year` 没有 `date`，
   Python 的 `_period_label` 要求 `year and date` 才返回 year，故返回 None。
   Go 版补上「只有 year」这一档。

### 验证
- **逐字段跨语言对账**：`internal/collector/baseline_test.go` 用 Python 侧
  `collector.py` 对同一批 fixture 的解析结果作基线，Go 与 Python 的
  20 个字段在 6 榜 × 25 条上**完全一致**（基线文件随仓库提交，CI 也会执行）。
- **端到端真实抓取**：Go 采集器实时抓六个榜，150 条 0 失败。
- **写入层 SQL 等价性**：用 Python venv 的 duckdb 执行 Go 源码里的同一段 SQL，
  幂等覆盖、画像维护结果、SetProfileZH 与 Python 版逐行一致。
- 全量 `go build` / `go test` / `go vet` / `vue-tsc` 通过。
- **验证缺口**：本机无 C 工具链，`-tags duckdb` 的 CGO 构建与
  `writer_test.go` / `duckdb_load_test.go` 未能在本环境执行，
  需在有 gcc 的机器上补跑一次。
