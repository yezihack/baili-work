# WorkBuddy 工作台 —— 常用构建任务
#
# 依赖：Go 1.25+（wails v2.16 要求）、Node.js 18+、Wails CLI v2.16（需与 go.mod 版本一致）
#   go install github.com/wailsapp/wails/v2/cmd/wails@latest
#
# 构建说明：
#   - 纯 Go 构建，无 CGO / DuckDB 依赖，直接 `wails build` 即可。
#   - 榜单 / 中文解读数据全部存放在工作台库 data/workbench.db。

APP_NAME := Baili-work
BUILD_DIR := build/bin

.DEFAULT_GOAL := help
.PHONY: help dev build package frontend build-only bindings tidy vet fmt typecheck clean run

help: ## 显示可用命令
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-14s\033[0m %s\n", $$1, $$2}'

dev: ## 开发模式（前端热重载）
	wails dev

build: ## 构建正式程序到 build/bin
	wails build

package: ## 生成 NSIS 安装包（需 makensis）
	wails build -nsis

frontend: ## 安装前端依赖
	cd frontend && npm install

build-only: ## 仅构建前端（产物输出到 internal/web/dist）
	cd frontend && npm run build

typecheck: ## 前端类型检查
	cd frontend && npm run typecheck

bindings: ## 重新生成 Wails TS 绑定（修改 Go 导出方法后执行）
	wails generate module

# 去 DuckDB 后项目已无 CGO 依赖，普通 go mod tidy 即可。
tidy: ## 整理 Go 依赖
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
