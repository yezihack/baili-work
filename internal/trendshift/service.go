// Package trendshift 提供 TrendShift 榜单数据的读取与展示能力。
//
// 数据链路分工（重要）：
//
//	采集           → internal/collector 抓 trendshift.io，写入 DuckDB（真相源）
//	中文解读       → internal/ai 生成，写入 DuckDB 的 repo_profiles
//	导出快照       → 本包把内存模型导出为 trendshift.snapshot.json（兼容路径）
//	读取 + 展示    → 本包经 app 层暴露给前端
//
// 读取侧有两条等价路径，产出同构的内存模型供 List/Meta/Detail 复用：
//
//	DuckDB（优先）→ internal/trendshift/duckdb_source.go，SQL 直查分析库；
//	JSON（兜底）  → 用 bytedance/sonic 解析导出的快照文件。
//
// DuckDB 绑定是 CGO 依赖，被隔离在 internal/duckdb 的 `//go:build duckdb` 之后，
// 默认构建不引入 CGO，走 JSON 兜底路径（见 internal/duckdb/duckdb_stub.go）。
package trendshift

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/bytedance/sonic"

	"workbench/internal/collector"
	"workbench/internal/duckdb"
)

// ---------------------------------------------------------------------------
// JSON 契约：与 Python 侧 run_sync.py 的 build_payload 一一对应。
// 该契约同时是 DuckDB 读层重建内存模型时的输出格式（见 duckdb_source.go）。
// ---------------------------------------------------------------------------

// Item 单个仓库在榜单上的快照条目。
type Item struct {
	Rank        int    `json:"rank"`
	Repo        string `json:"repo"`
	RepoURL     string `json:"repo_url"`
	Stars       int64  `json:"stars"`
	Forks       int64  `json:"forks"`
	StarsGained int64  `json:"stars_gained"`
	Score       int64  `json:"score"`
	Language    string `json:"language"`

	// 描述：Description 为英文原文，另外两个是中文解读
	Description     string   `json:"description"`
	DescriptionZh   string   `json:"description_zh"`
	ProblemSolvedZh string   `json:"problem_solved_zh"`
	Tags            []string `json:"tags"`
	PeriodLabel     string   `json:"period_label"`
	RepoCreatedAt   string   `json:"repo_created_at"`

	MentionPlatforms []string `json:"mention_platforms"`
	LikeCount        int      `json:"like_count"`
	BookmarkCount    int      `json:"bookmark_count"`

	// github-trending 专有字段
	BestRanking   int    `json:"best_ranking"`
	FeaturedCount int    `json:"featured_count"`
	Contributors  int    `json:"contributors"`
	LicenseName   string `json:"license_name"`

	// 历史上下文 —— 由 Python 侧预计算
	IsNew       bool   `json:"is_new"`
	TimesListed int    `json:"times_listed"`
	FirstSeenAt string `json:"first_seen_date"`
	LastSeenAt  string `json:"last_seen_date"`
	PrevRank    int    `json:"prev_rank"`
	RankChange  int    `json:"rank_change"`
	HasPrevRank bool   `json:"-"`
}

// Board 单个榜单。
type Board struct {
	Source       string `json:"source"`
	Label        string `json:"label"`
	URL          string `json:"url"`
	LatestDate   string `json:"latest_date"`
	OldestDate   string `json:"oldest_date"`
	SnapshotDays int    `json:"snapshot_days"`
	StaleDays    int    `json:"stale_days"`
	IsStale      bool   `json:"is_stale"`
	HasHistory   bool   `json:"has_history"`
	Count        int    `json:"count"`
	Items        []Item `json:"items"`
}

