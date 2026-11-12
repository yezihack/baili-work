package processes

import (
	"strings"
	"sync"
	"time"
)

// 进程监听：按固定间隔在后台采样某个软件（同时记录整机汇总），把点存进内存
// 环形缓冲，前端按「增量时间戳」拉取后画折线图。
//
// 为什么采样放在 Go 侧而不是前端轮询：
//  1. 用户切到别的选项卡、甚至隐藏窗口时，1 小时的曲线不能断档；
//  2. 页面 2 秒轮询与监听 1 秒采样共用同一个 Service.Snapshot，CPU 差值
//     基线只有一份，不会出现两套读数互相抢基线；
//  3. 前端只拿增量点（since 之后的），避免每秒回传整段历史。
//
// 历史生命周期跟随应用进程：Service 上按软件 key 分桶保存采样点（纯内存，
// 不落盘）。关闭监听只暂停后台采样，历史不清零；重新打开同一软件会接着采，
// 换软件则把旧会话归档、切回来还能看到。只有应用退出（Service.Close）才
// 整体清理，前端「重新采样」按 key 显式清空。
const (
	// DefaultIntervalMS 默认采样间隔 1 秒。
	DefaultIntervalMS = 1000
	// MinIntervalMS 下限与 Service.Snapshot 的 900ms 节流对齐，避免采到重复缓存点。
	MinIntervalMS = 1000
	MaxIntervalMS = 60000

	// DefaultWindowSec 默认有效区间 1 小时。
	DefaultWindowSec = 3600
	MinWindowSec     = 60
	MaxWindowSec     = 24 * 3600

	// monitorMaxPoints 极端配置（24h × 1s）下的内存上限兜底。
	monitorMaxPoints = 20000
)

// MonitorPoint 一个采样点。
//
// 同时带「软件级」与「整机级」读数，前端切换监控对象时不需要向后端重新要数据。
// Present=false 表示该轮没找到这个软件（已退出），前端应把折线断开而不是画成 0。
type MonitorPoint struct {
	Timestamp           int64   `json:"ts"`
	CPUPercent          float64 `json:"cpuPercent"`
	MemoryBytes         uint64  `json:"memoryBytes"`
	DedicatedUsedBytes  uint64  `json:"dedicatedUsedBytes"`
	TotalCPUPercent     float64 `json:"totalCpuPercent"`
	TotalMemoryBytes    uint64  `json:"totalMemoryBytes"`
	TotalDedicatedBytes uint64  `json:"totalDedicatedBytes"`
	Present             bool    `json:"present"`
}

// MonitorState 监听运行状态，供前端显示「监听中 / 采样点数 / 上次采样时间」。
type MonitorState struct {
	Active       bool   `json:"active"`
	Key          string `json:"key"`
	Name         string `json:"name"`
	StartedAt    int64  `json:"startedAt"`
	IntervalMS   int    `json:"intervalMs"`
	WindowSec    int    `json:"windowSec"`
	PointCount   int    `json:"pointCount"`
	LastSampleAt int64  `json:"lastSampleAt"`
	Message      string `json:"message"`
}

// MonitorData 增量拉取结果：状态 + since 之后的全部点。
type MonitorData struct {
	State  MonitorState   `json:"state"`
	Points []MonitorPoint `json:"points"`
}

// monitorHistory 一次监听会话归档下来的历史（应用级，进程内）。
// 只保留恢复曲线所需的点与会话题元信息，不含 goroutine 控制字段与采集器消息。
type monitorHistory struct {
	points    []MonitorPoint
	startedAt time.Time
	name      string
}

// monitor 一次监听会话。stop 由 stopOnce 保证只关闭一次（暂停后重开不会重复
// close），done 只在 runMonitor 退出时关闭，其余字段用 mu 保护；采样 goroutine
// 在调用 Service.Snapshot 期间不持有 mu。
type monitor struct {
	mu           sync.Mutex
	key          string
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
	gpuFn        func() GPUContext
}

// monitor 相关字段挂在 Service 上，独立于 Snapshot 用的 s.mu。
// 这样 StartMonitor 等待旧 goroutine 退出时不会与 Snapshot 持锁互相死锁。
func defaultMonitorState() MonitorState {
	return MonitorState{
		IntervalMS: DefaultIntervalMS,
		WindowSec:  DefaultWindowSec,
		Message:    "监听未启动",
	}
}

