# 移除 DuckDB，榜单数据并入工作台库

榜单数据原存于独立的 DuckDB 文件（CGO 绑定），与业务数据的 SQLite 库分离；现统一改用 `modernc.org/sqlite`（纯 Go、无 CGO），全部数据落在单个 `data/baili-work.db`（**工作台库**），不再需要 C 工具链，也不再随分发附送 `duckdb.dll`。历史快照与中文解读经「DuckDB 只读导出 JSON → 纯 Go 导入」两段式迁移保住，未重新采集。

## Status

accepted

## Considered Options

- **保留 DuckDB + CGO**：官方 Windows 静态库需 gcc ≤ 15（gcc 16 移除了 `__emutls_v` 符号），动态库在 MinGW 下还需 `libduckdb.dll.a` 导入库；本机三次构建均失败，且分发必须随附约 61MB 的 DLL。
- **原生 Go 迁移工具直读旧 DuckDB**：同样被上述工具链问题卡住，且会把 CGO 依赖临时留在 `go.mod`。
- **放弃历史数据、重新采集**：会丢失 11 个快照日与 298 条已生成的 AI 中文解读（有实际模型成本），历史上下文需从零累积。
- **Python duckdb wheel 在副本上导出 JSON → 纯 Go 导入**（采纳）：绕开整个 C 工具链，旧文件只读、不修改，导入幂等可重跑，导入后项目彻底无 CGO。

## Consequences

- `VARCHAR[]` 数组列改为 JSON TEXT；`any_value` / `arg_min` 聚合改为关联子查询；`MAX/MIN(snapshot_date)` 在 SQLite 返回字符串而非 `time.Time`，读层需 `parseDateValue` 解析。这些是引擎差异带来的**刻意改写**，不是可以「顺手改回去」的写法。
- 术语「榜单库」停用（只剩一个物理库，该词会让人误以为仍有独立数据库）：物理库称**工作台库**，逻辑数据称**榜单数据**，用户可见错误提示为「榜单数据不可用」。见 `GLOSSARY.md`。
- `config` 去掉 `duckdbPath`；构建脚本、Makefile、NSIS 安装包不再检测 C 工具链或部署 `duckdb.dll`；旧 `data/trendshift.duckdb` 保留作为冷备份，不再被应用读取。
- 迁移用的 `tools/import-trend-json` 是一次性工具，验证通过后即删除，不作为长期维护的入口。
