# 百里觅码工作台（Bailiwork）

基于 **Go + Wails v2 + Vue3** 的本地优先桌面工作台：GitHub 榜单洞察、任务与专注计时、进程 / 端口 / GPU 监控集于一处，所有数据仅存本机。

本阶段只交付「可运行的基础框架」：启动后即是完整的后台界面骨架——左侧两级树形导航、右侧多选项卡内容区，选项卡具备浏览器式行为（单独关闭、右键批量关闭、拖拽排序）。框架本身不含业务功能，业务模块在此基础上叠加。

当前已接入一个业务模块：**TrendShift GitHub 榜单**（见第八节）。

---

## 一、技术栈

| 层次 | 选型 |
| --- | --- |
| 桌面框架 | Wails v2（`github.com/wailsapp/wails/v2`） |
| 命令行 | `spf13/cobra` |
| 配置 | `spf13/viper`（YAML + 环境变量覆盖） |
| 日志 | `rs/zerolog`（console / json 双格式） |
| 工具库 | `samber/lo` |
| 数据库 | `modernc.org/sqlite`（纯 Go，无 CGO） |
| 前端框架 | Vue 3（`<script setup lang="ts">`） |
| UI 组件 | Element Plus |
| 状态管理 | Pinia |
| 样式 | TailwindCSS |
| 构建 | Vite |

---

## 二、目录结构

```
baili-work/
├── main.go                     # Wails 构建入口（薄封装，见文末「已知约束」）
├── wails.json                  # Wails 工程配置
├── cmd/
│   └── baili-work/main.go       # project-layout 约定的等价入口
├── internal/                   # 业务实现，外部不可导入
│   ├── cli/                    # cobra 命令定义与依赖装配（唯一实现）
│   ├── app/                    # Wails 绑定层：暴露给前端的 Go API
│   ├── config/                 # viper 配置加载 + embed 默认模板
│   │   └── config.example.yaml # 内嵌模板，首次启动写入用户目录
│   ├── logging/                # zerolog 初始化
│   ├── navigation/             # 导航树领域模型与服务（菜单来源）
│   ├── trendshift/             # TrendShift 榜单模块（数据读取 + 导航节点）
│   ├── version/                # 版本信息
│   └── web/                    # 前端产物 embed（dist/ 为 Vite 输出目录）
├── pkg/                        # 可对外复用的公共库（当前为空）
├── configs/
│   └── config.yaml             # 源码运行时可选配置（不入库）
├── frontend/                   # Vue3 前端工程
│   ├── index.html
│   ├── vite.config.ts
│   ├── tailwind.config.js
│   ├── wailsjs/                # Wails 自动生成的 TS 绑定（勿手改）
│   └── src/
│       ├── main.ts             # 启动流程：引导数据 -> 恢复首页 -> 挂载
│       ├── App.vue
│       ├── api/                # 后端调用统一入口
│       ├── types/              # 与 Go 结构体对应的类型
│       ├── stores/             # Pinia：app / navigation / tabs
│       ├── layouts/            # MainLayout 整体骨架
│       ├── components/
│       │   ├── layout/         # 顶部栏、侧边栏、状态栏
│       │   ├── nav/            # NavTree 树形导航
│       │   ├── tabs/           # TabBar / TabItem / TabContextMenu
│       │   └── baili-work/      # ViewContainer 内容区
│       └── views/              # 页面组件 + registry.ts 视图注册表
└── build/                      # Wails 打包资源（图标、清单、安装脚本）
```

---

## 三、快速开始

### 前置依赖

- Go 1.26+（与 `go.mod` 的 `go 1.26.0` 一致，Wails v2.16 + modernc sqlite 所需）
- Node.js 18+
- Wails CLI v2：**版本需与 `go.mod` 一致**，否则建议重装对应版本
  `go install github.com/wailsapp/wails/v2/cmd/wails@v2.16.0`

### 开发模式（热重载）

```bash
# 在项目根目录（baili-work/）下执行
wails dev
```

### 构建正式程序

```bash
wails build
# 产物：build/bin/bailiwork.exe
```

### 本地一键打包（Windows）

双击 `package.cmd`（或 `package.cmd 0.2.0` 指定版本）即可构建 amd64 产物到 `dist/`：

- `bailiwork-windows-<arch>-setup.exe`：NSIS 安装版
- `bailiwork-windows-<arch>-portable.zip`：绿色版，解压后双击 `bailiwork.exe`
- `bailiwork-windows-<arch>.exe`：单文件版，双击运行

