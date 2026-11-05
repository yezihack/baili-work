package trendshift

import (
	"database/sql"
	"fmt"
	"time"
)

// duckdbSchemaVersion DuckDB 重建出的内存 Snapshot 使用的 schema 版本（与 JSON 侧解耦，仅作占位）。
const duckdbSchemaVersion = 1

// sourceMeta 六榜的展示名与官网地址，移植自 trendshift-data/scripts/collector.py 的 SOURCE_PAGES。
// DuckDB 的 snapshots 表只存 source 键，label/url 需在此查表得到。
var sourceMeta = map[string]struct {
	Label string
	URL   string
}{
	"daily":           {"今日榜", "https://trendshift.io/"},
	"weekly":          {"周榜", "https://trendshift.io/weekly"},
	"monthly":         {"月榜", "https://trendshift.io/monthly"},
	"yearly":          {"年榜", "https://trendshift.io/yearly"},
	"live-mentions":   {"实时提及", "https://trendshift.io/live-mentions"},
	"github-trending": {"GitHub 趋势", "https://trendshift.io/github-trending-repositories"},
}

// sourceOrder 榜单展示顺序（与 Python 侧 SOURCE_ORDER 对齐）。
var sourceOrder = []string{
	"daily", "weekly", "monthly", "yearly", "live-mentions", "github-trending",
}

// sqlListView 移植自 queries.py 的 list_view：某榜某日全部行 + 每行历史上下文
// （is_new / times_listed / first_seen_date / prev_rank / last_seen_date / rank_change），
// 中文解读通过 repo_profiles LEFT JOIN 带入。排序交给内存侧 sortItems，这里只按 rank 升序取全量。
//
// 与 Python 原版的一处刻意差异：原版 hist CTE 不带日期约束（times_listed 统计全库出现次数），
// 这在查历史日期时会自相矛盾——某仓库若在 D 日首次上榜、之后又出现，Python 会把 D 日这条
// 也算成 times_listed>=2 而判 is_new=false，与「D 日首次上榜」的语义冲突。
// 这里给 hist 加上 snapshot_date <= D 约束：times_listed 变为「截至 D 日累计出现次数」，
// 于是 is_new = (times_listed <= 1) 恰好等价于「D 日之前从未在该榜出现过」，
// 与 Python 在「查最新一天」场景下的结果完全一致（历史场景则是 Python 的缺陷修正）。
//
// 占位符顺序：
//
//	hist.source, hist.date(<=), prev.source, prev.date(<), 主查询.source, 主查询.date。
const sqlListView = `
WITH hist AS (
    SELECT repo, COUNT(*) AS times_listed, MIN(snapshot_date) AS first_seen_date
    FROM snapshots WHERE source = ? AND snapshot_date <= ? GROUP BY repo
),
prev AS (
    SELECT p.repo, p.rank AS prev_rank, p.snapshot_date AS last_seen_date
    FROM snapshots p
    WHERE p.source = ?
      AND p.snapshot_date = (
          SELECT MAX(q.snapshot_date) FROM snapshots q
          WHERE q.repo = p.repo AND q.source = p.source AND q.snapshot_date < ?
      )
)
SELECT
    s.rank, s.repo, s.repo_url, s.stars, s.forks, s.stars_gained, s.score,
    s.language, s.description, s.tags, s.period_label, s.repo_created_at,
    s.best_ranking, s.featured_count, s.contributors, s.license_name,
    s.mention_platforms, s.like_count, s.bookmark_count,
    h.times_listed, h.first_seen_date, p.prev_rank, p.last_seen_date,
    CASE WHEN p.prev_rank IS NULL THEN NULL ELSE p.prev_rank - s.rank END,
    CASE WHEN h.times_listed IS NULL OR h.times_listed <= 1 THEN TRUE ELSE FALSE END,
    COALESCE(pr.description_zh, ''), COALESCE(pr.problem_solved_zh, '')
FROM snapshots s
LEFT JOIN hist h ON h.repo = s.repo
LEFT JOIN prev p ON p.repo = s.repo
LEFT JOIN repo_profiles pr ON pr.repo = s.repo
WHERE s.source = ? AND s.snapshot_date = ?
ORDER BY s.rank ASC`

