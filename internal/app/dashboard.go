package app

// 仪表盘聚合层。
//
// 设计取舍：
//   - GetDashboard 不返回 error。四个模块各自降级（Available / Message / Warnings），
//     任何一个采集失败都不该让整个仪表盘白屏。
//   - 只编排现有领域包的只读方法，不新增 SQL、不改领域包：工作台库不可用时，
//     榜单类统计会自动退化为「仅最新一天」或显示明确错误。
//   - 榜单明细用 List() 遍历六榜后在内存聚合，口径是「当前最新一天的榜单条目」，
//     与 Meta.TotalRepos（跨榜去重仓库数）不同，前端图表会标注。

import (
	"fmt"
	"os"
	"runtime"
	"sort"
	"strings"
	"time"

	"workbench/internal/logging"
	"workbench/internal/processes"
	"workbench/internal/trendshift"
	"workbench/internal/version"
)

const bytesPerMB = 1024 * 1024

// SelfProcessName 工作台自身进程的展示名，与构建产物保持一致
// （wails.json 的 outputfilename：Baili-work.exe → Baili-work）。
const SelfProcessName = "Baili-work"

// Dashboard 仪表盘一次拉取的全部数据。
type Dashboard struct {
	GeneratedAt string             `json:"generatedAt"`
	System      DashboardSystem    `json:"system"`
	Trend       DashboardTrend     `json:"trend"`
	Ports       DashboardPorts     `json:"ports"`
	GPU         DashboardGPU       `json:"gpu"`
	Resources   DashboardResources `json:"resources"`
	Self        DashboardSelf      `json:"self"`
	Warnings    []string           `json:"warnings"`
}

// DashboardCount 通用的「名称 -> 数值」条目，供柱状/饼图直接使用。
type DashboardCount struct {
	Name  string `json:"name"`
	Value int64  `json:"value"`
}

// DashboardFile 本地数据文件体积与修改时间。
type DashboardFile struct {
	Name       string `json:"name"`
	Path       string `json:"path"`
	Bytes      int64  `json:"bytes"`
	ModifiedAt string `json:"modifiedAt"`
	Exists     bool   `json:"exists"`
}

// DashboardSystem 应用运行状况。
type DashboardSystem struct {
	UptimeSec      int64           `json:"uptimeSec"`
	StartedAt      string          `json:"startedAt"`
	Version        string          `json:"version"`
	Commit         string          `json:"commit"`
	BuildTime      string          `json:"buildTime"`
	GoVersion      string          `json:"goVersion"`
	Platform       string          `json:"platform"`
	Debug          bool            `json:"debug"`
	Goroutines     int             `json:"goroutines"`
	HeapAllocMB    float64         `json:"heapAllocMB"`
	AutoRefreshOn  bool            `json:"autoRefreshOn"`
	AutoRefreshMin int             `json:"autoRefreshMinutes"`
	Groups         int             `json:"groups"`
	Pages          int             `json:"pages"`
	Files          []DashboardFile `json:"files"`
}

// DashboardBoard 单个榜单的条目规模。
type DashboardBoard struct {
	Source       string `json:"source"`
	Label        string `json:"label"`
	Count        int    `json:"count"`
	LatestDate   string `json:"latestDate"`
	SnapshotDays int    `json:"snapshotDays"`
}

// DashboardRepo 星标 TopN 仓库。
type DashboardRepo struct {
	Repo     string `json:"repo"`
	Stars    int64  `json:"stars"`
	Language string `json:"language"`
}

// DashboardTrend 榜单统计。
type DashboardTrend struct {
	Available    bool             `json:"available"`
	LoadError    string           `json:"loadError"`
	TotalRepos   int              `json:"totalRepos"`
	TotalRows    int              `json:"totalRows"`
	SnapshotDays int              `json:"snapshotDays"`
	LatestDate   string           `json:"latestDate"`
	OldestDate   string           `json:"oldestDate"`
	GeneratedAt  string           `json:"generatedAt"`
	StaleDays    int              `json:"staleDays"`
	IsStale      bool             `json:"isStale"`
	ProfiledZh   int              `json:"profiledZh"`
	NewCount     int              `json:"newCount"`
	Boards       []DashboardBoard `json:"boards"`
	Languages    []DashboardCount `json:"languages"`
	StarBuckets  []DashboardCount `json:"starBuckets"`
	Licenses     []DashboardCount `json:"licenses"`
	Tags         []DashboardCount `json:"tags"`
	Daily        []DashboardCount `json:"daily"`
	TopRepos     []DashboardRepo  `json:"topRepos"`
}