// Overall 全库概况。
type Overall struct {
	TotalSnapshots int            `json:"total_snapshots"`
	DistinctRepos  int            `json:"distinct_repos"`
	SnapshotDays   int            `json:"snapshot_days"`
	Profiles       int            `json:"profiles"`
	ProfilesWithZh int            `json:"profiles_with_zh"`
	BySource       map[string]any `json:"by_source"`
	LatestDate     string         `json:"latest_date"`
	OldestDate     string         `json:"oldest_date"`
	StaleDays      int            `json:"stale_days"`
	IsStale        bool           `json:"is_stale"`
	HasHistory     bool           `json:"has_history"`
}

// Snapshot 完整快照文件。
type Snapshot struct {
	SchemaVersion int      `json:"schema_version"`
	GeneratedAt   string   `json:"generated_at"`
	Overall       Overall  `json:"overall"`
	SourceOrder   []string `json:"source_order"`
	Boards        []Board  `json:"boards"`
}

// ---------------------------------------------------------------------------
// 服务
// ---------------------------------------------------------------------------

// Service 数据读取服务。快照文件只在启动时加载一次，
// 界面通过 Refresh 主动触发重载（对应文件被脚本重新生成后）。
type Service struct {
	jsonPath string
	// interpPath 中文解读缓存文件路径（与快照同目录）。
	// 由 app 内置 AI「补全解读」功能写入，独立于导出的 JSON 快照，
	// 避免与采集流程产出的快照互相覆盖。
	interpPath string

	// duckdbDB DuckDB 分析/榜单库连接（P2 新增）。为 nil 时整体回退到 JSON 快照。
	// 读取顺序：DuckDB 优先（库存在且有数据），失败/未配置时回退 JSON。
	duckdbDB *duckdb.DB

	// fetcher 采集函数，默认为真实网络采集。
	// 抽出成字段是为了让单测能注入假采集器（不依赖网络）。
	fetcher func(ctx context.Context, onProgress func(src string, count int, err error)) []collector.SourceResult

	mu      sync.RWMutex
	snap    *Snapshot
	byID    map[string]*Board // source -> board
	load    error             // 最近一次加载错误，供前端提示
	interps map[string]ZhInterp
}

// 默认快照路径，与数据库文件一样统一放在 ./data 目录下。
// 可用环境变量 TRENDSHIFT_SNAPSHOT 或配置项 trendshift.snapshotPath 覆盖。
const (
	defaultSnapshotPath = "./data/trendshift.snapshot.json"
	envSnapshotPath     = "TRENDSHIFT_SNAPSHOT"
)

// New 创建服务并尝试加载数据。文件缺失不视为致命错误——
// 界面仍能启动，只是数据为空并给出提示。
//
// duckDB 为可选的 DuckDB 连接（由 cli 按 db.duckdbPath 打开后注入）：
//   - 非 nil 且能查到数据 → 优先从 DuckDB 重建内存模型；
//   - 为 nil 或查询失败/为空 → 回退到 JSON 快照（jsonPath）。
//
// 注意：DuckDB 文件不存在时调用方应传 nil（而非打开一个空库），
// 否则空库会被误判为「已加载但无数据」，进而吞掉 JSON 回退。
func New(jsonPath string, duckDB *duckdb.DB) *Service {
	if jsonPath == "" {
		jsonPath = os.Getenv(envSnapshotPath)
	}
	if jsonPath == "" {
		jsonPath = defaultSnapshotPath
	}
	s := &Service{
		jsonPath: jsonPath,
		duckdbDB: duckDB,
		byID:     map[string]*Board{},
		interps:  map[string]ZhInterp{},
	}
	s.interpPath = filepath.Join(filepath.Dir(jsonPath), "trendshift.interpretations.json")
	s.loadInterps()
	_ = s.loadOnce()
	return s
}

// ---------------------------------------------------------------------------
// 中文解读缓存（app 内置 AI 补全，落盘到快照同目录）
// ---------------------------------------------------------------------------

// ZhInterp 单个仓库的中文解读缓存。
type ZhInterp struct {
	DescriptionZh   string `json:"description_zh"`
	ProblemSolvedZh string `json:"problem_solved_zh"`
}

