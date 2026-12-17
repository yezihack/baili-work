// Package traffic 采集本机实时网络下载/上传流量、网卡明细与活跃 TCP 连接。
//
// 设计取舍：
//   - Windows 下走 iphlpapi.dll 的 GetIfTable2Ex（64 位字节计数器，避免 32 位 4GB 溢出），
//     无需管理员权限、不启动外部命令，单次采集耗时不足 1ms。
//   - 默认汇总「活跃物理网卡」，自动剔除 NDIS 过滤层、回环接口与虚拟/VPN 网卡，
//     防止开启 TUN 代理或 WSL/VMware 时同一份流量被双倍统计；若无活跃物理网卡（如部分云主机），
//     自动回退到活跃非回环网卡。用户也可在页面里单独切换查看任意网卡（含 VPN/回环）。
//   - 状态栏 2 秒后台循环只调 Summary()，不枚举 TCP 连接与进程表；只有打开「流量监听」页时
//     才按需拉取活跃 TCP 连接明细，兼顾后台低开销与页面信息完整度。
//   - 平台支持：Windows 为完整实现，其它平台返回明确降级说明。
package traffic

import (
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// 导航与范围常量。
const (
	// GroupID 本模块挂载的分组 ID（由 ports 模块定义，这里复用）。
	GroupID = "group.tools"
	// ViewTraffic 流量监听页面的视图键。
	ViewTraffic = "system-traffic"

	// ScopeAllPhysical 默认监听范围：全部活跃物理网卡汇总（自动去重防双计）。
	ScopeAllPhysical = "physical"
	// ScopeAllActive 全部活跃非回环网卡汇总（含虚拟/VPN，便于对照排查）。
	ScopeAllActive = "all"

	KindPhysical = "physical"
	KindVirtual  = "virtual"
	KindLoopback = "loopback"

	DefaultWindowSec = 60
	MaxWindowSec     = 900

	// historyCap 每个统计桶保留的最大历史点数（1s 采样可覆盖 15 分钟，2s 可覆盖 30 分钟）。
	historyCap = 900
	// minSampleInterval 两次真实网卡采样的最小间隔，避免状态栏与页面同时轮询时压缩差值窗口。
	minSampleInterval = 800 * time.Millisecond
	// maxDeltaWindow 超过该间隔视为系统休眠/长时间中断，重置差值基线而非算出异常尖峰。
	maxDeltaWindow = 30 * time.Second
	// fallbackBandwidthBps 当系统未报告有效网卡速率时的默认带宽参考（100 Mbps）。
	fallbackBandwidthBps = 100_000_000
	// maxSaneLinkSpeedBps 过滤掉部分虚拟网卡返回的 ^uint64(0) 哨兵值（上限 1 Tbps）。
	maxSaneLinkSpeedBps = 1_000_000_000_000
)

// Point 单个时刻的速率采样点。
type Point struct {
	// Time Unix 毫秒时间戳。
	Time int64 `json:"time"`
	// RxBytesPerSec 下载速率（字节/秒）。
	RxBytesPerSec float64 `json:"rxBytesPerSec"`
	// TxBytesPerSec 上传速率（字节/秒）。
	TxBytesPerSec float64 `json:"txBytesPerSec"`
}

// Adapter 单个网络接口的实时与累计流量信息。
type Adapter struct {
	ID             string   `json:"id"`
	Index          int      `json:"index"`
	Alias          string   `json:"alias"`
	Description    string   `json:"description"`
	Kind           string   `json:"kind"`
	KindLabel      string   `json:"kindLabel"`
	Up             bool     `json:"up"`
	Included       bool     `json:"included"`
	MAC            string   `json:"mac"`
	IPv4           []string `json:"ipv4"`
	IPv6           []string `json:"ipv6"`
	LinkSpeedBps   uint64   `json:"linkSpeedBps"`
	MTU            uint32   `json:"mtu"`
	RxBytesPerSec  float64  `json:"rxBytesPerSec"`
	TxBytesPerSec  float64  `json:"txBytesPerSec"`
	SessionRxBytes uint64   `json:"sessionRxBytes"`
	SessionTxBytes uint64   `json:"sessionTxBytes"`
	TotalRxBytes   uint64   `json:"totalRxBytes"`
	TotalTxBytes   uint64   `json:"totalTxBytes"`
	InErrors       uint64   `json:"inErrors"`
	OutErrors      uint64   `json:"outErrors"`
	InDiscards     uint64   `json:"inDiscards"`
	OutDiscards    uint64   `json:"outDiscards"`
}

// Connection 一条活跃 TCP 连接（不含 LISTEN）。
type Connection struct {
	Protocol   string `json:"protocol"`
	Family     string `json:"family"`
	LocalAddr  string `json:"localAddr"`
	LocalPort  int    `json:"localPort"`
	RemoteAddr string `json:"remoteAddr"`
	RemotePort int    `json:"remotePort"`
	State      string `json:"state"`
	PID        int    `json:"pid"`
	Process    string `json:"process"`
}

// ProcessConnectionSummary 按进程聚合的活跃 TCP 连接摘要。
type ProcessConnectionSummary struct {
	Key           string   `json:"key"`
	Process       string   `json:"process"`
	PIDs          []int    `json:"pids"`
	Total         int      `json:"total"`
	Established   int      `json:"established"`
	TimeWait      int      `json:"timeWait"`
	CloseWait     int      `json:"closeWait"`
	SampleRemotes []string `json:"sampleRemotes"`
}

// Summary 供状态栏 / 任务栏 / 托盘 2 秒后台轮询使用的轻量摘要。
type Summary struct {
	Available      bool    `json:"available"`
	Warming        bool    `json:"warming"`
	Message        string  `json:"message"`
	SampledAt      string  `json:"sampledAt"`
	RxBytesPerSec  float64 `json:"rxBytesPerSec"`
	TxBytesPerSec  float64 `json:"txBytesPerSec"`
	SessionRxBytes uint64  `json:"sessionRxBytes"`
	SessionTxBytes uint64  `json:"sessionTxBytes"`
	LinkSpeedBps   uint64  `json:"linkSpeedBps"`
	ActiveAdapters int     `json:"activeAdapters"`
	PrimaryAdapter string  `json:"primaryAdapter"`
}

// Snapshot 流量监听页一次拉取的完整快照。
type Snapshot struct {
	Available          bool                       `json:"available"`
	Warming            bool                       `json:"warming"`
	Message            string                     `json:"message"`
	Scope              string                     `json:"scope"`
	ScopeLabel         string                     `json:"scopeLabel"`
	SampledAt          string                     `json:"sampledAt"`
	StartedAt          string                     `json:"startedAt"`
	ElapsedMS          int64                      `json:"elapsedMs"`
	RxBytesPerSec      float64                    `json:"rxBytesPerSec"`
	TxBytesPerSec      float64                    `json:"txBytesPerSec"`
	PeakRxBytesPerSec  float64                    `json:"peakRxBytesPerSec"`
	PeakTxBytesPerSec  float64                    `json:"peakTxBytesPerSec"`
	AvgRxBytesPerSec   float64                    `json:"avgRxBytesPerSec"`
	AvgTxBytesPerSec   float64                    `json:"avgTxBytesPerSec"`
	SessionRxBytes     uint64                     `json:"sessionRxBytes"`
	SessionTxBytes     uint64                     `json:"sessionTxBytes"`
	LinkSpeedBps       uint64                     `json:"linkSpeedBps"`
	UtilizationPercent float64                    `json:"utilizationPercent"`
	TotalErrors        uint64                     `json:"totalErrors"`
	ActiveAdapters     int                        `json:"activeAdapters"`
	History            []Point                    `json:"history"`
	Adapters           []Adapter                  `json:"adapters"`
	Connections        []Connection               `json:"connections"`
	ProcessConnections []ProcessConnectionSummary `json:"processConnections"`
	EstablishedCount   int                        `json:"establishedCount"`
	TotalConnCount     int                        `json:"totalConnCount"`
}

// rawAdapter 平台采集器返回的单条网卡原始计数。
type rawAdapter struct {
	ID           string
	Index        int
	Alias        string
	Description  string
	Kind         string
	Up           bool
	MAC          string
	IPv4         []string
	IPv6         []string
	LinkSpeedBps uint64
	MTU          uint32
	InOctets     uint64
	OutOctets    uint64
	InErrors     uint64
	OutErrors    uint64
	InDiscards   uint64
	OutDiscards  uint64
}

// collector 平台采集接口，便于单测注入确定性样本。
type collector interface {
	Adapters() ([]rawAdapter, error)
	Connections() ([]Connection, error)
	Close() error
}

// adapterState 单个网卡的差值基线与会话累计。
type adapterState struct {
	prevRx      uint64
	prevTx      uint64
	sessionRx   uint64
	sessionTx   uint64
	rxRate      float64
	txRate      float64
	peakRx      float64
	peakTx      float64
	initialized bool
}

// bucketStats 汇总桶（physical / all）的峰值与累计状态。
type bucketStats struct {
	sessionRx uint64
	sessionTx uint64
	peakRx    float64
	peakTx    float64
	history   []Point
}

// Service 提供实时流量统计与历史曲线服务。
type Service struct {
	mu      sync.Mutex
	c       collector
	initErr error
	nowFn   func() time.Time

	startedAt      time.Time
	lastAt         time.Time
	lastMessage    string
	warming        bool
	hasSample      bool
	lastAdapters   []Adapter
	states         map[string]*adapterState
	adapterHistory map[string][]Point
	physicalBucket bucketStats
	allBucket      bucketStats

	// 最新物理汇总缓存，供 Summary() 快速读取。
	lastSummary Summary
}

// New 创建流量监听服务。
func New() *Service {
	c, err := newCollector()
	return newWithCollector(c, err, time.Now)
}

func newWithCollector(c collector, initErr error, nowFn func() time.Time) *Service {
	if nowFn == nil {
		nowFn = time.Now
	}
	return &Service{
		c:              c,
		initErr:        initErr,
		nowFn:          nowFn,
		startedAt:      nowFn(),
		warming:        true,
		states:         map[string]*adapterState{},
		adapterHistory: map[string][]Point{},
	}
}

// Close 释放采集器资源。
func (s *Service) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.c == nil {
		return nil
	}
	err := s.c.Close()
	s.c = nil
	return err
}