// duckDBConn 返回可用的 DuckDB 连接；未注入库或未启用 CGO 构建时返回 nil。
// 调用方据此优雅降级（回退 JSON 快照）。
func (s *Service) duckDBConn() *sql.DB {
	if s.duckdbDB == nil {
		return nil
	}
	return s.duckdbDB.Conn()
}

// loadFromDuckDB 从 DuckDB 重建内存 Snapshot（与 JSON 路径产出同构，供 List/Meta/Detail 复用）。
// 返回 nil（且 error）时调用方应回退到 JSON。
func (s *Service) loadFromDuckDB() (*Snapshot, error) {
	conn := s.duckDBConn()
	if conn == nil {
		return nil, fmt.Errorf("DuckDB 连接不可用（未注入、未编译或打开失败）")
	}

	// 1) 各榜单概览
	type srcStat struct {
		source       string
		rows         int
		latest       time.Time
		oldest       time.Time
		snapshotDays int
		repos        int
	}
	statRows, err := conn.Query(`
		SELECT source, COUNT(*), MAX(snapshot_date), MIN(snapshot_date),
		       COUNT(DISTINCT snapshot_date), COUNT(DISTINCT repo)
		FROM snapshots GROUP BY source`)
	if err != nil {
		return nil, fmt.Errorf("查询榜单概览失败: %w", err)
	}
	statBySource := map[string]srcStat{}
	for statRows.Next() {
		var st srcStat
		var latest, oldest sql.NullTime
		if err := statRows.Scan(&st.source, &st.rows, &latest, &oldest, &st.snapshotDays, &st.repos); err != nil {
			statRows.Close()
			return nil, fmt.Errorf("扫描榜单概览失败: %w", err)
		}
		if latest.Valid {
			st.latest = latest.Time
		}
		if oldest.Valid {
			st.oldest = oldest.Time
		}
		statBySource[st.source] = st
	}
	if err := statRows.Err(); err != nil {
		return nil, fmt.Errorf("遍历榜单概览失败: %w", err)
	}
	statRows.Close()
	if len(statBySource) == 0 {
		return nil, fmt.Errorf("DuckDB 中暂无榜单数据")
	}

	// 2) 全局概况
	var (
		total, distinctRepos, snapshotDays, profiles, profilesWithZh int64
		ovLatest, ovOldest                                           sql.NullTime
	)
	if err := conn.QueryRow(`
		SELECT COUNT(*), COUNT(DISTINCT repo), COUNT(DISTINCT snapshot_date),
		       (SELECT COUNT(*) FROM repo_profiles),
		       (SELECT COUNT(*) FROM repo_profiles WHERE description_zh IS NOT NULL AND description_zh <> ''),
		       MAX(snapshot_date), MIN(snapshot_date)
		FROM snapshots`).Scan(&total, &distinctRepos, &snapshotDays, &profiles, &profilesWithZh,
		&ovLatest, &ovOldest); err != nil {
		return nil, fmt.Errorf("查询全局概况失败: %w", err)
	}

	// 3) 生成时间（取最近一次抓取时间；空则当前时间）
	var genAt sql.NullTime
	_ = conn.QueryRow(`SELECT MAX(captured_at) FROM snapshots`).Scan(&genAt)
	generatedAt := time.Now()
	if genAt.Valid {
		generatedAt = genAt.Time
	}

	// 4) 按 sourceOrder 重建各榜单（只取库中存在的）
	boards := make([]Board, 0, len(sourceOrder))
	for _, src := range sourceOrder {
		st, ok := statBySource[src]
		if !ok {
			continue
		}
		items, err := s.queryBoard(conn, src, st.latest)
		if err != nil {
			return nil, err
		}
		meta := sourceMeta[src]
		latestStr := dateStr(st.latest)
		oldestStr := dateStr(st.oldest)
		staleDays := 0
		if !st.latest.IsZero() {
			staleDays = int(time.Since(st.latest).Hours() / 24)
		}
		boards = append(boards, Board{
			Source:       src,
			Label:        meta.Label,
			URL:          meta.URL,
			LatestDate:   latestStr,
			OldestDate:   oldestStr,
			SnapshotDays: st.snapshotDays,
			StaleDays:    staleDays,
			IsStale:      staleDays > 1,
			HasHistory:   st.snapshotDays >= 2,
			Count:        len(items),
			Items:        items,
		})
	}

	// 5) 组装 Overall
	bySource := map[string]any{}
	for src, st := range statBySource {
		bySource[src] = map[string]any{
			"rows":       st.rows,
			"repos":      st.repos,
			"first_date": dateStr(st.oldest),
			"last_date":  dateStr(st.latest),
		}
	}
	snap := &Snapshot{
		SchemaVersion: duckdbSchemaVersion,
		GeneratedAt:   generatedAt.Format("2006-01-02 15:04:05"),
		SourceOrder:   boardSources(boards),
		Boards:        boards,
		Overall: Overall{
			TotalSnapshots: int(total),
			DistinctRepos:  int(distinctRepos),
			SnapshotDays:   int(snapshotDays),
			Profiles:       int(profiles),
			ProfilesWithZh: int(profilesWithZh),
			BySource:       bySource,
			LatestDate:     dateStr(ovLatest.Time),
			OldestDate:     dateStr(ovOldest.Time),
			HasHistory:     int(snapshotDays) >= 2,
		},
	}
	if snap.Overall.LatestDate != "" {
		staleDays := int(time.Since(ovLatest.Time).Hours() / 24)
		snap.Overall.StaleDays = staleDays
		snap.Overall.IsStale = staleDays > 1
	}
	return snap, nil
}