// DashboardPorts 监听端口统计。
//
// Total 是「记录数」：同一端口在 IPv4/IPv6 或多网卡上各占一条；
// UniquePorts 按 (协议, 端口) 去重，才是真正的端口数。
type DashboardPorts struct {
	Available    bool             `json:"available"`
	Message      string           `json:"message"`
	Total        int              `json:"total"`
	UniquePorts  int              `json:"uniquePorts"`
	TCP          int              `json:"tcp"`
	UDP          int              `json:"udp"`
	Exposed      int              `json:"exposed"`
	LoopbackOnly int              `json:"loopbackOnly"`
	Restricted   int              `json:"restricted"`
	Processes    int              `json:"processes"`
	ScannedAt    string           `json:"scannedAt"`
	ElapsedMS    int64            `json:"elapsedMs"`
	Protocol     []DashboardCount `json:"protocol"`
	Ranges       []DashboardCount `json:"ranges"`
	Families     []DashboardCount `json:"families"`
	Scopes       []DashboardCount `json:"scopes"`
	TopProcesses []DashboardCount `json:"topProcesses"`
}

// DashboardGPUPoint GPU 历史曲线的一个采样点。
type DashboardGPUPoint struct {
	Time        int64   `json:"time"`
	GPUPercent  float64 `json:"gpuPercent"`
	DedicatedMB float64 `json:"dedicatedMB"`
	PowerW      float64 `json:"powerW"`
	TempC       float64 `json:"tempC"`
	FanPercent  float64 `json:"fanPercent"`
}

// DashboardGPU GPU 实时指标与历史。
//
// HasTemp / HasPower / HasFan 来自 Capabilities：为 false 时对应数值是 0，
// 前端必须显示 N/A，不能把 0 当成真实读数。
type DashboardGPU struct {
	Available        bool                `json:"available"`
	Message          string              `json:"message"`
	DeviceName       string              `json:"deviceName"`
	Vendor           string              `json:"vendor"`
	Source           string              `json:"source"`
	GPUPercent       float64             `json:"gpuPercent"`
	DedicatedUsedMB  float64             `json:"dedicatedUsedMB"`
	DedicatedTotalMB float64             `json:"dedicatedTotalMB"`
	SharedUsedMB     float64             `json:"sharedUsedMB"`
	SharedTotalMB    float64             `json:"sharedTotalMB"`
	TempC            float64             `json:"tempC"`
	PowerW           float64             `json:"powerW"`
	PowerLimitW      float64             `json:"powerLimitW"`
	FanPercent       float64             `json:"fanPercent"`
	HasTemp          bool                `json:"hasTemp"`
	HasPower         bool                `json:"hasPower"`
	HasFan           bool                `json:"hasFan"`
	WindowSec        int                 `json:"windowSec"`
	SampledAt        string              `json:"sampledAt"`
	History          []DashboardGPUPoint `json:"history"`
	Processes        []DashboardCount    `json:"processes"`
}

// DashboardResources 整机资源概览，与「进程资源」页顶部三张汇总卡同口径。
//
// CPU / 内存是当前枚举到的所有软件之和（CPU 以全部逻辑核为分母，内存是工作集）；
// 专用显存取 GPU Adapter Memory 的全局读数，分母是显卡专用显存总量。
// GPU 不可用时 Available 仍可能为 true，此时 GpuAvailable=false，前端显存卡须显示「—」。
type DashboardResources struct {
	Available           bool    `json:"available"`
	Message             string  `json:"message"`
	Warming             bool    `json:"warming"`
	GeneratedAt         string  `json:"generatedAt"`
	CPUPercent          float64 `json:"cpuPercent"`
	LogicalCpus         int     `json:"logicalCpus"`
	AppCount            int     `json:"appCount"`
	ProcessCount        int     `json:"processCount"`
	MemoryBytes         uint64  `json:"memoryBytes"`
	TotalMemoryBytes    uint64  `json:"totalMemoryBytes"`
	MemoryPercent       float64 `json:"memoryPercent"`
	GpuAvailable        bool    `json:"gpuAvailable"`
	DedicatedUsedBytes  uint64  `json:"dedicatedUsedBytes"`
	DedicatedTotalBytes uint64  `json:"dedicatedTotalBytes"`
	VramPercent         float64 `json:"vramPercent"`
}