// ResetSession 清空本次监听的累计流量、峰值与历史曲线（保留当前基线，避免重置后跳变）。
func (s *Service) ResetSession() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.startedAt = s.nowFn()
	s.physicalBucket = bucketStats{}
	s.allBucket = bucketStats{}
	s.adapterHistory = map[string][]Point{}
	for _, st := range s.states {
		st.sessionRx = 0
		st.sessionTx = 0
		st.peakRx = 0
		st.peakTx = 0
	}
	for i := range s.lastAdapters {
		s.lastAdapters[i].SessionRxBytes = 0
		s.lastAdapters[i].SessionTxBytes = 0
	}
	s.lastSummary.SessionRxBytes = 0
	s.lastSummary.SessionTxBytes = 0
}

// Summary 返回物理网卡汇总的轻量实时摘要（状态栏 / 任务栏 / 托盘专用，不枚举 TCP 连接）。
func (s *Service) Summary() Summary {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.c == nil {
		msg := "流量采集不可用"
		if s.initErr != nil {
			msg = s.initErr.Error()
		}
		return Summary{Message: msg}
	}
	s.sampleLocked()
	return s.lastSummary
}

// Snapshot 返回流量监听页所需的完整快照（速率、曲线、网卡明细与可选的活跃连接）。
func (s *Service) Snapshot(scope string, windowSec int, includeConnections bool) Snapshot {
	start := s.nowFn()
	scope = normalizeScope(scope)
	windowSec = clampWindowSec(windowSec)

	s.mu.Lock()
	if s.c == nil {
		msg := "流量采集不可用"
		if s.initErr != nil {
			msg = s.initErr.Error()
		}
		s.mu.Unlock()
		return Snapshot{
			Scope:              scope,
			ScopeLabel:         scopeDisplayName(scope, nil),
			Message:            msg,
			History:            []Point{},
			Adapters:           []Adapter{},
			Connections:        []Connection{},
			ProcessConnections: []ProcessConnectionSummary{},
		}
	}

	didSample := s.sampleLocked()
	snap := s.buildSnapshotLocked(scope, windowSec)
	c := s.c
	s.mu.Unlock()

	if includeConnections && c != nil {
		conns, err := c.Connections()
		if err != nil {
			if snap.Message == "" {
				snap.Message = "活跃连接读取失败：" + err.Error()
			}
		} else {
			snap.Connections = conns
			snap.ProcessConnections = aggregateProcessConnections(conns)
			snap.TotalConnCount = len(conns)
			for _, cn := range conns {
				if cn.State == "ESTABLISHED" {
					snap.EstablishedCount++
				}
			}
		}
	}

	if didSample {
		snap.ElapsedMS = s.nowFn().Sub(start).Milliseconds()
		if snap.ElapsedMS < 0 {
			snap.ElapsedMS = 0
		}
	}
	return snap
}

