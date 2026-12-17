package ports

import "github.com/yezihack/baili-work/internal/navigation"

// Nodes 返回本模块要挂载到导航树上的节点。
//
// 按项目约定：模块自带 Nodes()，由 cli.go 通过 navSvc.Mount 挂载，
// 不需要改动 internal/navigation/defaults.go。
func Nodes() []*navigation.Node {
	return []*navigation.Node{
		{
			ID:          GroupID,
			Label:       "系统工具",
			Icon:        "Tools",
			Kind:        navigation.KindGroup,
			Description: "本机系统状态查看工具：监听端口、GPU 监控、进程资源与实时流量监听。",
			Children: []*navigation.Node{
				{
					ID:      "page.tool.ports",
					Label:   "端口查看",
					Icon:    "Connection",
					Kind:    navigation.KindPage,
					ViewKey: ViewPorts,
					Description: "列出本机所有处于监听状态的 TCP/UDP 端口，含占用进程与可执行文件路径。" +
						"标出绑定在 0.0.0.0 上的对外暴露端口。只读查看，不提供结束进程等写操作。",
				},
			},
		},
	}
}
