package duckdb

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"
)

// 本文件是 snapshots / repo_profiles 的写入层，移植自 trendshift-data/scripts/store.py。
//
// 刻意不依赖 CGO：所有函数都以 *sql.DB 为入参，调用方（internal/duckdb 的 DB.Conn()
// 或测试里的假连接）自行提供连接。这样默认构建（无 -tags duckdb）也能编译并跑单测，
// 而真正的驱动绑定仍在 duckdb_cgo.go / duckdb_stub.go 里按构建标签切换。
//
// 两张表的职责（与 Python 版一致）：
//
//	snapshots     事实表，只追加。同 (source, snapshot_date, repo) 重复抓取幂等覆盖。
//	repo_profiles 维度表，按仓库唯一。存中文解读（与日期无关，避免快照表重复存文本）。

// snapshotColumns snapshots 表的列顺序，与 Python 版 _COLUMNS 严格一致。
//
// 列顺序必须与 INSERT 语句的占位符顺序一致，改动时两处要同步。
var snapshotColumns = []string{
	"source", "snapshot_date", "rank", "repo", "repo_url",
	"score", "stars", "forks", "watchers", "stars_gained", "forks_gained",
	"language", "description", "repo_created_at", "tags", "period_label",
	"best_ranking", "featured_count", "contributors", "license_name",
	"mention_platforms", "like_count", "bookmark_count",
	"trendshift_repo_id", "captured_at",
}

// SnapshotRow 一行快照数据。
//
// 可空字段用指针表示「无值」：站点的同一字段在不同榜单上可能缺失
// （如 live-mentions 没有 score），需要区分「0」与「缺失」。
type SnapshotRow struct {
	Source           string
	SnapshotDate     string
	Rank             int
	Repo             string
	RepoURL          string
	Score            *int64
	Stars            *int64
	Forks            *int64
	Watchers         *int64
	StarsGained      *int64
	ForksGained      *int64
	Language         *string
	Description      *string
	RepoCreatedAt    *string
	Tags             []string
	PeriodLabel      *string
	BestRanking      *int64
	FeaturedCount    *int64
	Contributors     *int64
	LicenseName      *string
	MentionPlatforms []string
	LikeCount        *int64
	BookmarkCount    *int64
	TrendshiftRepoID *int64
	CapturedAt       *string
}

