package gpu

import (
	"strconv"
	"sync"
	"time"
)

// GPU 进程监控：按固定间隔在后台采样「某个 PID 的 GPU 占用 + 整卡指标 + 该进程
// 的 CPU / 内存」，把点存进内存环形缓冲，前端按增量时间戳拉取后画仪表盘与折线。
//
// 与进程资源页的监听同构，但关注点不同：
//   - 进程资源监听按「软件（映像名）」聚合，主看 CPU / 内存；
//   - 这里是 GPU 视角，按 PID 跟踪，主看 GPU 使用率与显存；功耗 / 温度 / 风扇
//     这类只有整卡口径的指标一并记录，前端不必再开第二条采样链路。
//
// 设计取舍：
//  1. 整卡指标复用 Service.Snapshot：它与页面轮询共用 800ms 节流，监听 1 秒采样
//     不会把 PDH 采集频率翻倍；
//  2. 进程的 CPU / 内存必须由 app 层注入（MonitorDeps.Proc），本包不依赖
//     internal/processes，保持领域包之间不互相依赖；
//  3. 历史纯内存、按 PID 归档：关闭抽屉只暂停采样，重新打开接着看，只有应用退出
//     或用户点「重新采样」才清空。
const (
	// MonitorDefaultIntervalMS 默认采样间隔 1 秒。
	MonitorDefaultIntervalMS = 1000
	// MonitorMinIntervalMS 下限与 Service.Snapshot 的 800ms 节流对齐。
	MonitorMinIntervalMS = 1000
	// MonitorMaxIntervalMS 上限 60 秒。
	MonitorMaxIntervalMS = 60000

	// MonitorDefaultWindowSec 默认有效区间 15 分钟。
	//
	// GPU 页面本身的实时曲线只有 60 秒，进程监控的默认区间取 15 分钟：
	// 打开抽屉就能看到「刚才是怎么变化的」，又不会因为点太密而糊成一片。
	MonitorDefaultWindowSec = 900
	// MonitorMinWindowSec 最小 1 分钟。
	MonitorMinWindowSec = 60
	// MonitorMaxWindowSec 最大 24 小时。
	MonitorMaxWindowSec = 24 * 3600

	// gpuMonitorMaxPoints 极端配置（24h × 1s）下的内存上限兜底。
	gpuMonitorMaxPoints = 20000
)

// MonitorProc 目标进程在同一时刻的 CPU / 内存读数，由 app 层注入。
type MonitorProc struct {
	// Name 软件显示名（用于抽屉标题），读不到时为空。
	Name string `json:"name"`
	// CPUPercent 占全部逻辑核的百分比，口径与进程资源页一致。
	CPUPercent float64 `json:"cpuPercent"`
	// MemoryBytes 工作集。
	MemoryBytes uint64 `json:"memoryBytes"`
	// Present 该 PID 是否仍然存在；false 时前端应断开折线。
	Present bool `json:"present"`
}

// MonitorDeps 采样所需的进程侧依赖。
type MonitorDeps struct {
	// TotalMemoryBytes 物理内存总量，内存占用率的分母。
	TotalMemoryBytes uint64
	// LogicalCPUs 逻辑处理器数量，用于说明 CPU 百分比口径。
	LogicalCPUs int
	// Proc 按 PID 读取目标进程的 CPU / 内存；为 nil 时只采 GPU 侧指标。
	Proc func(pid int) MonitorProc
}

// MonitorPoint 一个采样点：整卡指标 + 目标进程指标。
//
// Present=false 表示该轮没找到这个 PID（进程已退出），前端应断开进程级折线，
// 而不是画成 0；整卡指标仍然有效。
type MonitorPoint struct {
	Timestamp int64 `json:"ts"`

	// ---- 整卡（显卡全局） ----
	GPUPercent         float64 `json:"gpuPercent"`
	DedicatedUsedBytes uint64  `json:"dedicatedUsedBytes"`
	SharedUsedBytes    uint64  `json:"sharedUsedBytes"`
	PowerW             float64 `json:"powerW"`
	PowerLimitW        float64 `json:"powerLimitW"`
	TempC              float64 `json:"tempC"`
	FanPercent         float64 `json:"fanPercent"`

	// ---- 目标进程 ----
	ProcGPUPercent     float64 `json:"procGpuPercent"`
	ProcDedicatedBytes uint64  `json:"procDedicatedBytes"`
	ProcSharedBytes    uint64  `json:"procSharedBytes"`
	ProcCPUPercent     float64 `json:"procCpuPercent"`
	ProcMemoryBytes    uint64  `json:"procMemoryBytes"`

	// Present 目标进程在该采样点是否存在。
	Present bool `json:"present"`
}

