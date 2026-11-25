// Package gpu 采集本机显卡的使用率、显存、功耗、温度与进程占用。
//
// 设计取舍：
//   - 使用率与显存来自 Windows 性能计数器（PDH 的 GPU Engine / GPU Adapter
//     Memory / GPU Process Memory 三个计数器集）。这三个计数器集是 WDDM 自带
//     的，NVIDIA / AMD / Intel 通用，不依赖厂商 SDK，也避免了跨平台编译问题。
//   - 温度、功耗、风扇只有厂商工具能拿到，NVIDIA 走 nvidia-smi。拿不到就把
//     对应图隐藏，而不是显示假数据。
//   - 采样是「按需」的：前端每秒调一次 Snapshot 触发一次采集，离开页面就停。
//     历史点保存在服务端环形缓冲里，切回页面能接上之前的曲线。
//   - 显存上限不由性能计数器提供（GPU Adapter Memory 只有 Usage，没有 Limit），
//     专用显存取 nvidia-smi 的 memory.total 或注册表 qwMemorySize，
//     共享显存取物理内存的一半 —— 这正是任务管理器的口径。
//
// 平台支持：Windows 为完整实现，其他平台返回明确的「不支持」错误。
package gpu

import (
	"sync"
	"time"
)

// 导航相关常量。
const (
	// GroupID 本模块挂载的分组 ID（由 ports 模块定义，这里复用）。
	GroupID = "group.tools"
	// ViewGPU GPU 监控页面的视图键。
	ViewGPU = "system-gpu"
)

const (
	// HistoryWindow 图表展示窗口，单位秒。前端按时间戳映射到 x 轴。
	HistoryWindow = 60
	// historyCap 服务端保留的历史点数。留够 2 倍窗口，曲线断档后仍能补一段。
	historyCap = 150
	// minSampleInterval 两次真实采集的最小间隔。
	//
	// 前端按 1 秒轮询，正常情况下不会命中节流；多个页面实例或快速切页时
	// 靠它避免重复采集 —— PDH 采集要读全量计数器，不该被高频触发。
	minSampleInterval = 800 * time.Millisecond
)

// Device 显卡基本信息。
type Device struct {
	// Name 显卡名称，如 NVIDIA GeForce RTX 4060 Ti。
	Name string `json:"name"`
	// Vendor 厂商，NVIDIA / AMD / Intel / 其他。
	Vendor string `json:"vendor"`
	// DedicatedTotalBytes 专用显存容量上限。取不到时为 0，前端据此退化为
	// 「只显示已用值」而不画百分比。
	DedicatedTotalBytes uint64 `json:"dedicatedTotalBytes"`
	// SharedTotalBytes 共享显存上限（物理内存的一半）。
	SharedTotalBytes uint64 `json:"sharedTotalBytes"`
	// Source 显存上限的数据来源，便于排查（nvml / registry / unknown）。
	Source string `json:"source"`
}

// Point 单个时刻的采样点。
type Point struct {
	// Time Unix 毫秒时间戳，前端按它与窗口做时间映射。
	Time int64 `json:"time"`
	// GPUPercent GPU 总体使用率（0-100）。
	GPUPercent float64 `json:"gpuPercent"`
	// DedicatedUsedBytes 专用显存已用。
	DedicatedUsedBytes uint64 `json:"dedicatedUsedBytes"`
	// SharedUsedBytes 共享显存已用。
	SharedUsedBytes uint64 `json:"sharedUsedBytes"`
	// PowerW 当前功耗（瓦）。不可用时为 0。
	PowerW float64 `json:"powerW"`
	// PowerLimitW 功耗上限（瓦）。
	PowerLimitW float64 `json:"powerLimitW"`
	// TempC 核心温度（摄氏度）。
	TempC float64 `json:"tempC"`
	// FanPercent 风扇转速百分比。
	FanPercent float64 `json:"fanPercent"`
}

// ProcessUsage 单个进程的 GPU 占用。
//
// 跨多个适配器（luid）的同 PID 记录会合并：使用率相加后封顶 100，
// 显存（Local Usage 物理驻留）相加 —— 一个进程可能同时在核显与独显上分配资源。
type ProcessUsage struct {
	// PID 进程 ID。
	PID int `json:"pid"`
	// Name 进程映像名，取不到时为「进程 <pid>」。
	Name string `json:"name"`
	// GPUPercent 该进程的 GPU 使用率合计（0-100）。
	GPUPercent float64 `json:"gpuPercent"`
	// DedicatedUsedBytes 该进程占用专用显存的物理驻留量（Local Usage），
	// 不是 Dedicated Usage 的提交/预留量（后者可超过物理显存）。
	DedicatedUsedBytes uint64 `json:"dedicatedUsedBytes"`
	// SharedUsedBytes 该进程占用共享显存。
	SharedUsedBytes uint64 `json:"sharedUsedBytes"`
}

// Capabilities 本机实际可采集的指标，前端据此隐藏对应卡片。
type Capabilities struct {
	// Temperature 能否读到核心温度。
	Temperature bool `json:"temperature"`
	// Power 能否读到功耗。
	Power bool `json:"power"`
	// Fan 能否读到风扇转速。
	Fan bool `json:"fan"`
}

// Snapshot 一次查询返回的完整结果。
type Snapshot struct {
	Device       Device         `json:"device"`
	Current      Point          `json:"current"`
	History      []Point        `json:"history"`
	Processes    []ProcessUsage `json:"processes"`
	Capabilities Capabilities   `json:"capabilities"`
	// WindowSec 图表窗口长度（秒），前端不要写死。
	WindowSec int `json:"windowSec"`
	// SampledAt 本次采样时刻，RFC3339。命中节流时为上一次的采样时刻。
	SampledAt string `json:"sampledAt"`
	// ElapsedMS 本次真实采集耗时，命中节流时为 0。
	ElapsedMS int64 `json:"elapsedMs"`
	// Message 非致命提示，例如读不到温度或部分计数器不可用。
	Message string `json:"message"`
}