// loadInterps 尝试从磁盘加载解读缓存；文件缺失/损坏都不算错误（缓存是尽力而为）。
func (s *Service) loadInterps() {
	data, err := os.ReadFile(s.interpPath)
	if err != nil {
		return
	}
	m := map[string]ZhInterp{}
	if err := sonic.Unmarshal(data, &m); err != nil {
		return
	}
	s.interps = m
}

// persistInterps 把解读缓存写回磁盘（尽力而为，失败不影响内存态）。
func (s *Service) persistInterps() {
	data, err := sonic.Marshal(s.interps)
	if err != nil {
		return
	}
	_ = os.WriteFile(s.interpPath, data, 0o644)
}

// SetInterpretation 写入一条中文解读缓存并落盘。
// 供 app 层在 AI 生成成功后调用；下次快照重载后仍可通过 Overlay 生效。
func (s *Service) SetInterpretation(repo, descZh, problemZh string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.interps[strings.TrimSpace(repo)] = ZhInterp{
		DescriptionZh:   descZh,
		ProblemSolvedZh: problemZh,
	}
	s.persistInterps()
}

// InterpPath 返回解读缓存文件路径（前端可展示）。
func (s *Service) InterpPath() string { return s.interpPath }

// Interpretation 返回某仓库已生成的中文解读，供「收藏」等榜单之外的视图复用。
//
// 查找顺序：进程内解读缓存（落盘于 trendshift.interpretations.json，JSON 回退路径也有效）
// → DuckDB 的 repo_profiles（跨进程持久化的真相源）。两处都没有时 ok=false，
// 由调用方保留自己的原有值。DuckDB 不可用或查询失败一律静默降级，绝不打断主流程。
func (s *Service) Interpretation(repo string) (ZhInterp, bool) {
	repo = strings.TrimSpace(repo)
	if repo == "" {
		return ZhInterp{}, false
	}
	s.mu.RLock()
	c := s.interps[repo]
	s.mu.RUnlock()
	if c.DescriptionZh != "" && c.ProblemSolvedZh != "" {
		return c, true
	}
	if conn := s.duckDBConn(); conn != nil {
		desc, problem, ok, err := duckdb.GetProfileZH(conn, repo)
		if err == nil && ok {
			if c.DescriptionZh == "" {
				c.DescriptionZh = desc
			}
			if c.ProblemSolvedZh == "" {
				c.ProblemSolvedZh = problem
			}
		}
	}
	return c, c.DescriptionZh != "" || c.ProblemSolvedZh != ""
}

// overlayInterp 把缓存中的中文解读补到缺失条目上（值拷贝，安全）。
func overlayInterp(items []Item, interps map[string]ZhInterp) {
	for i := range items {
		it := &items[i]
		if it.DescriptionZh != "" && it.ProblemSolvedZh != "" {
			continue
		}
		c, ok := interps[it.Repo]
		if !ok {
			continue
		}
		if it.DescriptionZh == "" {
			it.DescriptionZh = c.DescriptionZh
		}
		if it.ProblemSolvedZh == "" {
			it.ProblemSolvedZh = c.ProblemSolvedZh
		}
	}
}

// SnapshotPath 返回当前使用的快照文件路径。
func (s *Service) SnapshotPath() string { return s.jsonPath }

func (s *Service) loadOnce() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.loadLocked()
}

// loadLocked 选择数据源并加载：DuckDB 优先，失败/未配置回退 JSON 快照。
func (s *Service) loadLocked() error {
	if s.duckdbDB != nil {
		if snap, err := s.loadFromDuckDB(); err == nil && snap != nil && len(snap.Boards) > 0 {
			s.applySnapshot(snap)
			return nil
		}
		// DuckDB 不可用/为空 → 回退 JSON；此处不覆盖 s.load（由 JSON 路径负责）。
	}
	return s.loadJSONLocked()
}

