package processes

import (
	"errors"
	"sync"
	"time"
)

const (
	// minSampleInterval 两次真实采集的最小间隔。前端按 2 秒轮询，
	// 正常不会命中；多个页面实例同时拉取时靠它避免重复枚举全量进程。
	minSampleInterval = 900 * time.Millisecond
	// maxCPUWindow CPU 差值窗口上限。超过它说明页面曾长时间隐藏或刚打开，
	// 拿几十秒前的基线算出的只是长期平均值，不如重新采一小段瞬时窗口。
	maxCPUWindow = 5 * time.Second
	// warmupDelay 断档后建立新基线所需的短窗口。它在 s.mu 之外执行，
	// 既不阻塞界面（Wails 绑定在独立 goroutine 跑），也不串行化其它
	// 调用方（任务栏 / 仪表盘 / 监听 goroutine 同样走 Snapshot）。
	warmupDelay = 220 * time.Millisecond
)

// collector 平台相关的进程采集器。
type collector interface {
	// Samples 枚举当前所有进程，返回含累计 CPU 时间的原始采样。
	Samples() ([]Sample, error)
	// Host 返回物理内存总量与逻辑核数。
	Host() (Host, error)
	// Close 释放底层资源（Windows 实现为空操作）。
	Close() error
}

// Service 提供进程占用查询能力。
//
// CPU 是差值型指标：服务保留上一轮各 PID 的累计 CPU 时间，Snapshot 时按
// 墙钟差算出百分比。历史只在进程内存中保留一轮，不落盘。
type Service struct {
	mu      sync.Mutex
	c       collector
	initErr error
	host    Host
	message string

	// prev 上一轮各 PID 的累计 CPU 时间（毫秒）。
	prev   map[int]float64
	prevAt time.Time

	last    Snapshot
	lastAt  time.Time
	hasLast bool

	// 后台监听会话。单独一把锁：StartMonitor 要等旧采样 goroutine 退出，
	// 而 goroutine 内部会调用 Snapshot 并短暂持有 s.mu，不能复用 s.mu。
	monMu sync.Mutex
	mon   *monitor

	// history 应用级监听历史（按软件 key 分桶），生命周期与 Service 一致：
	// 关闭监听只暂停不清零，Close() 时统一释放。同样由 monMu 保护。
	history map[string]*monitorHistory
}

// New 创建进程采集服务。初始化失败不 panic，Snapshot 时原样返回原因。
func New() *Service {
	s := &Service{}
	c, err := newCollector()
	if err != nil {
		s.initErr = err
		return s
	}
	s.c = c
	if h, err := c.Host(); err != nil {
		s.message = err.Error()
	} else {
		h.LogicalCPUs = normalizeCPUs(h.LogicalCPUs)
		s.host = h
	}
	return s
}

// Close 释放采集器持有的资源，并清空应用级监听历史（应用退出即清理）。
//
// 清理历史必须放在拿 s.mu 之前：clearMonitorHistory 会等采样 goroutine 退出，
// 而该 goroutine 收尾时可能正调用 Snapshot（需要 s.mu），反过来会死锁。
func (s *Service) Close() error {
	s.clearMonitorHistory()
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.c == nil {
		return nil
	}
	err := s.c.Close()
	s.c = nil
	return err
}

// clearMonitorHistory 应用退出时清空全部监听历史（含当前会话与分桶归档）。
func (s *Service) clearMonitorHistory() {
	s.monMu.Lock()
	m := s.mon
	s.mon = nil
	s.history = nil
	s.monMu.Unlock()
	if m == nil {
		return
	}
	m.shutdown()
	m.mu.Lock()
	m.points = nil
	m.mu.Unlock()
}