// collector 平台采集器。Windows 为真实实现，其他平台返回不支持。
type collector interface {
	// Devices 返回显卡信息，只在初始化时调用一次。
	Devices() ([]Device, error)
	// Sample 采集一个时刻的全部指标与进程占用。
	Sample() (Point, []ProcessUsage, error)
	// Capabilities 返回首轮采样后确认可用的指标集合。
	Capabilities() Capabilities
	// Message 返回最近一次采集的非致命提示（如 nvidia-smi 不可用）。
	Message() string
	// Close 释放底层资源（PDH 查询句柄等）。
	Close() error
}

// Service 提供 GPU 指标查询能力。
type Service struct {
	mu        sync.Mutex
	collector collector
	initErr   error

	device       Device
	capabilities Capabilities
	history      []Point
	processes    []ProcessUsage
	lastPoint    Point
	lastAt       time.Time
	lastMessage  string

	// 进程级监控会话（见 monitor.go）。独立互斥锁：StartGPUMonitor 要等旧
	// goroutine 退出，而它每帧都会调 Snapshot 拿 s.mu，共用一把锁会互相等待。
	monMu      sync.Mutex
	mon        *gpuMonitor
	monArchive map[int]*gpuMonitorHistory
}

// New 创建 GPU 服务。
//
// 初始化失败不 panic：把错误记录下来，Snapshot 时原样返回，
// 界面显示「当前平台不支持」而不是整个应用起不来。
func New() *Service {
	s := &Service{}
	s.init()
	return s
}

// init 建立平台采集器并取一次显卡信息。
func (s *Service) init() {
	c, err := newCollector()
	if err != nil {
		s.initErr = err
		return
	}
	s.collector = c

	devices, err := c.Devices()
	if err != nil && len(devices) == 0 {
		// 认不出显卡也要能采集指标，只是设备名为空
		s.lastMessage = err.Error()
	}
	if len(devices) > 0 {
		s.device = devices[0]
	} else {
		s.device = Device{Name: "未知显卡"}
	}

	// 采集器首轮采样就知道温度/功耗/风扇能不能读
	s.capabilities = c.Capabilities()
}

// Close 释放采集器持有的系统资源。
//
// 后台监控 goroutine 每帧都会读 PDH 计数器，必须先停掉它再释放句柄，
// 否则会用到已关闭的查询句柄。
func (s *Service) Close() error {
	s.stopGPUMonitorForClose()
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.collector == nil {
		return nil
	}
	err := s.collector.Close()
	s.collector = nil
	return err
}

// Snapshot 返回最新指标、历史曲线与进程占用。
//
// 距上次真实采集不足 minSampleInterval 时直接返回缓存结果，
// 不重复读计数器 —— 所以前端即便 1 秒轮询多次也不会放大开销。
func (s *Service) Snapshot() (Snapshot, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.collector == nil {
		return s.assemble(0), s.initErr
	}

	now := time.Now()
	fresh := s.lastAt.IsZero() || now.Sub(s.lastAt) >= minSampleInterval
	if fresh {
		start := now
		p, procs, err := s.collector.Sample()
		if err != nil {
			// 采集失败不清空历史：偶发失败（如 nvidia-smi 超时）应当保留已有曲线
			s.lastMessage = err.Error()
		} else {
			p.Time = now.UnixMilli()
			s.lastPoint = p
			s.processes = procs
			s.appendHistory(p)
			s.lastMessage = s.collector.Message()
			s.capabilities = s.collector.Capabilities()
			s.lastAt = now
		}
		return s.assemble(time.Since(start).Milliseconds()), nil
	}
	return s.assemble(0), nil
}

// appendHistory 追加一个采样点，超过容量时丢弃最旧的。
func (s *Service) appendHistory(p Point) {
	s.history = append(s.history, p)
	if len(s.history) > historyCap {
		// 用 copy 而不是切片后移，避免底层数组无限增长
		n := copy(s.history, s.history[len(s.history)-historyCap:])
		s.history = s.history[:n]
	}
}

// KillProcess 结束指定 PID 的进程（平台相关）。
//
// 仅用于 GPU 监控页「关闭占用进程」场景：平台不支持、目标为系统关键进程
// 或工作台自身时返回结果而非报错，由前端按 KillResult.Message 展示。
func (s *Service) KillProcess(pid int) (KillResult, error) {
	return killProcess(pid)
}

// DeviceInfo 返回初始化时识别到的显卡静态信息。
//
// 与 Snapshot 不同，这里不触发 PDH 采样，也不读取 nvidia-smi —— 硬件规格页
// 只需要在页面打开时拿一次型号与显存上限，不必跟着实时监控一起跑。
func (s *Service) DeviceInfo() Device {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.device
}

// assemble 组装返回快照。
//
// History 与 Processes 都是新切片，调用方无法触及服务内部状态。
func (s *Service) assemble(elapsedMS int64) Snapshot {
	history := make([]Point, len(s.history))
	copy(history, s.history)

	procs := make([]ProcessUsage, len(s.processes))
	copy(procs, s.processes)

	sampledAt := ""
	if !s.lastAt.IsZero() {
		sampledAt = s.lastAt.Format(time.RFC3339Nano)
	}

	return Snapshot{
		Device:       s.device,
		Current:      s.lastPoint,
		History:      history,
		Processes:    procs,
		Capabilities: s.capabilities,
		WindowSec:    HistoryWindow,
		SampledAt:    sampledAt,
		ElapsedMS:    elapsedMS,
		Message:      s.lastMessage,
	}
}