// DashboardSelf 工作台自身（Baili-work）及其 WebView2 子进程树的实时占用。
//
// 口径说明：
//   - 进程级指标（CPU / 工作集 / 私有字节 / 显存 / 线程）是整棵进程树之和，
//     因为 Wails 的界面渲染跑在 msedgewebview2.exe 子进程里，只算主进程会失真；
//   - Goroutines / HeapAllocMB / GOMAXPROCS 来自 Go 运行时，与进程树无关；
//   - MemoryPercent / VramPercent 的分母取不到时为 0，前端按 Available 与
//     DedicatedTotalBytes 判断是否显示「—」，不拿 0 冒充读数。
type DashboardSelf struct {
	Available           bool    `json:"available"`
	Message             string  `json:"message"`
	Name                string  `json:"name"`
	PID                 int     `json:"pid"`
	ProcessCount        int     `json:"processCount"`
	ThreadCount         int     `json:"threadCount"`
	CPUPercent          float64 `json:"cpuPercent"`
	MemoryBytes         uint64  `json:"memoryBytes"`
	PrivateBytes        uint64  `json:"privateBytes"`
	MemoryPercent       float64 `json:"memoryPercent"`
	TotalMemoryBytes    uint64  `json:"totalMemoryBytes"`
	GpuAvailable        bool    `json:"gpuAvailable"`
	GPUPercent          float64 `json:"gpuPercent"`
	DedicatedUsedBytes  uint64  `json:"dedicatedUsedBytes"`
	DedicatedTotalBytes uint64  `json:"dedicatedTotalBytes"`
	VramPercent         float64 `json:"vramPercent"`
	Goroutines          int     `json:"goroutines"`
	GOMAXPROCS          int     `json:"gomaxprocs"`
	HeapAllocMB         float64 `json:"heapAllocMB"`
	UptimeSec           int64   `json:"uptimeSec"`
	// Warming 进程侧正在建立 CPU 基线，本轮 CPU 读数不可用。
	Warming bool `json:"warming"`
}

// GetDashboard 一次返回系统运行、榜单、端口、GPU、整机资源与工作台自身占用的聚合统计。
//
// 前端按固定间隔轮询即可；本方法内部不缓存，各领域包自己有节流/内存快照。
// 进程快照只在这里取一次，同时喂给「整机资源」与「工作台自身占用」，
// 避免同一轮里两次枚举全量进程（第二次必然命中 900ms 节流，纯属白跑）。
func (a *App) GetDashboard() Dashboard {
	snap := a.processSnapshot()
	d := Dashboard{
		GeneratedAt: time.Now().Format("2006-01-02 15:04:05"),
		System:      a.dashboardSystem(),
		Trend:       a.dashboardTrend(),
		Ports:       a.dashboardPorts(),
		GPU:         a.dashboardGPU(),
		Resources:   a.dashboardResources(snap),
		Self:        a.dashboardSelf(snap),
	}
	d.Warnings = []string{}
	if !d.Trend.Available {
		d.Warnings = append(d.Warnings, "榜单数据不可用："+firstNonEmpty(d.Trend.LoadError, "榜单数据尚未加载"))
	}
	if !d.Ports.Available {
		d.Warnings = append(d.Warnings, "端口统计不可用："+firstNonEmpty(d.Ports.Message, "采集失败"))
	}
	if !d.GPU.Available {
		d.Warnings = append(d.Warnings, "GPU 统计不可用："+firstNonEmpty(d.GPU.Message, "未检测到可用计数器"))
	}
	if !d.Resources.Available {
		d.Warnings = append(d.Warnings, "整机资源不可用："+firstNonEmpty(d.Resources.Message, "进程采集服务未初始化"))
	} else if !d.Self.Available {
		// 整机快照正常、却定位不到自身进程：属于真异常（PID 缺失 / 权限不足），
		// 值得单独提示；进程采集整体不可用时上面那条已经说明原因，不重复刷屏。
		d.Warnings = append(d.Warnings, "工作台自身占用不可用："+firstNonEmpty(d.Self.Message, "未能定位工作台进程"))
	}
	return d
}

