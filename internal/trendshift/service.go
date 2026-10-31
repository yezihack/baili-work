// Package trendshift 提供 TrendShift 榜单数据的读取与展示能力。
//
// 数据链路分工（重要）：
//
//	采集 + 中文解读  → 由 Agent 侧脚本完成，写入 DuckDB（真相源）
//	导出快照         → 脚本同时导出 trendshift.snapshot.json（本包消费）
//	读取 + 展示      → 本包用 bytedance/sonic 解析 JSON，经 app 层暴露给前端
//
// 本包刻意不引入数据库驱动、不做网络请求：
//   - 读 DuckDB 需要 CGO，会给 Wails 的跨平台编译带来麻烦；
//   - JSON 契约让两侧解耦，历史比对结果由 Python 侧预计算好，Go 只做搬运。
package trendshift

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/bytedance/sonic"
)

// ---------------------------------------------------------------------------
// JSON 契约：与 Python 侧 run_sync.py 的 build_payload 一一对应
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
	// 由 app 内置 AI「补全解读」功能写入，独立于 Python 侧快照，
	// 避免与 run_sync.py 的产物互相覆盖。
	interpPath string

	mu      sync.RWMutex
	snap    *Snapshot
	byID    map[string]*Board // source -> board
	load    error             // 最近一次加载错误，供前端提示
	interps map[string]ZhInterp
}

// 默认快照路径。可用环境变量 TRENDSHIFT_SNAPSHOT 覆盖。
const (
	defaultSnapshotPath = `G:\AIDevlop\agent-vibercoding\trendshift-data\out\trendshift.snapshot.json`
	envSnapshotPath     = "TRENDSHIFT_SNAPSHOT"
)

// New 创建服务并尝试加载快照。文件缺失不视为致命错误——
// 界面仍能启动，只是数据为空并给出提示。
func New(path string) *Service {
	if path == "" {
		path = os.Getenv(envSnapshotPath)
	}
	if path == "" {
		path = defaultSnapshotPath
	}
	s := &Service{jsonPath: path, byID: map[string]*Board{}, interps: map[string]ZhInterp{}}
	s.interpPath = filepath.Join(filepath.Dir(path), "trendshift.interpretations.json")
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

func (s *Service) loadLocked() error {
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

	s.byID = make(map[string]*Board, len(snap.Boards))
	for i := range snap.Boards {
		b := &snap.Boards[i]
		if b.Items == nil {
			b.Items = []Item{}
		}
		for j := range b.Items {
			it := &b.Items[j]
			if it.RepoURL == "" && it.Repo != "" {
				it.RepoURL = "https://github.com/" + it.Repo
			}
			if it.TimesListed == 0 {
				it.TimesListed = 1
			}
			it.HasPrevRank = it.PrevRank > 0
		}
		s.byID[b.Source] = b
	}
	s.snap = &snap
	s.load = nil
	return nil
}

// Refresh 重新加载快照文件。
func (s *Service) Refresh() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.loadLocked()
}

// UpdateResult 一次「更新数据」的结果。
type UpdateResult struct {
	// Success 采集脚本是否成功执行
	Success bool `json:"success"`
	// Output 采集脚本的标准输出（合并 stderr）
	Output string `json:"output"`
	// Error 若失败，记录错误信息
	Error string `json:"error"`
	// Meta 更新后重新加载的元信息
	Meta Meta `json:"meta"`
}

// DerivedScriptPath 按快照路径推导采集脚本（run_sync.py）的默认位置。
//
// 约定：脚本位于 快照目录的 ../scripts/run_sync.py。
// 例如快照为 data/out/trendshift.snapshot.json，则脚本为 data/scripts/run_sync.py。
func (s *Service) DerivedScriptPath() string {
	dir := filepath.Dir(s.jsonPath)
	return filepath.Join(dir, "..", "scripts", "run_sync.py")
}

// Update 运行采集脚本重新生成数据，并重新加载快照。
//
// pythonBin / scriptPath 均可为空：为空时分别回退到 "python" 与 DerivedScriptPath()。
// 该方法阻塞直到脚本结束（或 ctx 超时），调用方应传入带超时的 context。
// 等价于 UpdateWithProgress(ctx, pythonBin, scriptPath, nil)。
func (s *Service) Update(ctx context.Context, pythonBin, scriptPath string) UpdateResult {
	return s.UpdateWithProgress(ctx, pythonBin, scriptPath, nil)
}

// lineWriter 把子进程输出按行拆开：一边回调给前端做实时进度，
// 一边累积进 strings.Builder 供结束后展示完整日志。
type lineWriter struct {
	onLine func(string)
	all    *strings.Builder
	partial []byte
}

func (w *lineWriter) Write(p []byte) (int, error) {
	w.all.Write(p)
	w.partial = append(w.partial, p...)
	for {
		idx := bytes.IndexByte(w.partial, '\n')
		if idx < 0 {
			break
		}
		line := strings.TrimRight(string(w.partial[:idx]), "\r")
		w.partial = w.partial[idx+1:]
		if line != "" && w.onLine != nil {
			w.onLine(line)
		}
	}
	return len(p), nil
}

// UpdateWithProgress 同 Update，但脚本每输出一行就回调一次 onLine，
// 供前端展示实时进度日志（onLine 为 nil 时行为与 Update 完全一致）。
func (s *Service) UpdateWithProgress(ctx context.Context, pythonBin, scriptPath string, onLine func(string)) UpdateResult {
	res := UpdateResult{}
	if pythonBin == "" {
		pythonBin = "python"
	}
	if scriptPath == "" {
		scriptPath = s.DerivedScriptPath()
	}

	if _, err := os.Stat(scriptPath); err != nil {
		res.Error = fmt.Sprintf("采集脚本不存在：%s（请在设置中指定正确路径，或确认 trendshift-data 目录存在）", scriptPath)
		res.Meta = s.Meta()
		return res
	}

	if onLine != nil {
		onLine(fmt.Sprintf("$ %s %s", pythonBin, scriptPath))
	}
	cmd := exec.CommandContext(ctx, pythonBin, scriptPath)
	// 强制子进程以 UTF-8 输出，避免 Windows 下中文乱码
	cmd.Env = append(os.Environ(), "PYTHONUTF8=1")
	lw := &lineWriter{onLine: onLine, all: &strings.Builder{}}
	cmd.Stdout = lw
	cmd.Stderr = lw
	err := cmd.Run()
	res.Output = strings.TrimSpace(lw.all.String())
	if err != nil {
		res.Error = fmt.Sprintf("采集脚本执行失败：%v", err)
		res.Meta = s.Meta()
		return res
	}

	// 脚本成功 → 重新加载快照
	if reloadErr := s.Refresh(); reloadErr != nil {
		res.Error = fmt.Sprintf("采集成功但重新加载快照失败：%v", reloadErr)
		res.Meta = s.Meta()
		return res
	}
	res.Success = true
	res.Meta = s.Meta()
	return res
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
	Source       string `json:"source"`
	Label        string `json:"label"`
	LatestDate   string `json:"latest_date"`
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

	items := make([]Item, 0, len(board.Items))
	newCount := 0
	for _, it := range board.Items {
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
