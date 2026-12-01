package trendshift

import (
	"context"
	"fmt"
	"time"

	"github.com/yezihack/baili-work/internal/collector"
	"github.com/yezihack/baili-work/internal/trendstore"
)

// 本文件是「采集 → 入库」编排层，取代原先的 trendshift-data/scripts/run_sync.py。
//
// 数据流：
//
//	collector.FetchAll  抓六个榜 → []collector.RepoRecord
//	    ↓ toSnapshotRows
//	trendstore.UpsertSnapshots  写 snapshots 表（同一天重复抓取幂等覆盖）
//	    ↓
//	trendstore.RefreshProfiles   维护 repo_profiles（补新仓库 + 同步英文原文）
//
// 全程只用 net/http 与 database/sql，不依赖外部 Python 进程，
// 也不再产生任何 JSON 快照文件：工作台库是唯一落库目标与数据源。

// snapshotDate 返回今天的日期字符串 YYYY-MM-DD（本地时区）。
func snapshotDate() string {
	return time.Now().Format("2006-01-02")
}

// capturedAt 返回当前时刻字符串（本地时区，秒级精度）。
func capturedAt() string {
	return time.Now().Format("2006-01-02 15:04:05")
}

// toSnapshotRows 把采集记录转成写入行。
//
// 空字符串一律转成 nil（NULL）：SQLite 的 DATE/TIMESTAMP 列虽能容忍空串，
// 但统一用 NULL 表达「无值」更干净，也避免 "invalid date" 之类的歧义。
func toSnapshotRows(records []collector.RepoRecord) []trendstore.SnapshotRow {
	rows := make([]trendstore.SnapshotRow, 0, len(records))
	for _, rec := range records {
		rows = append(rows, trendstore.SnapshotRow{
			Source:           rec.Source,
			SnapshotDate:     rec.SnapshotDate,
			Rank:             rec.Rank,
			Repo:             rec.Repo,
			RepoURL:          rec.RepoURL,
			Score:            rec.Score,
			Stars:            rec.Stars,
			Forks:            rec.Forks,
			Watchers:         rec.Watchers,
			StarsGained:      rec.StarsGained,
			ForksGained:      rec.ForksGained,
			Language:         optString(rec.Language),
			Description:      optString(rec.Description),
			RepoCreatedAt:    optString(rec.RepoCreatedAt),
			Tags:             nonNilSlice(rec.Tags),
			PeriodLabel:      optString(rec.PeriodLabel),
			BestRanking:      rec.BestRanking,
			FeaturedCount:    rec.FeaturedCount,
			Contributors:     rec.Contributors,
			LicenseName:      optString(rec.LicenseName),
			MentionPlatforms: nonNilSlice(rec.MentionPlatforms),
			LikeCount:        rec.LikeCount,
			BookmarkCount:    rec.BookmarkCount,
			TrendshiftRepoID: rec.TrendshiftRepoID,
			CapturedAt:       optString(rec.CapturedAt),
		})
	}
	return rows
}

