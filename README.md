# 百里觅码工作台（Bailiwork）

基于 **Go + Wails v2 + Vue 3** 的本地优先桌面工作台：将 **AI 新闻、GitHub 榜单、TODO / 修行 / 打卡、笔记、投资管理与股票市场、音乐与 DLNA 投屏、本机系统监控** 集于一处，配以 `Ctrl+K` 全局命令面板与一键热备份 / 启动期恢复，全部个人数据仅存本机。

---

## 一、核心模块与特性

左侧导航支持按模块独立插拔（即时隐藏入口 + 下次启动彻底卸载后端服务，见 [ADR-0009](./docs/adr/0009-pluggable-modules.md)）：

| 分组 | 页面与能力 |
| --- | --- |
| **首页仪表盘** | 每日诗词、今日待办、打卡进度、AI 资讯速览、正在播放卡、整机与工作台自身资源占用（工作集内存 / CPU / GPU） |
| **AI 新闻** | 最新 AI 资讯、今日 AI 日报、热门 AI 事件追踪、模型与配额重置监控（支持桌面推送提醒，直连 AIHOT 公共 API 并带缓存） |
| **TODO 与修行** | 层次化任务与专注计时、统计报表、独立习惯打卡（支持补签/阶段发放）、修仙境界/灵石/修为流水账、奖励兑换与徽章墙 |
| **笔记** | Markdown 自由笔记、标签检索、本地图片资产管理（`notes/assets/`）、回收站与跨模块「转笔记」联动 |
| **投资管理** | 持仓管理与收益追踪、历史净值快照、AI 深度分析报告、全市场 A 股只读清单与行业图谱（股票市场 / 关注清单） |
| **音乐模块** | 发现音乐、播放页（逐字歌词）、歌单、搜索、我喜欢的音乐、底部常驻播放器条、跨重启续播与局域网 DLNA 投屏 |
| **GitHub 榜单** | TrendShift 6 周期榜单（今日/周/月/年/实时提及/GitHub 趋势）+ 仓库星图 + 仓库收藏；内置 Go 采集器、多模型 AI 中文解读与历史排名上下文 |
| **系统工具** | 进程监控（AI 中文软件名标注）、端口占用、GPU 监控与硬件规格 |
| **系统管理** | 基础设置（多模型 AI 候选与限速转移、模块插拔、主题日出日落自动切换、AI 资讯通知、工作台数据热备份与恢复）、关于 |

全局交互亮点：

- **`Ctrl+K` 全局命令面板**：跨页面跳转、新建笔记 / 快捷 TODO、全局检索笔记 / TODO / 收藏 / AI 资讯。
- **跨模块联动**：AI 资讯与 GitHub 榜单支持一键「转笔记 / 转待办」并自动跳转定位。
- **热备份与安全恢复**：使用 SQLite `VACUUM INTO` 热导出完整 ZIP（库 + `config.yaml` + `notes/assets/`），恢复采用启动期暂存替换机制并保留安全回滚副本。

---

## 二、技术栈

| 层次 | 选型 |
| --- | --- |
| 桌面框架 | Wails v2（`github.com/wailsapp/wails/v2` v2.16） |
| 命令行 / 配置 / 日志 | `spf13/cobra`、`spf13/viper`、`rs/zerolog` |
| 本地数据库 | `modernc.org/sqlite`（纯 Go，无 CGO，单文件工作台库） |
| 工具库 | `samber/lo` |
| 前端框架 | Vue 3（`<script setup lang="ts">`）+ Pinia + Vite |
| UI 与可视化 | Element Plus（按需注册于 `src/plugins/element-plus.ts`）、TailwindCSS、ECharts |

---

## 三、目录结构

