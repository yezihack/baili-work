package processes

// 「结束软件」是本模块唯一的写操作。
//
// 设计取舍：
//   - 前端只传软件 key（映像名小写），PID 一律由后端重新枚举得到。前端快照
//     有 2 秒延迟，期间 PID 可能已被复用，信任前端传来的 PID 会误杀无关程序。
//   - 终止范围是「该软件下全部同名 PID + 它们派生出的子进程树」：先从同名
//     PID 出发沿 ParentPID 向下收集，再按深度倒序终止（先子后父，避免父进程
//     在退出前重新拉起子进程）。绝不向上追杀父进程——它常常是 explorer.exe
//     或 svchost.exe，杀掉会让桌面消失甚至系统崩溃。
//   - 系统关键进程与工作台自身一律跳过；终止前再校验一次映像名，挡住 PID
//     复用的最后一公里。前端的禁用只是提示，后端校验才是边界。
//   - 不解析 taskkill 的中英文输出，直接用 Win32 API，避免弹控制台窗口和
//     本地化文本匹配问题（见 terminate_windows.go）。

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// 终止结果的状态取值。
const (
	// TerminateKilled 已成功终止。
	TerminateKilled = "killed"
	// TerminateSkipped 按保护规则跳过，或发现 PID 已被复用。
	TerminateSkipped = "skipped"
	// TerminateFailed 终止失败（权限不足、句柄无效等）。
	TerminateFailed = "failed"
	// TerminateGone 执行时进程已不存在，语义上等同「已关闭」，不计入失败。
	TerminateGone = "gone"
)

// TerminateItem 单个 PID 的终止结果。
type TerminateItem struct {
	PID       int    `json:"pid"`
	Name      string `json:"name"`
	ParentPID int    `json:"parentPid"`
	// Depth 距离软件主进程的层数：0 是同名主进程，>0 是派生出的子进程。
	Depth   int    `json:"depth"`
	Status  string `json:"status"`
	Message string `json:"message"`
}

// TerminateResult 一次「结束软件」的完整结果。
//
// 与 KillGpuProcess 的约定一致：不抛 error，失败原因放在 Message / Items 里，
// 前端可直接按数量与文案给出反馈。
type TerminateResult struct {
	Key  string `json:"key"`
	Name string `json:"name"`
	// Requested 本次纳入终止范围的 PID 总数（含被保护而跳过的）。
	Requested int `json:"requested"`
	Killed    int `json:"killed"`
	Skipped   int `json:"skipped"`
	Failed    int `json:"failed"`
	// Gone 执行时已退出的进程数，不计入成功或失败。
	Gone    int             `json:"gone"`
	Items   []TerminateItem `json:"items"`
	Message string          `json:"message"`
}

// protectedProcesses 禁止结束的系统关键进程（键为小写映像名）。
//
// 名单刻意保守：宁可让用户少一个可点的按钮，也不能让他一次误触就搞崩桌面。
// 工作台自身不写死在这里，运行时按 os.Getpid() / os.Executable() 精确判断，
// 因为 dev 构建的可执行文件名与正式版不同。
var protectedProcesses = map[string]string{
	"system":                      "系统内核进程",
	"system idle process":         "系统空闲进程",
	"registry":                    "系统注册表进程",
	"memory compression":          "系统内存压缩进程",
	"smss.exe":                    "Windows 会话管理器",
	"csrss.exe":                   "Windows 客户端/服务器运行时",
	"wininit.exe":                 "Windows 启动进程",
	"winlogon.exe":                "Windows 登录进程",
	"services.exe":                "服务控制管理器",
	"lsass.exe":                   "本地安全授权进程",
	"lsm.exe":                     "本地会话管理器",
	"svchost.exe":                 "系统服务宿主进程",
	"fontdrvhost.exe":             "系统字体驱动宿主",
	"dwm.exe":                     "桌面窗口管理器",
	"explorer.exe":                "Windows 资源管理器（桌面外壳）",
	"sihost.exe":                  "Shell 基础结构宿主",
	"shellexperiencehost.exe":     "系统 Shell 体验宿主",
	"startmenuexperiencehost.exe": "开始菜单宿主",
	"searchhost.exe":              "系统搜索宿主",
	"applicationframehost.exe":    "系统应用框架宿主",
	"taskhostw.exe":               "系统任务宿主",
	"audiodg.exe":                 "Windows 音频设备图形隔离",
	"msmpeng.exe":                 "Windows Defender 防病毒（受系统保护）",
	"nissrv.exe":                  "Windows Defender 网络检查服务",
	"securityhealthservice.exe":   "Windows 安全中心服务",
}

