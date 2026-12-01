package app

import (
	"time"

	"github.com/yezihack/baili-work/internal/processes"
)

// 进程资源视图的编排层。
//
// 设计取舍：internal/processes 只负责 Windows 进程 API（CPU / 内存 / 元数据），
// 显存与 GPU 使用率来自 internal/gpu 的 WDDM 计数器。两边在 PID 上天然可关联，
// 所以由本层做一次合并，领域包之间不互相依赖。
//
// 与 GetDashboard 一样，本方法不返回 error：GPU 采集失败只让显存列降级，
// CPU / 内存视图仍然完整可用。

// GetProcessSnapshot 返回按软件聚合的进程占用快照。
//
// 前端按 2 秒轮询调用；服务端自带 900ms 节流与 CPU 差值基线，切走标签页时
// 前端会停止轮询，不会在后台常驻采集。
// 返回前会给每行补上中文标注（内置 / 缓存 / AI 已补全的），并把仍缺标注的
// 映像名交给后台异步补全——本方法本身永远不等待 AI 请求。
func (a *App) GetProcessSnapshot() processes.Snapshot {
	if a.procs == nil {
		return processes.Snapshot{
			GeneratedAt: time.Now().Format("2006-01-02 15:04:05"),
			Apps:        []processes.AppRow{},
			Message:     "进程采集服务未初始化",
		}
	}
	snap := a.procs.Snapshot(a.processGPUContext())
	a.decorateProcessNames(&snap)
	return snap
}

// SetProcessMonitor 启动或重新配置进程监听。
//
// 采样在 Go 侧后台 goroutine 里跑，因此用户切走选项卡 / 隐藏窗口时曲线不断档；
// 同一软件重复调用（改采样间隔或有效区间）会保留已采到的历史，换软件则重新开始。
// intervalMS 默认 1000（下限 1000、上限 60000），windowSec 默认 3600（下限 60、上限 86400）。
func (a *App) SetProcessMonitor(key string, intervalMS int, windowSec int) processes.MonitorState {
	if a.procs == nil {
		return processes.MonitorState{Message: "进程采集服务未初始化"}
	}
	return a.procs.StartMonitor(key, intervalMS, windowSec, a.processGPUContext)
}

// GetProcessMonitor 增量拉取监听数据：只返回 since（Unix 毫秒）之后的采样点。
// 前端按窗口自行裁剪，避免每秒回传整段 1 小时历史。
func (a *App) GetProcessMonitor(since int64) processes.MonitorData {
	if a.procs == nil {
		return processes.MonitorData{
			State:  processes.MonitorState{Message: "进程采集服务未初始化"},
			Points: []processes.MonitorPoint{},
		}
	}
	return a.procs.MonitorData(since)
}

// StopProcessMonitor 暂停后台采样（关闭监听抽屉时调用）。
//
// 历史不清零：采样点按软件 key 保留在进程内存里，重新打开抽屉会接着采，
// 切到别的软件再切回来也能看到旧曲线；只有应用退出或 ResetProcessMonitor
// 才会清空。
func (a *App) StopProcessMonitor() processes.MonitorState {
	if a.procs == nil {
		return processes.MonitorState{Message: "进程采集服务未初始化"}
	}
	return a.procs.StopMonitor()
}

// ResetProcessMonitor 清空指定软件已采到的历史（前端「重新采样」）。
//
// 关闭监听只暂停不清零，只有这里与应用退出才会真正清掉。后台采样循环不停，
// 下一帧就是新曲线的起点。
func (a *App) ResetProcessMonitor(key string) processes.MonitorState {
	if a.procs == nil {
		return processes.MonitorState{Message: "进程采集服务未初始化"}
	}
	return a.procs.ResetMonitor(key)
}

// TerminateProcessApp 结束某个软件下的全部进程及其子进程树。
//
// 前端只传软件 key（映像名小写），PID 由后端实时重新枚举，避免用 2 秒前的
// 快照误杀 PID 已被复用的无关程序。系统关键进程 / 工作台自身在后端再次校验，
// 前端的按钮禁用只是提示，不作为安全边界。
//
// 与 GetProcessSnapshot 一样不返回 error：逐 PID 的结果、被跳过与失败数量
// 都在 TerminateResult 里，前端据此给出反馈并刷新列表。
func (a *App) TerminateProcessApp(key string) processes.TerminateResult {
	if a.procs == nil {
		return processes.TerminateResult{
			Key:     key,
			Items:   []processes.TerminateItem{},
			Message: "进程采集服务未初始化",
		}
	}
	res := a.procs.TerminateApp(key)
	a.log.Info().
		Str("key", key).
		Int("requested", res.Requested).
		Int("killed", res.Killed).
		Int("skipped", res.Skipped).
		Int("failed", res.Failed).
		Msg("结束软件进程")
	return res
}

// processGPUContext 把 gpu.Snapshot 转成进程聚合所需的上下文。
//
// gpu.Snapshot 自身带 800ms 节流，多个页面同时轮询时只会有一次真实采样；
// 这里只读它，不额外触发计数器。GPU 服务初始化失败时返回 Available=false，
// 聚合逻辑会把显存列留空而不是写 0%。
func (a *App) processGPUContext() processes.GPUContext {
	ctx := processes.GPUContext{Processes: map[int]processes.GPUUsage{}}
	if a.gpu == nil {
		ctx.Message = "GPU 服务未初始化"
		return ctx
	}

	snap, err := a.gpu.Snapshot()
	if err != nil {
		ctx.Message = err.Error()
		return ctx
	}
	ctx.Available = snap.Device.Name != ""
	ctx.Message = snap.Message
	ctx.DeviceName = snap.Device.Name
	ctx.DedicatedTotalBytes = snap.Device.DedicatedTotalBytes
	ctx.SharedTotalBytes = snap.Device.SharedTotalBytes
	// 用 GPU Adapter Memory 的全局读数，而不是把各进程相加：
	// 前者包含驱动与其它非进程分配，才是「显卡已用显存」的准确口径。
	ctx.DedicatedUsedBytes = snap.Current.DedicatedUsedBytes
	ctx.SharedUsedBytes = snap.Current.SharedUsedBytes
	for _, p := range snap.Processes {
		ctx.Processes[p.PID] = processes.GPUUsage{
			GPUPercent:         p.GPUPercent,
			DedicatedUsedBytes: p.DedicatedUsedBytes,
			SharedUsedBytes:    p.SharedUsedBytes,
		}
	}
	return ctx
}
