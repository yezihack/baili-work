# C 工具链与 DuckDB 链接方式（CGO）

## 为什么需要

榜单数据存在 DuckDB 里，而 DuckDB 的 Go 绑定是 **CGO** 依赖（见 `internal/duckdb/duckdb_cgo.go`）。
没有 C 编译器（无法用 `-tags duckdb` 构建）时，应用启动会因 DuckDB 榜单库不可用而**直接退出**：

- 不再有 JSON 快照兜底，榜单数据完全依赖 DuckDB；
- 必须按下方方案 A / B 配置 C 工具链与 DuckDB 库才能正常启动。

## 两种链接方式

| 方式 | 构建 tag | 产物 | 工具链要求 |
|---|---|---|---|
| **动态库**（推荐） | `-tags "duckdb duckdb_use_lib"` | exe + `duckdb.dll` | 任何 gcc（≥ 12 即可） |
| 静态库 | `-tags duckdb` | 单独的 exe | **gcc ≤ 15**（见下方原因） |

> **为什么静态库要求 gcc ≤ 15？**
> DuckDB 官方预编译的 Windows 静态库（`go.duckdb.org/libduckdb/windows-amd64`）
> 是用 GCC 编译的，用到了 `__emutls_v.*` 这组线程局部存储符号。
> **GCC 16 移除了这些符号**（改用了新的实现），而 MSYS2 当前只提供 GCC 16，
> 因此静态库路径在本机会链接失败（`undefined reference to __emutls_v._ZSt11__once_call`）。
> 动态库路径不受影响——官方 DLL 是 MSVC 编译的，任何 gcc 都能链接。

---

## 方案 A：动态库（推荐，任何 gcc 均可）

### 1. 下载

DuckDB 官方 CDN（**比 GitHub Release 快很多**，实测 1MB/s vs 12KB/s）：

```
https://install.duckdb.org/v2.0.0/duckdb-shared-libs-windows-amd64.tar.gz
```

### 2. 解压到项目根目录（推荐）

把 `duckdb.dll` 与 `duckdb.lib` 放在**项目根目录**，构建脚本会优先使用，
项目自带依赖、不绑定某台机器的 D 盘路径：

```cmd
tar xzf duckdb-shared-libs-windows-amd64.tar.gz -C . duckdb.dll duckdb.lib
```

得到：

```
<项目根目录>\
├── duckdb.dll   ← 运行时需要（61MB）
└── duckdb.lib   ← 链接期需要（import lib，MSVC 格式，GNU ld 可直接读）
```

> 这两个二进制**不入库**（`.gitignore` 已排除）；新机器克隆后按本节重新放一次即可。
> 也可以放在 `D:\tools\duckdb-dll` 作为兜底：先 `mkdir D:\tools\duckdb-dll`，
> 再把上面命令的 `-C .` 换成 `-C D:\tools\duckdb-dll`。

**`dev.ps1` 的检测顺序**（`Makefile` 取前两项，即根目录 → `D:\tools\duckdb-dll`）：

1. 项目根目录（推荐）
2. `D:\tools\duckdb-dll`
3. `D:\duckdb`
4. `%LOCALAPPDATA%\duckdb`

> 找到后走动态库模式：`dev.ps1` 会把该目录加入 PATH（供链接期与 `go test` 用），
> 并且**无论 DLL 在哪个目录、无论 dev 还是 build 模式**，都会额外把 `duckdb.dll`
> 复制到 `build/bin/`（exe 同目录）。这一步是必须的：双击 exe 时不会继承脚本的 PATH，
> Windows 加载器只在「exe 同目录 → 系统目录 → PATH」里找 DLL。
> `Makefile` 的 `dev` / `build-duckdb-dll` / `package` 也会复制，且失败会直接报错。

### 3. 准备 C 编译器

CGO 仍需要一个 C 编译器（只用来编译 cgo 胶水代码，不编译 DuckDB 本身）：

```cmd
pacman -S mingw-w64-ucrt-x86_64-gcc     :: MSYS2 UCRT64 环境
```

或用便携版 MinGW-w64（解压后目录名改为 `mingw64`，放到 `D:\tools\mingw64`）。

### 4. 启动

```cmd
dev.cmd
```

控制台会显示：

```
检测到 DuckDB 动态库：<项目根目录>
构建模式：含 DuckDB（-tags duckdb duckdb_use_lib）
```

> 若根目录没有库而命中兜底目录，第一行会显示 `D:\tools\duckdb-dll`。

---

## 方案 B：静态库（产物是单独的 exe）

需要 **gcc ≤ 15**。MSYS2 当前只有 16，得另找旧版：