// processSnapshot 取一次进程快照，供「整机资源」与「工作台自身占用」共用。
//
// 与 GetProcessSnapshot 的区别：不补中文标注、不触发 AI 补全队列——
// 仪表盘每 10 秒轮询一次，走那条路径会无谓地唤醒后台 AI 请求。
func (a *App) processSnapshot() processes.Snapshot {
	if a.procs == nil {
		return processes.Snapshot{
			GeneratedAt: time.Now().Format("2006-01-02 15:04:05"),
			Apps:        []processes.AppRow{},
			Message:     "进程采集服务未初始化",
		}
	}
	return a.procs.Snapshot(a.processGPUContext())
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}

// ---------------------------------------------------------------------------
// 系统运行
// ---------------------------------------------------------------------------

func (a *App) dashboardSystem() DashboardSystem {
	v := version.Get()
	var ms runtime.MemStats
	runtime.ReadMemStats(&ms)

	s := DashboardSystem{
		Version:        v.Version,
		Commit:         v.Commit,
		BuildTime:      v.BuildTime,
		GoVersion:      v.GoVersion,
		Platform:       v.Platform,
		Debug:          a.cfg.App.Debug,
		Goroutines:     runtime.NumGoroutine(),
		HeapAllocMB:    float64(ms.HeapAlloc) / bytesPerMB,
		AutoRefreshMin: a.cfg.TrendShift.AutoRefreshMinutes,
		AutoRefreshOn:  a.autoRefreshStop != nil,
	}
	if !a.startedAt.IsZero() {
		s.StartedAt = a.startedAt.Format("2006-01-02 15:04:05")
		s.UptimeSec = int64(time.Since(a.startedAt).Seconds())
	}
	if a.nav != nil {
		for _, root := range a.nav.Tree() {
			if root.IsGroup() {
				s.Groups++
				s.Pages += len(root.Children)
			} else {
				s.Pages++
			}
		}
	}
	s.Files = a.dashboardFiles()
	return s
}

func (a *App) dashboardFiles() []DashboardFile {
	paths := []struct{ name, path string }{
		{"工作台库（含业务数据与榜单数据）", a.cfg.ResolveSQLitePath()},
		{"运行日志", logging.DefaultLogFile()},
	}
	out := make([]DashboardFile, 0, len(paths))
	for _, p := range paths {
		f := DashboardFile{Name: p.name, Path: p.path}
		if st, err := os.Stat(p.path); err == nil {
			f.Exists = true
			f.Bytes = st.Size()
			f.ModifiedAt = st.ModTime().Format("2006-01-02 15:04:05")
		}
		out = append(out, f)
	}
	return out
}

// ---------------------------------------------------------------------------
// 榜单
// ---------------------------------------------------------------------------

