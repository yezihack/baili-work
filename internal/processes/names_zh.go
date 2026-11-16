package processes

import (
	"strings"
	"unicode"
)

// 本文件维护「可执行映像名 → 中文标注 / 英文全称」的内置字典。
//
// 设计取舍：
//   - 这是最常见的 Windows 系统进程与常用软件，命中即零延迟、零成本展示，
//     不消耗 AI 额度；查不到的才交给 app 层的 AI 补全解析器。
//   - key 一律为小写映像名（保留 .exe）；查询时大小写不敏感，且允许省略后缀。
//   - 中文名是给用户看的短标签（尽量不超过 12 个汉字），英文全称作为
//     tooltip 的补充信息，二者都不参与进程聚合的 key 计算。
//   - 只做静态数据，不引入任何依赖，方便 app 层与其它模块复用与单测。

// NameInfo 一个映像名的展示标注。
type NameInfo struct {
	Zh string `json:"zh"`
	En string `json:"en"`
}

// builtinNames 内置进程名称表。
//
// 分组顺序只是便于维护：Windows 核心 / 系统服务 / 系统应用 / 浏览器 /
// 开发工具 / 通讯办公 / 显卡驱动 / 娱乐媒体 / 实用工具 / AI 与本地模型。
var builtinNames = map[string]NameInfo{
	// ---- Windows 核心进程 ----
	"system":                      {Zh: "系统", En: "System"},
	"system idle process":         {Zh: "系统空闲进程", En: "System Idle Process"},
	"registry":                    {Zh: "注册表", En: "Windows Registry"},
	"memory compression":          {Zh: "内存压缩", En: "Memory Compression"},
	"secure system":               {Zh: "安全系统", En: "Secure System"},
	"system interrupts":           {Zh: "系统中断", En: "System Interrupts"},
	"smss.exe":                    {Zh: "会话管理器", En: "Session Manager"},
	"csrss.exe":                   {Zh: "客户端服务器运行时", En: "Client Server Runtime Process"},
	"wininit.exe":                 {Zh: "Windows 启动程序", En: "Windows Start-Up Application"},
	"winlogon.exe":                {Zh: "Windows 登录程序", En: "Windows Logon Application"},
	"userinit.exe":                {Zh: "用户初始化", En: "Userinit Logon Application"},
	"services.exe":                {Zh: "服务控制管理器", En: "Service Control Manager"},
	"lsass.exe":                   {Zh: "本地安全授权", En: "Local Security Authority Process"},
	"svchost.exe":                 {Zh: "Windows 服务宿主", En: "Service Host"},
	"fontdrvhost.exe":             {Zh: "字体驱动宿主", En: "Font Driver Host"},
	"dwm.exe":                     {Zh: "桌面窗口管理器", En: "Desktop Window Manager"},
	"explorer.exe":                {Zh: "Windows 资源管理器", En: "Windows Explorer"},
	"sihost.exe":                  {Zh: "Shell 基础结构宿主", En: "Shell Infrastructure Host"},
	"taskhostw.exe":               {Zh: "Windows 任务宿主", En: "Host Process for Windows Tasks"},
	"runtimebroker.exe":           {Zh: "运行时代理", En: "Runtime Broker"},
	"applicationframehost.exe":    {Zh: "应用框架宿主", En: "Application Frame Host"},
	"shellexperiencehost.exe":     {Zh: "Shell 体验宿主", En: "Shell Experience Host"},
	"startmenuexperiencehost.exe": {Zh: "开始菜单体验宿主", En: "Start Menu Experience Host"},
	"searchhost.exe":              {Zh: "Windows 搜索宿主", En: "Search Host"},
	"searchapp.exe":               {Zh: "Windows 搜索", En: "Windows Search"},
	"searchindexer.exe":           {Zh: "Windows 搜索索引器", En: "Microsoft Windows Search Indexer"},
	"searchprotocolhost.exe":      {Zh: "搜索协议宿主", En: "Search Protocol Host"},
	"searchfilterhost.exe":        {Zh: "搜索筛选宿主", En: "Search Filter Host"},
	"ctfmon.exe":                  {Zh: "输入法框架", En: "Common Text Framework Monitor"},
	"textinputhost.exe":           {Zh: "文本输入宿主", En: "Text Input Host"},
	"chsime.exe":                  {Zh: "微软拼音输入法", En: "Microsoft Chinese IME"},
	"conhost.exe":                 {Zh: "控制台窗口宿主", En: "Console Window Host"},
	"openconsole.exe":             {Zh: "控制台宿主", En: "Open Console"},
	"windowsterminal.exe":         {Zh: "Windows 终端", En: "Windows Terminal"},
	"cmd.exe":                     {Zh: "命令提示符", En: "Windows Command Processor"},
	"powershell.exe":              {Zh: "Windows PowerShell", En: "Windows PowerShell"},
	"pwsh.exe":                    {Zh: "PowerShell 7", En: "PowerShell"},
	"wsl.exe":                     {Zh: "适用于 Linux 的 Windows 子系统", En: "Windows Subsystem for Linux"},
	"wslservice.exe":              {Zh: "WSL 服务", En: "WSL Service"},
	"vmmem":                       {Zh: "虚拟机内存进程", En: "Virtual Machine Memory"},
	"vmmem.exe":                   {Zh: "虚拟机内存进程", En: "Virtual Machine Memory"},
	"dllhost.exe":                 {Zh: "COM 代理进程", En: "COM Surrogate"},
	"wmiprvse.exe":                {Zh: "WMI 提供程序宿主", En: "WMI Provider Host"},
	"unsecapp.exe":                {Zh: "WMI 事件接收器", En: "WMI Sink"},
	"wudfhost.exe":                {Zh: "用户模式驱动宿主", En: "Windows User-Mode Driver Framework Host"},
	"audiodg.exe":                 {Zh: "音频设备图形隔离", En: "Windows Audio Device Graph Isolation"},
	"spoolsv.exe":                 {Zh: "打印后台处理程序", En: "Print Spooler"},
	"printisolationhost.exe":      {Zh: "打印隔离宿主", En: "Print Isolation Host"},
	"wuauclt.exe":                 {Zh: "Windows 更新客户端", En: "Windows Update Client"},
	"trustedinstaller.exe":        {Zh: "Windows 模块安装程序", En: "Windows Modules Installer"},
	"tiworker.exe":                {Zh: "Windows 模块安装工作进程", En: "Windows Modules Installer Worker"},
	"msiexec.exe":                 {Zh: "Windows 安装程序", En: "Windows Installer"},
	"mscorsvw.exe":                {Zh: ".NET 运行时优化服务", En: ".NET Runtime Optimization Service"},
	"wermgr.exe":                  {Zh: "Windows 错误报告", En: "Windows Error Reporting"},
	"werfault.exe":                {Zh: "Windows 错误报告", En: "Windows Error Reporting"},
	"consent.exe":                 {Zh: "用户账户控制", En: "User Account Control (UAC)"},
	"logonui.exe":                 {Zh: "登录界面", En: "Logon User Interface"},
	"lockapp.exe":                 {Zh: "锁屏界面", En: "Lock Screen"},
	"backgroundtaskhost.exe":      {Zh: "后台任务宿主", En: "Background Task Host"},
	"sgrmbroker.exe":              {Zh: "系统防护运行时代理", En: "System Guard Runtime Monitor Broker"},
	"dashost.exe":                 {Zh: "设备关联服务宿主", En: "Device Association Service Provider Host"},
	"securityhealthservice.exe":   {Zh: "Windows 安全中心服务", En: "Windows Security Health Service"},
	"securityhealthsystray.exe":   {Zh: "Windows 安全中心托盘", En: "Windows Security Notification Icon"},
	"msmpeng.exe":                 {Zh: "Microsoft Defender 反恶意软件服务", En: "Microsoft Defender Antimalware Service"},
	"mpdefendercoreservice.exe":   {Zh: "Microsoft Defender 核心服务", En: "Microsoft Defender Core Service"},
	"nissrv.exe":                  {Zh: "Microsoft Defender 网络检查", En: "Microsoft Defender Network Inspection"},
	"smartscreen.exe":             {Zh: "SmartScreen 筛选器", En: "Windows SmartScreen"},
	"crashpad_handler.exe":        {Zh: "崩溃报告处理程序", En: "Crashpad Handler"},

	// ---- 系统自带应用 ----
	"taskmgr.exe":         {Zh: "任务管理器", En: "Task Manager"},
	"resmon.exe":          {Zh: "资源监视器", En: "Resource Monitor"},
	"perfmon.exe":         {Zh: "性能监视器", En: "Performance Monitor"},
	"mmc.exe":             {Zh: "Microsoft 管理控制台", En: "Microsoft Management Console"},
	"regedit.exe":         {Zh: "注册表编辑器", En: "Registry Editor"},
	"notepad.exe":         {Zh: "记事本", En: "Notepad"},
	"mspaint.exe":         {Zh: "画图", En: "Paint"},
	"calc.exe":            {Zh: "计算器", En: "Calculator"},
	"systemsettings.exe":  {Zh: "Windows 设置", En: "Windows Settings"},
	"gamebar.exe":         {Zh: "Xbox 游戏栏", En: "Xbox Game Bar"},
	"gamebarftserver.exe": {Zh: "Xbox 游戏栏服务", En: "Xbox Game Bar FTServer"},

	// ---- 浏览器 ----
	"chrome.exe":         {Zh: "谷歌浏览器", En: "Google Chrome"},
	"msedge.exe":         {Zh: "微软 Edge 浏览器", En: "Microsoft Edge"},
	"msedgewebview2.exe": {Zh: "Edge WebView2 运行时", En: "Microsoft Edge WebView2"},
	"firefox.exe":        {Zh: "火狐浏览器", En: "Mozilla Firefox"},
	"brave.exe":          {Zh: "Brave 浏览器", En: "Brave Browser"},
	"opera.exe":          {Zh: "Opera 浏览器", En: "Opera Browser"},
	"vivaldi.exe":        {Zh: "Vivaldi 浏览器", En: "Vivaldi"},
	"qqbrowser.exe":      {Zh: "QQ 浏览器", En: "QQ Browser"},
	"sogouexplorer.exe":  {Zh: "搜狗浏览器", En: "Sogou Explorer"},
	"360chrome.exe":      {Zh: "360 极速浏览器", En: "360 Chrome"},
	"iexplore.exe":       {Zh: "Internet Explorer", En: "Internet Explorer"},

	// ---- 开发工具 ----
	"code.exe":               {Zh: "VS Code 编辑器", En: "Visual Studio Code"},
	"cursor.exe":             {Zh: "Cursor 编辑器", En: "Cursor"},
	"windsurf.exe":           {Zh: "Windsurf 编辑器", En: "Windsurf"},
	"devenv.exe":             {Zh: "Visual Studio", En: "Microsoft Visual Studio"},
	"idea64.exe":             {Zh: "IntelliJ IDEA", En: "IntelliJ IDEA"},
	"pycharm64.exe":          {Zh: "PyCharm", En: "PyCharm"},
	"goland64.exe":           {Zh: "GoLand", En: "GoLand"},
	"webstorm64.exe":         {Zh: "WebStorm", En: "WebStorm"},
	"clion64.exe":            {Zh: "CLion", En: "CLion"},
	"rider64.exe":            {Zh: "JetBrains Rider", En: "Rider"},
	"eclipse.exe":            {Zh: "Eclipse IDE", En: "Eclipse"},
	"node.exe":               {Zh: "Node.js 运行时", En: "Node.js"},
	"python.exe":             {Zh: "Python 解释器", En: "Python"},
	"pythonw.exe":            {Zh: "Python 无窗口解释器", En: "Python (Windowless)"},
	"java.exe":               {Zh: "Java 运行时", En: "Java"},
	"javaw.exe":              {Zh: "Java 无窗口运行时", En: "Java (Windowless)"},
	"go.exe":                 {Zh: "Go 工具链", En: "Go Toolchain"},
	"dotnet.exe":             {Zh: ".NET 命令行", En: ".NET CLI"},
	"git.exe":                {Zh: "Git 版本控制", En: "Git"},
	"bash.exe":               {Zh: "Bash Shell", En: "Bash"},
	"ssh.exe":                {Zh: "SSH 客户端", En: "OpenSSH Client"},
	"wails.exe":              {Zh: "Wails 开发工具", En: "Wails CLI"},
	"docker desktop.exe":     {Zh: "Docker 桌面版", En: "Docker Desktop"},
	"com.docker.backend.exe": {Zh: "Docker 后端服务", En: "Docker Desktop Backend"},
	"postman.exe":            {Zh: "Postman 接口调试", En: "Postman"},
	"dbeaver.exe":            {Zh: "DBeaver 数据库工具", En: "DBeaver"},
	"navicat.exe":            {Zh: "Navicat 数据库管理", En: "Navicat"},
	"winscp.exe":             {Zh: "WinSCP 文件传输", En: "WinSCP"},
	"filezilla.exe":          {Zh: "FileZilla FTP 客户端", En: "FileZilla"},

	// ---- 通讯与办公 ----
	"wechat.exe":         {Zh: "微信", En: "WeChat"},
	"weixin.exe":         {Zh: "微信", En: "Weixin"},
	"wechatappex.exe":    {Zh: "微信小程序运行时", En: "WeChat App Runtime"},
	"qq.exe":             {Zh: "腾讯 QQ", En: "Tencent QQ"},
	"dingtalk.exe":       {Zh: "钉钉", En: "DingTalk"},
	"wxwork.exe":         {Zh: "企业微信", En: "WeCom"},
	"wecom.exe":          {Zh: "企业微信", En: "WeCom"},
	"feishu.exe":         {Zh: "飞书", En: "Feishu"},
	"lark.exe":           {Zh: "飞书", En: "Lark"},
	"telegram.exe":       {Zh: "Telegram", En: "Telegram"},
	"discord.exe":        {Zh: "Discord", En: "Discord"},
	"slack.exe":          {Zh: "Slack", En: "Slack"},
	"zoom.exe":           {Zh: "Zoom 会议", En: "Zoom"},
	"wemeetapp.exe":      {Zh: "腾讯会议", En: "Tencent Meeting"},
	"tencentmeeting.exe": {Zh: "腾讯会议", En: "Tencent Meeting"},
	"teams.exe":          {Zh: "Microsoft Teams", En: "Microsoft Teams"},
	"outlook.exe":        {Zh: "Microsoft Outlook", En: "Microsoft Outlook"},
	"winword.exe":        {Zh: "Microsoft Word", En: "Microsoft Word"},
	"excel.exe":          {Zh: "Microsoft Excel", En: "Microsoft Excel"},
	"powerpnt.exe":       {Zh: "Microsoft PowerPoint", En: "Microsoft PowerPoint"},
	"onenote.exe":        {Zh: "Microsoft OneNote", En: "Microsoft OneNote"},
	"msaccess.exe":       {Zh: "Microsoft Access", En: "Microsoft Access"},
	"wps.exe":            {Zh: "WPS 文字", En: "WPS Office Writer"},
	"et.exe":             {Zh: "WPS 表格", En: "WPS Office Spreadsheets"},
	"wpp.exe":            {Zh: "WPS 演示", En: "WPS Office Presentation"},
	"wpscloudsvr.exe":    {Zh: "WPS 云服务", En: "WPS Cloud Service"},
	"ksolaunch.exe":      {Zh: "WPS 启动器", En: "WPS Office Launcher"},
	"acrobat.exe":        {Zh: "Adobe Acrobat", En: "Adobe Acrobat"},
	"photoshop.exe":      {Zh: "Adobe Photoshop", En: "Adobe Photoshop"},
	"illustrator.exe":    {Zh: "Adobe Illustrator", En: "Adobe Illustrator"},
	"adobeipcbroker.exe": {Zh: "Adobe IPC 代理", En: "Adobe IPC Broker"},
	"coresync.exe":       {Zh: "Adobe 同步服务", En: "Adobe CoreSync"},
	"ccxprocess.exe":     {Zh: "Adobe 创意云进程", En: "Adobe CCXProcess"},

	// ---- 显卡与音频驱动 ----
	"nvcontainer.exe":         {Zh: "NVIDIA 容器服务", En: "NVIDIA Container"},
	"nvdisplay.container.exe": {Zh: "NVIDIA 显示容器", En: "NVIDIA Display Container LS"},
	"nvsphelper64.exe":        {Zh: "NVIDIA ShadowPlay 助手", En: "NVIDIA Share Helper"},
	"radeonsoftware.exe":      {Zh: "AMD Radeon 软件", En: "AMD Radeon Software"},
	"atieclxx.exe":            {Zh: "AMD 外部事件模块", En: "AMD External Events Client Module"},
	"igfxem.exe":              {Zh: "英特尔显卡扩展模块", En: "Intel Graphics Extension Module"},
	"rtkauduservice64.exe":    {Zh: "Realtek 音频服务", En: "Realtek Audio Universal Service"},
	"ravbg64.exe":             {Zh: "Realtek 音频后台", En: "Realtek Audio Background"},
	"ravcpl64.exe":            {Zh: "Realtek 音频管理器", En: "Realtek HD Audio Manager"},

	// ---- 娱乐与媒体 ----
	"steam.exe":             {Zh: "Steam 客户端", En: "Steam"},
	"steamwebhelper.exe":    {Zh: "Steam 网页助手", En: "Steam Web Helper"},
	"epicgameslauncher.exe": {Zh: "Epic 游戏启动器", En: "Epic Games Launcher"},
	"battle.net.exe":        {Zh: "暴雪战网", En: "Battle.net"},
	"obs64.exe":             {Zh: "OBS Studio 录屏", En: "OBS Studio"},
	"obs32.exe":             {Zh: "OBS Studio 录屏", En: "OBS Studio"},
	"vlc.exe":               {Zh: "VLC 播放器", En: "VLC Media Player"},
	"mpv.exe":               {Zh: "mpv 播放器", En: "mpv"},
	"spotify.exe":           {Zh: "Spotify", En: "Spotify"},
	"cloudmusic.exe":        {Zh: "网易云音乐", En: "NetEase Cloud Music"},
	"qqmusic.exe":           {Zh: "QQ 音乐", En: "QQ Music"},
	"itunes.exe":            {Zh: "iTunes", En: "iTunes"},
	"potplayermini64.exe":   {Zh: "PotPlayer 播放器", En: "PotPlayer"},

	// ---- 实用工具 ----
	"onedrive.exe":     {Zh: "Microsoft OneDrive", En: "OneDrive"},
	"dropbox.exe":      {Zh: "Dropbox", En: "Dropbox"},
	"baidunetdisk.exe": {Zh: "百度网盘", En: "Baidu Netdisk"},
	"everything.exe":   {Zh: "Everything 文件搜索", En: "Everything"},
	"listary.exe":      {Zh: "Listary 启动器", En: "Listary"},
	"snipaste.exe":     {Zh: "Snipaste 截图", En: "Snipaste"},
	"sharex.exe":       {Zh: "ShareX 截图", En: "ShareX"},
	"7zfm.exe":         {Zh: "7-Zip 文件管理器", En: "7-Zip File Manager"},
	"winrar.exe":       {Zh: "WinRAR 压缩工具", En: "WinRAR"},
	"flowlauncher.exe": {Zh: "Flow Launcher", En: "Flow Launcher"},

	// ---- AI 与本地大模型 ----
	"llama.exe":          {Zh: "llama.cpp 本地推理服务", En: "llama.cpp Server"},
	"llama-server.exe":   {Zh: "llama.cpp 本地推理服务", En: "llama.cpp Server"},
	"ollama.exe":         {Zh: "Ollama 本地模型服务", En: "Ollama"},
	"baili-work.exe":     {Zh: "百里觅码工作台", En: "Baili Work Workbench"},
	"baili-work-dev.exe": {Zh: "百里觅码工作台（开发版）", En: "Baili Work Workbench (dev)"},
	// 改名前构建的旧产物：同一应用，优先按新名字展示。
	"workbench.exe":     {Zh: "百里觅码工作台", En: "Baili Work Workbench"},
	"workbench-dev.exe": {Zh: "百里觅码工作台（开发版）", En: "Baili Work Workbench (dev)"},
	"workbuddy.exe":     {Zh: "WorkBuddy 智能助手", En: "WorkBuddy"},
	"workbuddyai.exe":   {Zh: "WorkBuddy AI 服务", En: "WorkBuddy AI"},
	"codebuddy cn.exe":  {Zh: "CodeBuddy 编程助手", En: "CodeBuddy"},
	"trae cn.exe":       {Zh: "Trae 编程助手", En: "Trae"},
	"claude.exe":        {Zh: "Claude 桌面客户端", En: "Claude"},
	"githubdesktop.exe": {Zh: "GitHub Desktop", En: "GitHub Desktop"},
	"sourcetree.exe":    {Zh: "Sourcetree Git 客户端", En: "Sourcetree"},
	"typora.exe":        {Zh: "Typora 编辑器", En: "Typora"},
	"obsidian.exe":      {Zh: "Obsidian 笔记", En: "Obsidian"},
	"notion.exe":        {Zh: "Notion 笔记", En: "Notion"},
	"语雀.exe":            {Zh: "语雀文档", En: "Yuque"},
	"百度翻译.exe":          {Zh: "百度翻译", En: "Baidu Translate"},

	// ---- 远程控制 / 安全 / 输入法 ----
	"todesk.exe":             {Zh: "ToDesk 远程控制", En: "ToDesk"},
	"sunloginclient.exe":     {Zh: "向日葵远程控制", En: "Sunlogin"},
	"teamviewer.exe":         {Zh: "TeamViewer 远程控制", En: "TeamViewer"},
	"anydesk.exe":            {Zh: "AnyDesk 远程控制", En: "AnyDesk"},
	"hipstray.exe":           {Zh: "火绒安全软件", En: "Huorong Security"},
	"hipsdaemon.exe":         {Zh: "火绒安全服务", En: "Huorong Security Daemon"},
	"usysdiag.exe":           {Zh: "火绒系统诊断", En: "Huorong System Diagnostics"},
	"360tray.exe":            {Zh: "360 安全卫士", En: "360 Safe"},
	"zhudongfangyu.exe":      {Zh: "360 主动防御", En: "360 Active Defense"},
	"qqpctray.exe":           {Zh: "腾讯电脑管家", En: "Tencent PC Manager"},
	"mspcmanagerservice.exe": {Zh: "微软电脑管家服务", En: "Microsoft PC Manager Service"},
	"sogouimebroker.exe":     {Zh: "搜狗输入法代理", En: "Sogou IME Broker"},
	"sgtool.exe":             {Zh: "搜狗输入法工具", En: "Sogou IME Tool"},
	"sgimeguard.exe":         {Zh: "搜狗输入法守护", En: "Sogou IME Guard"},
	"googleupdate.exe":       {Zh: "Google 更新服务", En: "Google Update"},

	// ---- 效率 / 下载 / 其它工具 ----
	"systeminformer.exe": {Zh: "System Informer 系统工具", En: "System Informer"},
	"nvidia overlay.exe": {Zh: "NVIDIA 游戏内覆盖层", En: "NVIDIA Overlay"},
	"fdm.exe":            {Zh: "Free Download Manager 下载器", En: "Free Download Manager"},
	"motrix.exe":         {Zh: "Motrix 下载器", En: "Motrix"},
	"qbittorrent.exe":    {Zh: "qBittorrent 下载器", En: "qBittorrent"},
	"pixpin.exe":         {Zh: "PixPin 截图工具", En: "PixPin"},
	"utools.exe":         {Zh: "uTools 效率工具", En: "uTools"},
	"quicker.exe":        {Zh: "Quicker 快捷工具", En: "Quicker"},
}