// loadJSONLocked 从 JSON 快照文件加载（历史默认路径，作为 DuckDB 的兜底）。
func (s *Service) loadJSONLocked() error {
	data, err := os.ReadFile(s.jsonPath)
	if err != nil {
		s.load = fmt.Errorf("读取快照文件失败: %w", err)
		s.snap = nil
		s.byID = map[string]*Board{}
		return s.load
	}

	var snap Snapshot
	// bytedance/sonic：SIMD 加速的 JSON 解析，性能优于标准库
	if err := sonic.Unmarshal(data, &snap); err != nil {
		s.load = fmt.Errorf("解析快照 JSON 失败: %w", err)
		s.snap = nil
		s.byID = map[string]*Board{}
		return s.load
	}

	s.applySnapshot(&snap)
	return nil
}

// applySnapshot 把已解析/重建的 Snapshot 落到内存索引，并做字段规整。
func (s *Service) applySnapshot(snap *Snapshot) {
	s.byID = make(map[string]*Board, len(snap.Boards))
	for i := range snap.Boards {
		b := &snap.Boards[i]
		if b.Items == nil {
			b.Items = []Item{}
		}
		normalizeItems(b.Items)
		s.byID[b.Source] = b
	}
	s.snap = snap
	s.load = nil
}

// normalizeItems 规整条目的派生字段。
//
// 内存快照（JSON / DuckDB 重建）和历史日期直查（queryBoard）两条路径都会产出 Item，
// 必须走同一套规整，否则查历史日会出现 repo_url 为空、times_listed=0、
// has_prev_rank 缺失等与「最新一天」表现不一致的问题。
func normalizeItems(items []Item) {
	for j := range items {
		it := &items[j]
		if it.RepoURL == "" && it.Repo != "" {
			it.RepoURL = "https://github.com/" + it.Repo
		}
		if it.TimesListed == 0 {
			it.TimesListed = 1
		}
		it.HasPrevRank = it.PrevRank > 0
	}
}

// Refresh 重新加载快照文件。
func (s *Service) Refresh() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.loadLocked()
}

// UpdateResult 一次「更新数据」的结果。
type UpdateResult struct {
	// Success 采集是否成功执行
	Success bool `json:"success"`
	// Output 采集过程的可读摘要（各榜条数、入库统计）
	Output string `json:"output"`
	// Error 若失败，记录错误信息
	Error string `json:"error"`
	// Meta 更新后重新加载的元信息
	Meta Meta `json:"meta"`
}

// Update 重新采集榜单数据并写入 DuckDB，然后重新加载。
//
// 该方法阻塞直到采集结束（或 ctx 超时），调用方应传入带超时的 context。
// 等价于 UpdateWithProgress(ctx, nil)。
func (s *Service) Update(ctx context.Context) UpdateResult {
	return s.UpdateWithProgress(ctx, nil)
}

