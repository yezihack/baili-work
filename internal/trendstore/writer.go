package trendstore

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

// 本文件是 snapshots / repo_profiles 的写入层，移植自 trendshift-data/scripts/store.py。
//
// 所有函数都以 *sql.DB 为入参，调用方（internal/trendshift）自行提供连接。
// 这样无论走工作台库（modernc.org/sqlite，纯 Go）还是单测里的内存库，
// 都能编译并运行，与具体驱动解耦。
//
// 两张表的职责（与 Python 版一致）：
//
//	snapshots     事实表，只追加。同 (source, snapshot_date, repo) 重复抓取幂等覆盖。
//	repo_profiles 维度表，按仓库唯一。存中文解读（与日期无关，避免快照表重复存文本）。
//
// 与原 DuckDB 版的两处差异：
//  1. tags / mention_platforms 是 JSON 数组字符串（TEXT），写入前序列化、读取后解析；
//  2. RefreshProfiles 不再用 DuckDB 专属的 any_value / arg_min 聚合，改为关联子查询，
//     在 SQLite 与 DuckDB 下都能跑。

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

// jsonArray 把字符串切片序列化为 JSON 数组文本，供 TEXT 列存储。
// 空切片或 nil 统一返回 "[]"（而非 JSON null），与「空数组」语义一致。
func jsonArray(v []string) string {
	if len(v) == 0 {
		return "[]"
	}
	b, err := json.Marshal(v)
	if err != nil {
		return "[]"
	}
	return string(b)
}