func (a *App) dashboardTrend() DashboardTrend {
	out := DashboardTrend{
		Boards:    []DashboardBoard{},
		Languages: []DashboardCount{},
		Licenses:  []DashboardCount{},
		Tags:      []DashboardCount{},
		Daily:     []DashboardCount{},
		TopRepos:  []DashboardRepo{},
	}
	if a.ts == nil {
		out.LoadError = "榜单服务未初始化"
		return out
	}

	m := a.ts.Meta()
	out.LoadError = m.LoadError
	out.TotalRepos = m.TotalRepos
	out.TotalRows = m.TotalRows
	out.SnapshotDays = m.SnapshotDays
	out.LatestDate = m.LatestDate
	out.OldestDate = m.OldestDate
	out.GeneratedAt = m.GeneratedAt
	out.StaleDays = m.StaleDays
	out.IsStale = m.IsStale
	out.ProfiledZh = m.ProfiledZh
	out.Available = m.TotalRepos > 0 && strings.TrimSpace(m.LoadError) == ""

	for _, b := range m.Boards {
		out.Boards = append(out.Boards, DashboardBoard{
			Source:       b.Source,
			Label:        b.Label,
			Count:        b.Count,
			LatestDate:   b.LatestDate,
			SnapshotDays: b.SnapshotDays,
		})
	}

	// 六榜最新一天的明细合并后在内存聚合。List 每次单独持读锁，期间若正好
	// 发生 Refresh，各卡片可能来自相邻两个快照版本；仪表盘是概览级视图，可接受。
	all := make([]trendshift.Item, 0, 256)
	for _, b := range m.Boards {
		res, err := a.ts.List(trendshift.ListOptions{Source: b.Source})
		if err != nil {
			continue
		}
		out.NewCount += res.NewCount
		all = append(all, res.Items...)
	}

	languages := map[string]int64{}
	licenses := map[string]int64{}
	tags := map[string]int64{}
	var stars [5]int64
	repoMax := map[string]DashboardRepo{}
	for _, it := range all {
		lang := strings.TrimSpace(it.Language)
		if lang == "" {
			lang = "未知"
		}
		languages[lang]++
		lic := strings.TrimSpace(it.LicenseName)
		if lic == "" {
			lic = "未知"
		}
		licenses[lic]++
		for _, t := range it.Tags {
			if t = strings.TrimSpace(t); t != "" {
				tags[t]++
			}
		}
		switch {
		case it.Stars < 1000:
			stars[0]++
		case it.Stars < 5000:
			stars[1]++
		case it.Stars < 10000:
			stars[2]++
		case it.Stars < 50000:
			stars[3]++
		default:
			stars[4]++
		}
		if it.Repo != "" {
			prev, ok := repoMax[it.Repo]
			if !ok || it.Stars > prev.Stars {
				repoMax[it.Repo] = DashboardRepo{Repo: it.Repo, Stars: it.Stars, Language: lang}
			}
		}
	}

	out.Languages = topCounts(languages, 10, "其它")
	out.Licenses = topCounts(licenses, 8, "其它")
	out.Tags = topCounts(tags, 10, "其它")
	out.StarBuckets = []DashboardCount{
		{Name: "< 1k", Value: stars[0]},
		{Name: "1k–5k", Value: stars[1]},
		{Name: "5k–10k", Value: stars[2]},
		{Name: "10k–50k", Value: stars[3]},
		{Name: "≥ 50k", Value: stars[4]},
	}

	repos := make([]DashboardRepo, 0, len(repoMax))
	for _, r := range repoMax {
		repos = append(repos, r)
	}
	sort.Slice(repos, func(i, j int) bool { return repos[i].Stars > repos[j].Stars })
	if len(repos) > 10 {
		repos = repos[:10]
	}
	out.TopRepos = repos

	// 每日上榜条目总数：逐榜取日历再按日期累加。JSON 模式下每个榜只有最新一天，
	// 累加后自然也只剩一天，无需额外的降级分支。
	daily := map[string]int64{}
	for _, b := range m.Boards {
		days, err := a.ts.CalendarDays(b.Source)
		if err != nil {
			continue
		}
		for _, d := range days {
			daily[d.Date] += int64(d.Count)
		}
	}
	days := make([]DashboardCount, 0, len(daily))
	for k, v := range daily {
		days = append(days, DashboardCount{Name: k, Value: v})
	}
	sort.Slice(days, func(i, j int) bool { return days[i].Name < days[j].Name })
	if len(days) > 30 {
		days = days[len(days)-30:]
	}
	out.Daily = days
	return out
}

func topCounts(m map[string]int64, limit int, others string) []DashboardCount {
	out := make([]DashboardCount, 0, len(m))
	for k, v := range m {
		out = append(out, DashboardCount{Name: k, Value: v})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Value != out[j].Value {
			return out[i].Value > out[j].Value
		}
		return out[i].Name < out[j].Name
	})
	if limit > 0 && len(out) > limit {
		var rest int64
		for _, c := range out[limit:] {
			rest += c.Value
		}
		out = out[:limit]
		if rest > 0 && others != "" {
			out = append(out, DashboardCount{Name: others, Value: rest})
		}
	}
	return out
}

// ---------------------------------------------------------------------------
// 端口
// ---------------------------------------------------------------------------

