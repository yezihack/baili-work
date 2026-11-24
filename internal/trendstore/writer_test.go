package trendstore

import (
	"database/sql"
	"strings"
	"testing"
	"time"

	_ "modernc.org/sqlite"
)

func openTestDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("打开内存 SQLite 失败: %v", err)
	}
	if err := InitSchema(db); err != nil {
		t.Fatalf("初始化表结构失败: %v", err)
	}
	return db
}

func i64(v int64) *int64 { return &v }
func sp(s string) *string { return &s }

func TestUpsertSnapshotsWithArrays(t *testing.T) {
	db := openTestDB(t)
	defer db.Close()

	rows := []SnapshotRow{
		{
			Source: "daily", SnapshotDate: "2026-01-01", Rank: 1, Repo: "owner/a",
			RepoURL: "https://github.com/owner/a", Stars: i64(100), Tags: []string{"go", "cli"},
			MentionPlatforms: []string{"x", "reddit"},
		},
		{
			Source: "daily", SnapshotDate: "2026-01-01", Rank: 2, Repo: "owner/b",
			RepoURL: "https://github.com/owner/b", Stars: i64(50), Tags: nil,
			MentionPlatforms: []string{},
		},
	}
	if n, err := UpsertSnapshots(db, rows); err != nil || n != 2 {
		t.Fatalf("UpsertSnapshots 失败: n=%d err=%v", n, err)
	}

	// 幂等覆盖：同一 (source, date, repo) 再写一次应覆盖而非新增。
	rows[0].Stars = i64(200)
	if n, err := UpsertSnapshots(db, rows[:1]); err != nil || n != 1 {
		t.Fatalf("覆盖写入失败: n=%d err=%v", n, err)
	}
	var cnt int
	if err := db.QueryRow(`SELECT COUNT(*) FROM snapshots`).Scan(&cnt); err != nil || cnt != 2 {
		t.Fatalf("期望 2 行，实际 %d (err=%v)", cnt, err)
	}

	// 数组列应以 JSON 文本存储并能解析回来。
	var tags, mentions string
	if err := db.QueryRow(`SELECT tags, mention_platforms FROM snapshots WHERE repo='owner/a'`).
		Scan(&tags, &mentions); err != nil {
		t.Fatalf("读取数组列失败: %v", err)
	}
	if tags != `["go","cli"]` {
		t.Fatalf("tags 序列化不符: %q", tags)
	}
	if mentions != `["x","reddit"]` {
		t.Fatalf("mention_platforms 序列化不符: %q", mentions)
	}
	// 空数组应存为 "[]"。
	var bTags string
	if err := db.QueryRow(`SELECT tags FROM snapshots WHERE repo='owner/b'`).Scan(&bTags); err != nil {
		t.Fatalf("读取空数组失败: %v", err)
	}
	if bTags != "[]" {
		t.Fatalf("空数组应存为 []，实际 %q", bTags)
	}
}

func TestRefreshProfilesCorrelated(t *testing.T) {
	db := openTestDB(t)
	defer db.Close()

	now := time.Now().Format("2006-01-02 15:04:05")
	rows := []SnapshotRow{
		{Source: "daily", SnapshotDate: "2026-01-01", Rank: 1, Repo: "o/a", RepoURL: "https://github.com/o/a", Stars: i64(10), Description: sp("desc a"), CapturedAt: sp(now)},
		{Source: "weekly", SnapshotDate: "2026-01-05", Rank: 3, Repo: "o/a", RepoURL: "https://github.com/o/a", Stars: i64(10), Description: sp("desc a2"), CapturedAt: sp(now)},
		{Source: "daily", SnapshotDate: "2026-01-02", Rank: 2, Repo: "o/b", RepoURL: "https://github.com/o/b", Description: sp("desc b"), CapturedAt: sp(now)},
	}
	if _, err := UpsertSnapshots(db, rows); err != nil {
		t.Fatalf("写入失败: %v", err)
	}

	stats, err := RefreshProfiles(db)
	if err != nil {
		t.Fatalf("RefreshProfiles 失败: %v", err)
	}
	if stats.Inserted != 2 {
		t.Fatalf("期望新增 2 个画像，实际 %d", stats.Inserted)
	}

	// o/a 的 first_seen_source 应是最早日（daily 2026-01-01）所在榜单 "daily"。
	var src, raw, firstSeen string
	if err := db.QueryRow(`SELECT first_seen_source, raw_description, first_seen_at FROM repo_profiles WHERE repo='o/a'`).
		Scan(&src, &raw, &firstSeen); err != nil {
		t.Fatalf("读取画像失败: %v", err)
	}
	if src != "daily" {
		t.Fatalf("first_seen_source 期望 daily，实际 %q", src)
	}
	if raw != "desc a" {
		t.Fatalf("raw_description 期望最早日原文 desc a，实际 %q", raw)
	}
	if !strings.HasPrefix(firstSeen, "2026-01-01") {
		t.Fatalf("first_seen_at 期望以 2026-01-01 开头，实际 %q", firstSeen)
	}

	// 再跑一次应不再新增（幂等）。
	stats2, err := RefreshProfiles(db)
	if err != nil {
		t.Fatalf("二次 RefreshProfiles 失败: %v", err)
	}
	if stats2.Inserted != 0 {
		t.Fatalf("二次运行不应新增，实际 %d", stats2.Inserted)
	}

	// 补英文原文：o/b 已有 raw_description，不应被覆盖为 NULL。
	if _, err := db.Exec(`UPDATE repo_profiles SET raw_description = NULL WHERE repo='o/b'`); err != nil {
		t.Fatalf("清空 o/b 原文失败: %v", err)
	}
	if _, err := RefreshProfiles(db); err != nil {
		t.Fatalf("补原文失败: %v", err)
	}
	var rawB sql.NullString
	if err := db.QueryRow(`SELECT raw_description FROM repo_profiles WHERE repo='o/b'`).Scan(&rawB); err != nil {
		t.Fatalf("读取 o/b 原文失败: %v", err)
	}
	if !rawB.Valid || rawB.String != "desc b" {
		t.Fatalf("o/b 原文应补为 desc b，实际 %v", rawB)
	}
}