// UpdateWithProgress 同 Update，但每完成一榜回调一次 onLine，
// 供前端展示实时进度日志（onLine 为 nil 时行为与 Update 完全一致）。
//
// 流程：Go 抓取六个榜 → 写入 DuckDB → 重新加载内存模型 → 导出 JSON 快照。
// 最后一步是为了让「未启用 DuckDB 的构建」也能读到新数据——默认构建读的是 JSON 快照。
//
// 没有 DuckDB 连接时（默认构建无 CGO）自动降级为 JSON 模式：
// 重建内存模型并导出 JSON 快照，不写数据库。
//
// 成功与失败是互斥的：任何一榜采集失败或写入失败，Success 均为 false 且 Error 非空，
// 前端据此显示告警而非「采集成功」。已成功入库的榜不回滚（数据本身是有效的）。
func (s *Service) UpdateWithProgress(ctx context.Context, onLine func(string)) UpdateResult {
	res := UpdateResult{}

	if onLine != nil {
		onLine("开始采集 trendshift.io 榜单…")
	}

	// 有 DuckDB 走正常路径，否则降级为 JSON 模式。
	var (
		sync SyncResult
		err  error
	)
	if s.duckDBConn() != nil {
		sync, err = s.Sync(ctx, s.progressReporter(onLine))
	} else {
		if onLine != nil {
			onLine("未启用 DuckDB（CGO 未开启），本次以 JSON 快照模式更新：历史天数与名次对比仅与上一版比较，不完整。")
			onLine("提示：安装 C 工具链（gcc）后用 `wails dev -tags duckdb` 启动即可启用完整 DuckDB 能力。")
		}
		sync, err = s.SyncJSON(ctx, s.progressReporter(onLine))
	}
	res.Output = formatSyncSummary(sync)

	// 收集失败原因：单榜失败 + 整体性错误（入库失败等）。
	var failures []string
	if len(sync.Failed) > 0 {
		var parts []string
		for _, src := range collector.SourceOrder {
			if msg, ok := sync.Failed[src]; ok {
				parts = append(parts, fmt.Sprintf("%s: %v", src, msg))
			}
		}
		failures = append(failures, "部分榜单采集失败："+strings.Join(parts, "；"))
	}
	if err != nil {
		failures = append(failures, err.Error())
	}

	// DuckDB 模式需要重新加载（数据在库里）；JSON 模式的内存模型已由 SyncJSON 更新，
	// 此时再 Refresh 会从尚未更新的 JSON 文件读回旧数据，故跳过。
	if !sync.JSONFallback {
		if reloadErr := s.Refresh(); reloadErr != nil {
			failures = append(failures, fmt.Sprintf("重新加载失败：%v", reloadErr))
		}
	}

	// 导出 JSON 快照：默认构建（无 DuckDB）读的就是这个文件。
	// 导出失败不影响主流程（DuckDB 里已有数据），仅记入摘要。
	if exportErr := s.ExportJSONSnapshot(); exportErr != nil {
		res.Output += "\n注意：JSON 快照导出失败：" + exportErr.Error()
	}

	if len(failures) > 0 {
		res.Error = strings.Join(failures, "；")
		res.Meta = s.Meta()
		return res
	}

	res.Success = true
	res.Meta = s.Meta()
	return res
}

// progressReporter 把采集进度转成前端日志行。
func (s *Service) progressReporter(onLine func(string)) func(src string, count int, err error) {
	if onLine == nil {
		return nil
	}
	return func(src string, count int, err error) {
		if err != nil {
			onLine(fmt.Sprintf("  [FAIL] %-18s %v", src, err))
			return
		}
		onLine(fmt.Sprintf("  [OK]   %-18s %3d 条", src, count))
	}
}

// formatSyncSummary 把采集结果格式化为可读摘要。
func formatSyncSummary(r SyncResult) string {
	var sb strings.Builder
	fmt.Fprintf(&sb, "共采集 %d 条", r.Total)
	if r.JSONFallback {
		sb.WriteString("（JSON 快照模式，未写数据库）")
	} else {
		fmt.Fprintf(&sb, "，写入 %d 行", r.Written)
	}
	if r.ProfilesNew > 0 {
		fmt.Fprintf(&sb, "，新增仓库画像 %d 个", r.ProfilesNew)
	}
	if !r.JSONFallback {
		fmt.Fprintf(&sb, "（画像库累计 %d 个）", r.ProfilesTotal)
	}
	if len(r.Failed) > 0 {
		fmt.Fprintf(&sb, "，%d 个榜单失败", len(r.Failed))
	}
	return sb.String()
}

// Err 返回最近一次加载的错误（无错误则为 nil）。
func (s *Service) Err() error {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.load
}

// ---------------------------------------------------------------------------
// 读取接口（供 app 绑定层调用）
// ---------------------------------------------------------------------------

