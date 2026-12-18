# 百里觅码工作台 —— 常用构建任务
#
# 依赖：Go 1.26+（与 go.mod 一致）、Node.js 18+、Wails CLI v2.16（需与 go.mod 版本一致）
#   go install github.com/wailsapp/wails/v2/cmd/wails@v2.16.0
#
# 构建说明：
#   - 纯 Go 构建，无 CGO 依赖，直接 `wails build` 即可。
#   - 工作台库与本地数据统一存放在用户目录 ~/.bailiwork/baili-work.db。

APP_NAME := bailiwork
BUILD_DIR := build/bin
INSTALLER_DIR := build/Output
CHECKSUM_SCRIPT := scripts/generate-sha256.mjs
VERSION_PKG := github.com/yezihack/baili-work/internal/version

# 版本元数据：以 frontend/package.json 为版本源，Commit 取当前 Git 提交，构建时间取 UTC。
# 本地构建经 ldflags 注入，与 CI（build.yml）一致，避免显示 dev/unknown。
APP_VERSION := $(shell node -p "require('./frontend/package.json').version")
APP_COMMIT := $(shell git rev-parse --short HEAD 2>/dev/null || echo dev)
APP_BUILDTIME := $(shell date -u +%Y-%m-%dT%H:%M:%SZ)
LDFLAGS := -X $(VERSION_PKG).Version=$(APP_VERSION) -X $(VERSION_PKG).Commit=$(APP_COMMIT) -X $(VERSION_PKG).BuildTime=$(APP_BUILDTIME)

.DEFAULT_GOAL := help
.PHONY: help dev build package frontend build-only bindings tidy vet fmt typecheck clean run sync-version checksum

help: ## 显示可用命令
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-14s\033[0m %s\n", $$1, $$2}'

dev: ## 开发模式（前端热重载）
	wails dev

build: ## 构建正式程序到 build/bin（注入版本/Commit/构建时间，并生成 SHA256SUMS.txt）
	wails build -ldflags "$(LDFLAGS)"
	node $(CHECKSUM_SCRIPT) $(BUILD_DIR)/SHA256SUMS.txt $(BUILD_DIR)

package: ## 构建并生成 Inno Setup 安装包（需安装 Inno Setup / iscc）
	wails build -ldflags "$(LDFLAGS)"
	iscc /DMyAppVersion=$(APP_VERSION) build/installer.iss
	node $(CHECKSUM_SCRIPT) $(BUILD_DIR)/SHA256SUMS.txt $(BUILD_DIR)
	node $(CHECKSUM_SCRIPT) $(INSTALLER_DIR)/SHA256SUMS.txt $(INSTALLER_DIR)

checksum: ## 仅为已有构建产物补生成 SHA256SUMS.txt
	node $(CHECKSUM_SCRIPT) $(BUILD_DIR)/SHA256SUMS.txt $(BUILD_DIR)
	@if [ -d "$(INSTALLER_DIR)" ]; then node $(CHECKSUM_SCRIPT) $(INSTALLER_DIR)/SHA256SUMS.txt $(INSTALLER_DIR); fi

sync-version: ## 同步版本号到所有位置（参数 V=0.2.0 可同时更新源）
	node scripts/sync-version.mjs $(V)

frontend: ## 安装前端依赖
	cd frontend && npm install

build-only: ## 仅构建前端（产物输出到 internal/web/dist）
	cd frontend && npm run build

typecheck: ## 前端类型检查
	cd frontend && npm run typecheck

bindings: ## 重新生成 Wails TS 绑定（修改 Go 导出方法后执行）
	wails generate module

tidy: ## 整理 Go 依赖
	go mod tidy

fmt: ## 格式化 Go 代码
	gofmt -w ./cmd ./internal ./main.go

vet: ## Go 静态检查
	go vet ./...

run: ## 运行已构建的程序
	$(BUILD_DIR)/$(APP_NAME)$(if $(filter windows,$(shell go env GOOS)),.exe,)

clean: ## 清理构建产物
	rm -rf $(BUILD_DIR)
	rm -rf internal/web/dist/assets internal/web/dist/index.html
