package app

import (
	"encoding/json"
	"os"
	"runtime"
	"strings"
	"testing"
	"time"

	"workbench/internal/processes"
)

// 真实环境冒烟：自身进程树必须能被定位，且内存 / 协程读数为真。
// 不依赖 GPU、数据库与导航，只起一个进程采集服务。
func TestDashboardSelfLive(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("进程采集目前仅支持 Windows")
	}
	a := &App{procs: processes.New(), startedAt: time.Now().Add(-90 * time.Second)}
	defer a.procs.Close()

	snap := a.processSnapshot()
	if !snap.Available {
		t.Skipf("进程采集不可用，跳过：%s", snap.Message)
	}

	self := a.dashboardSelf(snap)
	if !self.Available {
		t.Fatalf("应能量化工作台自身占用：%s", self.Message)
	}
	if self.PID != os.Getpid() {
		t.Errorf("PID = %d，期望 %d", self.PID, os.Getpid())
	}
	if self.Name != SelfProcessName {
		t.Errorf("展示名 = %q，期望 %q", self.Name, SelfProcessName)
	}
	if self.ProcessCount < 1 {
		t.Errorf("树内进程数应至少为 1，实际 %d", self.ProcessCount)
	}
	if self.MemoryBytes == 0 {
		t.Error("工作集不应为 0：测试进程自身一定有 RSS")
	}
	if self.PrivateBytes > self.MemoryBytes*4 && self.MemoryBytes > 0 {
		t.Errorf("私有字节远大于工作集，口径可疑：%d / %d", self.PrivateBytes, self.MemoryBytes)
	}
	if self.Goroutines <= 0 || self.GOMAXPROCS <= 0 {
		t.Errorf("Go 运行时读数异常：goroutines=%d gomaxprocs=%d", self.Goroutines, self.GOMAXPROCS)
	}
	if self.UptimeSec < 60 {
		t.Errorf("运行时长应约等于 90 秒，实际 %d", self.UptimeSec)
	}
}

// JSON 字段名是与前端的契约：改错一个键，卡片就会静默显示 0 或「—」。
func TestDashboardSelfJSONKeys(t *testing.T) {
	raw, err := json.Marshal(DashboardSelf{})
	if err != nil {
		t.Fatalf("序列化失败：%v", err)
	}
	body := string(raw)
	for _, key := range []string{
		"available", "message", "name", "pid", "processCount", "threadCount",
		"cpuPercent", "memoryBytes", "privateBytes", "memoryPercent", "totalMemoryBytes",
		"gpuAvailable", "gpuPercent", "dedicatedUsedBytes", "dedicatedTotalBytes",
		"vramPercent", "goroutines", "gomaxprocs", "heapAllocMB", "uptimeSec", "warming",
	} {
		if !strings.Contains(body, `"`+key+`"`) {
			t.Errorf("缺少 JSON 字段 %q：%s", key, body)
		}
	}
}
