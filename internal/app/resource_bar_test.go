package app

import (
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/rs/zerolog"

	"github.com/yezihack/baili-work/internal/config"
	"github.com/yezihack/baili-work/internal/store"
)

func TestLoadResourceBarSettingsUpgradesLegacyJSON(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "rb.db"), nil)
	if err != nil {
		t.Fatalf("打开测试库失败: %v", err)
	}
	defer func() { _ = st.Close() }()

	// 模拟升级前未包含 showTraffic / confirmOnQuit 字段的旧 JSON：升级后应默认开启。
	legacy := `{"showCpu":true,"showMemory":false,"showVram":true,"showMinimize":true,"taskbarMetric":"memory"}`
	if err := st.PutSetting(store.SettingResourceBar, legacy); err != nil {
		t.Fatalf("写入旧设置失败: %v", err)
	}
	a := &App{cfg: config.Default(), store: st, log: zerolog.Nop()}
	got := a.loadResourceBarSettings()
	if !got.ShowTraffic {
		t.Fatalf("旧配置缺少 showTraffic 时应默认开启: %+v", got)
	}
	if !got.ConfirmOnQuit {
		t.Fatalf("旧配置缺少 confirmOnQuit 时应默认开启: %+v", got)
	}
	if got.ShowMemory {
		t.Fatalf("旧配置中明确关闭的 showMemory 应保持关闭: %+v", got)
	}
	if got.TaskbarMetric != MetricMem {
		t.Fatalf("taskbarMetric 应保留为 memory，实际 %q", got.TaskbarMetric)
	}

	// 用户显式关闭 showTraffic / confirmOnQuit 并选择 traffic 任务栏进度条后应原样读回。
	want := ResourceBarSettings{
		ShowCPU:              true,
		ShowMemory:           true,
		ShowVRAM:             false,
		ShowTraffic:          false,
		ShowMinimize:         true,
		ConfirmOnQuit:        false,
		TaskbarMetric:        MetricTraffic,
		TrafficBandwidthMbps: 300,
	}
	if err := a.saveResourceBarSettings(want); err != nil {
		t.Fatalf("保存新设置失败: %v", err)
	}
	got2 := a.loadResourceBarSettings()
	if got2 != want {
		t.Fatalf("读回设置不符: got=%+v want=%+v", got2, want)
	}
}

func TestSetConfirmOnQuitPreservesOtherFields(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "rb-quit.db"), nil)
	if err != nil {
		t.Fatalf("打开测试库失败: %v", err)
	}
	defer func() { _ = st.Close() }()

	a := &App{cfg: config.Default(), store: st, log: zerolog.Nop()}
	initial := ResourceBarSettings{
		ShowCPU:              false,
		ShowMemory:           true,
		ShowVRAM:             false,
		ShowTraffic:          true,
		ShowMinimize:         false,
		ConfirmOnQuit:        true,
		TaskbarMetric:        MetricTraffic,
		TrafficBandwidthMbps: 500,
	}
	if err := a.saveResourceBarSettings(initial); err != nil {
		t.Fatalf("写入初始设置失败: %v", err)
	}
	a.setResourceBarSettings(initial)

	if err := a.SetConfirmOnQuit(false); err != nil {
		t.Fatalf("关闭退出确认失败: %v", err)
	}
	wantOff := initial
	wantOff.ConfirmOnQuit = false
	if got := a.getResourceBarSettings(); got != wantOff {
		t.Fatalf("内存设置未更新或误改其他字段: got=%+v want=%+v", got, wantOff)
	}
	if got := a.loadResourceBarSettings(); got != wantOff {
		t.Fatalf("落库设置未更新或误改其他字段: got=%+v want=%+v", got, wantOff)
	}

	if err := a.SetConfirmOnQuit(true); err != nil {
		t.Fatalf("重新开启退出确认失败: %v", err)
	}
	if got := a.loadResourceBarSettings(); got != initial {
		t.Fatalf("恢复退出确认后设置不符: got=%+v want=%+v", got, initial)
	}
}

func TestNormalizeResourceBarSettings(t *testing.T) {
	cases := []struct {
		in   ResourceBarSettings
		want ResourceBarSettings
	}{
		{
			in:   ResourceBarSettings{TaskbarMetric: MetricTraffic, TrafficBandwidthMbps: -10},
			want: ResourceBarSettings{TaskbarMetric: MetricTraffic, TrafficBandwidthMbps: 0},
		},
		{
			in:   ResourceBarSettings{TaskbarMetric: "unknown", TrafficBandwidthMbps: 200000},
			want: ResourceBarSettings{TaskbarMetric: MetricNone, TrafficBandwidthMbps: 100000},
		},
	}
	for _, tc := range cases {
		if got := normalizeResourceBarSettings(tc.in); got != tc.want {
			t.Errorf("normalize(%+v) = %+v, want %+v", tc.in, got, tc.want)
		}
	}
}