需要 Go 1.25+、Wails CLI v2.16、Node.js 及 `makensis`（可用 `scoop install nsis` 安装）。
绿色版与安装版共用 `~/.bailiwork` 数据目录，发布包不含本地数据。
本机默认只构建 amd64；arm64 交叉编译在部分 Go 工具链下会挂起，双架构产物由 GitHub Actions 产出（见下）。

### GitHub Actions 自动构建 / 发布

`.github/workflows/build.yml` 会在推送 `v*` 标签（如 `v0.2.0`）或手动触发时，构建以下 6 个目标：

| 平台 | 架构 | 产物 |
| --- | --- | --- |
| Windows | amd64 / arm64 | NSIS 安装包 `.exe` + 便携版 `.zip` |
| Linux | amd64 / arm64 | `.tar.gz`（Wails v2 不产出原生 Linux 安装包） |
| macOS | amd64 / arm64 | `.dmg` + `.app.zip` |

- **打标签发布**：`git tag v0.2.0 && git push origin v0.2.0`，构建完成后自动创建 GitHub Release，产物作为 Release 资产上传。
- **手动构建**：在 Actions 页面运行 `Build & Release`，产物上传为本次工作流的工件（不建 Release）。
- **版本注入**：标签去掉 `v` 前缀写入 `Version`，同时注入短 commit 与 UTC 构建时间；手动触发时版本为 `0.0.0-dev`。运行时用 `bailiwork version` 查看。
- **构建约束**：Linux / macOS 只能在各自系统的 runner 上构建（Wails 不支持跨 OS 编译），故 Linux arm64 使用原生 arm runner，macOS 由 Apple Silicon runner 分别构建双架构。

### 单独构建前端（产物输出到 internal/web/dist）

```bash
cd frontend
npm install
npm run build      # 仅构建
npm run dev        # 浏览器预览（未连接 Go 后端时会启用降级数据）
```

> 前端 Vite 的 `outDir` 指向 `../internal/web/dist`，因为 `go:embed` 不支持 `..` 路径。
> 该目录中的产物会被 `internal/web` 包内置进最终二进制。

### 命令行参数

```bash
bailiwork --help                 # 查看命令
bailiwork --config ./my.yaml     # 指定配置文件
bailiwork --debug                # 调试模式（日志级别降为 debug）
bailiwork version                # 打印版本信息
```

---

## 四、界面结构

```
┌────────────────────────────────────────────────────┐
│ AppHeader   应用标题 / 导航开关 / 后端连接状态        │
├────────────┬───────────────────────────────────────┤
│            │ TabBar   多选项卡 + 右键菜单           │
│  Sidebar   ├───────────────────────────────────────┤
│  树形导航   │ ViewContainer  内容区（按选项卡切换）   │
│            │                                       │
├────────────┴───────────────────────────────────────┤
│ AppStatusBar  当前视图 / 打开数量 / 版本信息          │
└────────────────────────────────────────────────────┘
```

**左侧导航**

- 两级结构：一级为分组（仅展开/收起，最多 `MaxDepth = 2`），二级为页面（点击后在右侧打开选项卡）。
- 支持关键字过滤（命中自身或任一子节点即保留）、分组折叠、当前项高亮。
- 折叠侧边栏后变为图标条，展开时自动恢复此前的展开状态。

**右侧选项卡**

| 交互 | 行为 |
| --- | --- |
| 单击 | 切换选项卡 |
| 关闭按钮 / 鼠标中键 | 关闭该选项卡 |
| `Ctrl + W` | 关闭当前选项卡 |
| 右键选项卡 | 弹出菜单：关闭当前 / 关闭其他 / 关闭所有 / 关闭左侧 / 关闭右侧 |
| 拖拽 | 调整选项卡顺序 |
| 关闭规则 | 优先激活右侧邻居，无则激活左侧邻居（与浏览器一致） |
| 状态保留 | 已打开的页面保持挂载，切换不丢状态；关闭即销毁 |
| 固定选项卡 | 首页固定在最左，不可关闭、不可拖动，且不参与批量关闭 |

不可用的菜单项会自动置灰（例如左侧已无可关闭的选项卡时，「关闭左侧」为禁用态）。

---

## 五、扩展指南

### 1. 新增一个页面

1. 在 `frontend/src/views/` 新建组件，例如 `OrderView.vue`；
2. 在 `frontend/src/views/registry.ts` 中登记：

   ```ts
   import OrderView from './OrderView.vue'

   const registry: Record<string, Component> = {
     home: HomeView,
     about: AboutView,
     order: OrderView, // 新增
   }
   ```

