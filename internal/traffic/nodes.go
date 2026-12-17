package traffic

import "github.com/yezihack/baili-work/internal/navigation"

// Nodes 返回本模块要挂到「系统工具」分组下的页面节点。
//
// 分组本身由 internal/ports 创建，本模块与 gpu / processes 一样只提供子页面，
// 由 cli.go 以 navSvc.Mount(traffic.GroupID, ...) 挂载。
func Nodes() []*navigation.Node {
	return []*navigation.Node{
		{
			ID:      "page.tool.traffic",
			Label:   "流量监听",
			Icon:    "Sort",
			Kind:    navigation.KindPage,
			ViewKey: ViewTraffic,
			Description: "实时监听本机网络下载与上传速率、历史波形、各网卡流量明细与活跃 TCP 连接；" +
				"默认汇总活跃物理网卡并自动排除虚拟/VPN/回环网卡以防重复计数，也可切换监听单个网卡。",
		},
	}
}
