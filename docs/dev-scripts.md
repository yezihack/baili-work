# 开发脚本使用指南

本文档说明项目的开发和构建脚本使用方法。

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
- `file`: 日志文件路径（空则输出到标准输出）

### 界面配置 (ui)
- `sidebarWidth`: 侧边栏宽度
- `sidebarCollapsed`: 侧边栏是否默认折叠
- `homeViewKey`: 首页视图键

### 数据库配置 (db)
- `sqlitePath`: SQLite 数据库路径（统一库，存储设置/密钥/日记/TODO/收藏）
- `duckdbPath`: DuckDB 数据库路径（榜单数据）

### 榜单配置 (trendshift)
- `autoRefreshMinutes`: 自动刷新间隔（分钟）
- `duckdbPath`: 榜单 DuckDB 路径（已废弃，请使用 db.duckdbPath）

### AI 配置 (ai)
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

构建产物位于 `build/bin/` 目录。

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

### 4. C 工具链（DuckDB）

DuckDB 支持两种链接方式：

#### 动态库模式（推荐）
- 适用于任何版本的 gcc
- 需要 `duckdb.dll` 和 `duckdb.lib`
- 运行时需要 DLL 文件

查找顺序：
1. 项目根目录（优先）
2. `D:\tools\duckdb-dll`
3. `D:\duckdb`
4. `%LOCALAPPDATA%\duckdb`

下载地址：
https://install.duckdb.org/v2.0.0/duckdb-shared-libs-windows-amd64.tar.gz

#### 静态库模式
- 需要 gcc ≤ 15
- 单个 exe，无运行时依赖
- 适合分发

查找顺序：
1. PATH 环境变量
2. `D:\tools\mingw64\bin`
3. `D:\msys64\ucrt64\bin`
4. `D:\msys64\mingw64\bin`
5. `C:\msys64\ucrt64\bin`
6. `C:\msys64\mingw64\bin`
7. `C:\ProgramData\mingw64\mingw64\bin`
8. `C:\mingw64\bin`

### 未启用 DuckDB（CGO）时的行为
榜单数据完全依赖 DuckDB。如果构建时未加 `-tags duckdb`（或运行时缺少 `duckdb.dll`），
应用启动阶段就会因榜单库不可用而**直接退出**，并在日志中给出明确提示（详见
`%LOCALAPPDATA%\workbench\logs\crash.log`）。因此必须通过下方 C 工具链配置正常启用 DuckDB，
stub 构建不再作为可运行的回退路径。

## 目录结构

```
work-platform/
├── configs/
│   └── config.yaml          # 配置文件
├── data/                    # 数据目录（自动创建）
│   ├── workbench.db         # SQLite 数据库
│   └── trendshift.duckdb    # DuckDB 数据库
├── build/
│   └── bin/                 # 构建产物
│       ├── workbench.exe
│       └── duckdb.dll       # 动态库模式下会自动复制
├── dev.cmd                  # 开发脚本（CMD 入口）
├── dev.ps1                  # 开发脚本（PowerShell）
├── build.cmd                # 构建脚本（快捷方式）
├── duckdb.dll               # DuckDB 动态库（可选）
└── duckdb.lib               # DuckDB 链接库（可选）
```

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

### 3. DuckDB 链接失败
**问题**：找不到 DuckDB 库或编译失败

**解决方案 A（推荐）**：使用动态库
1. 下载 DuckDB 动态库
2. 解压后将 `duckdb.dll` 和 `duckdb.lib` 放到项目根目录

**解决方案 B**：使用静态库
1. 安装 gcc ≤ 15
2. MSYS2: `pacman -S mingw-w64-ucrt-x86_64-gcc`

### 4. 构建产物无法运行
**问题**：双击 exe 提示缺少 DLL

**解决**：
- 动态库模式下，确保 `duckdb.dll` 在 exe 同目录
- 或者使用静态库模式重新构建

### 5. 配置文件不生效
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
使用 `WORKBENCH_` 前缀覆盖配置：
```bash
$env:WORKBENCH_APP_WIDTH = 1920
$env:WORKBENCH_LOG_LEVEL = "debug"
.\dev.ps1 dev
```

### 生成 TypeScript 绑定
修改 Go 导出方法后：
```bash
wails generate module
```

## 参考文档

- [Wails 官方文档](https://wails.io/)
- [DuckDB 官方文档](https://duckdb.org/)
- [C 工具链配置](./c-toolchain.md)