// selfExecutableName 当前进程的可执行文件名（小写），用于禁止结束工作台自身。
// 包初始化时取一次，避免热路径里反复调用 os.Executable()。
var selfExecutableName = func() string {
	p, err := os.Executable()
	if err != nil {
		return ""
	}
	return strings.ToLower(filepath.Base(p))
}()

// guardReason 返回「不允许结束」的理由，空串表示允许。
//
// name 是映像名；pid <= 0 表示只做行级按名判断。selfPID / selfName 由调用方
// 注入，便于单测里伪造工作台自身而不必真的去杀进程。
func guardReason(name string, pid int, selfPID int, selfName string) string {
	if pid > 0 {
		if pid == selfPID {
			return "不能结束工作台自身进程"
		}
		if pid <= 4 {
			return "系统关键进程，已拒绝结束"
		}
	}
	n := strings.ToLower(strings.TrimSpace(name))
	if n == "" {
		return ""
	}
	if selfName != "" && n == selfName {
		return "不能结束工作台自身进程"
	}
	if reason, ok := protectedProcesses[n]; ok {
		return "系统关键进程（" + reason + "），已拒绝结束"
	}
	return ""
}

// applyGuard 给快照里的每个软件行补上禁止结束的理由。
//
// 前端据此禁用按钮；后端 TerminateApp 会再次逐个校验，不依赖前端是否守规矩。
func applyGuard(apps []AppRow) {
	selfPID := os.Getpid()
	for i := range apps {
		row := &apps[i]
		if reason := guardReason(row.Executable, 0, selfPID, selfExecutableName); reason != "" {
			row.ProtectedReason = reason
			continue
		}
		for _, p := range row.Processes {
			if reason := guardReason(p.Name, p.PID, selfPID, selfExecutableName); reason != "" {
				row.ProtectedReason = reason
				break
			}
		}
	}
}

// terminateTarget 一个待终止的进程，depth 用于决定终止顺序。
type terminateTarget struct {
	PID       int
	Name      string
	ParentPID int
	StartedAt string
	Depth     int
}

// collectProcessTree 从一次实时进程采样里，挑出某软件的全部同名 PID 及其子进程树。
//
// 纯函数，便于单测。返回值按「深度降序、PID 升序」排列，调用方直接顺序终止即可。
// 第二个返回值是软件展示名，找不到该软件时返回空串。
//
// ParentPID 是进程创建时的父 PID，父进程退出后这个号码可能被系统复用给完全
// 无关的进程。因此额外要求子进程的启动时间不早于父进程，挡掉这类张冠李戴；
// 两者都读不到启动时间（受限进程）时放宽，由后续的保护名单与映像名校验兜底。
func collectProcessTree(samples []Sample, key string) ([]terminateTarget, string) {
	key = strings.ToLower(strings.TrimSpace(key))
	if key == "" {
		return nil, ""
	}

	children := make(map[int][]Sample, len(samples))
	var roots []Sample
	name := ""
	for _, s := range samples {
		if s.ParentPID > 0 && s.ParentPID != s.PID {
			children[s.ParentPID] = append(children[s.ParentPID], s)
		}
		if strings.ToLower(strings.TrimSpace(s.Name)) == key {
			roots = append(roots, s)
			if name == "" {
				name = displayName(s.Name)
			}
		}
	}
	if len(roots) == 0 {
		return nil, ""
	}

	// BFS 向下收集；visited 同时挡住 ParentPID 造成的环与重复引用。
	visited := make(map[int]bool, len(samples))
	type node struct {
		s     Sample
		depth int
	}
	queue := make([]node, 0, len(samples))
	for _, r := range roots {
		if visited[r.PID] {
			continue
		}
		visited[r.PID] = true
		queue = append(queue, node{s: r, depth: 0})
	}

	out := make([]terminateTarget, 0, len(queue))
	for i := 0; i < len(queue); i++ {
		cur := queue[i]
		out = append(out, terminateTarget{
			PID:       cur.s.PID,
			Name:      cur.s.Name,
			ParentPID: cur.s.ParentPID,
			StartedAt: cur.s.StartedAt,
			Depth:     cur.depth,
		})
		for _, c := range children[cur.s.PID] {
			if visited[c.PID] || !startedNoEarlier(c, cur.s) {
				continue
			}
			visited[c.PID] = true
			queue = append(queue, node{s: c, depth: cur.depth + 1})
		}
	}

	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Depth != out[j].Depth {
			return out[i].Depth > out[j].Depth
		}
		return out[i].PID < out[j].PID
	})
	return out, name
}