```text
work-platform/
├── main.go                     # Wails 构建入口（薄封装，调用 internal/cli.Main）
├── wails.json                  # Wails 工程配置
├── cmd/baili-work/main.go      # 标准 project-layout 等价入口
├── internal/                   # Go 业务与基础设施（33 个子包）
│   ├── cli/                    # cobra 命令定义与依赖装配
│   ├── app/                    # Wails 绑定层（暴露给前端的 Go API）
│   ├── config/                 # viper 配置加载/写回 + embed 默认模板 config.example.yaml
│   ├── userdir/                # ~/.bailiwork 路径真相源与旧布局自动迁移
│   ├── store/                  # 工作台库共享连接 + AES-GCM 密钥存储 + 迁移
│   ├── backup/                 # VACUUM INTO 热备份 ZIP 与启动期恢复
│   ├── modules/                # 左侧导航 7 大可插拔业务模块开关
│   ├── navigation/             # 两级导航树领域模型与挂载服务
│   ├── ainews/                 # AI 新闻与模型配额重置客户端/缓存
│   ├── collector/              # TrendShift 榜单内置 Go 采集器
│   ├── trendstore/             # 榜单快照与仓库画像 SQLite 读写
│   ├── trendshift/             # TrendShift 榜单查询与历史上下文
│   ├── favorites/              # 仓库收藏
│   ├── ai/                     # 多协议（OpenAI/Anthropic/Gemini）多候选轮询与冷却
│   ├── todo/ / game/ / checkin/ / badge/  # TODO、修行流水、独立打卡、徽章
│   ├── note/                   # 笔记正文与本地图片资产
│   ├── investledger/           # 投资管理、A 股股票市场与深度分析素材
│   ├── music/                  # 曲库直连、音频代理、红心、DLNA 投屏
│   ├── ports/ / processes/ / gpu/ / hardware/  # 本机监控与硬件信息
│   ├── poetry/ / themeauto/ / tray/ / singleinstance/ / winui/ / logging/ / version/
│   └── web/                    # 前端产物 embed（dist/ 为 Vite 输出目录）
├── frontend/                   # Vue 3 前端工程
│   ├── index.html              # 零外网字体阻塞 + 首屏主题防闪烁脚本
│   ├── vite.config.ts
│   ├── tailwind.config.js
│   ├── wailsjs/                # Wails 自动生成的 TS 绑定（勿手改）
│   └── src/
│       ├── main.ts             # 启动流程：引导数据 -> 按需注册 UI -> 挂载
│       ├── plugins/            # element-plus.ts 集中式按需组件/图标注册
│       ├── api/                # Go 绑定封装（backend/todo/game/checkin/invest/ainews/backup）与浏览器预览降级
│       ├── types/              # 与 Go 结构体对应的本地镜像类型
│       ├── stores/             # Pinia 状态（app/tabs/navigation/music/drafts/handoff 等）
│       ├── composables/        # 生命周期与交互复用（useTabActive 等）
│       ├── layouts/            # MainLayout 外壳骨架
│       ├── components/         # layout / nav / tabs / baili-work / todo / trend / ainews / 音乐组件
│       ├── views/              # 32 个按需懒加载视图 + registry.ts
│       └── utils/              # 纯函数规则与工具
├── build/                      # 图标、清单与 Inno Setup 安装脚本（installer.iss）
├── docs/                       # ADR（docs/adr/）、设计文档（docs/design/）与专题记录
├── configs/triage-labels.json  # Issue 分诊标签真相源（CI 校验）
└── scripts/                    # check-conventions.mjs 规范门禁与 check.ps1 全量自检
```

---

## 四、快速开始

### 前置依赖

- **Go 1.26+**（与 `go.mod` 的 `go 1.26.0` 一致）
- **Node.js 18+**（CI 使用 Node 22）
- **Wails CLI v2.16.0**（需与 `go.mod` 严格同版本）：
  ```bash
  go install github.com/wailsapp/wails/v2/cmd/wails@v2.16.0
  ```
- **平台系统依赖**：
  - **Windows**：WebView2 Runtime（Win11 自带）
  - **macOS**：Xcode Command Line Tools（`xcode-select --install`），支持 Apple Silicon（`arm64`）与 Intel（`amd64`）
  - **Linux**：GTK3 与 WebKit2GTK 4.1 开发库（Ubuntu 24.04 / Debian：`sudo apt install pkg-config build-essential libgtk-3-dev libwebkit2gtk-4.1-dev`），编译时附带 `-tags webkit2_41`

### 开发与构建

```bash
# 开发模式（热重载；Windows 也可直接双击 dev.cmd）
wails dev

# 构建生产程序（Windows 可双击 build.cmd）
# Windows / macOS:
wails build
# macOS 指定 Apple Silicon / Intel 架构：
wails build -platform darwin/arm64
CGO_CFLAGS="-arch x86_64" CGO_LDFLAGS="-arch x86_64" wails build -platform darwin/amd64
# Linux（WebKit2GTK 4.1）：
wails build -tags webkit2_41

# 全量本地自检（规范门禁 + go vet/test + vue-tsc + vitest + vite build）
./scripts/check.ps1
```

### 仅前端构建与浏览器预览

