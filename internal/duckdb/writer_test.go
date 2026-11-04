//go:build duckdb

package duckdb

import (
	"database/sql"
	"testing"
	"time"
)

// openTestDB 打开一个内存 DuckDB 并建表。
func openTestDB(t *testing.T) *DB {
	t.Helper()
	db, err := Open(":memory:")
	if err != nil {
		t.Fatalf("打开内存 DuckDB 失败: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

// strPtr 返回指向 s 的指针。
func strPtr(s string) *string { return &s }

// int64Ptr 返回指向 v 的指针。
func int64Ptr(v int64) *int64 { return &v }

// TestUpsertSnapshots 验证写入与同日重复抓取的幂等覆盖。
func TestUpsertSnapshots(t *testing.T) {
	db := openTestDB(t)
	conn := db.Conn()
	if conn == nil {
		t.Fatal("conn 为空")
	}

	rows := []SnapshotRow{
		{
			Source: "daily", SnapshotDate: "2026-11-04", Rank: 1,
			Repo: "a/b", RepoURL: "https://github.com/a/b",
			Stars: int64Ptr(1441), Score: int64Ptr(982),
			Language: strPtr("Rust"), Description: strPtr("first"),
			Tags: []string{"ai-agent"}, MentionPlatforms: []string{"x"},
			CapturedAt: strPtr("2026-11-04 10:00:00"),
		},
		{
			Source: "daily", SnapshotDate: "2026-11-04", Rank: 2,
			Repo: "c/d", RepoURL: "https://github.com/c/d",
			Stars: int64Ptr(50), Tags: []string{}, MentionPlatforms: []string{},
			CapturedAt: strPtr("2026-11-04 10:00:00"),
		},
	}
	n, err := UpsertSnapshots(conn, rows)
	if err != nil {
		t.Fatalf("写入失败: %v", err)
	}
	if n != 2 {
		t.Fatalf("期望写入 2 行，实际 %d", n)
	}

	// 同日重复抓取：同样的主键应覆盖而非追加。
	rows[0].Stars = int64Ptr(2000)
	rows[0].Description = strPtr("updated")
	n, err = UpsertSnapshots(conn, rows[:1])
	if err != nil {
		t.Fatalf("覆盖写入失败: %v", err)
	}
	if n != 1 {
		t.Fatalf("期望写入 1 行，实际 %d", n)
	}

	var count int
	if err := conn.QueryRow(`SELECT COUNT(*) FROM snapshots`).Scan(&count); err != nil {
		t.Fatalf("统计失败: %v", err)
	}
	if count != 2 {
		t.Fatalf("幂等覆盖后期望 2 行，实际 %d", count)
	}
	var stars int64
	var desc string
	if err := conn.QueryRow(`SELECT stars, description FROM snapshots WHERE repo = 'a/b'`).Scan(&stars, &desc); err != nil {
		t.Fatalf("查询失败: %v", err)
	}
	if stars != 2000 {
		t.Errorf("覆盖后 stars 期望 2000，实际 %d", stars)
	}
	if desc != "updated" {
		t.Errorf("覆盖后 description 期望 updated，实际 %s", desc)
	}
}

// TestUpsertSnapshotsNullableFields 验证空值以 NULL 落库（而非空串）。
func TestUpsertSnapshotsNullableFields(t *testing.T) {
	db := openTestDB(t)
	conn := db.Conn()
	rows := []SnapshotRow{{
		Source: "daily", SnapshotDate: "2026-11-04", Rank: 1,
		Repo: "a/b", RepoURL: "https://github.com/a/b",
		// 全部可选字段留空
		Tags: []string{}, MentionPlatforms: []string{},
	}}
	if _, err := UpsertSnapshots(conn, rows); err != nil {
		t.Fatalf("写入失败: %v", err)
	}
	var score sql.NullInt64
	var lang sql.NullString
	var tags **[]any
	if err := conn.QueryRow(`SELECT score, language, tags FROM snapshots WHERE repo='a/b'`).
		Scan(&score, &lang, &tags); err != nil {
		t.Fatalf("查询失败: %v", err)
	}
	if score.Valid {
		t.Errorf("未提供的 score 应为 NULL，实际 %d", score.Int64)
	}
	if lang.Valid {
		t.Errorf("未提供的 language 应为 NULL，实际 %q", lang.String)
	}
	if tags == nil || *tags == nil || len(**tags) != 0 {
		t.Errorf("tags 应为空数组，实际 %v", tags)
	}
}

// TestRefreshProfiles 验证画像维护：新仓库补齐、英文原文同步。
func TestRefreshProfiles(t *testing.T) {
	db := openTestDB(t)
	conn := db.Conn()

	// a/b 先在 daily 出现，次日又在 weekly 出现；c/d 只在 daily 出现。
	rows := []SnapshotRow{
		{Source: "daily", SnapshotDate: "2026-10-31", Rank: 1, Repo: "a/b",
			RepoURL: "https://github.com/a/b", Description: strPtr("desc a")},
		{Source: "daily", SnapshotDate: "2026-10-31", Rank: 2, Repo: "c/d",
			RepoURL: "https://github.com/c/d", Description: strPtr("desc c")},
		{Source: "weekly", SnapshotDate: "2026-11-04", Rank: 1, Repo: "a/b",
			RepoURL: "https://github.com/a/b", Description: strPtr("desc a")},
	}
	if _, err := UpsertSnapshots(conn, rows); err != nil {
		t.Fatalf("写入失败: %v", err)
	}

	stats, err := RefreshProfiles(conn)
	if err != nil {
		t.Fatalf("RefreshProfiles 失败: %v", err)
	}
	if stats.Inserted != 2 {
		t.Errorf("期望新增 2 个画像，实际 %d", stats.Inserted)
	}
	if stats.Total != 2 {
		t.Errorf("期望累计 2 个画像，实际 %d", stats.Total)
	}

	// a/b 的首次出现应是 2026-10-31 的 daily 榜。
	var firstSeen time.Time
	var firstSource string
	if err := conn.QueryRow(`SELECT first_seen_at, first_seen_source FROM repo_profiles WHERE repo='a/b'`).
		Scan(&firstSeen, &firstSource); err != nil {
		t.Fatalf("查询失败: %v", err)
	}
	if firstSeen.Format("2006-01-02") != "2026-10-31" {
		t.Errorf("a/b first_seen_at 期望 2026-10-31，实际 %s", firstSeen.Format("2006-01-02"))
	}
	if firstSource != "daily" {
		t.Errorf("a/b first_seen_source 期望 daily，实际 %s", firstSource)
	}

	// 重复调用不应重复插入。
	stats2, err := RefreshProfiles(conn)
	if err != nil {
		t.Fatalf("二次 RefreshProfiles 失败: %v", err)
	}
	if stats2.Inserted != 0 {
		t.Errorf("二次调用不应新增画像，实际新增 %d", stats2.Inserted)
	}
	if stats2.Total != 2 {
		t.Errorf("二次调用后总数期望 2，实际 %d", stats2.Total)
	}
}

// TestRefreshProfilesKeepsInterpretation 验证已有中文解读不被覆盖。
func TestRefreshProfilesKeepsInterpretation(t *testing.T) {
	db := openTestDB(t)
	conn := db.Conn()

	if _, err := UpsertSnapshots(conn, []SnapshotRow{{
		Source: "daily", SnapshotDate: "2026-11-04", Rank: 1, Repo: "a/b",
		RepoURL: "https://github.com/a/b", Description: strPtr("english desc"),
	}}); err != nil {
		t.Fatalf("写入失败: %v", err)
	}
	if _, err := RefreshProfiles(conn); err != nil {
		t.Fatalf("RefreshProfiles 失败: %v", err)
	}
	// 写入中文解读
	if err := SetProfileZH(conn, "a/b", "中文简介", "解决的问题", time.Now()); err != nil {
		t.Fatalf("SetProfileZH 失败: %v", err)
	}
	// 再刷新一次，原文与解读都应保持
	if _, err := RefreshProfiles(conn); err != nil {
		t.Fatalf("二次 RefreshProfiles 失败: %v", err)
	}
	var descZH, raw string
	if err := conn.QueryRow(`SELECT description_zh, raw_description FROM repo_profiles WHERE repo='a/b'`).
		Scan(&descZH, &raw); err != nil {
		t.Fatalf("查询失败: %v", err)
	}
	if descZH != "中文简介" {
		t.Errorf("中文解读不应被覆盖，实际 %q", descZH)
	}
	if raw != "english desc" {
		t.Errorf("英文原文不应被覆盖，实际 %q", raw)
	}
}

// TestPendingProfiles 验证待补写解读的仓库查询。
func TestPendingProfiles(t *testing.T) {
	db := openTestDB(t)
	conn := db.Conn()

	if _, err := UpsertSnapshots(conn, []SnapshotRow{
		{Source: "daily", SnapshotDate: "2026-10-31", Rank: 1, Repo: "old/b",
			RepoURL: "https://github.com/old/b", Description: strPtr("old desc")},
		{Source: "daily", SnapshotDate: "2026-11-04", Rank: 1, Repo: "new/a",
			RepoURL: "https://github.com/new/a", Description: strPtr("new desc")},
	}); err != nil {
		t.Fatalf("写入失败: %v", err)
	}
	if _, err := RefreshProfiles(conn); err != nil {
		t.Fatalf("RefreshProfiles 失败: %v", err)
	}

	pending, err := PendingProfiles(conn, 100)
	if err != nil {
		t.Fatalf("PendingProfiles 失败: %v", err)
	}
	if len(pending) != 2 {
		t.Fatalf("期望 2 个待写，实际 %d", len(pending))
	}
	// 按 first_seen_at 倒序：new/a 更新，应排前面
	if pending[0].Repo != "new/a" {
		t.Errorf("期望 new/a 排第一，实际 %s", pending[0].Repo)
	}
	if pending[0].RawDescription != "new desc" {
		t.Errorf("raw_description 期望 new desc，实际 %q", pending[0].RawDescription)
	}

	// 给其中一个写解读后，它应从待办里消失
	if err := SetProfileZH(conn, "new/a", "简介", "问题", time.Now()); err != nil {
		t.Fatalf("SetProfileZH 失败: %v", err)
	}
	pending2, err := PendingProfiles(conn, 100)
	if err != nil {
		t.Fatalf("PendingProfiles 失败: %v", err)
	}
	if len(pending2) != 1 || pending2[0].Repo != "old/b" {
		t.Fatalf("期望只剩 old/b，实际 %+v", pending2)
	}

	// limit 生效
	pending3, err := PendingProfiles(conn, 1)
	if err != nil {
		t.Fatalf("PendingProfiles 失败: %v", err)
	}
	if len(pending3) != 1 {
		t.Errorf("limit=1 期望 1 条，实际 %d", len(pending3))
	}
}
