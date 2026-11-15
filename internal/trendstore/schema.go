package trendstore

import (
	"database/sql"
	"fmt"
)

// SchemaSQL 与 Python 侧 store.py 的 SCHEMA_SQL 保持一致：两张表 + 两个索引。
// 幂等（IF NOT EXISTS），无论何时打开库都安全执行。
//
// 移植自 trendshift-data/scripts/store.py，字段顺序与类型以真实库为准。
// 原 DuckDB 的 VARCHAR[] 数组列（tags / mention_platforms）在 SQLite 下改用
// TEXT 存放 JSON 数组字符串；DATE / TIMESTAMP 列保留类型名，modernc.org/sqlite
// 可把它们直接扫描进 sql.NullTime（已用内存 SQLite 验证）。
const SchemaSQL = `
CREATE TABLE IF NOT EXISTS snapshots (
    source            TEXT    NOT NULL,
    snapshot_date     DATE    NOT NULL,
    rank              INTEGER NOT NULL,
    repo              TEXT    NOT NULL,
    repo_url          TEXT    NOT NULL,
    score             BIGINT,
    stars             BIGINT,
    forks             BIGINT,
    watchers          BIGINT,
    stars_gained      BIGINT,
    forks_gained      BIGINT,
    language          TEXT,
    description       TEXT,
    repo_created_at   TIMESTAMP,
    tags              TEXT,
    period_label      TEXT,
    best_ranking      INTEGER,
    featured_count    INTEGER,
    contributors      INTEGER,
    license_name      TEXT,
    mention_platforms TEXT,
    like_count        INTEGER,
    bookmark_count    INTEGER,
    trendshift_repo_id BIGINT,
    captured_at       TIMESTAMP,
    PRIMARY KEY (source, snapshot_date, repo)
);

CREATE TABLE IF NOT EXISTS repo_profiles (
    repo              TEXT PRIMARY KEY,
    repo_url          TEXT NOT NULL,
    description_zh    TEXT,
    problem_solved_zh TEXT,
    first_seen_at     DATE,
    first_seen_source TEXT,
    profile_updated_at DATE,
    raw_description   TEXT
);

CREATE INDEX IF NOT EXISTS idx_snap_repo   ON snapshots (repo);
CREATE INDEX IF NOT EXISTS idx_snap_source ON snapshots (source, snapshot_date);
`

// InitSchema 在已打开的连接上初始化表结构。conn 必须非空。
// 该函数本身不依赖 CGO（只调用 database/sql），SQLite / 内存库测试共用。
func InitSchema(conn *sql.DB) error {
	if conn == nil {
		return fmt.Errorf("InitSchema: 连接为空")
	}
	if _, err := conn.Exec(SchemaSQL); err != nil {
		return fmt.Errorf("初始化工作台库表结构失败: %w", err)
	}
	return nil
}