// sampleLocked 执行一次节流后的网卡采样并推进所有桶的速率、累计与历史曲线。
// 返回本次是否执行了真实采集。调用方必须持有 s.mu。
func (s *Service) sampleLocked() bool {
	now := s.nowFn()
	if s.hasSample && now.Sub(s.lastAt) < minSampleInterval {
		return false
	}

	raws, err := s.c.Adapters()
	if err != nil {
		s.lastMessage = err.Error()
		if !s.hasSample {
			s.lastSummary = Summary{Available: false, Message: s.lastMessage}
		}
		return false
	}

	// 判断是否存在活跃物理网卡；若无（如纯虚拟化环境），默认汇总自动回退到活跃非回环网卡。
	hasUpPhysical := false
	for _, r := range raws {
		if r.Up && r.Kind == KindPhysical {
			hasUpPhysical = true
			break
		}
	}

	dt := 0.0
	baselineReset := !s.hasSample
	if s.hasSample {
		elapsed := now.Sub(s.lastAt)
		if elapsed <= 0 || elapsed > maxDeltaWindow {
			baselineReset = true
		} else {
			dt = elapsed.Seconds()
		}
	}

	var (
		physRxRate, physTxRate float64
		physRxDelta, physTxDelta uint64
		physLinkBps              uint64
		physActiveCount          int
		primaryName              string
		primaryRate              float64 = -1

		allRxRate, allTxRate   float64
		allRxDelta, allTxDelta uint64
	)

	nowMS := now.UnixMilli()
	adapters := make([]Adapter, 0, len(raws))

	for _, r := range raws {
		included := r.Up && (r.Kind == KindPhysical || (!hasUpPhysical && r.Kind != KindLoopback))

		st := s.states[r.ID]
		if st == nil {
			st = &adapterState{}
			s.states[r.ID] = st
		}

		var dRx, dTx uint64
		var rxRate, txRate float64
		if !baselineReset && st.initialized && dt > 0 {
			// 驱动重置或休眠唤醒导致计数器回落时，差值夹到 0 避免 uint64 下溢尖峰。
			if r.InOctets >= st.prevRx {
				dRx = r.InOctets - st.prevRx
			}
			if r.OutOctets >= st.prevTx {
				dTx = r.OutOctets - st.prevTx
			}
			rxRate = float64(dRx) / dt
			txRate = float64(dTx) / dt
			st.sessionRx += dRx
			st.sessionTx += dTx
			if rxRate > st.peakRx {
				st.peakRx = rxRate
			}
			if txRate > st.peakTx {
				st.peakTx = txRate
			}
		}
		st.prevRx = r.InOctets
		st.prevTx = r.OutOctets
		st.rxRate = rxRate
		st.txRate = txRate
		st.initialized = true

		if !baselineReset && (r.Up || rxRate > 0 || txRate > 0) {
			s.adapterHistory[r.ID] = appendPoint(s.adapterHistory[r.ID], Point{
				Time:          nowMS,
				RxBytesPerSec: rxRate,
				TxBytesPerSec: txRate,
			})
		}

		if included {
			physRxRate += rxRate
			physTxRate += txRate
			physRxDelta += dRx
			physTxDelta += dTx
			physLinkBps += sanitizeLinkSpeed(r.LinkSpeedBps)
			physActiveCount++
			combined := rxRate + txRate
			if combined > primaryRate {
				primaryRate = combined
				primaryName = firstNonEmpty(r.Alias, r.Description)
			}
		}
		if r.Up && r.Kind != KindLoopback {
			allRxRate += rxRate
			allTxRate += txRate
			allRxDelta += dRx
			allTxDelta += dTx
		}

		ipv4 := append([]string{}, r.IPv4...)
		if ipv4 == nil {
			ipv4 = []string{}
		}
		ipv6 := append([]string{}, r.IPv6...)
		if ipv6 == nil {
			ipv6 = []string{}
		}
		adapters = append(adapters, Adapter{
			ID:             r.ID,
			Index:          r.Index,
			Alias:          r.Alias,
			Description:    r.Description,
			Kind:           r.Kind,
			KindLabel:      KindLabel(r.Kind),
			Up:             r.Up,
			Included:       included,
			MAC:            r.MAC,
			IPv4:           ipv4,
			IPv6:           ipv6,
			LinkSpeedBps:   sanitizeLinkSpeed(r.LinkSpeedBps),
			MTU:            r.MTU,
			RxBytesPerSec:  rxRate,
			TxBytesPerSec:  txRate,
			SessionRxBytes: st.sessionRx,
			SessionTxBytes: st.sessionTx,
			TotalRxBytes:   r.InOctets,
			TotalTxBytes:   r.OutOctets,
			InErrors:       r.InErrors,
			OutErrors:      r.OutErrors,
			InDiscards:     r.InDiscards,
			OutDiscards:    r.OutDiscards,
		})
	}

	sortAdapters(adapters)

	if !baselineReset {
		s.physicalBucket.sessionRx += physRxDelta
		s.physicalBucket.sessionTx += physTxDelta
		if physRxRate > s.physicalBucket.peakRx {
			s.physicalBucket.peakRx = physRxRate
		}
		if physTxRate > s.physicalBucket.peakTx {
			s.physicalBucket.peakTx = physTxRate
		}
		s.physicalBucket.history = appendPoint(s.physicalBucket.history, Point{
			Time:          nowMS,
			RxBytesPerSec: physRxRate,
			TxBytesPerSec: physTxRate,
		})

		s.allBucket.sessionRx += allRxDelta
		s.allBucket.sessionTx += allTxDelta
		if allRxRate > s.allBucket.peakRx {
			s.allBucket.peakRx = allRxRate
		}
		if allTxRate > s.allBucket.peakTx {
			s.allBucket.peakTx = allTxRate
		}
		s.allBucket.history = appendPoint(s.allBucket.history, Point{
			Time:          nowMS,
			RxBytesPerSec: allRxRate,
			TxBytesPerSec: allTxRate,
		})
	}

	s.lastAdapters = adapters
	s.lastAt = now
	s.hasSample = true
	s.warming = baselineReset
	s.lastMessage = ""
	s.lastSummary = Summary{
		Available:      true,
		Warming:        baselineReset,
		SampledAt:      now.Format(time.RFC3339),
		RxBytesPerSec:  physRxRate,
		TxBytesPerSec:  physTxRate,
		SessionRxBytes: s.physicalBucket.sessionRx,
		SessionTxBytes: s.physicalBucket.sessionTx,
		LinkSpeedBps:   physLinkBps,
		ActiveAdapters: physActiveCount,
		PrimaryAdapter: primaryName,
	}
	return true
}

