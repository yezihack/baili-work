package gpu

import "github.com/yezihack/baili-work/internal/navigation"

// Nodes 返回本模块要挂载到导航树上的节点。
//
// 与 ports 模块不同：ports 持有「系统工具」这个分组本身，
// 本模块只是往这个分组里追加页面，所以由 cli.go 以
// navSvc.Mount(GroupID, ...) 挂载，parentID 必须传 group.tools。
func Nodes() []*navigation.Node {
	return []*navigation.Node{
		{
			ID:      "page.tool.gpu",
			Label:   "GPU 监控",
			Icon:    "Cpu",
			Kind:    navigation.KindPage,
			ViewKey: ViewGPU,
			Description: "实时查看显卡使用率、专用/共享显存、功耗、温度曲线，" +
				"并列出占用 GPU 的进程（进程名 / PID / 使用率 / 显存）。" +
				"进程行上的「监控」可按 PID 后台采样，用仪表盘与折线跟踪该进程的 " +
				"GPU 使用率、显存、CPU、内存，以及整卡的功耗 / 温度 / 风扇。" +
				"使用率与显存走 Windows WDDM 性能计数器，温度功耗风扇取 nvidia-smi。" +
				"只在打开本页面时采样，离开即停止。",
		},
	}
}