// Meta 服务元信息，前端顶栏展示数据时效用。
type Meta struct {
	SnapshotPath string `json:"snapshot_path"`
	GeneratedAt  string `json:"generated_at"`
	LatestDate   string `json:"latest_date"`
	OldestDate   string `json:"oldest_date"`
	SnapshotDays int    `json:"snapshot_days"`
	StaleDays    int    `json:"stale_days"`
	IsStale      bool   `json:"is_stale"`
	HasHistory   bool   `json:"has_history"`
	TotalRepos   int    `json:"total_repos"`
	TotalRows    int    `json:"total_rows"`
	ProfiledZh   int    `json:"profiled_zh"`
	LoadError    string `json:"load_error"`
	RefreshAt    string `json:"refresh_at"`
	// Boards 榜单清单，供前端渲染导航/切换器
	Boards []BoardBrief `json:"boards"`
}

// BoardBrief 榜单概要。
type BoardBrief struct {
	Source       string `json:"source"`
	Label        string `json:"label"`
	URL          string `json:"url"`
	Count        int    `json:"count"`
	LatestDate   string `json:"latest_date"`
	SnapshotDays int    `json:"snapshot_days"`
	HasHistory   bool   `json:"has_history"`
}

// Meta 返回数据元信息。
func (s *Service) Meta() Meta {
	s.mu.RLock()
	defer s.mu.RUnlock()

	m := Meta{
		SnapshotPath: s.jsonPath,
		RefreshAt:    time.Now().Format("2006-01-02 15:04:05"),
	}
	if s.load != nil {
		m.LoadError = s.load.Error()
	}
	if s.snap == nil {
		return m
	}

	snap := s.snap
	m.GeneratedAt = snap.GeneratedAt
	m.LatestDate = snap.Overall.LatestDate
	m.OldestDate = snap.Overall.OldestDate
	m.SnapshotDays = snap.Overall.SnapshotDays
	m.StaleDays = snap.Overall.StaleDays
	m.IsStale = snap.Overall.IsStale
	m.HasHistory = snap.Overall.HasHistory
	m.TotalRepos = snap.Overall.DistinctRepos
	m.TotalRows = snap.Overall.TotalSnapshots
	m.ProfiledZh = snap.Overall.ProfilesWithZh
	m.Boards = make([]BoardBrief, 0, len(snap.Boards))
	for _, b := range snap.Boards {
		m.Boards = append(m.Boards, BoardBrief{
			Source:       b.Source,
			Label:        b.Label,
			URL:          b.URL,
			Count:        len(b.Items),
			LatestDate:   b.LatestDate,
			SnapshotDays: b.SnapshotDays,
			HasHistory:   b.HasHistory,
		})
	}
	return m
}

// ListOptions 榜单查询参数。
type ListOptions struct {
	// Source 榜单标识，为空时取快照中的第一个
	Source string
	// Date 查看哪一天的快照（YYYY-MM-DD）。为空或等于该榜最新日期时看最新一天；
	// 其他日期走 DuckDB 的历史直查（sqlListView 已按日期修正 is_new 语义）。
	Date string
	// Keyword 关键字，匹配仓库名、英文描述、中文解读
	Keyword string
	// SortBy 排序字段：rank/repo/stars/stars_gained/score/language/times_listed
	SortBy string
	// Order 排序方向：asc/desc
	Order string
	// OnlyNew 仅看首次上榜
	OnlyNew bool
	// OnlyRankUp 仅看名次上升
	OnlyRankUp bool
}

// ListResult 榜单查询结果。
type ListResult struct {
	Source     string `json:"source"`
	Label      string `json:"label"`
	LatestDate string `json:"latest_date"`
	// Date 本次实际展示的快照日期（最新一天或用户选中的历史日期）
	Date string `json:"date"`
	// IsHistorical 是否正在查看历史快照（影响前端提示与「返回最新」入口）
	IsHistorical bool   `json:"is_historical"`
	SnapshotDays int    `json:"snapshot_days"`
	HasHistory   bool   `json:"has_history"`
	NewCount     int    `json:"new_count"`
	Total        int    `json:"total"`
	Items        []Item `json:"items"`
}

// List 按条件返回某个榜单的仓库列表。
func (s *Service) List(opt ListOptions) (*ListResult, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.listLocked(opt)
}