// UpsertSnapshots 写入快照行，返回写入行数。
//
// 同 (source, snapshot_date, repo) 覆盖旧行——支持同一天重复抓取（幂等）。
// 数组列（tags / mention_platforms）在此序列化为 JSON 文本。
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
			r.Language, r.Description, r.RepoCreatedAt, jsonArray(r.Tags), r.PeriodLabel,
			r.BestRanking, r.FeaturedCount, r.Contributors, r.LicenseName,
			jsonArray(r.MentionPlatforms), r.LikeCount, r.BookmarkCount,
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
//  1. 补齐新出现的仓库（first_seen_at = 其最早快照日期，first_seen_source = 该日所在榜单）
//  2. 同步英文原文，供后续生成中文解读
//
// 已有中文解读不动——解读由 AI 负责填充，写入层不覆盖。
//
// 不使用 DuckDB 专属的 any_value / arg_min 聚合（SQLite 无这两个函数），
// 改用关联子查询取「最早快照日的 repo_url / source / 英文原文」，两个引擎都能跑。
func RefreshProfiles(conn *sql.DB) (ProfileStats, error) {
	if conn == nil {
		return ProfileStats{}, errors.New("RefreshProfiles: 连接为空")
	}
	var before int
	if err := conn.QueryRow(`SELECT COUNT(*) FROM repo_profiles`).Scan(&before); err != nil {
		return ProfileStats{}, fmt.Errorf("统计画像数失败: %w", err)
	}

	// 新仓库：取该仓库最早快照日期与当时所在榜单。
	if _, err := conn.Exec(`
		INSERT INTO repo_profiles (repo, repo_url, first_seen_at, first_seen_source, raw_description)
		SELECT s.repo,
		       (SELECT s2.repo_url FROM snapshots s2
		          WHERE s2.repo = s.repo ORDER BY s2.snapshot_date ASC, s2.repo_url ASC LIMIT 1),
		       MIN(s.snapshot_date),
		       (SELECT s3.source FROM snapshots s3
		          WHERE s3.repo = s.repo ORDER BY s3.snapshot_date ASC, s3.source ASC LIMIT 1),
		       (SELECT s4.description FROM snapshots s4
		          WHERE s4.repo = s.repo AND s4.description IS NOT NULL AND s4.description <> ''
		          ORDER BY s4.snapshot_date ASC LIMIT 1)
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
		UPDATE repo_profiles
		SET raw_description = COALESCE(raw_description, (
		    SELECT s.description FROM snapshots s
		    WHERE s.repo = repo_profiles.repo AND s.description IS NOT NULL AND s.description <> ''
		    ORDER BY s.snapshot_date ASC LIMIT 1
		))
		WHERE (raw_description IS NULL OR raw_description = '')
		  AND EXISTS (
		    SELECT 1 FROM snapshots s
		    WHERE s.repo = repo_profiles.repo AND s.description IS NOT NULL AND s.description <> ''
		  )`); err != nil {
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

// PendingProfilesForDate 列出指定快照日期中缺中文解读的仓库（跨榜去重）。
//
// 用于抓取成功后的「一次补全」：范围严格限定为本次抓取到的仓库，
// 不去扫全库历史待补队列。英文原文优先取 repo_profiles.raw_description，
// 缺失时回退到 snapshots.description，避免刚上榜的仓库因维度表尚未回填原文被跳过。
func PendingProfilesForDate(conn *sql.DB, snapshotDate string) ([]PendingProfile, error) {
	if conn == nil {
		return nil, errors.New("PendingProfilesForDate: 连接为空")
	}
	snapshotDate = strings.TrimSpace(snapshotDate)
	if snapshotDate == "" {
		return nil, errors.New("PendingProfilesForDate: 快照日期为空")
	}
	rows, err := conn.Query(`
		SELECT DISTINCT s.repo,
		       COALESCE(NULLIF(p.repo_url, ''), s.repo_url, '') AS repo_url,
		       CASE WHEN COALESCE(p.raw_description, '') <> '' THEN p.raw_description
		            ELSE COALESCE(s.description, '') END AS raw_description
		FROM snapshots s
		LEFT JOIN repo_profiles p ON p.repo = s.repo
		WHERE s.snapshot_date = ?
		  AND (p.description_zh IS NULL OR TRIM(p.description_zh) = '')
		ORDER BY s.repo`, snapshotDate)
	if err != nil {
		return nil, fmt.Errorf("查询待写解读的本次榜单仓库失败: %w", err)
	}
	defer rows.Close()

	out := make([]PendingProfile, 0)
	for rows.Next() {
		var p PendingProfile
		if err := rows.Scan(&p.Repo, &p.RepoURL, &p.RawDescription); err != nil {
			return nil, fmt.Errorf("扫描待写解读的本次榜单仓库失败: %w", err)
		}
		out = append(out, p)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("遍历待写解读的本次榜单仓库失败: %w", err)
	}
	return out, nil
}

// SetProfileZH 写入单个仓库的中文解读（已存在则覆盖，不存在则新建画像）。
//
// 只更新解读两列与 profile_updated_at，不动其余字段（避免覆盖并发写入的原文）。
// 仓库还没进 repo_profiles（例如刚上榜、尚未跑过 RefreshProfiles）时按 repo
// 新建一行，repo_url 用 GitHub 地址兜底：中文解读只在这里持久化，不能因为
// 维度表缺行就把刚生成的解读丢掉。
//
// 用事务内的 SELECT + UPDATE/INSERT 而不是 UPSERT，SQLite 的冲突更新语法
// 与 INSERT OR REPLACE 各有差异，这套标准 SQL 跨引擎都能跑，也便于精确统计。
func SetProfileZH(conn *sql.DB, repo, descriptionZH, problemSolvedZH string, updatedAt time.Time) error {
	if conn == nil {
		return errors.New("SetProfileZH: 连接为空")
	}
	repo = strings.TrimSpace(repo)
	if repo == "" {
		return errors.New("SetProfileZH: 仓库名为空")
	}

	tx, err := conn.Begin()
	if err != nil {
		return fmt.Errorf("开启解读写入事务失败: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	var exists int
	err = tx.QueryRow(`SELECT 1 FROM repo_profiles WHERE repo = ?`, repo).Scan(&exists)
	stamp := updatedAt.Format("2006-01-02 15:04:05")
	if errors.Is(err, sql.ErrNoRows) {
		_, err = tx.Exec(`
			INSERT INTO repo_profiles
				(repo, repo_url, description_zh, problem_solved_zh, profile_updated_at)
			VALUES (?, ?, ?, ?, ?)`,
			repo, "https://github.com/"+repo, descriptionZH, problemSolvedZH, stamp)
		if err != nil {
			return fmt.Errorf("新建仓库 %s 的画像并写入解读失败: %w", repo, err)
		}
	} else if err != nil {
		return fmt.Errorf("查询仓库 %s 的画像失败: %w", repo, err)
	} else {
		_, err = tx.Exec(`
			UPDATE repo_profiles
			SET description_zh = ?, problem_solved_zh = ?, profile_updated_at = ?
			WHERE repo = ?`,
			descriptionZH, problemSolvedZH, stamp, repo)
		if err != nil {
			return fmt.Errorf("写入仓库 %s 的中文解读失败: %w", repo, err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("提交解读写入事务失败: %w", err)
	}
	return nil
}

// GetProfileZH 读取单个仓库已持久化的中文解读。
//
// 供「收藏」等榜单之外的视图复用解读结果：repo_profiles 是解读的真相源，
// 收藏记录只是抓拍快照，早期快照缺解读时可以从这里补。
// ok=false 表示库里没有该仓库或两列都为空；查询失败才返回 error。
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

// ---------------------------------------------------------------------------
// 解读回填（一次性迁移：历史数据 → repo_profiles）
// ---------------------------------------------------------------------------

// ProfileZH 一条中文解读。Repo 为 owner/name，对应 repo_profiles 的主键。
type ProfileZH struct {
	Repo            string
	DescriptionZH   string
	ProblemSolvedZH string
}

// BackfillStats 回填统计。
type BackfillStats struct {
	// Inserted 新建画像的仓库数（原库里没有该 repo）。
	Inserted int
	// Filled 补上了空解读列的仓库数。
	Filled int
	// Skipped 已有非空解读、保持不动的仓库数。
	Skipped int
}

// BackfillProfiles 把历史仓库的中文解读合并回 repo_profiles。
//
// 语义是「只补空、不覆盖」：数据库是真相源，已有解读的行保持原值，
// 只把空列用传入值补齐；仓库不存在时按 repo 新建一行画像，repo_url
// 用 GitHub 地址兜底。整批在一个事务里完成，中途失败整体回滚。
//
// 刻意用 SELECT + UPDATE/INSERT 而不是 UPSERT：不同引擎的冲突更新语法有差异，
// 这套标准 SQL 两边都能跑，也便于精确统计补了哪些行。
func BackfillProfiles(conn *sql.DB, rows []ProfileZH, updatedAt time.Time) (BackfillStats, error) {
	var out BackfillStats
	if conn == nil {
		return out, errors.New("BackfillProfiles: 连接为空")
	}
	if len(rows) == 0 {
		return out, nil
	}

	tx, err := conn.Begin()
	if err != nil {
		return out, fmt.Errorf("开启解读回填事务失败: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	query, err := tx.Prepare(`
		SELECT COALESCE(description_zh, ''), COALESCE(problem_solved_zh, '')
		FROM repo_profiles WHERE repo = ?`)
	if err != nil {
		return out, fmt.Errorf("准备解读查询失败: %w", err)
	}
	defer query.Close()

	update, err := tx.Prepare(`
		UPDATE repo_profiles
		SET description_zh = ?, problem_solved_zh = ?, profile_updated_at = ?
		WHERE repo = ?`)
	if err != nil {
		return out, fmt.Errorf("准备解读更新语句失败: %w", err)
	}
	defer update.Close()

	insert, err := tx.Prepare(`
		INSERT INTO repo_profiles
			(repo, repo_url, description_zh, problem_solved_zh, profile_updated_at)
		VALUES (?, ?, ?, ?, ?)`)
	if err != nil {
		return out, fmt.Errorf("准备画像插入语句失败: %w", err)
	}
	defer insert.Close()

	stamp := updatedAt.Format("2006-01-02 15:04:05")
	for _, row := range rows {
		repo := strings.TrimSpace(row.Repo)
		descZH := strings.TrimSpace(row.DescriptionZH)
		problemZH := strings.TrimSpace(row.ProblemSolvedZH)
		if repo == "" || (descZH == "" && problemZH == "") {
			continue
		}

		var desc, problem string
		err := query.QueryRow(repo).Scan(&desc, &problem)
		if errors.Is(err, sql.ErrNoRows) {
			url := "https://github.com/" + repo
			if _, err := insert.Exec(repo, url, descZH, problemZH, stamp); err != nil {
				return out, fmt.Errorf("新建仓库 %s 的画像失败: %w", repo, err)
			}
			out.Inserted++
			continue
		}
		if err != nil {
			return out, fmt.Errorf("查询仓库 %s 的解读失败: %w", repo, err)
		}

		// 按列补空，绝不覆盖数据库里已有的解读。
		newDesc, newProblem := desc, problem
		if newDesc == "" {
			newDesc = descZH
		}
		if newProblem == "" {
			newProblem = problemZH
		}
		if newDesc == desc && newProblem == problem {
			out.Skipped++
			continue
		}
		if _, err := update.Exec(newDesc, newProblem, stamp, repo); err != nil {
			return out, fmt.Errorf("补齐仓库 %s 的解读失败: %w", repo, err)
		}
		out.Filled++
	}

	if err := tx.Commit(); err != nil {
		return out, fmt.Errorf("提交解读回填事务失败: %w", err)
	}
	return out, nil
}
