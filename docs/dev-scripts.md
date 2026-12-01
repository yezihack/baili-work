# 开发脚本使用指南

本文档说明项目的开发和构建脚本使用方法。

本项目是**纯 Go 构建**：存储使用 `modernc.org/sqlite`（无 CGO），因此不需要 C 编译器、
不需要 `duckdb.dll` 之类的运行时库，直接 `wails build` 即可。相关决策见
[ADR-0001 移除 DuckDB，榜单数据并入工作台库](./adr/0001-remove-duckdb.md)。

## 配置文件

项目配置文件位于 `configs/config.yaml`，包含以下配置：

### 应用配置 (app)
- `name`: 应用名称
- `title`: 窗口标题
- `width/height`: 窗口尺寸
- `minWidth/minHeight`: 最小窗口尺寸
- `debug`: 调试模式开关

### 日志配置 (log)
- `level`: 日志级别（trace/debug/info/warn/error/fatal）
- `format`: 日志格式（console/json）
- `file`: 日志文件路径（空则写入默认位置 `%LOCALAPPDATA%\baili-work\logs\baili-work.log`）

### 界面配置 (ui)
- `sidebarWidth`: 侧边栏宽度
- `sidebarCollapsed`: 侧边栏是否默认折叠
- `homeViewKey`: 首页视图键

### 数据库配置 (db)
- `sqlitePath`: 工作台库路径。留空 ⇒ 默认 `./data/baili-work.db`。
  业务数据与榜单数据都在这个库里，共用同一条连接。

### 榜单配置 (trendshift)
- `autoRefreshMinutes`: 应用启动后延迟采集榜单的分钟数；`0` 表示关闭。同一自然日成功更新一次后不再重复（手动更新计入），失败不计数。

### AI 配置 (ai)
> 仅作为首次运行的迁移来源：启动时会把本段写入工作台库（apiKey 加密落库），
> 之后以工作台库为准，本文件不再承担密钥存储，也不会被写回。

- `enabled`: 是否启用 AI 功能
- `protocol`: 协议类型（openai/anthropic/gemini）
- `baseURL`: API 基址（空则使用默认）
- `apiKey`: API 密钥
- `model`: 模型名称（空则使用默认）
- `timeoutSec`: 请求超时时间（秒）

## 开发脚本

### 开发模式

启动开发服务器，支持前端热重载：

```bash
# 双击运行（Windows）
dev.cmd

# 或命令行
.\dev.cmd dev
.\dev.ps1 dev
```

开发模式特性：
- 前端热重载（修改 Vue/TS 文件自动刷新）
- 自动重启后端（修改 Go 文件自动重编译）
- 开发者工具可用
- 详细日志输出

### 构建模式

构建生产版本：

```bash
# 仅构建
.\dev.cmd build
.\build.cmd

# 或使用 PowerShell
.\dev.ps1 build
```

构建后运行：

```bash
# 构建并运行
.\dev.cmd build run
.\build.cmd run

# 或使用 PowerShell
.\dev.ps1 build -Run
```

构建产物位于 `build/bin/` 目录，为一个独立 exe，无外部 DLL 依赖。
生成 NSIS 安装包：`.\dev.cmd build nsis` 或 `make package`（需 `makensis`）。

## 依赖检查

脚本会自动检查以下依赖：

### 1. Go 工具链
- 要求 Go 1.25+
- 自动检测版本

### 2. Wails CLI
- 自动检测版本
- 验证与 go.mod 中的版本一致性
- 不一致时会提示升级

### 3. 前端依赖
- 自动检测 `frontend/node_modules`
- 缺失时自动运行 `npm install`

> 不再检查 C 工具链：项目已无 CGO 依赖。

## 目录结构

```
work-platform/
├── configs/
│   └── config.yaml          # 配置文件
├── data/                    # 数据目录（自动创建）
│   └── baili-work.db         # 工作台库（业务数据 + 榜单数据，单文件）
├── build/
│   └── bin/                 # 构建产物
│       └── bailiwork.exe
├── dev.cmd                  # 开发脚本（CMD 入口）
├── dev.ps1                  # 开发脚本（PowerShell）
└── build.cmd                # 构建脚本（快捷方式）
```

> `data/trendshift.duckdb` 若仍存在，是旧版留下的冷备份，应用不会读取它。

## 常见问题

### 1. Wails 版本不一致
**问题**：CLI 版本与 go.mod 不一致

**解决**：
```bash
go install github.com/wailsapp/wails/v2/cmd/wails@v2.x.x
```
（将 v2.x.x 替换为 go.mod 中的版本）

### 2. 前端依赖安装失败
**问题**：npm install 失败

**解决**：
1. 检查 Node.js 版本（建议 18+）
2. 清理缓存：`npm cache clean --force`
3. 删除 `frontend/node_modules` 和 `frontend/package-lock.json`
4. 重新运行脚本

### 3. 构建产物无法运行
**问题**：双击 exe 没反应

**解决**：
- 查看日志 `%LOCALAPPDATA%\baili-work\logs\baili-work.log` 与 `crash.log`
- 确认 WebView2 Runtime 已安装
- 用 `bailiwork.exe version` 验证 exe 本身可执行

### 4. 配置文件不生效
**问题**：修改配置后没有变化

**解决**：
1. 确认配置文件路径正确：`configs/config.yaml`
2. 检查 YAML 语法（缩进必须使用空格）
3. 重启应用

## 高级用法

### 指定配置文件
```bash
wails dev -c /path/to/config.yaml
```

### 调试模式
在 `config.yaml` 中设置：
```yaml
app:
  debug: true
log:
  level: debug
```

### 环境变量覆盖
使用 `BAILI_WORK_` 前缀覆盖配置：
```bash
$env:BAILI_WORK_APP_WIDTH = 1920
$env:BAILI_WORK_DB_SQLITEPATH = "D:\data\baili-work.db"
.\dev.ps1 dev
```

### 生成 TypeScript 绑定
修改 Go 导出方法后：
```bash
wails generate module
```

## 参考文档

- [Wails 官方文档](https://wails.io/)
- [ADR-0001 移除 DuckDB](./adr/0001-remove-duckdb.md)
- [GLOSSARY.md](../GLOSSARY.md)
