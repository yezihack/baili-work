package store

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// migrationMarkerKey 记录已完成迁移的旧库路径，保证重复启动不会重复导入。
const migrationMarkerKey = "migration.legacy.v1"

// migratableTables 是允许搬运的业务表白名单。
// 只认工作台库已知的表，避免把旧库里的任意表 / 系统表带进来，也防止表名注入。
var migratableTables = map[string]bool{
	"settings":  true,
	"secrets":   true,
	"journal":   true,
	"todos":     true,
	"favorites": true,
}

// LegacyDB 描述一个旧版分散库。Tables 为空时自动发现该库中白名单内的表。
type LegacyDB struct {
	Path   string
	Tables []string
}

// MigrateReport 记录一次迁移的结果，供启动日志与排障使用。
type MigrateReport struct {
	Migrated []string // 本次成功迁移的旧库路径
	Skipped  []string // 已迁移过 / 不存在而跳过的路径
	Copied   int64    // 累计导入行数
	Warnings []string // 非致命问题（如某表结构不兼容被跳过）
}

// LegacyPaths 返回旧版分散库可能所在的路径列表（去重、排除 current 本身）。
//
// 旧版默认主库为 ./baili-work.db，todo / favorites 由主库路径派生
// -todo / -favorites 后缀；用户也可能显式配置过其它主库路径，
// 因此同时按 current 派生一份，覆盖两种历史布局。
func LegacyPaths(current string) []LegacyDB {
	candidates := []string{
		"./baili-work.db",
		"./baili-work-todo.db",
		"./baili-work-favorites.db",
	}
	if ext := filepath.Ext(current); ext != "" {
		base := strings.TrimSuffix(current, ext)
		candidates = append(candidates,
			base+ext, // 与 current 相同，会被排除
			base+"-todo"+ext,
			base+"-favorites"+ext,
		)
	}

	cur := filepath.Clean(current)
	seen := map[string]bool{}
	out := make([]LegacyDB, 0, len(candidates))
	for _, p := range candidates {
		c := filepath.Clean(p)
		if c == cur || seen[c] {
			continue
		}
		seen[c] = true
		out = append(out, LegacyDB{Path: p})
	}
	return out
}

// MigrateLegacy 把旧版分散库的数据合并进工作台库。
//
// 设计要点：
//   - 幂等：用 settings 表里的 marker 记录已处理的路径，重复启动不会重复导入；
//     SQL 侧再用 INSERT OR IGNORE 兜底，中途失败重试也不会产生重复行。
//   - 不解密：secrets 表按 ciphertext/nonce 原样搬运，密钥是内置静态密钥，
//     跨文件复制后仍可正常解密。
//   - 不删除旧库：旧文件原地保留作为备份（用户要求数据不丢）。
//   - 单库失败不阻断启动，只记进 Warnings。
//
// 调用前需确保工作台库里三套表都已建好（store.Open + todo.NewWithDB + favorites.NewWithDB），
// 否则目标缺表会被跳过并记 warning。
func (s *Store) MigrateLegacy(legacy []LegacyDB) (MigrateReport, error) {
	var rep MigrateReport

	marker, _, err := s.GetSetting(migrationMarkerKey)
	if err != nil {
		return rep, fmt.Errorf("读取迁移标记失败: %w", err)
	}
	done := map[string]bool{}
	if marker != "" {
		if err := json.Unmarshal([]byte(marker), &done); err != nil {
			done = map[string]bool{}
		}
	}

	for _, l := range legacy {
		if done[l.Path] {
			rep.Skipped = append(rep.Skipped, l.Path)
			continue
		}
		info, statErr := os.Stat(l.Path)
		if statErr != nil || info.IsDir() {
			// 旧库不存在：记进 marker，之后不再重复 stat
			done[l.Path] = true
			rep.Skipped = append(rep.Skipped, l.Path)
			continue
		}

		n, warnings, copyErr := s.attachAndCopy(l)
		if copyErr != nil {
			rep.Warnings = append(rep.Warnings, fmt.Sprintf("%s: %v", l.Path, copyErr))
			continue // 不写 marker，下次启动重试
		}
		rep.Warnings = append(rep.Warnings, warnings...)
		rep.Copied += n
		rep.Migrated = append(rep.Migrated, l.Path)
		done[l.Path] = true
	}

	data, err := json.Marshal(done)
	if err != nil {
		return rep, fmt.Errorf("序列化迁移标记失败: %w", err)
	}
	if err := s.PutSetting(migrationMarkerKey, string(data)); err != nil {
		return rep, fmt.Errorf("写入迁移标记失败: %w", err)
	}
	return rep, nil
}