// optString 空串返回 nil（NULL），非空返回其指针。
func optString(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

// nonNilSlice nil 切片换成空切片。
//
// 数组列以 JSON 文本存储，统一写空数组而非 NULL，
// 与 Python 版 `v = v or []` 的行为一致（避免「NULL 数组」与「空数组」两种空态）。
func nonNilSlice(v []string) []string {
	if v == nil {
		return []string{}
	}
	return v
}

// SyncResult 一次「采集 + 入库」的结果。
type SyncResult struct {
	// Fetched 各榜抓到的记录数（source -> 条数）。
	Fetched map[string]int
	// Written 实际写入快照表的行数。
	Written int
	// ProfilesNew 本次新增的仓库画像数。
	ProfilesNew int
	// ProfilesTotal 库内画像总数。
	ProfilesTotal int
	// Failed 抓取失败的榜单（source -> 错误信息）。
	Failed map[string]string
	// Total 抓取到的记录总数。
	Total int
}

// fetchSources 执行一次采集。默认走真实网络；测试可注入 fetcher 替换。
func (s *Service) fetchSources(
	ctx context.Context,
	onProgress func(src string, count int, err error),
) []collector.SourceResult {
	if s.fetcher != nil {
		return s.fetcher(ctx, onProgress)
	}
	client := collector.NewClient(collectorTimeout, collectorRetries)
	return client.FetchAll(ctx, snapshotDate(), capturedAt(), collectorDelay, onProgress)
}

// Sync 抓取六个榜并写入工作台库。
//
// 单榜失败不影响其他榜：失败信息记入 Failed，其余榜照常入库。
// onProgress 每完成一榜回调一次（可为 nil），用于向前端推送实时进度。
//
// 未连接工作台库时返回明确错误——没有数据库就没有地方落历史数据，
// 也不会再退化为写文件。
func (s *Service) Sync(ctx context.Context, onProgress func(src string, count int, err error)) (SyncResult, error) {
	conn := s.trendDBConn()
	if conn == nil {
		return SyncResult{}, fmt.Errorf("未连接工作台库，无法写入采集结果（应用启动时未能打开工作台库）")
	}

	results := s.fetchSources(ctx, onProgress)

	res := SyncResult{
		Fetched: map[string]int{},
		Failed:  map[string]string{},
	}
	for _, r := range results {
		if r.Err != nil {
			res.Failed[r.Source] = r.Err.Error()
			continue
		}
		res.Fetched[r.Source] = len(r.Records)
		res.Total += len(r.Records)

		n, err := trendstore.UpsertSnapshots(conn, toSnapshotRows(r.Records))
		if err != nil {
			return res, fmt.Errorf("写入 %s 榜数据失败: %w", r.Source, err)
		}
		res.Written += n
	}

	// 维护仓库画像（补新仓库 + 同步英文原文）。
	stats, err := trendstore.RefreshProfiles(conn)
	if err != nil {
		return res, fmt.Errorf("维护仓库画像失败: %w", err)
	}
	res.ProfilesNew = stats.Inserted
	res.ProfilesTotal = stats.Total

	return res, nil
}

// PendingProfiles 返回待补写中文解读的仓库（最多 limit 条）。
//
// 供 app 层批量调用 AI 生成解读后写回。
func (s *Service) PendingProfiles(limit int) ([]trendstore.PendingProfile, error) {
	conn := s.trendDBConn()
	if conn == nil {
		return nil, fmt.Errorf("未连接工作台库，无法查询待写解读的仓库")
	}
	return trendstore.PendingProfiles(conn, limit)
}

// PendingProfilesForDate 返回指定快照日期中缺中文解读的仓库（跨榜去重，无条数上限）。
//
// 供抓取成功后的「一次补全」使用：只补本次抓到的仓库，不扫全库历史队列。
func (s *Service) PendingProfilesForDate(snapshotDate string) ([]trendstore.PendingProfile, error) {
	conn := s.trendDBConn()
	if conn == nil {
		return nil, fmt.Errorf("未连接工作台库，无法查询待写解读的仓库")
	}
	return trendstore.PendingProfilesForDate(conn, snapshotDate)
}

// ProfileZHReady 报告中文解读能否持久化（是否已连上工作台库的 repo_profiles）。
//
// app 层在调用 AI 之前先检查它：工作台库不可用（未打开）时与其白跑一次模型
// 再丢掉结果，不如直接给出可理解的错误。
func (s *Service) ProfileZHReady() bool { return s.trendDBConn() != nil }

// SetProfileZH 把单个仓库的中文解读写回 repo_profiles 表（唯一真相源）。
func (s *Service) SetProfileZH(repo, descriptionZH, problemSolvedZH string) error {
	conn := s.trendDBConn()
	if conn == nil {
		return fmt.Errorf("未连接工作台库，无法保存中文解读（请检查工作台库路径是否可写）")
	}
	return trendstore.SetProfileZH(conn, repo, descriptionZH, problemSolvedZH, time.Now())
}

// 采集相关的默认参数。
const (
	// collectorTimeout 单次 HTTP 请求超时。
	collectorTimeout = 60 * time.Second
	// collectorRetries 单次抓取的重试次数。
	collectorRetries = 3
	// collectorDelay 相邻两榜的抓取间隔，避免连续请求触发风控。
	collectorDelay = 800 * time.Millisecond
)
