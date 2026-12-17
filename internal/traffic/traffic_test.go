package traffic

import (
	"math"
	"runtime"
	"testing"
	"time"
)

type fakeCollector struct {
	adapters []rawAdapter
	conns    []Connection
	err      error
}

func (f *fakeCollector) Adapters() ([]rawAdapter, error) {
	if f.err != nil {
		return nil, f.err
	}
	out := make([]rawAdapter, len(f.adapters))
	copy(out, f.adapters)
	return out, nil
}

func (f *fakeCollector) Connections() ([]Connection, error) {
	out := make([]Connection, len(f.conns))
	copy(out, f.conns)
	return out, nil
}

func (f *fakeCollector) Close() error { return nil }

func TestServiceRateCalculationAndVirtualDedup(t *testing.T) {
	clock := time.Date(2026, 12, 17, 10, 0, 0, 0, time.Local)
	fc := &fakeCollector{
		adapters: []rawAdapter{
			{
				ID:           "100",
				Index:        1,
				Alias:        "以太网",
				Description:  "Realtek 2.5GbE",
				Kind:         KindPhysical,
				Up:           true,
				LinkSpeedBps: 1_000_000_000, // 1 Gbps
				InOctets:     10_000,
				OutOctets:    5_000,
			},
			{
				ID:           "200",
				Index:        2,
				Alias:        "Clash",
				Description:  "Meta Wintun",
				Kind:         KindVirtual,
				Up:           true,
				LinkSpeedBps: 1_000_000_000,
				InOctets:     10_000,
				OutOctets:    5_000,
			},
			{
				ID:        "300",
				Index:     3,
				Alias:     "Loopback",
				Kind:      KindLoopback,
				Up:        true,
				InOctets:  99_000,
				OutOctets: 99_000,
			},
		},
	}

	svc := newWithCollector(fc, nil, func() time.Time { return clock })

	// 首轮：建立基线，速率为 0，Warming=true
	s1 := svc.Summary()
	if !s1.Available || !s1.Warming {
		t.Fatalf("首轮应 Available=true 且 Warming=true，实际: %+v", s1)
	}
	if s1.RxBytesPerSec != 0 || s1.TxBytesPerSec != 0 {
		t.Fatalf("首轮速率应为 0，实际: rx=%v tx=%v", s1.RxBytesPerSec, s1.TxBytesPerSec)
	}

	// 推进 2 秒：物理网卡 +2MB/+400KB，虚拟网卡也 +2MB/+400KB（模拟 TUN 双计风险）
	clock = clock.Add(2 * time.Second)
	fc.adapters[0].InOctets += 2_000_000
	fc.adapters[0].OutOctets += 400_000
	fc.adapters[1].InOctets += 2_000_000
	fc.adapters[1].OutOctets += 400_000
	fc.adapters[2].InOctets += 5_000_000

	s2 := svc.Summary()
	if s2.Warming {
		t.Fatal("第二轮应退出 Warming")
	}
	if math.Abs(s2.RxBytesPerSec-1_000_000) > 1 {
		t.Fatalf("物理汇总下载速率应为 1000000 B/s（不重复计入虚拟/回环），实际 %v", s2.RxBytesPerSec)
	}
	if math.Abs(s2.TxBytesPerSec-200_000) > 1 {
		t.Fatalf("物理汇总上传速率应为 200000 B/s，实际 %v", s2.TxBytesPerSec)
	}
	if s2.SessionRxBytes != 2_000_000 || s2.SessionTxBytes != 400_000 {
		t.Fatalf("会话累计不符: rx=%d tx=%d", s2.SessionRxBytes, s2.SessionTxBytes)
	}

	// 切到单独监听 Clash 虚拟网卡，应能独立看到虚拟网卡的速率与历史
	snapVpn := svc.Snapshot("200", 60, false)
	if math.Abs(snapVpn.RxBytesPerSec-1_000_000) > 1 {
		t.Fatalf("单独查看虚拟网卡速率应为 1000000 B/s，实际 %v", snapVpn.RxBytesPerSec)
	}
	if len(snapVpn.History) != 1 {
		t.Fatalf("虚拟网卡应已有 1 个历史点，实际 %d", len(snapVpn.History))
	}

	// 测试计数器回落（驱动重置）不会出现 uint64 下溢巨数
	clock = clock.Add(2 * time.Second)
	fc.adapters[0].InOctets = 100
	fc.adapters[0].OutOctets = 50
	s3 := svc.Summary()
	if s3.RxBytesPerSec != 0 || s3.TxBytesPerSec != 0 {
		t.Fatalf("计数器回落时速率应夹为 0，实际 rx=%v tx=%v", s3.RxBytesPerSec, s3.TxBytesPerSec)
	}

	// 重置会话累计与历史
	svc.ResetSession()
	snapReset := svc.Snapshot(ScopeAllPhysical, 60, false)
	if snapReset.SessionRxBytes != 0 || snapReset.SessionTxBytes != 0 || len(snapReset.History) != 0 {
		t.Fatalf("重置后累计与历史应归零: %+v", snapReset)
	}
}