3. 在 Go 侧 `internal/navigation/defaults.go` 增加同 `viewKey` 的页面节点：

   ```go
   {
       ID: "page.order", Label: "订单管理", Icon: "Tickets",
       Kind: KindPage, ViewKey: "order",
       Description: "订单列表与详情。",
   }
   ```

4. 重启（或依赖 `wails dev` 热重载）后即可在左侧看到新页面。

> 未在 `registry.ts` 中登记的 `viewKey` 会自动落到 `PlaceholderView` 占位页，不会白屏。

### 2. 新增一个导航分组（业务模块自治挂载）

业务模块可以自带页面并在启动阶段挂载，不必改动 `defaults.go`：

```go
// internal/order/module.go
func Nodes() []*navigation.Node {
    return []*navigation.Node{
        {ID: "page.order.list", Label: "订单列表", Kind: navigation.KindPage, ViewKey: "order-list"},
    }
}

// internal/cli/cli.go 中挂载：
if err := navSvc.Mount("group.system", order.Nodes()...); err != nil {
    return err
}
```

`Mount` 会校验层级不超过两级、ID 不重复。

### 3. 新增一个 Go API

在 `internal/app/app.go` 中追加导出方法即可（本包方法即前端可调用的 API）：

```go
// QueryOrders 查询订单列表。
func (a *App) QueryOrders(keyword string) ([]Order, error) { ... }
```

修改后重新生成 TS 绑定：

```bash
wails generate module
```

前端在 `frontend/src/api/backend.ts` 中薄封装后使用，**不要**用 fetch 直接请求本地服务。

---

## 六、用户数据目录与配置

所有可变数据统一放在当前用户主目录下的 `.bailiwork/`（Windows 为 `%USERPROFILE%\.bailiwork\`），**不写入安装目录**（Program Files 对普通用户只读）：

```
~/.bailiwork/
├── baili-work.db              # 工作台库：设置 / 密钥 / TODO / 收藏 / 榜单快照 / 中文解读
├── config.yaml               # 本地配置（设置页保存写回这里）
├── process-names.zh.json     # 进程中文名缓存
├── .migration.json           # 旧数据迁移标记
└── logs/                     # baili-work.log / crash.log / startup.log
```

该目录由程序首次启动时自动创建；若检测到旧布局（源码根目录或旧安装目录的
`data/baili-work.db`、`config.yaml`、进程名缓存、`%LOCALAPPDATA%\baili-work\logs`），
会**自动复制一份**到新目录并写入迁移标记，旧文件原地保留不删除。NSIS 安装时也会预建目录，卸载时保留用户数据。

配置加载顺序（后者覆盖前者）：

1. 内置默认值
2. 配置文件：`--config` 显式指定，否则依次查找 `~/.bailiwork/config.yaml` → `./config.yaml` → `./configs/config.yaml`
3. 环境变量（前缀 `BAILI_WORK_`，层级用 `_` 连接，如 `BAILI_WORK_APP_WIDTH=1600`）

首次启动若 `~/.bailiwork/config.yaml` 不存在或为空，程序会自动用内嵌模板生成该文件；模板源为 `internal/config/config.example.yaml`，已有非空配置不会被覆盖。
需要自定义时直接编辑 `~/.bailiwork/config.yaml` 即可，也可用 `BAILI_WORK_DB_SQLITEPATH` 覆盖数据库路径。`ui.homeViewKey` 决定启动时自动打开的首页选项卡，该选项卡为固定不可关闭。

---

## 七、已知约束

- **Wails v2 的 CLI 以项目根目录作为编译与绑定生成目标**，因此根目录必须存在 main 包。为此根目录 `main.go` 与 `cmd/baili-work/main.go` 都只是 `internal/cli.Main()` 的薄封装，命令实现与依赖装配只有一份（在 `internal/cli`）。
- 修改 Go 侧结构体或导出方法后，需执行 `wails generate module`（或直接 `wails dev`）刷新前端绑定。
- `internal/config` 目前只读不写，界面偏好尚未落盘。

---

## 八、TrendShift GitHub 榜单模块

侧边栏「GitHub 榜单」分组下挂六个页面，展示 TrendShift 各周期榜单：

| 页面 | viewKey | 数据源 |
| --- | --- | --- |
| 今日榜 | `trend-daily` | `daily` |
| 周榜 | `trend-weekly` | `weekly` |
| 月榜 | `trend-monthly` | `monthly` |
| 年榜 | `trend-yearly` | `yearly` |
| 实时提及 | `trend-live-mentions` | `live-mentions` |
| GitHub 趋势 | `trend-github-trending` | `github-trending` |

### 数据链路

```
Go 侧内部采集器 internal/collector
  抓 trendshift.io 六榜 → 写工作台库（唯一真相源）
                            │
                            ▼