// boardSources 按 boards 顺序返回 source 列表。
func boardSources(boards []Board) []string {
	out := make([]string, 0, len(boards))
	for _, b := range boards {
		out = append(out, b.Source)
	}
	return out
}

// queryBoard 取某榜某日的全部行并重建 Item（含历史上下文）。
func (s *Service) queryBoard(conn *sql.DB, source string, date time.Time) ([]Item, error) {
	rows, err := conn.Query(sqlListView, source, date, source, date, source, date)
	if err != nil {
		return nil, fmt.Errorf("查询榜单 %s 失败: %w", source, err)
	}
	defer rows.Close()

	items := make([]Item, 0, 64)
	for rows.Next() {
		var (
			rank, stars, forks, starsGained, score,
			bestRanking, featuredCount, contributors, likeCount, bookmarkCount sql.NullInt64
			timesListed                                     int64
			repo, repoURL                                   string
			language, description, periodLabel, licenseName sql.NullString
			tags, mentionPlatforms                          **[]any
			repoCreatedAt, firstSeenAt, lastSeenAt          sql.NullTime
			prevRank, rankChange                            sql.NullInt64
			isNew                                           bool
			descZh, probZh                                  string
		)
		if err := rows.Scan(
			&rank, &repo, &repoURL, &stars, &forks, &starsGained, &score,
			&language, &description, &tags, &periodLabel, &repoCreatedAt,
			&bestRanking, &featuredCount, &contributors, &licenseName,
			&mentionPlatforms, &likeCount, &bookmarkCount,
			&timesListed, &firstSeenAt, &prevRank, &lastSeenAt,
			&rankChange, &isNew, &descZh, &probZh,
		); err != nil {
			return nil, fmt.Errorf("扫描榜单行失败: %w", err)
		}

		it := Item{
			Rank:             int(rank.Int64),
			Repo:             repo,
			RepoURL:          repoURL,
			Stars:            stars.Int64,
			Forks:            forks.Int64,
			StarsGained:      starsGained.Int64,
			Score:            score.Int64,
			Language:         language.String,
			Description:      description.String,
			DescriptionZh:    descZh,
			ProblemSolvedZh:  probZh,
			Tags:             anySliceToStrings(tags),
			PeriodLabel:      periodLabel.String,
			RepoCreatedAt:    timeStr(repoCreatedAt),
			MentionPlatforms: anySliceToStrings(mentionPlatforms), LikeCount: int(likeCount.Int64),
			BookmarkCount: int(bookmarkCount.Int64),
			BestRanking:   int(bestRanking.Int64),
			FeaturedCount: int(featuredCount.Int64),
			Contributors:  int(contributors.Int64),
			LicenseName:   licenseName.String,
			IsNew:         isNew,
			TimesListed:   int(timesListed),
			FirstSeenAt:   dateStr(firstSeenAt.Time),
			LastSeenAt:    dateStr(lastSeenAt.Time),
			PrevRank:      int(prevRank.Int64),
			RankChange:    int(rankChange.Int64),
		}
		// 与 JSON 路径保持一致：PrevRank>0 才认为有上一期名次
		it.HasPrevRank = prevRank.Valid && prevRank.Int64 > 0
		items = append(items, it)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("遍历榜单行失败: %w", err)
	}
	return items, nil
}

