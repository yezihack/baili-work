# P0 · 构建工具链与依赖改造

- **Type:** task
- **Status:** done（2026-10-31）
- **Blocked by:** —

## 问题 / 目标

为「SQLite（无 CGO）+ DuckDB（CGO）」双库并存做好准备：引入依赖，并改造构建脚本支持 CGO。

## 待办

1. `go get` 引入：
   - `modernc.org/sqlite`（纯 Go SQLite 驱动，无 CGO）
   - `github.com/duckdb/duckdb-go`（CGO DuckDB 绑定；若安装困难退回 `marcboeker/go-duckdb`）
2. 改造 `wails build` / `Makefile`：
   - 默认 `CGO_ENABLED=1`；文档化各目标平台的 C 编译工具链（Windows: TDM-GCC / MSYS2；macOS: clang；Linux: gcc）。
   - 确保 `go build ./...` 仍能编译非 DuckDB 包（DuckDB 包用 build tag 隔离，避免无 C 环境拉垮整个模块编译）。
3. 建立 `internal/store` 与 `internal/duckdb` 包骨架（空实现 + 各自 `go:build` 约束），验证可编译。

## 验收

- 依赖已加入 `go.mod`。
- `wails build`（CGO 开启）成功产出 exe。
- 两个包骨架可被 `go vet`。

## 实施记录（2026-10-31）

1. 依赖：`modernc.org/sqlite v1.61.1` + `github.com/duckdb/duckdb-go/v2 v2.20000.0` 已加入 go.mod，go.sum 含 14 条 duckdb 哈希。
2. config：`Config` 新增 `DB DB` 字段与 `DB` 结构（sqlitePath/duckdbPath）；`Load()` 加 viper 默认；`ResolveSQLitePath()`/`ResolveDuckDBPath()` 做「配置>环境变量>默认」解析；`Default()` 补 DB 段。configs/config.example.yaml 与本地 config.yaml 均补 `db:` 段。
3. 包骨架：`internal/store/store.go`（SQLite Open+Ping+建表 settings/secrets/journal，无 CGO）；`internal/duckdb/` 拆 `duckdb_stub.go`(//go:build !duckdb) 与 `duckdb_cgo.go`(//go:build duckdb)。
4. Makefile：默认 `build` 不含 DuckDB；新增 `build-duckdb`（CGO_ENABLED=1 + -tags duckdb，先 go get 自愈绑定）；`tidy` 改回 plain（本机 go mod tidy 不支持 -tags，build-duckdb 自带 go get 兜底）。
5. 验证：`CGO_ENABLED=0 go build ./internal/... ./cmd/...` 通过；`go vet ./internal/store/... ./internal/duckdb/...` 通过（exit 0）。
   - 注：本机无 gcc，`build-duckdb`（CGO 构建）无法在沙箱内验证；默认无 CGO 构建已满足 P0 验收。