// startedNoEarlier 子进程的启动时间不得早于父进程；数据缺失时放宽。
// StartedAt 是 "2006-01-02 15:04:05" 定长格式，可直接按字典序比较。
func startedNoEarlier(child, parent Sample) bool {
	if child.StartedAt == "" || parent.StartedAt == "" {
		return true
	}
	return child.StartedAt >= parent.StartedAt
}

// TerminateApp 结束某软件下的全部同名进程及其子进程树。
//
// 每次调用都重新枚举进程，不使用 Snapshot 的 900ms 缓存，避免拿旧 PID 动手；
// 返回结果而非 error，单个进程失败不影响其余进程。
func (s *Service) TerminateApp(key string) TerminateResult {
	res := TerminateResult{Key: key, Items: []TerminateItem{}}

	s.mu.Lock()
	if s.c == nil {
		msg := "进程采集不可用，无法结束软件"
		if s.initErr != nil {
			msg = s.initErr.Error()
		}
		s.mu.Unlock()
		res.Message = msg
		return res
	}
	samples, err := s.c.Samples()
	s.mu.Unlock()
	if err != nil {
		res.Message = "重新枚举进程失败：" + err.Error()
		return res
	}

	targets, name := collectProcessTree(samples, key)
	res.Name = name
	if len(targets) == 0 {
		res.Message = fmt.Sprintf("未找到软件「%s」的运行进程，可能已退出", key)
		return res
	}
	res.Requested = len(targets)

	selfPID := os.Getpid()
	for _, t := range targets {
		item := TerminateItem{
			PID: t.PID, Name: t.Name, ParentPID: t.ParentPID, Depth: t.Depth,
		}
		if reason := guardReason(t.Name, t.PID, selfPID, selfExecutableName); reason != "" {
			item.Status, item.Message = TerminateSkipped, reason
		} else {
			item.Status, item.Message = terminateOne(t.PID, t.Name)
		}
		switch item.Status {
		case TerminateKilled:
			res.Killed++
		case TerminateSkipped:
			res.Skipped++
		case TerminateGone:
			res.Gone++
		default:
			res.Failed++
		}
		res.Items = append(res.Items, item)
	}

	res.Message = fmt.Sprintf("共 %d 个进程：成功 %d", res.Requested, res.Killed)
	if res.Skipped > 0 {
		res.Message += fmt.Sprintf("，按保护规则跳过 %d", res.Skipped)
	}
	if res.Failed > 0 {
		res.Message += fmt.Sprintf("，失败 %d", res.Failed)
	}
	if res.Gone > 0 {
		res.Message += fmt.Sprintf("，已退出 %d", res.Gone)
	}

	// 让下一次 Snapshot 强制重采：不能让 900ms 节流把刚杀掉的进程又显示回来。
	s.invalidateAfterTerminate(targets)
	return res
}

// invalidateAfterTerminate 清掉快照缓存与被杀进程的 CPU 差值基线。
func (s *Service) invalidateAfterTerminate(targets []terminateTarget) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.hasLast = false
	s.lastAt = time.Time{}
	for _, t := range targets {
		delete(s.prev, t.PID)
	}
}
