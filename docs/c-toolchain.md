# C 工具链安装说明（DuckDB / CGO）

## 为什么需要

榜单数据存在 DuckDB 里，而 DuckDB 的 Go 绑定是 **CGO** 依赖（见 `internal/duckdb/duckdb_cgo.go`）。
没有 C 编译器时，`wails dev` 会退化为 stub 构建：

- 榜单更新只能走 **JSON 快照模式**，历史天数与名次对比不完整；
- 界面会提示「未启用 DuckDB（CGO 未开启）」。

> DuckDB 官方 Go 绑定已自带 Windows 预编译静态库（`libduckdb_static.a`），
> **不需要本地编译 DuckDB 源码**，只要有一个能链接 C 静态库的 gcc 即可。

## 推荐安装方式（MinGW-w64）

### 1. 下载

推荐 **winlibs** 的 posix 版（zip 免安装）：

- 页面：<https://winlibs.com/>
- 直接下载（示例版本，文件名随版本变化）：
  `winlibs-x86_64-posix-seh-gcc-<版本>-mingw-w64ucrt-<版本>-r<修订>.zip`

> 也可以用 TDM-GCC 或 MSYS2，二者都提供 gcc。
> **务必选 x86_64 / 64 位版本**，且需要 `binutils`（ar、ld 等，zip 包里都有）。

### 2. 解压到约定目录

解压后目录里应直接有 `bin/`、`lib/`、`include/`：

```
D:\tools\mingw64\
├── bin\        ← gcc.exe、ar.exe、ld.exe 在这里
├── include\
└── lib\
```

> 目录名必须是 `mingw64`（脚本按这个路径自动识别），
> 或把 `D:\tools\mingw64\bin` 加入系统 PATH。

### 3. 验证

在 PowerShell / CMD 里：

```cmd
gcc --version
```

能打印版本号即成功。

### 4. 启动开发模式

双击 `dev.cmd` 即可——脚本会自动检测 gcc 并以 `-tags duckdb` 启动，
控制台会显示「检测到 C 工具链：…」与「构建模式：含 DuckDB（-tags duckdb）」。

也可以手动：

```cmd
set CGO_ENABLED=1
wails dev -tags duckdb
```

或用 Makefile：

```cmd
make dev            :: 自动检测 gcc
make dev-noduckdb   :: 强制 stub 构建
```

## 构建正式版

```cmd
make build-duckdb
```

会先 `go get` 重新固定 duckdb 绑定，再以 `-tags duckdb` 构建，
产物在 `build/bin/workbench.exe`。

> 注意：本机 Go 的 `go mod tidy` 不支持 `-tags`，会把仅 `-tags duckdb` 用到的依赖裁掉，
> 所以 `build-duckdb` 自带 `go get` 自愈；**不要依赖普通 `go mod tidy` 保留 duckdb 依赖**。

## 排查

| 现象 | 原因 / 处理 |
|---|---|
| `exec: "gcc": executable file not found` | gcc 不在 PATH，且不在 `D:\tools\mingw64\bin` |
| `cgo: C compiler "gcc" not found` | 同上；确认 `gcc --version` 可用 |
| 链接期报 `undefined reference to ...` | 装的 gcc 与 duckdb 静态库的 ABI 不匹配（试 posix 版而非 win32 版） |
| `duckdb_use_lib` 相关错误 | 不要加这个 tag——本项目用默认的静态库路径 |
| 启动后仍提示「未启用 DuckDB」 | 脚本没检测到 gcc；看控制台「检测到 C 工具链」那行是否出现 |