// NormalizeExeKey 把映像名规范成字典 key：去空白、转小写、保留原后缀。
func NormalizeExeKey(exe string) string {
	return strings.ToLower(strings.TrimSpace(exe))
}

// BuiltinName 查询内置标注。
//
// 兼容两种输入：带后缀的 "dwm.exe" 与聚合行的 "dwm"；对 "System"、
// "Registry" 这类本身没有后缀的系统进程同样适用。
func BuiltinName(exe string) (NameInfo, bool) {
	key := NormalizeExeKey(exe)
	if key == "" {
		return NameInfo{}, false
	}
	if info, ok := builtinNames[key]; ok {
		return info, true
	}
	if !strings.HasSuffix(key, ".exe") {
		if info, ok := builtinNames[key+".exe"]; ok {
			return info, true
		}
	}
	return NameInfo{}, false
}

// InferFromChineseExe 从本身含中文的可执行文件名推断标注。
//
// 例如「百度翻译.exe」「语雀.exe」——中文名已经是最好的标注，既不需要查字典
// 也不该浪费一次 AI 请求；去掉 .exe 后直接返回中文名（英文名留空）。
func InferFromChineseExe(exe string) (NameInfo, bool) {
	name := strings.TrimSpace(exe)
	if len(name) >= 4 && strings.EqualFold(name[len(name)-4:], ".exe") {
		name = name[:len(name)-4]
	}
	name = strings.TrimSpace(name)
	if name == "" {
		return NameInfo{}, false
	}
	han := false
	for _, r := range name {
		if unicode.Is(unicode.Han, r) {
			han = true
			break
		}
	}
	if !han {
		return NameInfo{}, false
	}
	return NameInfo{Zh: name}, true
}

// BuiltinNameCount 返回内置条目数，供状态栏与单测使用。
func BuiltinNameCount() int {
	return len(builtinNames)
}
