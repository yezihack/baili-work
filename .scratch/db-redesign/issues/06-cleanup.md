# P5 · 清理与文档

- **Type:** task
- **Status:** open
- **Blocked by:** 03, 04

## 问题 / 目标

迁移稳定后，移除过渡期的旧路径与冗余代码，更新文档。

## 待办

1. [ ] 移除 `config.yaml` 的 `ai:` 段（AI 配置已迁 SQLite）。（待办，不在本次清理范围）
2. [x] 移除 JSON 快照读取路径与 `snapshotPath` 配置：DuckDB 为唯一数据源，未启用 CGO 时启动即失败。
3. [x] 更新 `README.md`：双库架构、构建 CGO 要求、配置项变更（AGENTS.md 无快照遗留，无需改）。
4. [x] 更新 `internal/trendshift/service.go` 顶部注释（不再「DuckDB 会破坏跨平台」——现在接受 CGO）。

## 验收

- 全量走 DuckDB + SQLite；旧 JSON 路径代码已删或明确标注废弃。
- 文档与现状一致；`wails build` 通过。