```bash
cd frontend
npm install
npm run build      # 产物输出至 ../internal/web/dist，供 Go embed
npm run dev        # 纯浏览器预览模式（自动启用 api/preview-*.ts 降级数据）
```

> 前端 Vite `outDir` 指向 `../internal/web/dist`，因为 `go:embed` 不支持 `..` 路径。

### 打包与发布

正式打包由 GitHub Actions（[.github/workflows/build.yml](./.github/workflows/build.yml)）自动执行，覆盖 **Windows / macOS / Linux 三大平台 × 双架构（共 6 个目标、10 份产物）**：

| 平台 | 架构 | 产物 |
| --- | --- | --- |
| **Windows** | `amd64` (x64) / `arm64` | Inno Setup 安装包 `bailiwork-windows-<arch>-Setup.exe` + 便携版 `bailiwork-windows-<arch>.zip` |
| **macOS** | `arm64` (Apple Silicon M 系列) / `amd64` (Intel) | 磁盘镜像 `bailiwork-macos-<arch>.dmg` + 应用包 `bailiwork-macos-<arch>.zip` |
| **Linux** | `amd64` (x86_64) / `arm64` (aarch64) | 压缩包 `bailiwork-linux-<arch>.tar.gz`（含可执行文件、`bailiwork.desktop` 与图标） |