// attachAndCopy 把单个旧库 ATTACH 到工作台库连接上，按表名逐表搬运。
func (s *Store) attachAndCopy(l LegacyDB) (int64, []string, error) {
	var warnings []string
	if _, err := s.db.Exec("ATTACH DATABASE ? AS legacy", l.Path); err != nil {
		return 0, warnings, fmt.Errorf("附加旧库失败: %w", err)
	}
	defer func() { _, _ = s.db.Exec("DETACH DATABASE legacy") }()

	tables := l.Tables
	if len(tables) == 0 {
		rows, err := s.db.Query(
			`SELECT name FROM legacy.sqlite_master WHERE type='table' AND name NOT LIKE 'sqlite_%' ORDER BY name`,
		)
		if err != nil {
			return 0, warnings, fmt.Errorf("读取旧库表清单失败: %w", err)
		}
		for rows.Next() {
			var name string
			if err := rows.Scan(&name); err != nil {
				rows.Close()
				return 0, warnings, fmt.Errorf("读取旧库表名失败: %w", err)
			}
			tables = append(tables, name)
		}
		if err := rows.Err(); err != nil {
			rows.Close()
			return 0, warnings, fmt.Errorf("遍历旧库表清单失败: %w", err)
		}
		rows.Close()
	}

	var total int64
	for _, t := range tables {
		if !migratableTables[t] {
			continue
		}
		exists, err := tableExists(s.db, t)
		if err != nil {
			return total, warnings, fmt.Errorf("检查表 %s 失败: %w", t, err)
		}
		if !exists {
			warnings = append(warnings, fmt.Sprintf("工作台库缺少表 %s，跳过（%s）", t, l.Path))
			continue
		}

		dstCols, err := tableColumns(s.db, "main", t)
		if err != nil {
			return total, warnings, fmt.Errorf("读取工作台库表 %s 列失败: %w", t, err)
		}
		srcCols, err := tableColumns(s.db, "legacy", t)
		if err != nil {
			return total, warnings, fmt.Errorf("读取旧库表 %s 列失败: %w", t, err)
		}
		n, err := copyTable(s.db, t, dstCols, srcCols)
		if err != nil {
			// 表结构不兼容只跳过该表，不算整个库失败
			warnings = append(warnings, fmt.Sprintf("表 %s 跳过: %v", t, err))
			continue
		}
		total += n
	}
	return total, warnings, nil
}

func tableExists(db *sql.DB, table string) (bool, error) {
	var n int
	err := db.QueryRow(
		`SELECT COUNT(*) FROM main.sqlite_master WHERE type='table' AND name = ?`, table,
	).Scan(&n)
	return n > 0, err
}

// tableColumns 用 LIMIT 0 查询拿列名，避免依赖 PRAGMA 的 schema 前缀语法差异。
func tableColumns(db *sql.DB, schema, table string) ([]string, error) {
	rows, err := db.Query(fmt.Sprintf("SELECT * FROM %s.%q LIMIT 0", schema, table))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return rows.Columns()
}

// copyTable 按目标表的列名从源表 SELECT 同名列，避免列顺序差异导致数据错位。
func copyTable(db *sql.DB, table string, dstCols, srcCols []string) (int64, error) {
	srcSet := make(map[string]bool, len(srcCols))
	for _, c := range srcCols {
		srcSet[c] = true
	}
	quoted := make([]string, 0, len(dstCols))
	for _, c := range dstCols {
		if !srcSet[c] {
			return 0, fmt.Errorf("源表缺少列 %q（目标列：%v）", c, dstCols)
		}
		quoted = append(quoted, fmt.Sprintf("%q", c))
	}
	cols := strings.Join(quoted, ", ")
	q := fmt.Sprintf(
		"INSERT OR IGNORE INTO main.%q (%s) SELECT %s FROM legacy.%q",
		table, cols, cols, table,
	)
	res, err := db.Exec(q)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}
