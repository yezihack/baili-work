# P5 · 清理与文档

- **Type:** task
- **Status:** open
- **Blocked by:** 03, 04

## 问题 / 目标

迁移稳定后，移除过渡期的旧路径与冗余代码，更新文档。

## 待办

1. 移除 `config.yaml` 的 `ai:` 段（AI 配置已迁 SQLite）。
2. 移除 JSON 快照读取路径（DuckDB 稳定后）；`snapshotPath` 仅留作兜底/调试。
3. 更新 `README.md`、`AGENTS.md`：双库架构、构建 CGO 要求、配置项变更。
4. 更新 `internal/trendshift/service.go` 顶部注释（不再「DuckDB 会破坏跨平台」——现在接受 CGO）。

## 验收

- 全量走 DuckDB + SQLite；旧 JSON 路径代码已删或明确标注废弃。
- 文档与现状一致；`wails build` 通过。