func TestSetGetProfileZH(t *testing.T) {
	db := openTestDB(t)
	defer db.Close()

	if err := SetProfileZH(db, "o/a", "中文描述", "解决问题", time.Now()); err != nil {
		t.Fatalf("SetProfileZH 失败: %v", err)
	}
	desc, prob, ok, err := GetProfileZH(db, "o/a")
	if err != nil || !ok {
		t.Fatalf("GetProfileZH 失败: ok=%v err=%v", ok, err)
	}
	if desc != "中文描述" || prob != "解决问题" {
		t.Fatalf("解读内容不符: %q / %q", desc, prob)
	}

	// 不存在的仓库创建时兜底 repo_url。
	var url string
	if err := db.QueryRow(`SELECT repo_url FROM repo_profiles WHERE repo='o/a'`).Scan(&url); err != nil {
		t.Fatalf("读取 url 失败: %v", err)
	}
	if url != "https://github.com/o/a" {
		t.Fatalf("repo_url 兜底不符: %q", url)
	}

	// 覆盖只更新解读，不动 repo_url。
	if err := SetProfileZH(db, "o/a", "新描述", "新问题", time.Now()); err != nil {
		t.Fatalf("覆盖失败: %v", err)
	}
	if err := db.QueryRow(`SELECT repo_url FROM repo_profiles WHERE repo='o/a'`).Scan(&url); err != nil {
		t.Fatalf("读取 url 失败: %v", err)
	}
	if url != "https://github.com/o/a" {
		t.Fatalf("覆盖不应改 url，实际 %q", url)
	}
}

func TestPendingAndBackfill(t *testing.T) {
	db := openTestDB(t)
	defer db.Close()
	now := time.Now()

	// 先造两个有原文但无解读的画像。
	if _, err := db.Exec(`INSERT INTO repo_profiles(repo, repo_url, first_seen_at, raw_description) VALUES('o/a','u/a','2026-01-01','ra')`); err != nil {
		t.Fatalf("插入画像失败: %v", err)
	}
	if _, err := db.Exec(`INSERT INTO repo_profiles(repo, repo_url, first_seen_at, raw_description) VALUES('o/b','u/b','2026-01-02','rb')`); err != nil {
		t.Fatalf("插入画像失败: %v", err)
	}

	pending, err := PendingProfiles(db, 10)
	if err != nil {
		t.Fatalf("PendingProfiles 失败: %v", err)
	}
	if len(pending) != 2 {
		t.Fatalf("期望 2 条待写，实际 %d", len(pending))
	}

	stats, err := BackfillProfiles(db, []ProfileZH{
		{Repo: "o/a", DescriptionZH: "甲", ProblemSolvedZH: "乙"},
	}, now)
	if err != nil {
		t.Fatalf("BackfillProfiles 失败: %v", err)
	}
	if stats.Filled != 1 {
		t.Fatalf("期望补 1 条，实际 %+v", stats)
	}

	// 已补的不应再出现在待写列表。
	pending2, err := PendingProfiles(db, 10)
	if err != nil {
		t.Fatalf("二次 PendingProfiles 失败: %v", err)
	}
	if len(pending2) != 1 {
		t.Fatalf("期望还剩 1 条待写，实际 %d", len(pending2))
	}
}

// 抓取后一次补全只认本次快照：跨榜去重、排除已补仓库与历史日期，
// 且画像缺英文原文时应回退快照描述，避免刚上榜的仓库被跳过。
func TestPendingProfilesForDate(t *testing.T) {
	db := openTestDB(t)
	defer db.Close()

	rows := []string{
		`INSERT INTO snapshots(source,snapshot_date,rank,repo,repo_url,description) VALUES('daily','2026-11-24',1,'o/a','u/a','desc a')`,
		`INSERT INTO snapshots(source,snapshot_date,rank,repo,repo_url,description) VALUES('weekly','2026-11-24',1,'o/a','u/a','desc a')`,
		`INSERT INTO snapshots(source,snapshot_date,rank,repo,repo_url,description) VALUES('daily','2026-11-24',2,'o/b','u/b','desc b')`,
		`INSERT INTO snapshots(source,snapshot_date,rank,repo,repo_url,description) VALUES('daily','2026-11-23',1,'o/old','u/old','desc old')`,
		`INSERT INTO repo_profiles(repo,repo_url,description_zh) VALUES('o/b','u/b','已补')`,
	}
	for _, q := range rows {
		if _, err := db.Exec(q); err != nil {
			t.Fatalf("造数失败 %s: %v", q, err)
		}
	}

	got, err := PendingProfilesForDate(db, "2026-11-24")
	if err != nil {
		t.Fatalf("PendingProfilesForDate 失败: %v", err)
	}
	if len(got) != 1 || got[0].Repo != "o/a" {
		t.Fatalf("期望只剩 o/a 一条，实际 %+v", got)
	}
	if got[0].RawDescription != "desc a" {
		t.Fatalf("英文原文应回退到快照描述，实际 %q", got[0].RawDescription)
	}
	if _, err := PendingProfilesForDate(db, "  "); err == nil {
		t.Fatal("空日期应报错")
	}
}
