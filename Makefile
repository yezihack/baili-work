# WorkBuddy 工作台 —— 常用构建任务
#
# 依赖：Go 1.25+（wails v2.16 要求）、Node.js 18+、Wails CLI v2.16（需与 go.mod 版本一致）
#   go install github.com/wailsapp/wails/v2/cmd/wails@latest
#
# 双库构建说明：
#   - 默认构建不含 DuckDB（internal/duckdb 走 duckdb_stub.go，无 CGO），
#     可在无 C 工具链的环境直接编译。
#   - 需要 DuckDB 分析/榜单库（CGO）时，用 `make build-duckdb`，
#     它开启 CGO_ENABLED=1 并带 -tags duckdb；各平台需对应 C 工具链：
#       Windows: TDM-GCC / MSYS2 (gcc)   macOS: clang   Linux: gcc
#   - 动态库模式：duckdb.dll + duckdb.lib 优先放项目根目录（不入库，见 .gitignore），
#     找不到时回退本机 D:/tools/duckdb-dll。
#     构建时 duckdb.dll 必须同时落到 build/bin（与 exe 同目录），
#     否则双击 exe 时 Windows 加载器找不到 DLL，报 0xc0000135。

APP_NAME := workbench
BUILD_DIR := build/bin

# gcc -L 要用 Windows 形式绝对路径；pwd -W 是 Git Bash 扩展，其它环境回退 pwd。
DUCKDB_ROOT_WIN := $(shell pwd -W 2>/dev/null || pwd)
ifeq ($(wildcard duckdb.dll),duckdb.dll)
DUCKDB_LIB_DIR  := $(DUCKDB_ROOT_WIN)
DUCKDB_DLL_SRC  := ./duckdb.dll
else
DUCKDB_LIB_DIR  := D:/tools/duckdb-dll
DUCKDB_DLL_SRC  := D:/tools/duckdb-dll/duckdb.dll
endif

.DEFAULT_GOAL := help
.PHONY: help dev dev-noduckdb build build-duckdb build-duckdb-dll package frontend build-only bindings tidy vet fmt typecheck clean run

help: ## 显示可用命令
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-14s\033[0m %s\n", $$1, $$2}'

dev: ## 开发模式（前端热重载；自动检测 DuckDB 链接方式）
	@if [ -f "$(DUCKDB_DLL_SRC)" ]; then \
		echo "检测到 DuckDB 动态库：$(DUCKDB_LIB_DIR)（使用 -tags 'duckdb duckdb_use_lib'）"; \
		mkdir -p build/bin || exit 1; \
		cp "$(DUCKDB_DLL_SRC)" build/bin/duckdb.dll || { echo "错误：无法复制 duckdb.dll 到 build/bin（双击 exe 会报 0xc0000135）"; exit 1; }; \
		CGO_ENABLED=1 CGO_LDFLAGS="-L$(DUCKDB_LIB_DIR) -lduckdb" wails dev -tags "duckdb duckdb_use_lib"; \
	elif command -v gcc >/dev/null 2>&1 && [ "$$(gcc -dumpversion | cut -d. -f1)" -le 15 ]; then \
		echo "检测到 gcc（$$(gcc -dumpversion)），使用静态库"; \
		CGO_ENABLED=1 wails dev -tags duckdb; \
	else \
		echo "未检测到可用的 DuckDB 链接方式，stub 构建（榜单更新走 JSON 快照模式）"; \
		echo "详见 docs/c-toolchain.md"; \
		wails dev; \
	fi

dev-noduckdb: ## 开发模式（强制不含 DuckDB，无需 C 工具链）
	wails dev

build: ## 构建正式程序到 build/bin（不含 DuckDB，无需 C 工具链）
	wails build

build-duckdb: ## 构建含 DuckDB（CGO）的正式程序，需 C 工具链（TDM-GCC/clang/gcc）
	CGO_ENABLED=1 go get github.com/duckdb/duckdb-go/v2@v2.20000.0
	CGO_ENABLED=1 wails build -tags duckdb

build-duckdb-dll: ## 构建含 DuckDB 的正式程序（动态库版，任何 gcc 均可）
	@mkdir -p build/bin && cp "$(DUCKDB_DLL_SRC)" build/bin/duckdb.dll
	CGO_ENABLED=1 CGO_LDFLAGS="-L$(DUCKDB_LIB_DIR) -lduckdb" wails build -tags "duckdb duckdb_use_lib"
	@test -f build/bin/duckdb.dll || { echo "错误：build/bin/duckdb.dll 丢失，请检查复制步骤"; exit 1; }

package: ## 生成 NSIS 安装包（动态库版，自动带上 duckdb.dll；需 makensis）
	@mkdir -p build/bin && cp "$(DUCKDB_DLL_SRC)" build/bin/duckdb.dll
	CGO_ENABLED=1 CGO_LDFLAGS="-L$(DUCKDB_LIB_DIR) -lduckdb" wails build -nsis -tags "duckdb duckdb_use_lib"

frontend: ## 安装前端依赖
	cd frontend && npm install

build-only: ## 仅构建前端（产物输出到 internal/web/dist）
	cd frontend && npm run build

typecheck: ## 前端类型检查
	cd frontend && npm run typecheck

bindings: ## 重新生成 Wails TS 绑定（修改 Go 导出方法后执行）
	wails generate module

# 注意：本机 Go 的 `go mod tidy` 不支持 -tags，无法在整理时保留仅 -tags duckdb
# 才用到的 CGO 绑定（github.com/duckdb/duckdb-go/v2）。默认 tidy 会把它从 go.mod 中
# 裁剪掉；需要构建 DuckDB 变体时，make build-duckdb 会先 `go get` 重新固定该依赖。
tidy: ## 整理 Go 依赖（默认构建图；不含 duckdb tag）
	go mod tidy

fmt: ## 格式化 Go 代码
	gofmt -w ./cmd ./internal ./pkg ./main.go

vet: ## Go 静态检查
	go vet ./...

run: ## 运行已构建的程序
	$(BUILD_DIR)/$(APP_NAME)$(if $(filter windows,$(shell go env GOOS)),.exe,)

clean: ## 清理构建产物
	rm -rf $(BUILD_DIR)
	rm -rf internal/web/dist/assets internal/web/dist/index.html