func (a *App) dashboardPorts() DashboardPorts {
	out := DashboardPorts{
		Protocol:     []DashboardCount{},
		Ranges:       []DashboardCount{},
		Families:     []DashboardCount{},
		Scopes:       []DashboardCount{},
		TopProcesses: []DashboardCount{},
	}
	if a.ports == nil {
		out.Message = "端口服务未初始化"
		return out
	}
	snap, err := a.ports.List()
	if err != nil {
		out.Message = err.Error()
		return out
	}
	out.Available = true
	out.Message = snap.Summary.Message
	out.Total = snap.Summary.Total
	out.TCP = snap.Summary.TCP
	out.UDP = snap.Summary.UDP
	out.Exposed = snap.Summary.Exposed
	out.LoopbackOnly = snap.Summary.LoopbackOnly
	out.Restricted = snap.Summary.Restricted
	out.ScannedAt = snap.Summary.ScannedAt
	out.ElapsedMS = snap.Summary.ElapsedMS
	out.Protocol = []DashboardCount{
		{Name: "TCP", Value: int64(out.TCP)},
		{Name: "UDP", Value: int64(out.UDP)},
	}

	seen := map[string]bool{}
	pids := map[int]bool{}
	families := map[string]int64{}
	scopes := map[string]int64{}
	processes := map[string]int64{}
	var ranges [3]int64
	for _, e := range snap.Entries {
		key := fmt.Sprintf("%s/%d", e.Protocol, e.Port)
		if !seen[key] {
			seen[key] = true
			out.UniquePorts++
		}
		if e.PID > 0 {
			pids[e.PID] = true
		}
		switch {
		case e.Port < 1024:
			ranges[0]++
		case e.Port < 49152:
			ranges[1]++
		default:
			ranges[2]++
		}
		family := firstNonEmpty(e.Family, "未知")
		families[family]++
		scope := firstNonEmpty(e.ScopeLabel, e.Scope, "未知")
		scopes[scope]++
		name := firstNonEmpty(e.Process, "未知进程")
		processes[name]++
	}
	out.Processes = len(pids)
	out.Ranges = []DashboardCount{
		{Name: "熟知端口 <1024", Value: ranges[0]},
		{Name: "注册端口 1024–49151", Value: ranges[1]},
		{Name: "动态端口 ≥49152", Value: ranges[2]},
	}
	out.Families = topCounts(families, 0, "")
	out.Scopes = topCounts(scopes, 0, "")
	out.TopProcesses = topCounts(processes, 8, "其它")
	return out
}

// ---------------------------------------------------------------------------
// GPU
// ---------------------------------------------------------------------------

func (a *App) dashboardGPU() DashboardGPU {
	out := DashboardGPU{History: []DashboardGPUPoint{}, Processes: []DashboardCount{}}
	if a.gpu == nil {
		out.Message = "GPU 服务未初始化"
		return out
	}
	snap, err := a.gpu.Snapshot()
	if err != nil {
		out.Message = err.Error()
		return out
	}
	if snap.Device.Name == "" && len(snap.History) == 0 {
		out.Message = firstNonEmpty(snap.Message, "未检测到可用的 GPU 计数器")
		return out
	}

	out.Available = true
	out.Message = snap.Message
	out.DeviceName = snap.Device.Name
	out.Vendor = snap.Device.Vendor
	out.Source = snap.Device.Source
	out.GPUPercent = snap.Current.GPUPercent
	out.DedicatedUsedMB = float64(snap.Current.DedicatedUsedBytes) / bytesPerMB
	out.DedicatedTotalMB = float64(snap.Device.DedicatedTotalBytes) / bytesPerMB
	out.SharedUsedMB = float64(snap.Current.SharedUsedBytes) / bytesPerMB
	out.SharedTotalMB = float64(snap.Device.SharedTotalBytes) / bytesPerMB
	out.TempC = snap.Current.TempC
	out.PowerW = snap.Current.PowerW
	out.PowerLimitW = snap.Current.PowerLimitW
	out.FanPercent = snap.Current.FanPercent
	out.HasTemp = snap.Capabilities.Temperature
	out.HasPower = snap.Capabilities.Power
	out.HasFan = snap.Capabilities.Fan
	out.WindowSec = snap.WindowSec
	out.SampledAt = snap.SampledAt

	for _, p := range snap.History {
		out.History = append(out.History, DashboardGPUPoint{
			Time:        p.Time,
			GPUPercent:  p.GPUPercent,
			DedicatedMB: float64(p.DedicatedUsedBytes) / bytesPerMB,
			PowerW:      p.PowerW,
			TempC:       p.TempC,
			FanPercent:  p.FanPercent,
		})
	}

	procs := make([]DashboardCount, 0, len(snap.Processes))
	for _, p := range snap.Processes {
		procs = append(procs, DashboardCount{
			Name:  firstNonEmpty(p.Name, fmt.Sprintf("进程 %d", p.PID)),
			Value: int64(p.DedicatedUsedBytes / bytesPerMB),
		})
	}
	sort.Slice(procs, func(i, j int) bool { return procs[i].Value > procs[j].Value })
	if len(procs) > 8 {
		procs = procs[:8]
	}
	out.Processes = procs
	return out
}

// ---------------------------------------------------------------------------
// 整机资源
// ---------------------------------------------------------------------------

