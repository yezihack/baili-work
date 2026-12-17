# 安装与快速上手

**百里觅码工作台（Bailiwork）** 是基于 Go + Wails v2 + Vue 3 构建的跨平台本地优先桌面工作台。你的全部个人数据均存放在本机用户目录 `~/.bailiwork/` 中，无需注册账号、不依赖云端存储。

## 1. 下载与安装

前往 [GitHub Releases](https://github.com/yezihack/baili-work/releases) 按操作系统与处理器架构下载对应安装包：

| 平台 | 处理器架构 | 推荐安装包 | 免安装 / 压缩包 |
| --- | --- | --- | --- |
| **Windows** | x64 (`amd64`) | `bailiwork-windows-amd64-Setup.exe` | `bailiwork-windows-amd64.zip` |
| **Windows** | ARM64 (`arm64`) | `bailiwork-windows-arm64-Setup.exe` | `bailiwork-windows-arm64.zip` |
| **macOS** | Apple Silicon M1–M4 (`arm64`) | `bailiwork-macos-arm64.dmg` | `bailiwork-macos-arm64.zip` |
| **macOS** | Intel (`amd64`) | `bailiwork-macos-amd64.dmg` | `bailiwork-macos-amd64.zip` |
| **Linux** | x86_64 (`amd64`) | — | `bailiwork-linux-amd64.tar.gz` |
| **Linux** | ARM64 / aarch64 (`arm64`) | — | `bailiwork-linux-arm64.tar.gz` |

### 各平台首次启动说明

- **Windows**：需要系统已安装 WebView2 Runtime（Windows 11 默认自带）。安装版与便携版共用 `%USERPROFILE%\.bailiwork\`，卸载时保留个人数据。
- **macOS**：打开 `.dmg` 后将 `bailiwork.app` 拖入 `Applications` 文件夹。由于应用未经过苹果公证签名，首次启动若触发 Gatekeeper 提示「无法验证开发者」或「已损坏」，在终端执行一次以下命令或右键点击「打开」即可：
  ```bash
  xattr -cr /Applications/bailiwork.app
  ```
- **Linux**：运行前需确保系统安装 GTK3 与 WebKit2GTK 4.1 运行库：
  ```bash
  # Ubuntu / Debian
  sudo apt install libgtk-3-0t64 libwebkit2gtk-4.1-0
  # Fedora
  sudo dnf install gtk3 webkit2gtk4.1
  # Arch Linux
  sudo pacman -S gtk3 webkit2gtk-4.1
  ```

## 2. 认识工作台界面

首次启动后，程序会自动初始化 `~/.bailiwork/config.yaml` 与本地**工作台库**（`baili-work.db`），并进入首页仪表盘。

![百里觅码工作台暗色主题全景](/images/home-dashboard.webp)
*百里觅码工作台暗色主题全景：左侧导航栏、顶部多选项卡、主内容区、底部播放器条与全局状态栏*

界面自左向右、自上而下分为五个常驻区域：

1. **左侧导航栏（Sidebar）**：
   - 顶部提供品牌标识与折叠按钮（<kbd>Ctrl</kbd> + <kbd>B</kbd>）；
   - 上方内嵌「快速跳转 / 命令」入口（<kbd>Ctrl</kbd> + <kbd>K</kbd>）与实时导航关键词过滤框；
   - 中部展示两级业务导航树（可在「系统管理 → 基础设置」按需开关任意模块）；
   - 下方常驻正在进行中的 **TODO 专注计时卡**（有正在计时的任务时自动出现）；
   - 底部提供 **暗色 / 亮色 / 自动** 三态主题切换。
2. **顶部多选项卡栏（TabBar）**：
   - 「仪表盘」默认固定不可关闭，其余页面均可多开、拖拽排序、鼠标中键关闭或右键批量管理；
   - 工作台内置 LRU 视图缓存（保留最近 6 个活跃视图），切走标签时自动暂停后台轮询并保护未保存草稿。
3. **主内容区（ViewContainer）**：承载当前激活的功能页面。
4. **底部播放器条（PlayerBar）**：跨选项卡常驻的音乐控制条，可在底部状态栏一键隐藏，隐藏后仅收起界面、音频播放不中断。
5. **底部状态栏（StatusBar）**：展示后端连接状态、当前视图名、已开选项卡数、正在进行中的专注任务倒计时、**健康提醒迷你倒计时**、整机 CPU / 工作集内存 / 显存 / **实时流量（↓/↑）**读数、音乐快捷入口、**使用手册直达按钮**、最小化到托盘与退出按钮。

## 3. 暗色、亮色与日出日落自动主题

工作台提供三种主题模式，点击左侧导航栏底部三态开关或通过命令面板即可即时切换：

- **暗色**：中性炭黑与石墨灰层级，配克制琥珀金强调色，适合长时间编码与夜间阅读；
- **亮色**：纯白纸感高对比度方案，适合白天强光办公环境；
- **自动**：根据当地经纬度自动计算日出日落时刻，白天切换亮色、入夜自动切回暗色。

![百里觅码工作台亮色主题界面](/images/theme-light.webp)
*亮色主题下的首页仪表盘：纯白纸感背景配合清晰的卡片边界与图表配色*

## 4. 建议的首次配置顺序

完成安装后，推荐花 2 分钟完成以下三项配置，即可解锁全部智能特性：

1. 进入 **系统管理 → 基础设置 → AI 模型**，开启 **AI 大模型接入**，填入任意 OpenAI 兼容 / Anthropic / Gemini 模型的 API Key 并点击「立即检查全部」（用于 GitHub 榜单中文解读、进程中文名标注、投资**持仓分析报告**与股票 **AI 投研记录 / 政策与快讯解读**）。
2. 切换至 **模块与界面** 分组，按自己的日常习惯开关八大业务模块（支持按需隐藏不用的模块）、调整开机启动以及底部状态栏/任务栏进度条显示项。
3. 前往 **健康管理 → 健康提醒 / 提醒设置** 确认久坐、补水与护眼间隔，并按需开启强制休息或提示音；前往 **GitHub 榜单 → 今日榜** 点击「更新数据」拉取当日榜单快照，并在 **AI 新闻 → 最新资讯** 浏览当日动态。

::: tip 随时打开本手册
在工作台任意页面中，你都可以通过以下三种方式直达本使用手册：
- 点击底部状态栏右侧的 **书本图标（打开使用手册）**；
- 按 <kbd>Ctrl</kbd> + <kbd>K</kbd> 输入 `手册` 或 `help`，选择 **打开工作台使用手册**；
- 前往 **系统管理 → 关于**，点击 **使用手册** 按钮。
:::
