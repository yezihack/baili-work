# 百里觅码工作台（Bailiwork）

> 作者：**百里觅码（yezihack）** · 个人主页：[7778880.xyz](https://7778880.xyz) · 联系邮箱：[findhtop@163.com](mailto:findhtop@163.com) · 开源协议：[Apache-2.0](./LICENSE)（含 [NOTICE](./NOTICE)） · [免责声明](./DISCLAIMER.md)

基于 **Go + Wails v2 + Vue 3** 的本地优先桌面工作台：将 **AI 新闻、GitHub 榜单、TODO / 修行 / 打卡 / 倒计时、健康管理、笔记、投资管理与股票投研、音乐与 DLNA 投屏、本机系统监控（进程 / GPU / 端口 / 流量）** 集于一处，配以 `Ctrl+K` 全局命令面板与一键热备份 / 启动期恢复，全部个人数据仅存本机。

📖 **在线使用手册（GitHub Pages）**：[https://yezihack.github.io/baili-work/](https://yezihack.github.io/baili-work/)（含全部模块功能介绍、快捷键速查与高清实机截图；工作台状态栏、`Ctrl+K` 命令面板与「关于」页均可一键直达）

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
| **健康管理** | 久坐 / 补水 / 护眼与自定义提醒的多任务排程（间隔循环 / 每日定点）、多闹钟动态错峰防连环休息、强制多屏锁屏与全局键盘拦截、锁屏媒体处理、3 款内置提示音与自定义音频、智能空闲检测重置与近 7 日休息统计 |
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
├── manual/                     # VitePress 在线使用手册站点（GitHub Actions 自动部署至 Pages）
├── configs/triage-labels.json  # Issue 分诊标签真相源（CI 校验）
└── scripts/                    # check-conventions.mjs、check.ps1 与手册截图采集脚本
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

### 在线使用手册本地预览与发布

使用手册位于 `manual/`（基于 VitePress），通过 [.github/workflows/pages.yml](./.github/workflows/pages.yml) 在推送 `main` 或手动触发时自动构建并部署至 GitHub Pages（首次启用需在仓库 `Settings → Pages → Build and deployment → Source` 选择 **GitHub Actions**）：

```bash
# 本地实时预览使用手册
cd manual
npm install
npm run dev

# 构建静态站点（同步执行死链检查）
npm run build

# 界面迭代后一键重新采集全部功能高清截图（需 Python + Playwright + Pillow）
python scripts/capture-manual-screenshots.py
```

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

## 十、参考借鉴、数据来源与开源许可

本项目自研源代码以 **[Apache License 2.0](./LICENSE)** 开源（`Copyright 2026 百里觅码 (yezihack)`），二次分发或衍生作品须按协议第 4(d) 条保留 **[NOTICE](./NOTICE)** 归属声明。完整的第三方版权、上游 `NOTICE` 摘录及接口条款边界请见 **[THIRD_PARTY_NOTICES.md](./THIRD_PARTY_NOTICES.md)**。

### 1. 借鉴与参考项目

| 项目 | 协议 | 说明 |
| --- | --- | --- |
| [Health Reminder（健康办公助手）](https://github.com/kaima2022/Health-reminder) | MIT（`Copyright (c) 2025 健康办公助手项目组`） | 本项目健康管理模块的多任务排程、全屏强制休息、严格模式、空闲检测重置与媒体处理等产品理念与交互设计参考自该项目；代码由 Go + Wails + Vue 3 独立重写，未复制原项目源码或音频资源。 |
| [NeteaseCloudMusicApiEnhanced](https://github.com/NeteaseCloudMusicApiEnhanced/api-enhanced) | MIT | 仅作为 [ADR-0003](./docs/adr/0003-go-direct-netease-api.md) 音乐模块选型参考，未引入其代码或 Node.js 运行时。 |

### 2. 外部数据来源与第三方服务

以下外部服务均仅在用户本机运行时按需直连请求，本仓库不托管、不镜像、不二次分发任何第三方原始数据：

| 来源 / 服务 | 对应模块 | 协议与使用边界 |
| --- | --- | --- |
| [AIHOT](https://aihot.news/)（[使用规则](https://aihot.news/terms)） | AI 新闻、日报/周报/月报、热点与额度重置 | 遵循 AIHOT Public Usage Rules（非开源数据）：**个人/公益非商业及组织内部使用免费**；**任何对外商业产品、付费服务、公开镜像或模型训练均须提前取得书面授权**（仅标注来源不构成商业授权）。客户端遵守 gzip、ETag/304、Cache-Control 与限流规则，并保留原始信源与 AIHOT 规范链接。 |
| [TrendShift](https://trendshift.io/)（[服务条款](https://trendshift.io/tos)） | GitHub 榜单（六榜快照与仓库星图） | 榜单排名、趋势分析与编排属于 TrendShift 知识产权；仅限本机低频刷新并存本地库供个人浏览与研究，**禁止公开镜像、转售或再分发原始榜单数据**。各开源仓库版权归各自维护者所有。 |
| [zread.ai](https://zread.ai/) | 仓库 AI 解读速览与外链 | 遵循 `robots.txt`（`use=reference, ai-train=no`），仅按需实时预览不落库、不用于模型训练，并保留原站全文链接。 |
| [诗泉 / chinese-poetry-api](https://github.com/palemoky/chinese-poetry-api)（[poetry.palemoky.com](https://poetry.palemoky.com/)） | 首页「每日诗」卡片 | 仅低频 HTTP GET 调用在线随机诗词接口，未嵌入或链接其 GPL-3.0 服务端源码；底层古诗词数据源自 [chinese-poetry](https://github.com/chinese-poetry/chinese-poetry)。 |
| [GitHub REST API](https://api.github.com/) | 按地址手动收藏仓库兜底元数据 | 遵守 GitHub 服务条款与未认证速率限制（60 次/小时）。 |
| 东方财富 / 天天基金 / 新浪财经 / 腾讯财经 | 投资管理、A 股股票市场与财经快讯 | 公开 Web 行情与资讯端点，原始数据版权归各数据源方及交易所所有；**仅供个人查看与研究，禁止商业再分发，数据仅供参考、不构成任何投资建议**。 |
| 网易云音乐（经 [chaunsin/netease-cloud-music](https://github.com/chaunsin/netease-cloud-music)） | 音乐在线播放与局域网 DLNA 投屏 | 依赖库为 MIT，但库作者明确声明 **「仅供个人学习使用，切勿用于商业用途或非法用途」**；仅支持用户自主登录本人账号在线播放，不提供离线下载、不绕过版权/VIP 限制。 |
| [ipwho.is](https://ipwho.is/) / [ipapi.co](https://ipapi.co/) + NOAA 太阳位置算法 | 主题日出日落自动切换 | 仅查询粗略经纬度并本地缓存，遵守免费额度限制；NOAA 太阳位置公式属公有领域。 |

### 3. 开源许可与品牌声明

- **许可边界**：[Apache License 2.0](./LICENSE) 仅覆盖本项目原创源码，**不适用于**上述第三方在线数据、网站内容、音频流媒体及外部服务；本项目所有编译进二进制的 Go/前端开源依赖均为 MIT / Apache-2.0 / BSD 宽松许可（详见 [THIRD_PARTY_NOTICES.md](./THIRD_PARTY_NOTICES.md)）。
- **商标与个人 IP 保护**：根据 Apache-2.0 第 6 条，「百里觅码」「百里觅码工作台」「Bailiwork」名称及原创图标归作者 **百里觅码（yezihack）** 所有；二次分发修改版须保留 [NOTICE](./NOTICE)，且不得冒用官方名义发布或宣传。

---

## 十一、免责声明（Disclaimer）

完整条款请阅读 **[DISCLAIMER.md](./DISCLAIMER.md)**（软件内「系统管理 → 关于」页亦可随时离线查看全文）。使用本软件即视为您理解并同意以下核心原则：

1. **按现状提供**：本软件免费开源、按「现状（AS IS）」提供，不作任何明示或暗示担保，因使用或无法使用本软件造成的任何直接或间接损失由使用者自行承担。
2. **第三方接口与非商业边界**：开源协议不代表第三方数据接口的商业授权；集成的 AIHOT、TrendShift、财经行情及网易云音乐等服务均受各自条款约束，如需对外商用或公网再分发，请先取得对应服务方书面授权或移除相关模块。
3. **非投资与非医疗建议**：股票/基金行情、技术指标及 AI 投研分析可能存在延迟或偏差，**绝对不构成任何投资建议**；健康管理定时提醒仅作日常辅助，**不构成任何医学诊断或治疗建议**。
4. **系统高权限操作风险**：健康管理的严格锁屏（全局键盘钩子 `WH_KEYBOARD_LL`）与系统监控的结束进程功能涉及系统级操作，请在非关键作业场景下谨慎使用并自行确认。
5. **本地数据与隐私**：所有个人数据、API Key 与登录凭证仅存本机 `~/.bailiwork/`，本项目不收集不上传用户数据；请妥善保护本机安全并定期热备份。
6. **侵权反馈与联系**：如任何权利人认为本项目的引用或接口调用存在不妥，请联系 **[findhtop@163.com](mailto:findhtop@163.com)** 或提交 [GitHub Issue](https://github.com/yezihack/baili-work/issues)，核实后第一时间更正或下线。

