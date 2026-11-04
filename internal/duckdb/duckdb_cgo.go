//go:build duckdb

// Package duckdb 提供分析 / 榜单库（DuckDB）访问能力。
//
// 本文件仅在带 -tags duckdb 构建时参与编译，引入 CGO 绑定
// github.com/duckdb/duckdb-go/v2，取代外部 Python 采集（见 spec D3）。
// 构建前需在各目标平台准备 C 工具链：
//
//	Windows: TDM-GCC / MSYS2 (gcc)
//	macOS:   clang (Xcode Command Line Tools)
//	Linux:   gcc
//
// 默认（不带 tag）构建走 duckdb_stub.go，不引入 CGO。
package duckdb

import (
	"database/sql"
	"fmt"

	_ "github.com/duckdb/duckdb-go/v2"
)

// DB 封装一个 DuckDB 数据库连接。
type DB struct {
	conn *sql.DB
	path string
}

// Open 打开（必要时创建）位于 path 的 DuckDB 库。
// driver 名为 duckdb-go 注册的 "duckdb"；path 传文件路径即可，库不存在时自动创建。
func Open(path string) (*DB, error) {
	conn, err := sql.Open("duckdb", path)
	if err != nil {
		return nil, fmt.Errorf("打开 DuckDB 库 %s 失败: %w", path, err)
	}
	if err := conn.Ping(); err != nil {
		_ = conn.Close()
		return nil, fmt.Errorf("连接 DuckDB 库 %s 失败: %w", path, err)
	}
	// 幂等建表：读取既有库时无副作用；P3 Go 采集器写入新库时确保表存在。
	if err := InitSchema(conn); err != nil {
		_ = conn.Close()
		return nil, err
	}
	return &DB{conn: conn, path: path}, nil
}

// Close 关闭数据库连接。
func (db *DB) Close() error {
	if db.conn == nil {
		return nil
	}
	return db.conn.Close()
}

// Conn 暴露底层 *sql.DB，供 P2 查询层（snapshots / repo_profiles）直接使用。
func (db *DB) Conn() *sql.DB {
	return db.conn
}

// Path 返回当前库文件路径。
func (db *DB) Path() string {
	return db.path
}