func (s *Service) listLocked(opt ListOptions) (*ListResult, error) {
	if s.snap == nil {
		if s.load != nil {
			return nil, s.load
		}
		return nil, errors.New("快照数据尚未加载")
	}

	source := opt.Source
	if source == "" && len(s.snap.SourceOrder) > 0 {
		source = s.snap.SourceOrder[0]
	}
	board, ok := s.byID[source]
	if !ok {
		return nil, fmt.Errorf("未知榜单 %q", source)
	}

	// 解析查看日期。空串 = 最新一天；历史日期直接查 DuckDB 的 snapshots 表，
	// 因为内存模型（无论来自 DuckDB 还是 JSON）只装载了每个榜的最新一天。
	viewDate := strings.TrimSpace(opt.Date)
	var (
		day          time.Time
		isHistorical bool
		sourceItems  []Item
	)
	if viewDate != "" {
		var err error
		day, err = time.Parse("2006-01-02", viewDate)
		if err != nil {
			return nil, fmt.Errorf("日期格式无效 %q（应为 YYYY-MM-DD）", viewDate)
		}
		viewDate = day.Format("2006-01-02")
		isHistorical = viewDate != board.LatestDate
	}
	if viewDate == "" {
		viewDate = board.LatestDate
	}

	if isHistorical {
		conn := s.duckDBConn()
		if conn == nil {
			return nil, errors.New("查看历史榜单需要 DuckDB（当前为 JSON 快照模式，仅保留最新一天数据）")
		}
		var err error
		sourceItems, err = s.queryBoard(conn, source, day)
		if err != nil {
			return nil, err
		}
		// 历史直查不经过 applySnapshot，这里补上同样的字段规整
		normalizeItems(sourceItems)
	} else {
		sourceItems = board.Items
	}

	items := make([]Item, 0, len(sourceItems))
	newCount := 0
	for _, it := range sourceItems {
		if it.IsNew {
			newCount++
		}
		if opt.OnlyNew && !it.IsNew {
			continue
		}
		if opt.OnlyRankUp && it.RankChange <= 0 {
			continue
		}
		if !matchKeyword(it, opt.Keyword) {
			continue
		}
		items = append(items, it)
	}

	sortItems(items, opt.SortBy, opt.Order)
	overlayInterp(items, s.interps)

	return &ListResult{
		Source:       board.Source,
		Label:        board.Label,
		LatestDate:   board.LatestDate,
		Date:         viewDate,
		IsHistorical: isHistorical,
		SnapshotDays: board.SnapshotDays,
		HasHistory:   board.HasHistory,
		NewCount:     newCount,
		Total:        len(items),
		Items:        items,
	}, nil
}

// RepoDetail 单仓库详情（含在六个榜上的全部记录）。
type RepoDetail struct {
	Repo            string   `json:"repo"`
	RepoURL         string   `json:"repo_url"`
	DescriptionZh   string   `json:"description_zh"`
	ProblemSolvedZh string   `json:"problem_solved_zh"`
	Description     string   `json:"description"`
	Language        string   `json:"language"`
	Tags            []string `json:"tags"`
	// Records 该仓库出现在各榜的记录
	Records []RepoRecord `json:"records"`
}

// RepoRecord 某仓库在某个榜单上的一条记录。
type RepoRecord struct {
	Source      string `json:"source"`
	Label       string `json:"label"`
	Rank        int    `json:"rank"`
	Stars       int64  `json:"stars"`
	StarsGained int64  `json:"stars_gained"`
	IsNew       bool   `json:"is_new"`
	TimesListed int    `json:"times_listed"`
	LastSeenAt  string `json:"last_seen_date"`
	PrevRank    int    `json:"prev_rank"`
	RankChange  int    `json:"rank_change"`
}