func (s *Service) buildSnapshotLocked(scope string, windowSec int) Snapshot {
	adapters := make([]Adapter, len(s.lastAdapters))
	copy(adapters, s.lastAdapters)

	snap := Snapshot{
		Available:          s.hasSample,
		Warming:            s.warming,
		Message:            s.lastMessage,
		Scope:              scope,
		ScopeLabel:         scopeDisplayName(scope, adapters),
		StartedAt:          s.startedAt.Format(time.RFC3339),
		ActiveAdapters:     s.lastSummary.ActiveAdapters,
		Adapters:           adapters,
		History:            []Point{},
		Connections:        []Connection{},
		ProcessConnections: []ProcessConnectionSummary{},
	}
	if !s.lastAt.IsZero() {
		snap.SampledAt = s.lastAt.Format(time.RFC3339)
	}

	var rawHist []Point
	switch scope {
	case ScopeAllPhysical:
		snap.RxBytesPerSec = s.lastSummary.RxBytesPerSec
		snap.TxBytesPerSec = s.lastSummary.TxBytesPerSec
		snap.PeakRxBytesPerSec = s.physicalBucket.peakRx
		snap.PeakTxBytesPerSec = s.physicalBucket.peakTx
		snap.SessionRxBytes = s.physicalBucket.sessionRx
		snap.SessionTxBytes = s.physicalBucket.sessionTx
		snap.LinkSpeedBps = s.lastSummary.LinkSpeedBps
		rawHist = s.physicalBucket.history
		for _, a := range adapters {
			if a.Included {
				snap.TotalErrors += a.InErrors + a.OutErrors + a.InDiscards + a.OutDiscards
			}
		}
	case ScopeAllActive:
		for _, a := range adapters {
			if a.Up && a.Kind != KindLoopback {
				snap.RxBytesPerSec += a.RxBytesPerSec
				snap.TxBytesPerSec += a.TxBytesPerSec
				snap.LinkSpeedBps += a.LinkSpeedBps
				snap.TotalErrors += a.InErrors + a.OutErrors + a.InDiscards + a.OutDiscards
			}
		}
		snap.PeakRxBytesPerSec = s.allBucket.peakRx
		snap.PeakTxBytesPerSec = s.allBucket.peakTx
		snap.SessionRxBytes = s.allBucket.sessionRx
		snap.SessionTxBytes = s.allBucket.sessionTx
		rawHist = s.allBucket.history
	default:
		var found *Adapter
		for i := range adapters {
			if adapters[i].ID == scope {
				found = &adapters[i]
				break
			}
		}
		if found != nil {
			snap.RxBytesPerSec = found.RxBytesPerSec
			snap.TxBytesPerSec = found.TxBytesPerSec
			snap.SessionRxBytes = found.SessionRxBytes
			snap.SessionTxBytes = found.SessionTxBytes
			snap.LinkSpeedBps = found.LinkSpeedBps
			snap.TotalErrors = found.InErrors + found.OutErrors + found.InDiscards + found.OutDiscards
			if st := s.states[scope]; st != nil {
				snap.PeakRxBytesPerSec = st.peakRx
				snap.PeakTxBytesPerSec = st.peakTx
			}
			rawHist = s.adapterHistory[scope]
		} else {
			// 目标网卡已拔出/消失时优雅回退到物理汇总
			snap.Scope = ScopeAllPhysical
			snap.ScopeLabel = scopeDisplayName(ScopeAllPhysical, adapters)
			snap.RxBytesPerSec = s.lastSummary.RxBytesPerSec
			snap.TxBytesPerSec = s.lastSummary.TxBytesPerSec
			snap.PeakRxBytesPerSec = s.physicalBucket.peakRx
			snap.PeakTxBytesPerSec = s.physicalBucket.peakTx
			snap.SessionRxBytes = s.physicalBucket.sessionRx
			snap.SessionTxBytes = s.physicalBucket.sessionTx
			snap.LinkSpeedBps = s.lastSummary.LinkSpeedBps
			rawHist = s.physicalBucket.history
		}
	}

	cutoff := s.nowFn().UnixMilli() - int64(windowSec)*1000 - 3000
	hist := make([]Point, 0, len(rawHist))
	var sumRx, sumTx float64
	for _, p := range rawHist {
		if p.Time >= cutoff {
			hist = append(hist, p)
			sumRx += p.RxBytesPerSec
			sumTx += p.TxBytesPerSec
		}
	}
	snap.History = hist
	if len(hist) > 0 {
		snap.AvgRxBytesPerSec = sumRx / float64(len(hist))
		snap.AvgTxBytesPerSec = sumTx / float64(len(hist))
	}
	snap.UtilizationPercent = UtilizationPercent(snap.RxBytesPerSec, snap.TxBytesPerSec, snap.LinkSpeedBps, 0)
	return snap
}

