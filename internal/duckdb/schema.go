package duckdb

import (
	"database/sql"
	"fmt"
)

// SchemaSQL 与 Python 侧 store.py 的 SCHEMA_SQL 保持一致：两张表 + 两个索引。
// 幂等（IF NOT EXISTS），无论何时打开库都安全执行。
//
// 移植自 trendshift-data/scripts/store.py，字段顺序与类型以真实库为准
// （已用本机 Python venv 的 duckdb 对照 trendshift.duckdb 校验）。
const SchemaSQL = `
CREATE TABLE IF NOT EXISTS snapshots (
    source            VARCHAR NOT NULL,
    snapshot_date     DATE    NOT NULL,
    rank              INTEGER NOT NULL,
    repo              VARCHAR NOT NULL,
    repo_url          VARCHAR NOT NULL,
    score             BIGINT,
    stars             BIGINT,
    forks             BIGINT,
    watchers          BIGINT,
    stars_gained      BIGINT,
    forks_gained      BIGINT,
    language          VARCHAR,
    description       VARCHAR,
    repo_created_at   TIMESTAMP,
    tags              VARCHAR[],
    period_label      VARCHAR,
    best_ranking      INTEGER,
    featured_count    INTEGER,
    contributors      INTEGER,
    license_name      VARCHAR,
    mention_platforms VARCHAR[],
    like_count        INTEGER,
    bookmark_count    INTEGER,
    trendshift_repo_id BIGINT,
    captured_at       TIMESTAMP,
    PRIMARY KEY (source, snapshot_date, repo)
);

CREATE TABLE IF NOT EXISTS repo_profiles (
    repo              VARCHAR PRIMARY KEY,
    repo_url          VARCHAR NOT NULL,
    description_zh    VARCHAR,
    problem_solved_zh VARCHAR,
    first_seen_at     DATE,
    first_seen_source VARCHAR,
    profile_updated_at DATE,
    raw_description   VARCHAR
);

CREATE INDEX IF NOT EXISTS idx_snap_repo   ON snapshots (repo);
CREATE INDEX IF NOT EXISTS idx_snap_source ON snapshots (source, snapshot_date);
`

// InitSchema 在已打开的连接上初始化表结构。conn 必须非空。
// 该函数本身不依赖 CGO（只调用 database/sql），由 CGO 构建的 Open 与单测共同复用。
func InitSchema(conn *sql.DB) error {
	if conn == nil {
		return fmt.Errorf("InitSchema: 连接为空")
	}
	if _, err := conn.Exec(SchemaSQL); err != nil {
		return fmt.Errorf("初始化 DuckDB 表结构失败: %w", err)
	}
	return nil
}