- **打标签发布**：`git tag v1.1.0 && git push origin v1.1.0`，自动构建全部 6 个目标并创建 GitHub Release 上传 10 份资产。
- **macOS 首次启动提示**：未公证签名应用若触发 Gatekeeper 拦截，在终端执行一次 `xattr -cr /Applications/bailiwork.app` 或右键「打开」即可。
- **Linux 运行依赖**：需系统安装 `libgtk-3` 与 `libwebkit2gtk-4.1`（Ubuntu/Debian：`sudo apt install libwebkit2gtk-4.1-0`）。
- **本机生成 Windows 安装包**：执行 `dev.cmd build installer`（或 `make package`），需安装 Inno Setup 6（`iscc`），脚本位于 `build/installer.iss`。
- **数据目录**：三端所有分发形态统一读写 `~/.bailiwork/`（Windows 为 `%USERPROFILE%\.bailiwork\`），卸载保留用户数据。

### 命令行参数

```bash
bailiwork --help                 # 查看命令
bailiwork --config ./my.yaml     # 指定配置文件
bailiwork --debug                # 调试模式（日志级别降为 debug）
bailiwork version                # 打印版本信息
```

---

## 五、界面结构与快捷键

```text
┌────────────┬──────────────────────────────────────────────┐
│            │ TabBar       多选项卡 + 右键菜单 + 拖拽排序     │
│ AppSidebar ├──────────────────────────────────────────────┤
│ 品牌行 +    │ ViewContainer  内容区（<KeepAlive :max="6">）  │
│ 两级导航 +  │                                              │
│ 专注计时卡  │         [Ctrl+K] CommandPalette 浮层          │
│            ├──────────────────────────────────────────────┤
│            │ PlayerBar    全局底部播放器条（可隐藏不中断播放）│
├────────────┴──────────────────────────────────────────────┤
│ AppStatusBar  当前视图 / 整机资源 / 播放器开关 / 托盘与退出   │
└───────────────────────────────────────────────────────────┘
```

### 常用快捷键与选项卡交互

| 操作 / 快捷键 | 行为 |
| --- | --- |
| `Ctrl + K` / `⌘K` | 打开全局命令面板（跳转页面、新建笔记/待办、跨模块搜索） |
| `Ctrl + B` / `⌘B` | 折叠 / 展开左侧导航栏（折叠后支持原生 Popover 悬停子菜单） |
| `Ctrl + W` / `⌘W` / 鼠标中键 | 关闭当前或指定选项卡（首页固定不可关闭） |
| `Ctrl + ,` / `⌘,` | 快速打开「系统管理 → 设置」 |
| `Ctrl + Tab` / `Ctrl + 1..9` | 切换上一个/下一个或指定序号选项卡 |
| 右键选项卡 / 拖拽 | 关闭当前/其他/所有/左侧/右侧；拖拽调整顺序 |
| 状态保留 | 使用 `<KeepAlive :max="6">` 按 LRU 缓存最近 6 个视图，配合 `useTabActive` 在切走时暂停轮询，未保存草稿由 `stores/drafts.ts` 保护 |

---

## 六、扩展指南

### 1. 新增一个页面

1. 在 `frontend/src/views/` 新建组件，例如 `OrderView.vue`；
2. 在 `frontend/src/views/registry.ts` 中通过 `defineAsyncComponent` 懒加载登记（CI 门禁 `scripts/check-conventions.mjs` 禁止除 `PlaceholderView` 外的同步视图导入）：

   ```ts
   const OrderAsync = defineAsyncComponent(() => import('./OrderView.vue'))

   const registry: Record<string, Component> = {
     // ...
     order: OrderAsync,
   }
   ```

3. 在 Go 侧 `internal/navigation/defaults.go` 或对应业务模块 `Nodes()` 中声明同 `viewKey` 的页面节点；若新增一级业务模块，按 [ADR-0009](./docs/adr/0009-pluggable-modules.md) 同步登记至 `internal/modules`。

> 未在 `registry.ts` 中登记的 `viewKey` 会回退到 `PlaceholderView`，不会白屏。若视图使用了尚未注册的 Element Plus 组件或图标，请一并补充到 `frontend/src/plugins/element-plus.ts`。

### 2. 新增一个 Go API

1. 在 `internal/app/` 中为 `*App` 增加导出方法；
2. 运行 `wails generate module`（或依赖 `wails dev` 自动刷新）同步 `frontend/wailsjs/`；
3. 在 `frontend/src/api/` 对应封装模块中调用绑定，**不要**使用 `fetch` 直连本地服务。

---

## 七、用户数据目录与配置

所有可变数据统一放在当前用户主目录 `~/.bailiwork/`（Windows 为 `%USERPROFILE%\.bailiwork\`），不写入安装目录：

```text
~/.bailiwork/
├── baili-work.db              # 工作台库：设置 / 密钥 / 笔记 / TODO / 修行 / 打卡 / 投资 / 收藏 / 榜单
├── config.yaml                # 本地配置（设置页保存写回 trendshift 与 db 段）
├── process-names.zh.json      # 进程中文名缓存
├── notes/assets/              # 笔记引用的本地图片资源
├── backups/                   # 导出的工作台热备份与待恢复暂存
├── logs/                      # baili-work.log / crash.log / startup.log
└── .migration.json            # 旧布局自动迁移标记
```

配置加载顺序（后者覆盖前者）：

1. 内置默认值；
2. 配置文件：`--config` 显式指定，否则依次查找 `~/.bailiwork/config.yaml` → `./config.yaml` → `./configs/config.yaml`；
3. 环境变量（前缀 `BAILI_WORK_`，层级用 `_` 连接，如 `BAILI_WORK_DB_SQLITEPATH`）。

首次启动若 `~/.bailiwork/config.yaml` 缺失或为空，程序会自动用内嵌模板 `internal/config/config.example.yaml` 生成；界面主题、模块插拔、AI 候选与加密密钥等运行时偏好统一持久化在工作台库 `settings` / `secrets` 表中。

---

## 八、GitHub 榜单（TrendShift）模块说明

侧边栏「GitHub 榜单」分组下共 8 个页面：

- **6 个周期榜单**（共用 `TrendListView.vue`）：今日榜（`trend-daily`）、周榜（`trend-weekly`）、月榜（`trend-monthly`）、年榜（`trend-yearly`）、实时提及（`trend-live-mentions`）、GitHub 趋势（`trend-github-trending`）；
- **仓库星图**（`trend-atlas`）与 **收藏**（`trend-favorites`）。

数据链路：内置 Go 采集器 `internal/collector` 抓取 trendshift.io 六榜写入工作台库 `snapshots` 表，AI 解读写入 `repo_profiles` 表，`internal/trendshift` 直读工作台库并计算历史上下文（`is_new`、`times_listed`、`prev_rank`、`rank_change`、`last_seen_date`）。

---

## 九、规范与参考文档

- **领域术语**：[GLOSSARY.md](./GLOSSARY.md)
- **架构决策记录**：[docs/adr/](./docs/adr/)（如单库无 DuckDB 的 [ADR-0001](./docs/adr/0001-remove-duckdb.md)、笔记模块 [ADR-0007](./docs/adr/0007-notes-module.md)、可插拔模块 [ADR-0009](./docs/adr/0009-pluggable-modules.md)）
- **工程约定与浏览器策略**：[AGENTS.md](./AGENTS.md)
- **Wails 根目录约束**：`wails` CLI 要求项目根目录存在 `main` 包，因此根目录 `main.go` 与 `cmd/baili-work/main.go` 均为 `internal/cli.Main()` 的薄封装。
