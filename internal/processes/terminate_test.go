package processes

import (
	"os"
	"testing"
)

// TestCollectProcessTree 同名主进程 + 不同名子进程树；父进程与无关进程不得入选。
func TestCollectProcessTree(t *testing.T) {
	samples := []Sample{
		{PID: 10, Name: "app.exe", ParentPID: 100, StartedAt: "2026-01-01 10:00:00"},
		{PID: 11, Name: "app.exe", ParentPID: 10, StartedAt: "2026-01-01 10:00:05"},
		{PID: 12, Name: "helper.exe", ParentPID: 10, StartedAt: "2026-01-01 10:00:06"},
		{PID: 13, Name: "leaf.exe", ParentPID: 12, StartedAt: "2026-01-01 10:00:07"},
		// 上层父进程（桌面外壳）绝不能被当成子进程带进来
		{PID: 100, Name: "explorer.exe", ParentPID: 1, StartedAt: "2026-01-01 09:00:00"},
		{PID: 14, Name: "other.exe", ParentPID: 999, StartedAt: "2026-01-01 10:00:08"},
	}

	got, name := collectProcessTree(samples, "APP.EXE")
	if name != "app" {
		t.Fatalf("软件展示名 = %q，期望 app", name)
	}
	// 终止顺序：叶子优先，同层按 PID 升序
	wantPIDs := []int{13, 12, 10, 11}
	if len(got) != len(wantPIDs) {
		t.Fatalf("目标进程数 = %d，期望 %d：%+v", len(got), len(wantPIDs), got)
	}
	for i, want := range wantPIDs {
		if got[i].PID != want {
			t.Errorf("第 %d 个 PID = %d，期望 %d；完整结果 %+v", i, got[i].PID, want, got)
		}
	}
	if got[0].Depth != 2 || got[3].Depth != 0 {
		t.Errorf("深度计算异常：%+v", got)
	}
}

// TestCollectProcessTreeRejectsPIDReuse 父 PID 被复用时，启动时间早于父进程的
// 「假子进程」必须排除，否则会误杀完全无关的程序。
func TestCollectProcessTreeRejectsPIDReuse(t *testing.T) {
	samples := []Sample{
		{PID: 50, Name: "app.exe", ParentPID: 1, StartedAt: "2026-01-01 10:30:00"},
		{PID: 51, Name: "victim.exe", ParentPID: 50, StartedAt: "2026-01-01 09:00:00"},
		{PID: 52, Name: "realchild.exe", ParentPID: 50, StartedAt: "2026-01-01 10:31:00"},
	}
	got, _ := collectProcessTree(samples, "app.exe")
	if len(got) != 2 {
		t.Fatalf("目标进程数 = %d，期望 2：%+v", len(got), got)
	}
	for _, g := range got {
		if g.PID == 51 {
			t.Fatalf("误把 PID 复用前的无关进程当成子进程：%+v", got)
		}
	}
}

// TestCollectProcessTreeCycle ParentPID 成环时不能死循环或重复收集。
func TestCollectProcessTreeCycle(t *testing.T) {
	samples := []Sample{
		{PID: 1, Name: "app.exe", ParentPID: 2, StartedAt: "2026-01-01 10:00:00"},
		{PID: 2, Name: "child.exe", ParentPID: 1, StartedAt: "2026-01-01 10:00:01"},
	}
	got, _ := collectProcessTree(samples, "app.exe")
	if len(got) != 2 {
		t.Fatalf("成环时应恰好收集 2 个进程，实际 %d：%+v", len(got), got)
	}
}

func TestCollectProcessTreeMissing(t *testing.T) {
	got, name := collectProcessTree([]Sample{{PID: 1, Name: "app.exe"}}, "ghost.exe")
	if len(got) != 0 || name != "" {
		t.Fatalf("软件不存在应返回空结果，实际 %+v / %q", got, name)
	}
	if got, _ := collectProcessTree(nil, "  "); len(got) != 0 {
		t.Fatalf("空 key 应返回空结果，实际 %+v", got)
	}
}

func TestGuardReason(t *testing.T) {
	const selfPID = 4242
	const selfName = "baili-work.exe"
	cases := []struct {
		name   string
		pid    int
		denied bool
	}{
		{"app.exe", 100, false},
		{"EXPLORER.EXE", 100, true},
		{"svchost.exe", 100, true},
		{"System", 100, true},
		{"baili-work.exe", 5000, true},
		{"app.exe", selfPID, true},
		{"app.exe", 4, true},
		{"  ", 100, false},
	}
	for _, c := range cases {
		got := guardReason(c.name, c.pid, selfPID, selfName)
		if (got != "") != c.denied {
			t.Errorf("guardReason(%q, %d) = %q，denied 期望 %v", c.name, c.pid, got, c.denied)
		}
	}
}

func TestApplyGuard(t *testing.T) {
	apps := []AppRow{
		{Key: "app.exe", Executable: "app.exe", Processes: []ProcessDetail{{PID: 100, Name: "app.exe"}}},
		{Key: "dwm.exe", Executable: "dwm.exe", Processes: []ProcessDetail{{PID: 200, Name: "dwm.exe"}}},
		{Key: "self.exe", Executable: "self.exe", Processes: []ProcessDetail{{PID: os.Getpid(), Name: "self.exe"}}},
	}
	applyGuard(apps)
	if apps[0].ProtectedReason != "" {
		t.Errorf("普通软件不应被保护：%q", apps[0].ProtectedReason)
	}
	if apps[1].ProtectedReason == "" {
		t.Error("dwm.exe 应被标记为系统关键进程")
	}
	if apps[2].ProtectedReason == "" {
		t.Error("包含工作台自身 PID 的软件行应被保护")
	}
}

func TestTerminateAppWithoutCollector(t *testing.T) {
	s := &Service{}
	res := s.TerminateApp("app.exe")
	if res.Requested != 0 || res.Killed != 0 || res.Message == "" {
		t.Fatalf("采集器不可用时不应尝试终止任何进程：%+v", res)
	}
	if res.Items == nil {
		t.Error("Items 应为非 nil 空数组，避免前端收到 null")
	}
}