// UtilizationPercent 把下载+上传速率（字节/秒）折算成相对参考带宽的百分比（0-100）。
//
// overrideMbps > 0 时按用户指定的带宽上限（单位 Mbps）计算；
// 否则按活跃网卡协商速率 linkSpeedBps 计算；若网卡未报告有效速率，则兜底按 100 Mbps 计算。
func UtilizationPercent(rxBytesPerSec, txBytesPerSec float64, linkSpeedBps uint64, overrideMbps int) float64 {
	totalBytes := rxBytesPerSec + txBytesPerSec
	if totalBytes <= 0 || math.IsNaN(totalBytes) || math.IsInf(totalBytes, 0) {
		return 0
	}
	var capBps float64
	switch {
	case overrideMbps > 0:
		capBps = float64(overrideMbps) * 1_000_000
	case linkSpeedBps > 0:
		capBps = float64(linkSpeedBps)
	default:
		capBps = fallbackBandwidthBps
	}
	pct := (totalBytes * 8 / capBps) * 100
	if pct < 0 {
		return 0
	}
	if pct > 100 {
		return 100
	}
	return pct
}

// KindLabel 返回网卡类型的中文说明。
func KindLabel(kind string) string {
	switch kind {
	case KindPhysical:
		return "物理网卡"
	case KindVirtual:
		return "虚拟/VPN"
	case KindLoopback:
		return "回环"
	default:
		return "其他"
	}
}

