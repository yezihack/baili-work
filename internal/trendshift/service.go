// Package trendshift 提供 TrendShift 榜单数据的读取与展示能力。
//
// 数据链路（P5 清理后，工作台库是唯一数据源）：
//
//	采集           → internal/collector 抓 trendshift.io，写入工作台库的 snapshots
//	中文解读       → internal/ai 生成，存工作台库的 repo_profiles（repo 为主键，
//	               与仓库名同一行），经 LEFT JOIN 带入榜单
//	读取 + 展示    → internal/trendshift/trendstore_read.go SQL 直查，重建内存模型，
//	               再经 app 层暴露给前端
//
// 不再有任何 JSON 快照文件：读兜底、采集后导出、无库时的降级采集均已移除。
// 工作台库为纯 Go 的 SQLite（modernc.org/sqlite，无 CGO），与工作台库 baili-work.db
// 共用同一个连接；连接不可用（未打开）时所有读取都返回明确错误。
package trendshift

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/yezihack/baili-work/internal/collector"
	"github.com/yezihack/baili-work/internal/trendstore"
)

// ---------------------------------------------------------------------------
// API 契约：字段与早期 Python 侧 build_payload 的 JSON 一致，现作为
// app → 前端的传输结构；工作台库读层重建内存模型时也产出同构结构。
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

	// 描述：Description 为英文原文，另外两个是中文解读。
	// 中文解读只在工作台库的 repo_profiles 持久化；omitempty 让导出的公开快照
	// 不带这两列（导出时会先把值清空），避免再产生一份文件副本。
	Description     string   `json:"description"`
	DescriptionZh   string   `json:"description_zh,omitempty"`
	ProblemSolvedZh string   `json:"problem_solved_zh,omitempty"`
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

// Service 榜单数据读取服务。启动时从工作台库重建一次内存模型，
// 界面通过 Refresh 主动触发重载（采集入库后）。
type Service struct {
	// trendDB 工作台库（SQLite）连接，唯一数据源；由 cli 启动时注入（工作台库的共享连接）。
	// 未注入或连接不可用时所有读取都返回明确错误，不再有任何文件兜底。
	trendDB *sql.DB

	// fetcher 采集函数，默认为真实网络采集。
	// 抽出成字段是为了让单测能注入假采集器（不依赖网络）。
	fetcher func(ctx context.Context, onProgress func(src string, count int, err error)) []collector.SourceResult

	mu   sync.RWMutex
	snap *Snapshot
	byID map[string]*Board // source -> board
	load error             // 最近一次加载错误，供前端提示
}

// New 创建服务并从工作台库加载数据。
//
// db 为工作台库的共享连接（也可传入独立连接或内存库用于测试）。
// 连接为 nil 时不做 panic，而是把错误记入 Err()，由调用方在界面上提示。
func New(db *sql.DB) *Service {
	s := &Service{
		trendDB: db,
		byID:    map[string]*Board{},
	}
	_ = s.loadOnce()
	return s
}

// ---------------------------------------------------------------------------
// 中文解读读取（唯一来源：工作台库 repo_profiles）
// ---------------------------------------------------------------------------

// ZhInterp 单个仓库的中文解读，来自 repo_profiles 的 description_zh /
// problem_solved_zh 两列（与 repo 同一行）。
type ZhInterp struct {
	DescriptionZh   string `json:"description_zh"`
	ProblemSolvedZh string `json:"problem_solved_zh"`
}

// Interpretation 返回某仓库已生成的中文解读，供「收藏」等榜单之外的视图复用。
//
// repo_profiles 是唯一真相源；工作台库不可用或查询失败时返回 ok=false，
// 由调用方保留自己的原有值。绝不回退到任何 JSON 文件。
func (s *Service) Interpretation(repo string) (ZhInterp, bool) {
	return s.profileZH(strings.TrimSpace(repo))
}

// profileZH 直查 repo_profiles，不持有 s.mu —— Detail() 在持读锁时也要复用它，
// 嵌套取读锁在「有写锁等待」时会死锁，所以这里刻意不加锁。
func (s *Service) profileZH(repo string) (ZhInterp, bool) {
	if repo == "" {
		return ZhInterp{}, false
	}
	conn := s.trendDBConn()
	if conn == nil {
		return ZhInterp{}, false
	}
	desc, problem, ok, err := trendstore.GetProfileZH(conn, repo)
	if err != nil || !ok {
		return ZhInterp{}, false
	}
	return ZhInterp{DescriptionZh: desc, ProblemSolvedZh: problem}, true
}