func (m *monitor) stateLocked() MonitorState {
	active := true
	select {
	case <-m.stop:
		active = false
	default:
	}
	return MonitorState{
		Active:       active,
		Key:          m.key,
		Name:         m.name,
		StartedAt:    m.startedAt.UnixMilli(),
		IntervalMS:   int(m.interval / time.Millisecond),
		WindowSec:    int(m.window / time.Second),
		PointCount:   len(m.points),
		LastSampleAt: m.lastSampleAt,
		Message:      m.message,
	}
}

func (m *monitor) state() MonitorState {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.stateLocked()
}

// shutdown 幂等停止采样 goroutine 并等它真正退出。
// 暂停过的会话 stop 已关闭，这里不会重复 close，done 也是已关闭状态会立即返回。
func (m *monitor) shutdown() {
	m.stopOnce.Do(func() { close(m.stop) })
	<-m.done
}

func clampInt(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

// trimPoints 丢弃窗口外的旧点，并兜住极端配置下的内存占用（调用方需持有 mu）。
func trimPoints(points *[]MonitorPoint, now time.Time, window time.Duration) {
	cutoff := now.Add(-window).UnixMilli()
	drop := 0
	for drop < len(*points) && (*points)[drop].Timestamp < cutoff {
		drop++
	}
	if drop > 0 {
		// 原地搬移，复用底层数组，避免每秒都重新分配几千个点
		*points = append((*points)[:0], (*points)[drop:]...)
	}
	if len(*points) > monitorMaxPoints {
		*points = append((*points)[:0], (*points)[len(*points)-monitorMaxPoints:]...)
	}
}

// archiveMonitor 把会话当前的历史归档到应用级仓库（换出会话 / 暂停时调用）。
// 复制一份切片，避免与仍在写的 points 共享底层数组。
func (s *Service) archiveMonitor(m *monitor) {
	if m == nil {
		return
	}
	m.mu.Lock()
	h := monitorHistory{
		points:    append([]MonitorPoint(nil), m.points...),
		startedAt: m.startedAt,
		name:      m.name,
	}
	m.mu.Unlock()

	s.monMu.Lock()
	if s.history == nil {
		s.history = make(map[string]*monitorHistory)
	}
	s.history[m.key] = &h
	s.monMu.Unlock()
}

// StartMonitor 启动或重新配置监听。
//
// 同一软件重复调用（改间隔 / 改区间）会保留已采到的历史并重启采样 goroutine；
// 换软件则把旧会话归档到应用级仓库，新软件从自己的归档恢复（没有就从头开始）。
// gpuFn 由 app 层注入，本包仍不依赖 internal/gpu。
func (s *Service) StartMonitor(key string, intervalMS, windowSec int, gpuFn func() GPUContext) MonitorState {
	key = strings.ToLower(strings.TrimSpace(key))
	interval := time.Duration(clampInt(intervalMS, MinIntervalMS, MaxIntervalMS)) * time.Millisecond
	window := time.Duration(clampInt(windowSec, MinWindowSec, MaxWindowSec)) * time.Second

	// 先摘掉旧会话并等它真正退出，之后才能安全归档 points 切片
	s.monMu.Lock()
	old := s.mon
	s.mon = nil
	s.monMu.Unlock()
	if old != nil {
		old.shutdown()
		s.archiveMonitor(old)
	}

	now := time.Now()
	m := &monitor{
		key:       key,
		name:      displayName(key),
		interval:  interval,
		window:    window,
		startedAt: now,
		stop:      make(chan struct{}),
		done:      make(chan struct{}),
		gpuFn:     gpuFn,
		points:    make([]MonitorPoint, 0, 1024),
	}

	// 从应用级仓库恢复这个软件此前采到的历史：关闭监听、换软件都不会丢点。
	// message 不恢复，交给新会话的第一帧采样填写。
	s.monMu.Lock()
	if h := s.history[key]; h != nil {
		m.points = append(m.points, h.points...)
		m.startedAt = h.startedAt
		if h.name != "" {
			m.name = h.name
		}
	}
	s.monMu.Unlock()
	trimPoints(&m.points, now, window)

	// 显示名优先用上一轮快照里的「软件名」，读不到才退回映像名去后缀
	s.mu.Lock()
	for i := range s.last.Apps {
		if s.last.Apps[i].Key == key {
			m.name = s.last.Apps[i].Name
			break
		}
	}
	s.mu.Unlock()

	if m.gpuFn == nil {
		m.gpuFn = func() GPUContext { return GPUContext{} }
	}

	s.monMu.Lock()
	s.mon = m
	s.monMu.Unlock()
	go s.runMonitor(m)
	return m.state()
}

// StopMonitor 暂停后台采样，但保留已采到的历史。
//
// 会话对象继续挂在 s.mon 上（Active=false），并归档到应用级仓库；重新打开
// 同一软件会接着采，切到别的软件再切回来也能看到旧曲线。只有 Service.Close
// （应用退出）或 ResetMonitor（用户点「重新采样」）才会清空。
func (s *Service) StopMonitor() MonitorState {
	s.monMu.Lock()
	m := s.mon
	s.monMu.Unlock()
	if m == nil {
		return defaultMonitorState()
	}
	m.shutdown()
	m.mu.Lock()
	m.message = "监听已暂停，历史已保留"
	m.mu.Unlock()
	s.archiveMonitor(m)
	return m.state()
}

// ResetMonitor 清空指定软件的历史（前端「重新采样」）。
//
// 只清数据，不停后台 goroutine：抽屉打开时采样循环继续跑，下一帧就是新曲线
// 的起点。同时删掉应用级仓库里该 key 的归档，避免重开时又把旧点带回来。
func (s *Service) ResetMonitor(key string) MonitorState {
	key = strings.ToLower(strings.TrimSpace(key))
	s.monMu.Lock()
	if s.history != nil {
		delete(s.history, key)
	}
	m := s.mon
	s.monMu.Unlock()
	if m == nil {
		return defaultMonitorState()
	}
	if m.key == key {
		m.mu.Lock()
		m.points = nil
		m.lastSampleAt = 0
		m.message = ""
		m.mu.Unlock()
	}
	return m.state()
}

// MonitorState 返回当前监听状态（不返回历史点）。
// 暂停态的会话仍在 s.mon 上，因此这里会如实报出保留的点数与 Active=false。
func (s *Service) MonitorState() MonitorState {
	s.monMu.Lock()
	m := s.mon
	s.monMu.Unlock()
	if m == nil {
		return defaultMonitorState()
	}
	return m.state()
}

// MonitorData 拉取 since（Unix 毫秒）之后的增量点，前端按窗口自行裁剪。
// 暂停态同样能读到历史；前端重新打开抽屉时传 since=0 即可拉回整段曲线。
func (s *Service) MonitorData(since int64) MonitorData {
	s.monMu.Lock()
	m := s.mon
	s.monMu.Unlock()
	if m == nil {
		return MonitorData{State: defaultMonitorState(), Points: []MonitorPoint{}}
	}

	m.mu.Lock()
	defer m.mu.Unlock()
	trimPoints(&m.points, time.Now(), m.window)
	out := make([]MonitorPoint, 0, len(m.points))
	for _, p := range m.points {
		if p.Timestamp > since {
			out = append(out, p)
		}
	}
	return MonitorData{State: m.stateLocked(), Points: out}
}

// runMonitor 后台采样循环。间隔改了会重新计时；启动后立刻采一帧，
// 避免刚打开抽屉时图表空白。
func (s *Service) runMonitor(m *monitor) {
	defer close(m.done)
	s.sampleMonitor(m)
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
			s.sampleMonitor(m)
		}
	}
}