```cmd
:: MSYS2（需自行找 gcc 14/15 的包，官方仓库已不保留历史版本）
:: 或便携版 MinGW-w64 14.x：
::   https://winlibs.com/  →  放到 D:\tools\mingw64
```

然后：

```cmd
make build-duckdb
```

### 附带说明

- DuckDB 官方 Go 绑定**自带预编译静态库**，**不需要本地编译 DuckDB 源码**。
- `go mod tidy` 在本机不支持 `-tags`，会把仅 `-tags duckdb` 用到的依赖裁掉，
  故 `build-duckdb` 自带 `go get` 自愈；**不要依赖普通 `go mod tidy` 保留 duckdb 依赖**。

---

## 命令速查

```cmd
dev.cmd                 :: 开发模式
dev.cmd build           :: 构建正式版（duckdb.dll 自动落到 build/bin）
dev.cmd build run       :: 构建后运行
build.cmd               :: 双击构建（等同 dev.cmd build）
build.cmd nsis          :: 构建并生成 NSIS 安装包（需 makensis）
make dev                :: 自动检测（动态库 → 静态库 → stub）
make dev-noduckdb       :: 强制 stub 构建
make build              :: 正式版，不含 DuckDB（无需 C 工具链）
make build-duckdb       :: 正式版，静态库（需 gcc ≤ 15）
make build-duckdb-dll   :: 正式版，动态库（并把 duckdb.dll 拷到 build/bin/）
make package            :: NSIS 安装包（动态库版，安装包内含 duckdb.dll，需 makensis）
```

> 所有动态库构建路径都会把 `duckdb.dll` 拷到 `build/bin/`，
> 所以 `build/bin/` 整个目录直接分发即可，不用手工放 DLL、也不用改 PATH。
> **单独只拷贝 exe 会再次触发 `0xc0000135`**。

### NSIS 安装包

`build/windows/installer/project.nsi` 在 `!insertmacro wails.files` 之后，
把 `duckdb.dll` 一起装到 `$INSTDIR`（与 exe 同目录），卸载时随 `RMDir /r $INSTDIR` 删除：

```nsis
File /nonfatal "..\..\bin\duckdb.dll"
```

- `wails build -nsis` 在**编译期**读取该文件，因此 `dev.ps1` / `make package` 会在构建**之前**
  先把 DLL 部署到 `build/bin`；直接手工敲 `wails build -nsis` 前也要先跑过一次构建，
  否则安装包里会缺 DLL。
- `/nonfatal` 让不含 DuckDB 的 stub 构建也能正常编译安装包。
- 需要本机安装 **NSIS 3.x**（`makensis` 在 PATH 中）。`build.cmd nsis` 与 `make package`
  是推荐入口，它们会先部署 DLL 再打安装包。

---

## 排查

| 现象 | 原因 / 处理 |
|---|---|
| `exec: "gcc": executable file not found` | gcc 不在 PATH，也不在常见本地目录（`D:\msys64\ucrt64\bin` 等） |
| `undefined reference to __emutls_v._ZSt11__once_call` | 用了静态库 + gcc 16。改用动态库（方案 A） |
| 链接报 `cannot find -lduckdb` | 动态库模式缺 `CGO_LDFLAGS`；确认项目根目录（或兜底目录）的 `duckdb.lib` 与 `duckdb.dll` 同目录存在 |
| 运行时 `0xc0000135`（DLL 找不到） | `duckdb.dll` 不在 exe 同目录。用 `dev.cmd` / `build.cmd` / `make dev` / `make build-duckdb-dll` 重新构建一次（会自动拷到 `build/bin/`）；单独分发 exe 时必须连 `duckdb.dll` 一起带上 |
| `unsupported Scan ... []interface {} into type *[]string` | DuckDB 的 `VARCHAR[]` 列不能直接扫进 `*[]string`，需扫进 `**[]any` 后转换（见 `internal/trendshift/duckdb_source.go` 的 `anySliceToStrings`） |
| 启动后仍提示「未启用 DuckDB」 | 控制台没有「检测到 DuckDB 动态库」那行；看脚本的检测输出 |

## 已验证的环境（本机）

- MSYS2 在 `D:\msys64`，UCRT64 gcc 16.2.0 已装
- DuckDB 动态库 v2.0.0：项目根目录的 `duckdb.dll` + `duckdb.lib`
  （从 `D:\tools\duckdb-dll` 复制，源目录保留作兜底；两者均被 `.gitignore` 排除）
- 动态库路径下 `go test -tags "duckdb duckdb_use_lib" ./internal/...` 全绿，
  端到端采集验证：六榜 150 条入库、快照天数 2→3、仓库画像 247→299