// CalendarDay 日历上某一天的快照情况。
//
// Count 是当天该榜的条目数，前端据此区分「有榜单」与「无数据」，
// 并按条数给有数据的日期做颜色深浅分级。
type CalendarDay struct {
	Date  string `json:"date"`
	Count int    `json:"count"`
}

// CalendarDays 返回某榜每天是否有榜单（日期升序，含当天条数），供日历渲染。
// 优先走 DuckDB 的真实历史；JSON 回退时仅能给出最新一天（JSON 快照不含历史）。
func (s *Service) CalendarDays(source string) ([]CalendarDay, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.calendarDaysLocked(source)
}

// calendarDaysLocked 是 CalendarDays / Calendar 的共用实现，调用方需已持有读锁。
func (s *Service) calendarDaysLocked(source string) ([]CalendarDay, error) {
	if conn := s.duckDBConn(); conn != nil {
		rows, err := conn.Query(`
			SELECT snapshot_date, COUNT(*)
			FROM snapshots WHERE source = ?
			GROUP BY snapshot_date ORDER BY snapshot_date`, source)
		if err != nil {
			return nil, fmt.Errorf("查询日历日期失败: %w", err)
		}
		defer rows.Close()
		out := make([]CalendarDay, 0, 32)
		for rows.Next() {
			var (
				d time.Time
				n int64
			)
			if err := rows.Scan(&d, &n); err != nil {
				return nil, fmt.Errorf("扫描日历日期失败: %w", err)
			}
			out = append(out, CalendarDay{Date: d.Format("2006-01-02"), Count: int(n)})
		}
		if err := rows.Err(); err != nil {
			return nil, fmt.Errorf("遍历日历日期失败: %w", err)
		}
		return out, nil
	}

	// JSON 回退：仅最新一天
	if s.snap != nil {
		for _, b := range s.snap.Boards {
			if b.Source == source && b.LatestDate != "" {
				return []CalendarDay{{Date: b.LatestDate, Count: len(b.Items)}}, nil
			}
		}
	}
	return []CalendarDay{}, nil
}

// Calendar 返回某榜出现的全部日期（升序）。
// 保留给只关心日期本身、不需要条数的调用方；日历 UI 请用 CalendarDays。
func (s *Service) Calendar(source string) ([]string, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	days, err := s.calendarDaysLocked(source)
	if err != nil {
		return nil, err
	}
	out := make([]string, 0, len(days))
	for _, d := range days {
		out = append(out, d.Date)
	}
	return out, nil
}

// Close 释放 DuckDB 连接（如有）。JSON 路径无需关闭。
func (s *Service) Close() error {
	if s.duckdbDB != nil {
		return s.duckdbDB.Close()
	}
	return nil
}

// --- 小工具 ---

// anySliceToStrings 把扫出的数组列转成字符串切片。
//
// DuckDB 的 VARCHAR[] 列被 duckdb-go v2 作为 driver.Value（[]interface{}）返回，
// 而 database/sql 不支持直接扫进 *[]string（报 "unsupported Scan"）；
// NULL 列扫进 *[]any 也会失败，故用 **[]any（指针的指针）——
// 外层指针为 nil 表示 SQL NULL，内层为 nil 表示空数组。
// 三种情况统一归一为「空切片」，与 JSON 路径保持一致。
func anySliceToStrings(v **[]any) []string {
	if v == nil || *v == nil {
		return []string{}
	}
	out := make([]string, 0, len(**v))
	for _, e := range **v {
		if s, ok := e.(string); ok && s != "" {
			out = append(out, s)
		}
	}
	return out
}

func dateStr(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.Format("2006-01-02")
}

func timeStr(t sql.NullTime) string {
	if !t.Valid {
		return ""
	}
	return t.Time.Format("2006-01-02 15:04:05")
}