func normalizeScope(scope string) string {
	scope = strings.TrimSpace(scope)
	if scope == "" {
		return ScopeAllPhysical
	}
	return scope
}

func clampWindowSec(sec int) int {
	if sec <= 0 {
		return DefaultWindowSec
	}
	if sec < 30 {
		return 30
	}
	if sec > MaxWindowSec {
		return MaxWindowSec
	}
	return sec
}

func scopeDisplayName(scope string, adapters []Adapter) string {
	switch scope {
	case ScopeAllPhysical:
		return "活跃物理网卡汇总"
	case ScopeAllActive:
		return "全部活跃网卡汇总"
	default:
		for _, a := range adapters {
			if a.ID == scope {
				return firstNonEmpty(a.Alias, a.Description, scope)
			}
		}
		return scope
	}
}

func sanitizeLinkSpeed(bps uint64) uint64 {
	if bps == 0 || bps == ^uint64(0) || bps > maxSaneLinkSpeedBps {
		return 0
	}
	return bps
}

func appendPoint(list []Point, p Point) []Point {
	list = append(list, p)
	if len(list) > historyCap {
		n := copy(list, list[len(list)-historyCap:])
		list = list[:n]
	}
	return list
}

func sortAdapters(adapters []Adapter) {
	kindRank := func(k string) int {
		switch k {
		case KindPhysical:
			return 0
		case KindVirtual:
			return 1
		default:
			return 2
		}
	}
	sort.SliceStable(adapters, func(i, j int) bool {
		a, b := adapters[i], adapters[j]
		if a.Included != b.Included {
			return a.Included
		}
		if a.Up != b.Up {
			return a.Up
		}
		if ka, kb := kindRank(a.Kind), kindRank(b.Kind); ka != kb {
			return ka < kb
		}
		ra := a.RxBytesPerSec + a.TxBytesPerSec
		rb := b.RxBytesPerSec + b.TxBytesPerSec
		if ra != rb {
			return ra > rb
		}
		return a.Alias < b.Alias
	})
}