func (s *Service) loadOnce() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.loadLocked()
}

// loadLocked 只从工作台库重建内存模型。任何失败都不做降级——
// 没有数据库就没有榜单数据，静默展示过期数据比明确报错更危险。
func (s *Service) loadLocked() error {
	fail := func(err error) error {
		s.load = err
		s.snap = nil
		s.byID = map[string]*Board{}
		return s.load
	}

	conn := s.trendDBConn()
	if conn == nil {
		return fail(fmt.Errorf("工作台库未连接：应用启动时未能打开工作台库，请检查数据目录是否可写"))
	}
	snap, err := s.loadFromTrendStore()
	if err != nil {
		return fail(fmt.Errorf("从工作台库加载榜单失败: %w", err))
	}
	if snap == nil || len(snap.Boards) == 0 {
		return fail(fmt.Errorf("工作台库已连接但暂无数据，请先点「更新数据」采集一次"))
	}
	s.applySnapshot(snap)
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
// 内存快照（工作台库重建）和历史日期直查（queryBoard）两条路径都会产出 Item，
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

// Refresh 从工作台库重新加载榜单数据。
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

// Update 重新采集榜单数据并写入工作台库，然后重新加载。
//
// 该方法阻塞直到采集结束（或 ctx 超时），调用方应传入带超时的 context。
// 等价于 UpdateWithProgress(ctx, nil)。
func (s *Service) Update(ctx context.Context) UpdateResult {
	return s.UpdateWithProgress(ctx, nil)
}

// UpdateWithProgress 同 Update，但每完成一榜回调一次 onLine，
// 供前端展示实时进度日志（onLine 为 nil 时行为与 Update 完全一致）。
//
// 流程：Go 抓取六个榜 → 写入工作台库 → 从库里重新加载内存模型。
// 没有工作台库连接时直接返回失败，不做任何降级，也不再导出 JSON 快照。
//
// 成功与失败是互斥的：任何一榜采集失败或写入失败，Success 均为 false 且 Error 非空，
// 前端据此显示告警而非「采集成功」。已成功入库的榜不回滚（数据本身是有效的）。
func (s *Service) UpdateWithProgress(ctx context.Context, onLine func(string)) UpdateResult {
	res := UpdateResult{}

	if s.trendDBConn() == nil {
		res.Error = "工作台库未连接，无法采集入库（应用启动时未能打开工作台库）"
		res.Meta = s.Meta()
		return res
	}

	if onLine != nil {
		onLine("开始采集 trendshift.io 榜单…")
	}
	sync, err := s.Sync(ctx, s.progressReporter(onLine))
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

	if reloadErr := s.Refresh(); reloadErr != nil {
		failures = append(failures, fmt.Sprintf("重新加载失败：%v", reloadErr))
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
	fmt.Fprintf(&sb, "共采集 %d 条，写入 %d 行", r.Total, r.Written)
	if r.ProfilesNew > 0 {
		fmt.Fprintf(&sb, "，新增仓库画像 %d 个", r.ProfilesNew)
	}
	fmt.Fprintf(&sb, "（画像库累计 %d 个）", r.ProfilesTotal)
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
		RefreshAt: time.Now().Format("2006-01-02 15:04:05"),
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
	// 其他日期走工作台库的历史直查（sqlListView 已按日期修正 is_new 语义）。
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

	// 解析查看日期。空串 = 最新一天；历史日期直接查工作台库的 snapshots 表，
	// 因为内存模型只装载了每个榜的最新一天。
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
		conn := s.trendDBConn()
		if conn == nil {
			return nil, errors.New("查看历史榜单需要工作台库连接")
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
		// 内存模型只装各榜最新一天；只在历史快照出现过的仓库（星图里很常见）
		// 会落到这里，此时改查工作台库全表，避免误报「未找到仓库」。
		fromDB, err := s.detailFromDB(repo)
		if err != nil {
			return nil, err
		}
		if fromDB != nil {
			return fromDB, nil
		}
		return nil, fmt.Errorf("未找到仓库 %q 的数据", repo)
	}
	// 缺中文解读时从 repo_profiles 补上（唯一真相源）。
	if detail.DescriptionZh == "" || detail.ProblemSolvedZh == "" {
		if c, ok := s.profileZH(detail.Repo); ok {
			if detail.DescriptionZh == "" {
				detail.DescriptionZh = c.DescriptionZh
			}
			if detail.ProblemSolvedZh == "" {
				detail.ProblemSolvedZh = c.ProblemSolvedZh
			}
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