// Detail 返回某个仓库的跨榜详情。
func (s *Service) Detail(repo string) (*RepoDetail, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if s.snap == nil {
		if s.load != nil {
			return nil, s.load
		}
		return nil, errors.New("快照数据尚未加载")
	}
	repo = strings.TrimSpace(repo)
	if repo == "" {
		return nil, errors.New("仓库名不能为空")
	}

	var detail *RepoDetail
	for _, b := range s.snap.Boards {
		for _, it := range b.Items {
			if !strings.EqualFold(it.Repo, repo) {
				continue
			}
			if detail == nil {
				detail = &RepoDetail{
					Repo:            it.Repo,
					RepoURL:         it.RepoURL,
					DescriptionZh:   it.DescriptionZh,
					ProblemSolvedZh: it.ProblemSolvedZh,
					Description:     it.Description,
					Language:        it.Language,
					Tags:            it.Tags,
					Records:         []RepoRecord{},
				}
			}
			detail.Records = append(detail.Records, RepoRecord{
				Source:      b.Source,
				Label:       b.Label,
				Rank:        it.Rank,
				Stars:       it.Stars,
				StarsGained: it.StarsGained,
				IsNew:       it.IsNew,
				TimesListed: it.TimesListed,
				LastSeenAt:  it.LastSeenAt,
				PrevRank:    it.PrevRank,
				RankChange:  it.RankChange,
			})
		}
	}
	if detail == nil {
		return nil, fmt.Errorf("未找到仓库 %q 的数据", repo)
	}
	// 缺中文解读时用缓存补上
	if c, ok := s.interps[detail.Repo]; ok {
		if detail.DescriptionZh == "" {
			detail.DescriptionZh = c.DescriptionZh
		}
		if detail.ProblemSolvedZh == "" {
			detail.ProblemSolvedZh = c.ProblemSolvedZh
		}
	}
	sort.Slice(detail.Records, func(i, j int) bool {
		return detail.Records[i].Rank < detail.Records[j].Rank
	})
	return detail, nil
}

// ---------------------------------------------------------------------------
// 辅助
// ---------------------------------------------------------------------------

func matchKeyword(it Item, kw string) bool {
	kw = strings.TrimSpace(kw)
	if kw == "" {
		return true
	}
	kw = strings.ToLower(kw)
	haystack := []string{
		it.Repo, it.Description, it.DescriptionZh, it.ProblemSolvedZh,
		it.Language, strings.Join(it.Tags, " "),
	}
	for _, h := range haystack {
		if strings.Contains(strings.ToLower(h), kw) {
			return true
		}
	}
	return false
}

func sortItems(items []Item, sortBy, order string) {
	desc := strings.EqualFold(order, "desc")
	less := func(i, j int) bool { return items[i].Rank < items[j].Rank }

	switch sortBy {
	case "repo":
		less = func(i, j int) bool { return items[i].Repo < items[j].Repo }
	case "stars":
		less = func(i, j int) bool { return items[i].Stars < items[j].Stars }
	case "stars_gained":
		less = func(i, j int) bool { return items[i].StarsGained < items[j].StarsGained }
	case "score":
		less = func(i, j int) bool { return items[i].Score < items[j].Score }
	case "language":
		less = func(i, j int) bool { return items[i].Language < items[j].Language }
	case "times_listed":
		less = func(i, j int) bool { return items[i].TimesListed < items[j].TimesListed }
	}

	sort.SliceStable(items, func(i, j int) bool {
		if desc {
			return less(j, i)
		}
		return less(i, j)
	})
}

// ResolveSnapshotPath 供外部构造服务时复用路径解析逻辑。
func ResolveSnapshotPath(explicit string) string {
	if explicit != "" {
		return explicit
	}
	if env := os.Getenv(envSnapshotPath); env != "" {
		return env
	}
	return defaultSnapshotPath
}

// DefaultSnapshotPath 返回默认快照路径（绝对化后）。
func DefaultSnapshotPath() string {
	p := ResolveSnapshotPath("")
	if abs, err := filepath.Abs(p); err == nil {
		return abs
	}
	return p
}