// aggregateProcessConnections 按进程名聚合活跃 TCP 连接，便于快速定位谁在联网。
func aggregateProcessConnections(conns []Connection) []ProcessConnectionSummary {
	type acc struct {
		key         string
		process     string
		pids        map[int]struct{}
		total       int
		established int
		timeWait    int
		closeWait   int
		remotes     map[string]int
	}
	groups := map[string]*acc{}
	for _, c := range conns {
		proc := strings.TrimSpace(c.Process)
		key := strings.ToLower(proc)
		if key == "" {
			key = "pid:" + strconv.Itoa(c.PID)
			proc = fmt.Sprintf("PID %d", c.PID)
		}
		g := groups[key]
		if g == nil {
			g = &acc{
				key:     key,
				process: proc,
				pids:    map[int]struct{}{},
				remotes: map[string]int{},
			}
			groups[key] = g
		}
		if c.PID > 0 {
			g.pids[c.PID] = struct{}{}
		}
		g.total++
		switch c.State {
		case "ESTABLISHED":
			g.established++
		case "TIME_WAIT":
			g.timeWait++
		case "CLOSE_WAIT":
			g.closeWait++
		}
		if c.RemoteAddr != "" && c.RemotePort > 0 {
			ep := formatEndpoint(c.RemoteAddr, c.RemotePort)
			g.remotes[ep]++
		}
	}

	out := make([]ProcessConnectionSummary, 0, len(groups))
	for _, g := range groups {
		pids := make([]int, 0, len(g.pids))
		for pid := range g.pids {
			pids = append(pids, pid)
		}
		sort.Ints(pids)

		type remItem struct {
			ep    string
			count int
		}
		rems := make([]remItem, 0, len(g.remotes))
		for ep, n := range g.remotes {
			rems = append(rems, remItem{ep: ep, count: n})
		}
		sort.Slice(rems, func(i, j int) bool {
			if rems[i].count != rems[j].count {
				return rems[i].count > rems[j].count
			}
			return rems[i].ep < rems[j].ep
		})
		sampleRemotes := make([]string, 0, 4)
		for i := 0; i < len(rems) && i < 4; i++ {
			sampleRemotes = append(sampleRemotes, rems[i].ep)
		}

		out = append(out, ProcessConnectionSummary{
			Key:           g.key,
			Process:       g.process,
			PIDs:          pids,
			Total:         g.total,
			Established:   g.established,
			TimeWait:      g.timeWait,
			CloseWait:     g.closeWait,
			SampleRemotes: sampleRemotes,
		})
	}

	sort.Slice(out, func(i, j int) bool {
		if out[i].Established != out[j].Established {
			return out[i].Established > out[j].Established
		}
		if out[i].Total != out[j].Total {
			return out[i].Total > out[j].Total
		}
		return out[i].Process < out[j].Process
	})
	return out
}

func formatEndpoint(addr string, port int) string {
	if strings.Contains(addr, ":") {
		return fmt.Sprintf("[%s]:%d", addr, port)
	}
	return fmt.Sprintf("%s:%d", addr, port)
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}
