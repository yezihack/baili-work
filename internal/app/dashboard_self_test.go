package app

import (
	"encoding/json"
	"os"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/yezihack/baili-work/internal/processes"
)

// 真实环境冒烟：自身进程树必须能被定位，PID 与树规模有效。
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
		t.Fatalf("应能量化工作台自身进程信息：%s", self.Message)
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
	if self.ThreadCount < 1 {
		t.Errorf("树内线程数应至少为 1，实际 %d", self.ThreadCount)
	}
}

// JSON 字段名是与前端的契约：仪表盘不再重复展示资源占用，
// 这些字段不应再出现在 DashboardSelf 中。
func TestDashboardSelfJSONKeys(t *testing.T) {
	raw, err := json.Marshal(DashboardSelf{})
	if err != nil {
		t.Fatalf("序列化失败：%v", err)
	}
	body := string(raw)
	for _, key := range []string{
		"available", "message", "name", "pid", "processCount", "threadCount",
	} {
		if !strings.Contains(body, `"`+key+`"`) {
			t.Errorf("缺少 JSON 字段 %q：%s", key, body)
		}
	}
	for _, key := range []string{
		"cpuPercent", "memoryBytes", "gpuPercent", "warming", "goroutines",
	} {
		if strings.Contains(body, `"`+key+`"`) {
			t.Errorf("仪表盘不应再返回自身资源字段 %q：%s", key, body)
		}
	}
}
