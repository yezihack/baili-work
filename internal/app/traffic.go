package app

import (
	"github.com/yezihack/baili-work/internal/traffic"
)

// 流量监听视图的编排层。
//
// 底层数据来自 internal/traffic（Windows GetIfTable2Ex 64 位网卡计数 + 活跃 TCP 连接）。
// 状态栏 2 秒后台循环只调 Summary()，打开本页时再通过 GetTrafficSnapshot 拉取完整曲线、
// 网卡明细与活跃连接；两处共用同一份服务状态与 800ms 节流，不会互相抢基线。

// GetTrafficSnapshot 返回流量监听页完整快照。
//
// scope："" / "physical"（活跃物理网卡汇总，默认）| "all"（全部活跃非回环网卡）| <adapterID>。
// windowSec：曲线展示窗口（秒，30–900，默认 60）。
// includeConnections：是否同时采集活跃 TCP 连接与进程连接汇总。
func (a *App) GetTrafficSnapshot(scope string, windowSec int, includeConnections bool) traffic.Snapshot {
	if a.traffic == nil {
		return traffic.Snapshot{
			Scope:              traffic.ScopeAllPhysical,
			ScopeLabel:         "活跃物理网卡汇总",
			Message:            "流量监听服务未初始化（系统工具模块已关闭或尚未启动）",
			History:            []traffic.Point{},
			Adapters:           []traffic.Adapter{},
			Connections:        []traffic.Connection{},
			ProcessConnections: []traffic.ProcessConnectionSummary{},
		}
	}
	return a.traffic.Snapshot(scope, windowSec, includeConnections)
}

// ResetTrafficSession 清空本次会话的累计流量、峰值与历史曲线（保留当前基线，避免重置瞬间尖峰）。
func (a *App) ResetTrafficSession() {
	if a.traffic == nil {
		return
	}
	a.traffic.ResetSession()
}