func TestTaskbarTrafficMetricAndLabels(t *testing.T) {
	// 基线建立中不展示进度条与角标
	warming := DashboardResources{TrafficAvailable: true, TrafficWarming: true, RxBytesPerSec: 1024}
	if _, ok := metricPercent(warming, MetricTraffic); ok {
		t.Fatal("TrafficWarming=true 时不应输出任务栏进度")
	}
	if title, badge := taskbarLabel(warming, MetricTraffic); title != "" || badge != "" {
		t.Fatalf("Warming 期间任务栏文字与角标应为空，实际 %q / %q", title, badge)
	}

	active := DashboardResources{
		TrafficAvailable: true,
		TrafficWarming:   false,
		RxBytesPerSec:    12.5 * 1024 * 1024,
		TxBytesPerSec:    420 * 1024,
		TrafficPercent:   42.5,
	}
	pct, ok := metricPercent(active, MetricTraffic)
	if !ok || pct != 42.5 {
		t.Fatalf("期望 (42.5, true)，实际 (%v, %v)", pct, ok)
	}
	title, badge := taskbarLabel(active, MetricTraffic)
	if !strings.Contains(title, "↓12.5M") || !strings.Contains(title, "↑420K") {
		t.Fatalf("任务栏标题格式不符: %q", title)
	}
	if len([]rune(badge)) > 4 || badge == "" {
		t.Fatalf("任务栏角标应控制在 1–4 字符内，实际 %q", badge)
	}

	// 验证极端速率的角标宽度绝不溢出 32x32 胶囊
	for _, bps := range []float64{0, 200, 600, 1024, 999 * 1024, 999.9 * 1024, 5.4 * 1024 * 1024, 512 * 1024 * 1024, 999.9 * 1024 * 1024, 2.3 * 1024 * 1024 * 1024} {
		b := fmtBadgeRate(bps)
		if n := utf8.RuneCountInString(b); n < 2 || n > 4 {
			t.Errorf("fmtBadgeRate(%v) = %q（长度 %d），超出 2–4 字符限制", bps, b, n)
		}
	}
}

func TestApplyResourceBarSettingsRecomputesTrafficPercent(t *testing.T) {
	a := &App{
		cfg: config.Default(),
		log: zerolog.Nop(),
		resourceCache: DashboardResources{
			TrafficAvailable: true,
			TrafficWarming:   false,
			RxBytesPerSec:    12_500_000, // 100 Mbps
			TxBytesPerSec:    0,
			LinkSpeedBps:     1_000_000_000, // 1 Gbps
			TrafficPercent:   10,
		},
	}
	a.applyResourceBarSettings(ResourceBarSettings{
		TaskbarMetric:        MetricTraffic,
		TrafficBandwidthMbps: 200, // 200 Mbps -> 100 Mbps 应立即变为 50%
	})
	if a.resourceCache.TrafficPercent < 49.9 || a.resourceCache.TrafficPercent > 50.1 {
		t.Fatalf("保存新参考带宽后应立即重算 TrafficPercent≈50%%，实际 %v", a.resourceCache.TrafficPercent)
	}
}

func TestFormatResourceTooltipFitsWindowsLimit(t *testing.T) {
	tip := formatResourceTooltip(DashboardResources{
		Available:           true,
		CPUPercent:          99.9,
		MemoryBytes:         63 * 1024 * 1024 * 1024,
		TotalMemoryBytes:    64 * 1024 * 1024 * 1024,
		GpuAvailable:        true,
		DedicatedUsedBytes:  15 * 1024 * 1024 * 1024,
		DedicatedTotalBytes: 16 * 1024 * 1024 * 1024,
		TrafficAvailable:    true,
		RxBytesPerSec:       125 * 1024 * 1024,
		TxBytesPerSec:       32.5 * 1024 * 1024,
	}, LocaleZhCN)
	if !strings.Contains(tip, "流量") || !strings.Contains(tip, "↓") || !strings.Contains(tip, "↑") {
		t.Fatalf("托盘提示应包含流量上下行读数: %q", tip)
	}
	// Windows NOTIFYICONDATA.szTip 上限 127 个 UTF-16 字符
	if n := utf8.RuneCountInString(tip); n > 127 {
		t.Fatalf("托盘提示长度 %d 超过 Windows 127 字符上限: %q", n, tip)
	}
}

func TestFormatTrayStatus(t *testing.T) {
	if got := formatTrayStatus(DashboardResources{Available: false}, LocaleZhCN); got != "资源监控：采样中…" {
		t.Fatalf("未就绪时文案不符: %q", got)
	}
	got := formatTrayStatus(DashboardResources{
		Available:           true,
		CPUPercent:          18.4,
		MemoryPercent:       42.6,
		TotalMemoryBytes:    32 * 1024 * 1024 * 1024,
		GpuAvailable:        true,
		DedicatedTotalBytes: 16 * 1024 * 1024 * 1024,
		VramPercent:         25.2,
		TrafficAvailable:    true,
		RxBytesPerSec:       2.5 * 1024 * 1024,
		TxBytesPerSec:       128 * 1024,
	}, LocaleZhCN)
	for _, want := range []string{"CPU 18%", "内存 43%", "显存 25%", "↓2.5M", "↑128K"} {
		if !strings.Contains(got, want) {
			t.Errorf("formatTrayStatus 缺少 %q: %q", want, got)
		}
	}
}