func TestFallbackToVirtualWhenNoPhysicalUp(t *testing.T) {
	clock := time.Date(2026, 12, 17, 10, 0, 0, 0, time.Local)
	fc := &fakeCollector{
		adapters: []rawAdapter{
			{ID: "1", Alias: "vNIC", Kind: KindVirtual, Up: true, LinkSpeedBps: 1_000_000_000, InOctets: 1000, OutOctets: 500},
			{ID: "2", Alias: "Loopback", Kind: KindLoopback, Up: true, InOctets: 5000, OutOctets: 5000},
		},
	}
	svc := newWithCollector(fc, nil, func() time.Time { return clock })
	_ = svc.Summary()

	clock = clock.Add(1 * time.Second)
	fc.adapters[0].InOctets += 500_000
	fc.adapters[1].InOctets += 999_999

	s := svc.Summary()
	if math.Abs(s.RxBytesPerSec-500_000) > 1 {
		t.Fatalf("无物理网卡时应自动回退到活跃非回环虚拟网卡，实际 %v", s.RxBytesPerSec)
	}
}

func TestUtilizationPercent(t *testing.T) {
	// 100 Mbps = 12.5 MB/s；6.25 MB/s 合计应为 50%
	pct := UtilizationPercent(5_000_000, 1_250_000, 1_000_000_000, 100)
	if math.Abs(pct-50.0) > 0.01 {
		t.Fatalf("期望 50%%，实际 %v", pct)
	}
	// 无 override 时按网卡链路速率（1 Gbps = 125 MB/s）
	pctLink := UtilizationPercent(12_500_000, 0, 1_000_000_000, 0)
	if math.Abs(pctLink-10.0) > 0.01 {
		t.Fatalf("期望 10%%，实际 %v", pctLink)
	}
	// 超过 100% 封顶
	if capPct := UtilizationPercent(500_000_000, 0, 100_000_000, 0); capPct != 100 {
		t.Fatalf("超过带宽应封顶 100%%，实际 %v", capPct)
	}
}

func TestAggregateProcessConnections(t *testing.T) {
	list := aggregateProcessConnections([]Connection{
		{Process: "chrome.exe", PID: 100, State: "ESTABLISHED", RemoteAddr: "1.1.1.1", RemotePort: 443},
		{Process: "chrome.exe", PID: 101, State: "ESTABLISHED", RemoteAddr: "1.1.1.1", RemotePort: 443},
		{Process: "chrome.exe", PID: 100, State: "TIME_WAIT", RemoteAddr: "8.8.8.8", RemotePort: 443},
		{Process: "code.exe", PID: 200, State: "ESTABLISHED", RemoteAddr: "140.82.121.4", RemotePort: 443},
	})
	if len(list) != 2 {
		t.Fatalf("应聚合为 2 个进程，实际 %d", len(list))
	}
	if list[0].Process != "chrome.exe" || list[0].Established != 2 || list[0].TimeWait != 1 || len(list[0].PIDs) != 2 {
		t.Fatalf("chrome.exe 聚合结果不符: %+v", list[0])
	}
}

func TestWindowsLiveSmoke(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("仅在 Windows 上运行真实网卡采集冒烟测试")
	}
	svc := New()
	defer func() { _ = svc.Close() }()

	snap := svc.Snapshot(ScopeAllPhysical, 60, true)
	if !snap.Available {
		t.Fatalf("Windows 下流量快照应可用，message=%q", snap.Message)
	}
	if len(snap.Adapters) == 0 {
		t.Fatal("Windows 下应至少检测到一个网络接口")
	}
	t.Logf("检测到 %d 个接口，活跃物理网卡=%d，活跃TCP连接=%d (ESTABLISHED=%d)",
		len(snap.Adapters), snap.ActiveAdapters, snap.TotalConnCount, snap.EstablishedCount)
	for _, a := range snap.Adapters {
		if a.Up {
			t.Logf("  [UP included=%v kind=%s] alias=%q desc=%q speed=%d ipv4=%v",
				a.Included, a.Kind, a.Alias, a.Description, a.LinkSpeedBps, a.IPv4)
		}
	}
}
