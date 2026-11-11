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
// 采样只在进程内保存，不落盘：监听是临时诊断工具，退出应用即清空。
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

// monitor 一次监听会话。stop/done 只由 Start/Stop 在 monMu 保护下关闭一次，
// 其余字段用 mu 保护；采样 goroutine 在调用 Service.Snapshot 期间不持有 mu。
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

// StartMonitor 启动或重新配置监听。
//
// 同一软件重复调用（改间隔 / 改区间）会保留已采到的历史并重启采样 goroutine；
// 换软件则从头开始。gpuFn 由 app 层注入，本包仍不依赖 internal/gpu。
func (s *Service) StartMonitor(key string, intervalMS, windowSec int, gpuFn func() GPUContext) MonitorState {
	key = strings.ToLower(strings.TrimSpace(key))
	interval := time.Duration(clampInt(intervalMS, MinIntervalMS, MaxIntervalMS)) * time.Millisecond
	window := time.Duration(clampInt(windowSec, MinWindowSec, MaxWindowSec)) * time.Second

	// 先摘掉旧会话并等它真正退出，之后才能安全接管 points 切片
	s.monMu.Lock()
	old := s.mon
	s.mon = nil
	s.monMu.Unlock()
	if old != nil {
		close(old.stop)
		<-old.done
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
	if old != nil && old.key == key {
		old.mu.Lock()
		m.points = append(m.points, old.points...)
		m.startedAt = old.startedAt
		m.message = old.message
		old.mu.Unlock()
	}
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

	if gpuFn == nil {
		m.gpuFn = func() GPUContext { return GPUContext{} }
	}

	s.monMu.Lock()
	s.mon = m
	s.monMu.Unlock()
	go s.runMonitor(m)
	return m.state()
}

// StopMonitor 停止后台采样并清空历史。
func (s *Service) StopMonitor() MonitorState {
	s.monMu.Lock()
	m := s.mon
	s.mon = nil
	s.monMu.Unlock()
	if m == nil {
		return defaultMonitorState()
	}
	close(m.stop)
	<-m.done
	m.mu.Lock()
	m.points = nil
	m.message = "监听已停止"
	m.mu.Unlock()
	return m.state()
}

// MonitorState 返回当前监听状态（不返回历史点）。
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