Go 侧 internal/trendshift（直读 SQLite）
  经 app 层暴露 API
                            │
                            ▼
前端 TrendListView.vue
  六个榜单共用同一组件，靠 viewKey 区分数据源
```

采集由应用内置的 Go 采集器（`internal/collector`）完成，抓取 trendshift.io 六个榜写入
工作台库（`~/.bailiwork/baili-work.db` 中的 snapshots 表），应用通过 `internal/trendstore` 直读。
SQLite 是榜单数据的**唯一真相源**，不再有 JSON 快照文件与独立的榜单引擎，应用启动即会对工作台库
做只读校验。工作台库默认落在 `~/.bailiwork/baili-work.db`，可通过 `config.yaml` 或环境变量覆盖
（详见 `internal/config/config.example.yaml`，首次启动会自动复制到用户目录）。

### 列表字段

每条记录展示：名次、仓库名（点击用系统浏览器打开 GitHub）、名次变化、语言、
总星标、本榜涨星、Fork、Score、中文简介、「解决了什么」、标签、上榜历史。

**历史上下文**（本模块的核心价值）由后端预计算：

| 字段 | 含义 |
| --- | --- |
| `is_new` | 本次是否首次出现在该榜 |
| `times_listed` | 该仓库在该榜累计出现次数 |
| `prev_rank` | 上一次的名次 |
| `rank_change` | 名次变化，正数表示上升（沿用国内习惯：升红降绿） |
| `last_seen_date` | 上一次出现的日期 |

> **注意**：历史比对需要至少两天快照。首次运行时库里只有当天数据，
> 所有条目都会显示为「新上榜」，界面会给出相应提示 —— 第二天起功能才真正生效。

### 数据时效

顶栏显示「数据截至 X 月 X 日」与时效标签。超过 1 天未更新会标黄提示。

「重读本地」按钮**只重读本地 SQLite 工作台库，不触发网络抓取** —— 采集由「更新数据」或定时任务负责。

### 相关配置

```yaml
trendshift:
  # 启动后延迟 N 分钟采集一次榜单；同一自然日成功更新过一次后不再重复（含手动更新）；默认 0 关闭
  autoRefreshMinutes: 0
db:
  # 工作台库（配置/密钥/日记本/TODO/收藏/榜单快照/中文解读），留空用 ~/.bailiwork/baili-work.db
  sqlitePath: ""
```

也可用环境变量 `BAILI_WORK_DB_SQLITEPATH` 覆盖。

### 新增 API

| 方法 | 说明 |
| --- | --- |
| `GetTrendShiftMeta()` | 数据元信息（日期、时效、榜单清单） |
| `ListTrendRepos(source, date, keyword, sortBy, order, onlyNew)` | 榜单查询；`date` 为 `YYYY-MM-DD`，空串看最新一天，历史日期查 SQLite 快照 |
| `GetTrendCalendar(source)` | 某榜每天的快照日期与条数，供日历区分有榜单的日期 |
| `GetTrendRepoDetail(repo)` | 单仓库跨榜详情 |
| `RefreshTrendData()` | 重新加载本地快照 |
| `OpenExternalLink(url)` | 用系统浏览器打开链接（仅允许 http/https） |

---

## 九、已知约束（续）

- 所有数据统一放在用户目录 `~/.bailiwork/` 下的**工作台库** `baili-work.db`（单个 SQLite 文件）：
  业务数据（AI 设置/密钥、日记本、TODO、收藏）与榜单数据（快照、仓库画像、中文解读）
  共用同一个库与同一条连接。首次启动会把旧 cwd 下的 `data/baili-work.db`、`config.yaml`、
  进程名缓存与旧日志自动迁移到用户目录，并合并旧版散落在根目录的 `baili-work*.db`，
  旧文件均原地保留作为备份。
- 榜单数据没有 JSON 兜底快照：工作台库不可写或表结构初始化失败时，榜单功能不可用，
  界面显示空状态并给出提示，但不会阻断应用启动。历史上下文需要连续采集多天才有意义。
- 旧版 `data/trendshift.duckdb` 仅保留作冷备份，应用不再读取；迁移方式见
  [ADR-0001](./docs/adr/0001-remove-duckdb.md)。
