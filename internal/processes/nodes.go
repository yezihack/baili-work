package processes

import "github.com/yezihack/baili-work/internal/navigation"

// Nodes 返回本模块要挂到「系统工具」分组下的页面节点。
//
// 分组本身由 internal/ports 创建，本模块与 gpu 一样只提供子页面，
// 由 cli.go 以 navSvc.Mount(processes.GroupID, ...) 挂载。
func Nodes() []*navigation.Node {
	return []*navigation.Node{
		{
			ID:      "page.tool.processes",
			Label:   "进程资源",
			Icon:    "Monitor",
			Kind:    navigation.KindPage,
			ViewKey: ViewProcesses,
			Description: "按软件聚合本机正在运行的进程，实时查看 CPU、内存与显存占用及占比；" +
				"点击任一软件可展开各 PID 明细与资源占比饼图。" +
				"CPU 走 GetProcessTimes 差值，内存取工作集，显存复用 WDDM 性能计数器。" +
				"只在打开本页面时采样，离开即停止；全程只读，不提供结束进程操作。",
		},
	}
}
