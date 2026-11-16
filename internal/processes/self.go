package processes

// 工作台自身（含 WebView2 子进程）的占用汇总。
//
// 设计取舍：
//   - Wails 的界面渲染跑在 msedgewebview2.exe 子进程里，只统计主进程 PID 会得到
//     「显存 0、CPU 很低」的假读数，所以口径定为整棵进程树；
//   - 快照按映像名聚合成软件行，同一棵树里的进程会散落在不同的 AppRow
//     （Baili-work 与 msedgewebview2），因此先把明细摊平，再按 ParentPID 建邻接表；
//   - 纯函数，不碰系统 API：仪表盘只读快照，便于单测与降级。

// TreeUsage 一棵进程树的合并占用。
type TreeUsage struct {
	// Found rootPID 是否出现在本次快照里；false 时其余字段全为 0，
	// 调用方应据此显示「—」而不是 0。
	Found bool `json:"found"`
	// PID 树根进程的 PID。
	PID int `json:"pid"`
	// ProcessCount 树内进程数（含根进程）。
	ProcessCount int `json:"processCount"`
	// ThreadCount 树内线程总数。
	ThreadCount int `json:"threadCount"`
	// CPUPercent 各进程 CPU 使用率之和，封顶 100（与软件行同口径）。
	CPUPercent float64 `json:"cpuPercent"`
	// MemoryBytes 工作集之和，PrivateBytes 私有提交之和。
	MemoryBytes  uint64 `json:"memoryBytes"`
	PrivateBytes uint64 `json:"privateBytes"`
	// DedicatedUsedBytes / SharedUsedBytes 显存占用之和，GPUPercent 使用率之和（封顶 100）。
	DedicatedUsedBytes uint64  `json:"dedicatedUsedBytes"`
	SharedUsedBytes    uint64  `json:"sharedUsedBytes"`
	GPUPercent         float64 `json:"gpuPercent"`
}

// TreeUsageOf 汇总 rootPID 及其全部后代进程的占用。
//
// 广度优先遍历：先摊平所有 AppRow 的明细，再按 ParentPID 建立子进程表，
// 用 seen 集合挡住 PID 复用或异常父子关系造成的环，保证不会遍历不返回。
func TreeUsageOf(snap Snapshot, rootPID int) TreeUsage {
	out := TreeUsage{PID: rootPID}
	if rootPID <= 0 {
		return out
	}

	details := make(map[int]ProcessDetail, len(snap.Apps))
	for _, app := range snap.Apps {
		for _, p := range app.Processes {
			details[p.PID] = p
		}
	}
	root, ok := details[rootPID]
	if !ok {
		return out
	}

	children := make(map[int][]int, len(details))
	for pid, p := range details {
		if p.ParentPID <= 0 || p.ParentPID == pid {
			continue // 父 PID 缺失或自指：不参与建树，避免把自己挂到自己下面
		}
		children[p.ParentPID] = append(children[p.ParentPID], pid)
	}

	out.Found = true
	seen := map[int]bool{rootPID: true}
	queue := []ProcessDetail{root}
	for len(queue) > 0 {
		p := queue[0]
		queue = queue[1:]

		out.ProcessCount++
		out.ThreadCount += p.ThreadCount
		out.CPUPercent += p.CPUPercent
		out.MemoryBytes += p.MemoryBytes
		out.PrivateBytes += p.PrivateBytes
		out.DedicatedUsedBytes += p.DedicatedUsedBytes
		out.SharedUsedBytes += p.SharedUsedBytes
		out.GPUPercent += p.GPUPercent

		for _, pid := range children[p.PID] {
			if seen[pid] {
				continue
			}
			seen[pid] = true
			queue = append(queue, details[pid])
		}
	}

	out.CPUPercent = round1(clamp100(out.CPUPercent))
	out.GPUPercent = round1(clamp100(out.GPUPercent))
	return out
}