// MonitorState 监控运行状态与仪表盘所需的分母信息。
type MonitorState struct {
	Active       bool   `json:"active"`
	PID          int    `json:"pid"`
	Name         string `json:"name"`
	StartedAt    int64  `json:"startedAt"`
	IntervalMS   int    `json:"intervalMs"`
	WindowSec    int    `json:"windowSec"`
	PointCount   int    `json:"pointCount"`
	LastSampleAt int64  `json:"lastSampleAt"`
	Message      string `json:"message"`

	// ---- 仪表盘分母（随采样刷新，前端不要写死） ----
	DeviceName          string       `json:"deviceName"`
	DedicatedTotalBytes uint64       `json:"dedicatedTotalBytes"`
	SharedTotalBytes    uint64       `json:"sharedTotalBytes"`
	TotalMemoryBytes    uint64       `json:"totalMemoryBytes"`
	LogicalCPUs         int          `json:"logicalCpus"`
	Capabilities        Capabilities `json:"capabilities"`
}

// MonitorData 增量拉取结果：状态 + since 之后的全部点。
type MonitorData struct {
	State  MonitorState   `json:"state"`
	Points []MonitorPoint `json:"points"`
}

// gpuMonitorHistory 一次监控会话归档下来的历史（应用级，进程内）。
type gpuMonitorHistory struct {
	points    []MonitorPoint
	startedAt time.Time
	name      string
}

// gpuMonitor 一次监控会话。stop 由 stopOnce 保证只关闭一次，done 只在
// runGPUMonitor 退出时关闭；采样 goroutine 在调用 Service.Snapshot 期间不持有 mu。
type gpuMonitor struct {
	mu           sync.Mutex
	pid          int
	name         string
	interval     time.Duration
	window       time.Duration
	startedAt    time.Time
	lastSampleAt int64
	points       []MonitorPoint
	message      string
	stop         chan struct{}
	stopOnce     sync.Once
	done         chan struct{}
	deps         MonitorDeps

	// 整卡口径的分母与能力，随每帧采样刷新
	deviceName          string
	dedicatedTotalBytes uint64
	sharedTotalBytes    uint64
	capabilities        Capabilities
}

func defaultGPUMonitorState() MonitorState {
	return MonitorState{
		IntervalMS: MonitorDefaultIntervalMS,
		WindowSec:  MonitorDefaultWindowSec,
		Message:    "监控未启动",
	}
}

func (m *gpuMonitor) stateLocked() MonitorState {
	active := true
	select {
	case <-m.stop:
		active = false
	default:
	}
	return MonitorState{
		Active:              active,
		PID:                 m.pid,
		Name:                m.name,
		StartedAt:           m.startedAt.UnixMilli(),
		IntervalMS:          int(m.interval / time.Millisecond),
		WindowSec:           int(m.window / time.Second),
		PointCount:          len(m.points),
		LastSampleAt:        m.lastSampleAt,
		Message:             m.message,
		DeviceName:          m.deviceName,
		DedicatedTotalBytes: m.dedicatedTotalBytes,
		SharedTotalBytes:    m.sharedTotalBytes,
		TotalMemoryBytes:    m.deps.TotalMemoryBytes,
		LogicalCPUs:         m.deps.LogicalCPUs,
		Capabilities:        m.capabilities,
	}
}

func (m *gpuMonitor) state() MonitorState {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.stateLocked()
}

// shutdown 幂等停止采样 goroutine 并等它真正退出。
func (m *gpuMonitor) shutdown() {
	m.stopOnce.Do(func() { close(m.stop) })
	<-m.done
}