// dashboardResources 复用「进程资源」页的同一份快照，只取 Totals / Host。
//
// 刻意不调用 GetProcessSnapshot()：那个方法会给每行补中文标注并把仍缺标注的
// 映像名推进 AI 补全队列，仪表盘每 10 秒轮询一次会无谓地触发后台 AI 请求。
// Service.Snapshot 自带 900ms 节流与 CPU 差值基线，两个页面共用一份状态；
// 前端只在页面可见时轮询，同一时刻只有一个页面在采集，不会互相抢基线。
func (a *App) dashboardResources(snap processes.Snapshot) DashboardResources {
	out := DashboardResources{GeneratedAt: time.Now().Format("2006-01-02 15:04:05")}
	if a.procs == nil {
		out.Message = "进程采集服务未初始化"
		return out
	}

	out.Available = snap.Available
	out.Message = snap.Message
	out.Warming = snap.Warming
	if snap.GeneratedAt != "" {
		out.GeneratedAt = snap.GeneratedAt
	}
	out.CPUPercent = snap.Totals.CPUPercent
	out.LogicalCpus = snap.Host.LogicalCPUs
	out.AppCount = snap.Totals.AppCount
	out.ProcessCount = snap.Totals.ProcessCount
	out.MemoryBytes = snap.Totals.MemoryBytes
	out.TotalMemoryBytes = snap.Host.TotalMemoryBytes
	out.MemoryPercent = snap.Totals.MemoryPercent
	out.GpuAvailable = snap.Host.GpuAvailable
	out.DedicatedUsedBytes = snap.Totals.DedicatedUsedBytes
	out.DedicatedTotalBytes = snap.Host.DedicatedTotalBytes
	out.VramPercent = snap.Totals.VramPercent
	return out
}

// ---------------------------------------------------------------------------
// 工作台自身占用
// ---------------------------------------------------------------------------

// dashboardSelf 汇总工作台自身（含 WebView2 子进程树）的实时占用。
//
// 进程侧数字来自本次快照的进程树，Go 运行时数字（协程 / 堆 / P 数）直接现读；
// 两类指标刻意放在同一个结构里，前端一张卡片就能说清「工作台这个应用吃了多少」。
func (a *App) dashboardSelf(snap processes.Snapshot) DashboardSelf {
	var ms runtime.MemStats
	runtime.ReadMemStats(&ms)

	out := DashboardSelf{
		Name:                SelfProcessName,
		PID:                 os.Getpid(),
		Goroutines:          runtime.NumGoroutine(),
		GOMAXPROCS:          runtime.GOMAXPROCS(0),
		HeapAllocMB:         float64(ms.HeapAlloc) / bytesPerMB,
		TotalMemoryBytes:    snap.Host.TotalMemoryBytes,
		DedicatedTotalBytes: snap.Host.DedicatedTotalBytes,
		GpuAvailable:        snap.Host.GpuAvailable,
		Warming:             snap.Warming,
	}
	if !a.startedAt.IsZero() {
		out.UptimeSec = int64(time.Since(a.startedAt).Seconds())
	}
	if a.procs == nil || !snap.Available {
		out.Message = firstNonEmpty(snap.Message, "进程采集不可用")
		return out
	}

	usage := processes.TreeUsageOf(snap, out.PID)
	if !usage.Found {
		out.Message = "未在当前进程快照中找到工作台自身进程"
		return out
	}

	out.Available = true
	out.ProcessCount = usage.ProcessCount
	out.ThreadCount = usage.ThreadCount
	out.CPUPercent = usage.CPUPercent
	out.MemoryBytes = usage.MemoryBytes
	out.PrivateBytes = usage.PrivateBytes
	out.GPUPercent = usage.GPUPercent
	out.DedicatedUsedBytes = usage.DedicatedUsedBytes
	if out.TotalMemoryBytes > 0 {
		out.MemoryPercent = round1pct(float64(out.MemoryBytes) / float64(out.TotalMemoryBytes) * 100)
	}
	// 显存分母必须同时有 GPU 计数器和上限：缺一个就保持 0，前端显示「—」。
	if out.GpuAvailable && out.DedicatedTotalBytes > 0 {
		out.VramPercent = round1pct(float64(out.DedicatedUsedBytes) / float64(out.DedicatedTotalBytes) * 100)
	}
	return out
}

// round1pct 百分比统一保留一位小数，与进程聚合层的读数口径一致。
func round1pct(v float64) float64 {
	if v <= 0 {
		return 0
	}
	return float64(int64(v*10+0.5)) / 10
}