// UpsertSnapshots 写入快照行，返回写入行数。
//
// 同 (source, snapshot_date, repo) 覆盖旧行——支持同一天重复抓取（幂等）。
func UpsertSnapshots(conn *sql.DB, rows []SnapshotRow) (int, error) {
	if conn == nil {
		return 0, errors.New("UpsertSnapshots: 连接为空")
	}
	if len(rows) == 0 {
		return 0, nil
	}

	placeholders := strings.TrimSuffix(strings.Repeat("?, ", len(snapshotColumns)), ", ")
	stmt := fmt.Sprintf("INSERT OR REPLACE INTO snapshots (%s) VALUES (%s)",
		strings.Join(snapshotColumns, ", "), placeholders)

	tx, err := conn.Begin()
	if err != nil {
		return 0, fmt.Errorf("开启事务失败: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	prepared, err := tx.Prepare(stmt)
	if err != nil {
		return 0, fmt.Errorf("准备写入语句失败: %w", err)
	}
	defer prepared.Close()

	for _, r := range rows {
		if _, err := prepared.Exec(
			r.Source, r.SnapshotDate, r.Rank, r.Repo, r.RepoURL,
			r.Score, r.Stars, r.Forks, r.Watchers, r.StarsGained, r.ForksGained,
			r.Language, r.Description, r.RepoCreatedAt, r.Tags, r.PeriodLabel,
			r.BestRanking, r.FeaturedCount, r.Contributors, r.LicenseName,
			r.MentionPlatforms, r.LikeCount, r.BookmarkCount,
			r.TrendshiftRepoID, r.CapturedAt,
		); err != nil {
			return 0, fmt.Errorf("写入快照行 %s 失败: %w", r.Repo, err)
		}
	}

	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("提交事务失败: %w", err)
	}
	return len(rows), nil
}

// ProfileStats RefreshProfiles 的返回结果。
type ProfileStats struct {
	// Inserted 本次新增的仓库画像数。
	Inserted int
	// Total 库内画像总数。
	Total int
}

// RefreshProfiles 维护 repo_profiles：
//
//  1. 补齐新出现的仓库（first_seen_at = 其最早快照日期）
//  2. 同步英文原文，供后续生成中文解读
//
// 已有中文解读不动——解读由 AI 负责填充，写入层不覆盖。
func RefreshProfiles(conn *sql.DB) (ProfileStats, error) {
	if conn == nil {
		return ProfileStats{}, errors.New("RefreshProfiles: 连接为空")
	}
	var before int
	if err := conn.QueryRow(`SELECT COUNT(*) FROM repo_profiles`).Scan(&before); err != nil {
		return ProfileStats{}, fmt.Errorf("统计画像数失败: %w", err)
	}

	// 新仓库：取该仓库最早快照日期与当时的榜单。
	if _, err := conn.Exec(`
		INSERT INTO repo_profiles (repo, repo_url, first_seen_at, first_seen_source, raw_description)
		SELECT s.repo,
		       any_value(s.repo_url),
		       MIN(s.snapshot_date),
		       arg_min(s.source, s.snapshot_date),
		       any_value(s.description)
		FROM snapshots s
		WHERE s.repo NOT IN (SELECT repo FROM repo_profiles)
		GROUP BY s.repo`); err != nil {
		return ProfileStats{}, fmt.Errorf("补齐新仓库画像失败: %w", err)
	}

	var after int
	if err := conn.QueryRow(`SELECT COUNT(*) FROM repo_profiles`).Scan(&after); err != nil {
		return ProfileStats{}, fmt.Errorf("统计画像数失败: %w", err)
	}

	// 补英文原文（中文解读为空但原文有值时，仅更新原文列，不动解读）。
	if _, err := conn.Exec(`
		UPDATE repo_profiles p
		SET raw_description = COALESCE(p.raw_description, s.description)
		FROM (
		    SELECT repo, any_value(description) AS description
		    FROM snapshots
		    WHERE description IS NOT NULL AND description <> ''
		    GROUP BY repo
		) s
		WHERE p.repo = s.repo
		  AND (p.raw_description IS NULL OR p.raw_description = '')
		  AND s.description IS NOT NULL`); err != nil {
		return ProfileStats{}, fmt.Errorf("同步英文原文失败: %w", err)
	}

	return ProfileStats{Inserted: after - before, Total: after}, nil
}

// PendingProfile 待补写中文解读的仓库。
type PendingProfile struct {
	// Repo 仓库全名 owner/name。
	Repo string
	// RepoURL 仓库地址。
	RepoURL string
	// RawDescription 英文原文（供 AI 生成中文解读时参考）。
	RawDescription string
}

// PendingProfiles 列出还没写中文解读的仓库，供批量补写。
//
// 按 first_seen_at 倒序（越新的仓库越优先补写），最多 limit 条。
func PendingProfiles(conn *sql.DB, limit int) ([]PendingProfile, error) {
	if conn == nil {
		return nil, errors.New("PendingProfiles: 连接为空")
	}
	if limit <= 0 {
		limit = 100
	}
	rows, err := conn.Query(`
		SELECT repo, repo_url, COALESCE(raw_description, '')
		FROM repo_profiles
		WHERE description_zh IS NULL OR description_zh = ''
		ORDER BY first_seen_at DESC
		LIMIT ?`, limit)
	if err != nil {
		return nil, fmt.Errorf("查询待写解读的仓库失败: %w", err)
	}
	defer rows.Close()

	out := make([]PendingProfile, 0, limit)
	for rows.Next() {
		var p PendingProfile
		if err := rows.Scan(&p.Repo, &p.RepoURL, &p.RawDescription); err != nil {
			return nil, fmt.Errorf("扫描待写解读的仓库失败: %w", err)
		}
		out = append(out, p)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("遍历待写解读的仓库失败: %w", err)
	}
	return out, nil
}

// SetProfileZH 写入单个仓库的中文解读。
//
// 只更新解读两列与 profile_updated_at，不动其余字段（避免覆盖并发写入的原文）。
//
// 仓库不在 repo_profiles 里时返回明确错误——静默 0 行会让调用方误以为写入成功
// （Python 版 write_profiles.py 会显式报告「跳过 N 条（库中无此仓库）」）。
func SetProfileZH(conn *sql.DB, repo, descriptionZH, problemSolvedZH string, updatedAt time.Time) error {
	if conn == nil {
		return errors.New("SetProfileZH: 连接为空")
	}
	res, err := conn.Exec(`
		UPDATE repo_profiles
		SET description_zh = ?, problem_solved_zh = ?, profile_updated_at = ?
		WHERE repo = ?`,
		descriptionZH, problemSolvedZH, updatedAt.Format("2006-01-02 15:04:05"), repo)
	if err != nil {
		return fmt.Errorf("写入仓库 %s 的中文解读失败: %w", repo, err)
	}
	affected, err := res.RowsAffected()
	if err != nil {
		// 拿不到影响行数不算失败（部分驱动不支持），但也不静默吞掉——按成功处理。
		return nil
	}
	if affected == 0 {
		return fmt.Errorf("仓库 %s 不在 repo_profiles 中，无法写入中文解读", repo)
	}
	return nil
}

// GetProfileZH 读取单个仓库已持久化的中文解读。
//
// 供「收藏」等榜单之外的视图复用解读结果：repo_profiles 是解读的真相源，
// 收藏记录只是抓拍快照，早期快照缺解读时可以从这里补。
// ok=false 表示库里没有该仓库或两列都为空；查询失败才返回 error。
// 同样不依赖 CGO（只调用 database/sql），默认构建也能编译。
func GetProfileZH(conn *sql.DB, repo string) (descriptionZH, problemSolvedZH string, ok bool, err error) {
	if conn == nil {
		return "", "", false, nil
	}
	var desc, problem sql.NullString
	err = conn.QueryRow(`
		SELECT COALESCE(description_zh, ''), COALESCE(problem_solved_zh, '')
		FROM repo_profiles WHERE repo = ?`, repo).Scan(&desc, &problem)
	if errors.Is(err, sql.ErrNoRows) {
		return "", "", false, nil
	}
	if err != nil {
		return "", "", false, fmt.Errorf("读取仓库 %s 的中文解读失败: %w", repo, err)
	}
	return desc.String, problem.String, desc.String != "" || problem.String != "", nil
}