// clampMonitorInt 把配置夹到合法区间。
func clampMonitorInt(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

// trimMonitorPoints 丢弃窗口外的旧点并兜住内存上限（调用方需持有 mu）。
func trimMonitorPoints(points *[]MonitorPoint, now time.Time, window time.Duration) {
	cutoff := now.Add(-window).UnixMilli()
	drop := 0
	for drop < len(*points) && (*points)[drop].Timestamp < cutoff {
		drop++
	}
	if drop > 0 {
		// 原地搬移，复用底层数组，避免每秒都重新分配几千个点
		*points = append((*points)[:0], (*points)[drop:]...)
	}
	if len(*points) > gpuMonitorMaxPoints {
		*points = append((*points)[:0], (*points)[len(*points)-gpuMonitorMaxPoints:]...)
	}
}

// archiveGPUMonitor 把会话历史归档到应用级仓库（换会话 / 暂停时调用）。
func (s *Service) archiveGPUMonitor(m *gpuMonitor) {
	if m == nil {
		return
	}
	m.mu.Lock()
	h := gpuMonitorHistory{
		points:    append([]MonitorPoint(nil), m.points...),
		startedAt: m.startedAt,
		name:      m.name,
	}
	m.mu.Unlock()

	s.monMu.Lock()
	if s.monArchive == nil {
		s.monArchive = make(map[int]*gpuMonitorHistory)
	}
	s.monArchive[m.pid] = &h
	s.monMu.Unlock()
}

// StartGPUMonitor 启动或重新配置某个 PID 的 GPU 监控。
//
// 同一 PID 重复调用（改间隔 / 改区间）保留已采到的历史并重启采样 goroutine；
// 换 PID 则把旧会话归档，新 PID 从自己的归档恢复（没有就从头开始）。
func (s *Service) StartGPUMonitor(pid, intervalMS, windowSec int, deps MonitorDeps) MonitorState {
	interval := time.Duration(clampMonitorInt(intervalMS, MonitorMinIntervalMS, MonitorMaxIntervalMS)) * time.Millisecond
	window := time.Duration(clampMonitorInt(windowSec, MonitorMinWindowSec, MonitorMaxWindowSec)) * time.Second

	// 先摘掉旧会话并等它真正退出，之后才能安全归档 points 切片
	s.monMu.Lock()
	old := s.mon
	s.mon = nil
	s.monMu.Unlock()
	if old != nil {
		old.shutdown()
		s.archiveGPUMonitor(old)
	}

	now := time.Now()
	m := &gpuMonitor{
		pid:      pid,
		interval: interval,
		window:   window,
		stop:     make(chan struct{}),
		done:     make(chan struct{}),
		deps:     deps,
		points:   make([]MonitorPoint, 0, 1024),
	}

	if pid <= 0 {
		// 没有目标进程时不启 goroutine，只回一个说明性状态。
		// stop/done 立即结束，保证 StopGPUMonitor / Close 里的 shutdown 不会一直等。
		m.stopOnce.Do(func() { close(m.stop) })
		close(m.done)
		m.startedAt = now
		m.message = "未指定要监控的进程"
		s.monMu.Lock()
		s.mon = m
		s.monMu.Unlock()
		return m.state()
	}

	// 从应用级仓库恢复这个 PID 此前采到的历史
	s.monMu.Lock()
	if h := s.monArchive[pid]; h != nil {
		m.points = append(m.points, h.points...)
		m.startedAt = h.startedAt
		m.name = h.name
	}
	s.monMu.Unlock()
	if m.startedAt.IsZero() {
		m.startedAt = now
	}
	trimMonitorPoints(&m.points, now, window)

	// 整卡口径先落地一帧当前值，仪表盘首屏不必等第一次采样
	s.mu.Lock()
	m.deviceName = s.device.Name
	m.dedicatedTotalBytes = s.device.DedicatedTotalBytes
	m.sharedTotalBytes = s.device.SharedTotalBytes
	m.capabilities = s.capabilities
	for i := range s.processes {
		if s.processes[i].PID == pid {
			m.name = s.processes[i].Name
			break
		}
	}
	s.mu.Unlock()
	if m.name == "" {
		m.name = "进程 " + strconv.Itoa(pid)
	}

	s.monMu.Lock()
	s.mon = m
	s.monMu.Unlock()
	go s.runGPUMonitor(m)
	return m.state()
}

// StopGPUMonitor 暂停后台采样，但保留已采到的历史。
func (s *Service) StopGPUMonitor() MonitorState {
	s.monMu.Lock()
	m := s.mon
	s.monMu.Unlock()
	if m == nil {
		return defaultGPUMonitorState()
	}
	m.shutdown()
	m.mu.Lock()
	m.message = "监控已暂停，历史已保留"
	m.mu.Unlock()
	s.archiveGPUMonitor(m)
	return m.state()
}

// ResetGPUMonitor 清空指定 PID 的历史（前端「重新采样」），不停后台 goroutine。
func (s *Service) ResetGPUMonitor(pid int) MonitorState {
	s.monMu.Lock()
	if s.monArchive != nil {
		delete(s.monArchive, pid)
	}
	m := s.mon
	s.monMu.Unlock()
	if m == nil {
		return defaultGPUMonitorState()
	}
	if m.pid == pid {
		m.mu.Lock()
		m.points = nil
		m.lastSampleAt = 0
		m.message = ""
		m.mu.Unlock()
	}
	return m.state()
}

// GPUMonitorState 返回当前监控状态（不返回历史点）。
func (s *Service) GPUMonitorState() MonitorState {
	s.monMu.Lock()
	m := s.mon
	s.monMu.Unlock()
	if m == nil {
		return defaultGPUMonitorState()
	}
	return m.state()
}

// GPUMonitorData 拉取 since（Unix 毫秒）之后的增量点；暂停态同样能读到历史。
func (s *Service) GPUMonitorData(since int64) MonitorData {
	s.monMu.Lock()
	m := s.mon
	s.monMu.Unlock()
	if m == nil {
		return MonitorData{State: defaultGPUMonitorState(), Points: []MonitorPoint{}}
	}

	m.mu.Lock()
	defer m.mu.Unlock()
	trimMonitorPoints(&m.points, time.Now(), m.window)
	out := make([]MonitorPoint, 0, len(m.points))
	for _, p := range m.points {
		if p.Timestamp > since {
			out = append(out, p)
		}
	}
	return MonitorData{State: m.stateLocked(), Points: out}
}

// stopGPUMonitorForClose 在释放 PDH 句柄前停掉后台采样，并清空归档。
func (s *Service) stopGPUMonitorForClose() {
	s.monMu.Lock()
	m := s.mon
	s.mon = nil
	s.monArchive = nil
	s.monMu.Unlock()
	if m != nil {
		m.shutdown()
	}
}

// runGPUMonitor 后台采样循环。启动后立刻采一帧，避免刚打开抽屉时图表空白。
func (s *Service) runGPUMonitor(m *gpuMonitor) {
	defer close(m.done)
	s.sampleGPUMonitor(m)
	for {
		m.mu.Lock()
		d := m.interval
		m.mu.Unlock()
		timer := time.NewTimer(d)
		select {
		case <-m.stop:
			timer.Stop()
			return
		case <-timer.C:
			s.sampleGPUMonitor(m)
		}
	}
}

// sampleGPUMonitor 采一帧并写入缓冲。
//
// 整卡指标来自 Service.Snapshot：它与页面轮询共用 800ms 节流，因此监听与页面
// 同时运行时不会把 PDH 采集频率翻倍。进程级 CPU / 内存走注入的 deps.Proc，
// 与进程资源页共用同一份 CPU 差值基线。
func (s *Service) sampleGPUMonitor(m *gpuMonitor) {
	now := time.Now()
	snap, _ := s.Snapshot() // 采集失败时返回缓存点，不打断已有曲线

	var proc MonitorProc
	if m.deps.Proc != nil {
		proc = m.deps.Proc(m.pid)
	}

	p := MonitorPoint{
		Timestamp:          now.UnixMilli(),
		GPUPercent:         snap.Current.GPUPercent,
		DedicatedUsedBytes: snap.Current.DedicatedUsedBytes,
		SharedUsedBytes:    snap.Current.SharedUsedBytes,
		PowerW:             snap.Current.PowerW,
		PowerLimitW:        snap.Current.PowerLimitW,
		TempC:              snap.Current.TempC,
		FanPercent:         snap.Current.FanPercent,
		ProcCPUPercent:     proc.CPUPercent,
		ProcMemoryBytes:    proc.MemoryBytes,
	}
	found := false
	for i := range snap.Processes {
		if snap.Processes[i].PID == m.pid {
			p.ProcGPUPercent = snap.Processes[i].GPUPercent
			p.ProcDedicatedBytes = snap.Processes[i].DedicatedUsedBytes
			p.ProcSharedBytes = snap.Processes[i].SharedUsedBytes
			found = true
			break
		}
	}
	// 有进程侧读数时以它为准（进程还在跑但当前没占 GPU 时，GPU 计数器里
	// 不会有这个 PID 的记录，只用 found 判断会误报已退出）。
	p.Present = found
	if m.deps.Proc != nil {
		p.Present = proc.Present
	}

	m.mu.Lock()
	if p.Present && proc.Name != "" {
		m.name = proc.Name
	}
	m.deviceName = snap.Device.Name
	m.dedicatedTotalBytes = snap.Device.DedicatedTotalBytes
	m.sharedTotalBytes = snap.Device.SharedTotalBytes
	m.capabilities = snap.Capabilities
	m.points = append(m.points, p)
	trimMonitorPoints(&m.points, now, m.window)
	m.lastSampleAt = p.Timestamp
	m.message = snap.Message
	m.mu.Unlock()
}