// sampleMonitor 采一帧并写入缓冲。
//
// CPU 是差值型指标：这里复用主页面的 Service.Snapshot，因此与页面轮询共用
// 同一份 CPU 基线；每次调用得到的都是「距上一次调用」这段窗口的瞬时占用率。
func (s *Service) sampleMonitor(m *monitor) {
	now := time.Now()
	snap := s.Snapshot(m.gpuFn())

	var row *AppRow
	for i := range snap.Apps {
		if snap.Apps[i].Key == m.key {
			row = &snap.Apps[i]
			break
		}
	}
	p := MonitorPoint{
		Timestamp:           now.UnixMilli(),
		TotalCPUPercent:     snap.Totals.CPUPercent,
		TotalMemoryBytes:    snap.Totals.MemoryBytes,
		TotalDedicatedBytes: snap.Totals.DedicatedUsedBytes,
		Present:             row != nil,
	}
	if row != nil {
		p.CPUPercent = row.CPUPercent
		p.MemoryBytes = row.MemoryBytes
		p.DedicatedUsedBytes = row.DedicatedUsedBytes
	}

	m.mu.Lock()
	m.points = append(m.points, p)
	trimPoints(&m.points, now, m.window)
	m.lastSampleAt = p.Timestamp
	m.message = snap.Message
	m.mu.Unlock()
}
