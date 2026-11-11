package app

import (
	"time"

	"workbench/internal/processes"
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
func (a *App) GetProcessSnapshot() processes.Snapshot {
	if a.procs == nil {
		return processes.Snapshot{
			GeneratedAt: time.Now().Format("2006-01-02 15:04:05"),
			Apps:        []processes.AppRow{},
			Message:     "进程采集服务未初始化",
		}
	}
	return a.procs.Snapshot(a.processGPUContext())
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