// Snapshot 采集一次进程占用并与注入的 GPU 数据聚合。
//
// 返回的快照始终不含 error：采集失败时保留上一轮数据并在 Message 里说明，
// 与 GPU / 仪表盘接口的降级约定一致，前端不会因为一次抖动清空整张表。
func (s *Service) Snapshot(gpu GPUContext) Snapshot {
	now := time.Now()

	// ---- 快速路径：不可用 / 命中节流，都在锁内立刻返回，不碰慢速采集 ----
	s.mu.Lock()
	if s.c == nil {
		msg := "进程采集不可用"
		if s.initErr != nil {
			msg = s.initErr.Error()
		}
		s.mu.Unlock()
		return Snapshot{
			GeneratedAt: time.Now().Format("2006-01-02 15:04:05"),
			Host:        s.hostWithGPU(gpu),
			Apps:        []AppRow{},
			Message:     msg,
		}
	}
	if s.hasLast && now.Sub(s.lastAt) < minSampleInterval {
		// 命中节流直接返回上一轮结果。GPU 服务自身也带节流，这里不做二次合并，
		// 避免为一次「缓存命中」额外引入两套数据的时序错位。
		last := s.last
		s.mu.Unlock()
		return last
	}
	// 捕获采集器并复制共享基线，随后释放锁。枚举全量进程与 warmup 的 220ms
	// 睡眠都挪到锁外，否则断档后的第一次采样会把任务栏 / 仪表盘 / 监听 goroutine
	// 全部卡在 s.mu 后面（它们也走 Snapshot）。捕获 c 可避免 Close() 并发把
	// s.c 置 nil 后在这里空指针，c 持有的底层采集器在 Close 后依旧可用。
	c := s.c
	prev := s.prev
	prevAt := s.prevAt
	hasPrev := len(prev) > 0
	s.mu.Unlock()

	start := now
	samples, err := c.Samples()
	if err != nil {
		s.mu.Lock()
		out := s.degrade(err.Error())
		s.mu.Unlock()
		return out
	}

	warming := false
	curAt := now
	dt := now.Sub(prevAt)
	if hasPrev && dt > 0 && dt <= maxCPUWindow {
		applyCPU(samples, prev, float64(dt.Microseconds())/1000, s.host.LogicalCPUs)
	} else {
		// 首次打开或页面长时间隐藏：用本次采样作基线，短暂等待后再采一次，
		// 拿到真正的「当前瞬时 CPU」而不是几十秒的平均值。这两步在锁外执行，
		// 不阻塞其它调用方；基线 base/fresh 是自包含的，不依赖共享状态。
		base := cpuTimesFrom(samples)
		baseAt := now
		time.Sleep(warmupDelay)
		fresh, freshErr := c.Samples()
		if freshErr != nil {
			warming = true
			// 保留第一轮的进程清单，CPU 列全 0，下一轮自会补上。
		} else {
			curAt = time.Now()
			applyCPU(fresh, base, float64(curAt.Sub(baseAt).Microseconds())/1000, s.host.LogicalCPUs)
			samples = fresh
		}
	}

	apps, totals := Aggregate(samples, gpu, s.host)
	applyGuard(apps)

	msg := s.message
	if !gpu.Available && gpu.Message != "" {
		msg = joinMessage(msg, "GPU 计数器不可用，显存与 GPU 使用率显示为 —："+gpu.Message)
	} else if gpu.Message != "" {
		msg = joinMessage(msg, gpu.Message)
	}
	if warming {
		msg = joinMessage(msg, "正在建立 CPU 采样基线，下一轮刷新后 CPU 数据可用")
	}

	result := Snapshot{
		GeneratedAt: curAt.Format("2006-01-02 15:04:05"),
		Host:        s.hostWithGPU(gpu),
		Totals:      totals,
		Apps:        apps,
		Available:   true,
		Message:     msg,
		Warming:     warming,
		ElapsedMS:   time.Since(start).Milliseconds(),
	}

	// ---- 写回共享基线 / 缓存（短临界区）----
	s.mu.Lock()
	s.prev = cpuTimesFrom(samples)
	s.prevAt = curAt
	s.last = result
	s.lastAt = curAt
	s.hasLast = true
	s.mu.Unlock()
	return result
}

// hostWithGPU 把进程侧采集到的资源总量与 GPU 侧信息合成前端用的 Host。
func (s *Service) hostWithGPU(gpu GPUContext) Host {
	h := s.host
	h.GpuName = gpu.DeviceName
	h.GpuAvailable = gpu.Available
	h.DedicatedTotalBytes = gpu.DedicatedTotalBytes
	h.SharedTotalBytes = gpu.SharedTotalBytes
	return h
}

// degrade 采集失败时保留上一轮结果，只把原因追加到 Message。
func (s *Service) degrade(reason string) Snapshot {
	out := s.last
	out.Message = joinMessage(out.Message, reason)
	if !s.hasLast {
		return Snapshot{
			GeneratedAt: time.Now().Format("2006-01-02 15:04:05"),
			Host:        s.host,
			Apps:        []AppRow{},
			Message:     reason,
		}
	}
	return out
}

// applyCPU 原地填写各进程的 CPU 使用率。
//
// ΔCPU 时间 / Δ墙钟时间 / 逻辑核数 * 100：8 核机器上单线程跑满为 12.5%，
// 与 Windows 任务管理器一致。新启动的进程没有基线，本轮记 0。
func applyCPU(samples []Sample, prev map[int]float64, wallMS float64, cpus int) {
	if wallMS <= 0 || cpus <= 0 {
		return
	}
	for i := range samples {
		s := &samples[i]
		if s.CPUTimeMS < 0 {
			continue // 权限不足
		}
		before, ok := prev[s.PID]
		if !ok {
			continue
		}
		delta := s.CPUTimeMS - before
		if delta < 0 {
			delta = 0 // PID 复用 / 计数器回绕兜底
		}
		s.CPUPercent = clamp100(delta / wallMS / float64(cpus) * 100)
	}
}

// cpuTimesFrom 提取本轮可用于下一轮作差值的 CPU 时间基线。
func cpuTimesFrom(samples []Sample) map[int]float64 {
	out := make(map[int]float64, len(samples))
	for _, s := range samples {
		if s.CPUTimeMS >= 0 {
			out[s.PID] = s.CPUTimeMS
		}
	}
	return out
}

func joinMessage(a, b string) string {
	if a == "" {
		return b
	}
	if b == "" {
		return a
	}
	return a + "；" + b
}

// ErrNotSupported 非 Windows 平台返回的统一提示，便于上层判等。
var ErrNotSupported = errors.New("进程资源采集目前仅支持 Windows")
