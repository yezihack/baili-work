// Package ports 采集本机处于监听状态的网络端口。
//
// 设计取舍：
//   - 数据来源为 Windows 原生 API（iphlpapi.dll 的 GetExtendedTcpTable /
//     GetExtendedUdpTable），直接得到结构化结果，不解析 netstat 文本。
//     原因：中文 Windows 控制台输出为 GB2312 编码，走 exec 读 stdout 会引入
//     编码转换与文本格式双重脆弱性。
//   - TCP 使用 TCP_TABLE_OWNER_PID_LISTENER 表类，系统只返回监听态，
//     天然匹配「只看监听端口」的需求，无需自行过滤状态。
//   - 模块只读，不含任何结束进程、关闭端口之类的写操作。
//
// 平台支持：Windows 为完整实现，其他平台返回空列表并附带说明。
package ports

import (
	"net"
	"sort"
	"strconv"
	"strings"
)

// 视图键与分组标识。
const (
	// GroupID 本模块挂载的分组 ID。
	GroupID = "group.tools"
	// ViewPorts 端口查看页面的视图键。
	ViewPorts = "system-ports"
)

// 协议与地址族取值。
const (
	ProtoTCP = "TCP"
	ProtoUDP = "UDP"

	FamilyV4 = "IPv4"
	FamilyV6 = "IPv6"
)

// 监听地址的暴露范围。
const (
	// ScopeAll 绑定 0.0.0.0 / ::，局域网内任意主机均可访问。
	ScopeAll = "all"
	// ScopeLoopback 绑定回环地址，只有本机能访问。
	ScopeLoopback = "loopback"
	// ScopeInterface 绑定某个具体网卡地址。
	ScopeInterface = "interface"
)

// scopeLabels 暴露范围的中文说明。
var scopeLabels = map[string]string{
	ScopeAll:       "对外暴露",
	ScopeLoopback:  "仅本机",
	ScopeInterface: "指定网卡",
}

// ScopeLabel 返回暴露范围的中文说明。
func ScopeLabel(scope string) string {
	if s, ok := scopeLabels[scope]; ok {
		return s
	}
	return scope
}

// Entry 一条监听端口记录。
//
// 同一端口在 IPv4 与 IPv6、或多个网卡地址上会各占一条，
// 这样「绑定在 0.0.0.0」与「只绑定在某个内网地址」的区别才不会被抹掉。
type Entry struct {
	// Protocol 协议，TCP / UDP。
	Protocol string `json:"protocol"`
	// Family 地址族，IPv4 / IPv6。
	Family string `json:"family"`
	// Address 监听地址，如 0.0.0.0、127.0.0.1、::。
	Address string `json:"address"`
	// Port 监听端口号。
	Port int `json:"port"`
	// Local 地址与端口的拼接形式，便于展示与复制。
	Local string `json:"local"`
	// Scope 暴露范围：all / loopback / interface。
	Scope string `json:"scope"`
	// ScopeLabel 暴露范围的中文说明。
	ScopeLabel string `json:"scopeLabel"`
	// PID 占用该端口的进程 ID。
	PID int `json:"pid"`
	// Process 进程名，如 svchost.exe。系统内核进程可能为空。
	Process string `json:"process"`
	// Path 进程可执行文件完整路径。取不到时为空。
	Path string `json:"path"`
	// Restricted 为真表示进程路径因权限或进程性质（如 System）无法获取。
	Restricted bool `json:"restricted"`
}

// Summary 本次采集的汇总信息。
type Summary struct {
	// Total 记录总数。
	Total int `json:"total"`
	// TCP 记录数。
	TCP int `json:"tcp"`
	// UDP 记录数。
	UDP int `json:"udp"`
	// Exposed 绑定在 0.0.0.0 / :: 上、对局域网开放的数量。
	Exposed int `json:"exposed"`
	// LoopbackOnly 仅绑定回环地址的数量。
	LoopbackOnly int `json:"loopbackOnly"`
	// Restricted 进程路径不可得的记录数。
	Restricted int `json:"restricted"`
	// ScannedAt 采集时刻，RFC3339 格式。
	ScannedAt string `json:"scannedAt"`
	// ElapsedMS 采集耗时（毫秒）。
	ElapsedMS int64 `json:"elapsedMs"`
	// Message 非致命提示，例如平台不支持时的说明。
	Message string `json:"message"`
}

// Snapshot 一次采集的完整结果。
type Snapshot struct {
	Entries []Entry `json:"entries"`
	Summary Summary `json:"summary"`
}

// Service 提供端口列表查询能力。
//
// 每次调用都实时采集：端口状态变化频繁，缓存会带来过期数据。
type Service struct{}

// New 创建端口服务。
func New() *Service {
	return &Service{}
}

// List 采集当前所有监听端口。
//
// 失败只在完全无法取到任何数据时返回错误；单个进程信息缺失属于正常情况，
// 会以 Restricted 标记体现，不影响整体结果。
func (s *Service) List() (Snapshot, error) {
	entries, summary, err := collect()
	if err != nil && len(entries) == 0 {
		return Snapshot{Summary: summary}, err
	}
	normalize(entries)
	summarize(entries, &summary)
	return Snapshot{Entries: entries, Summary: summary}, nil
}

// normalize 补齐派生字段并排序。
//
// 排序规则：端口升序 → 协议 → 地址族。前端默认沿用此顺序，
// 同端口的 IPv4/IPv6 与多网卡记录会自然相邻，便于成组阅读。
func normalize(entries []Entry) {
	for i := range entries {
		e := &entries[i]
		e.Local = net.JoinHostPort(e.Address, strconv.Itoa(e.Port))
		e.Scope = classify(e.Address)
		e.ScopeLabel = ScopeLabel(e.Scope)
		e.Restricted = e.Path == ""
	}
	sort.SliceStable(entries, func(i, j int) bool {
		a, b := entries[i], entries[j]
		if a.Port != b.Port {
			return a.Port < b.Port
		}
		if a.Protocol != b.Protocol {
			return a.Protocol < b.Protocol
		}
		if a.Family != b.Family {
			return a.Family < b.Family
		}
		return a.Address < b.Address
	})
}

// summarize 重新统计汇总数据。
//
// 统计放在 normalize 之后，保证 Scope 已就绪。
func summarize(entries []Entry, s *Summary) {
	s.Total = len(entries)
	s.TCP, s.UDP, s.Exposed, s.LoopbackOnly, s.Restricted = 0, 0, 0, 0, 0
	for _, e := range entries {
		switch e.Protocol {
		case ProtoTCP:
			s.TCP++
		case ProtoUDP:
			s.UDP++
		}
		switch e.Scope {
		case ScopeAll:
			s.Exposed++
		case ScopeLoopback:
			s.LoopbackOnly++
		}
		if e.Restricted {
			s.Restricted++
		}
	}
}

// classify 判定监听地址的暴露范围。
//
// 通配地址意味着任何来源都能连上，是「端口对外开放」的判定依据；
// 回环地址只有本机可达；其余为绑定到具体网卡的地址。
func classify(addr string) string {
	// 链路本地地址可能带 %scopeId 后缀，判定前先剥掉。
	if i := strings.IndexByte(addr, '%'); i >= 0 {
		addr = addr[:i]
	}
	ip := net.ParseIP(addr)
	if ip == nil {
		return ScopeInterface
	}
	if ip.IsUnspecified() {
		return ScopeAll
	}
	if ip.IsLoopback() {
		return ScopeLoopback
	}
	return ScopeInterface
}
