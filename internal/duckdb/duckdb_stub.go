//go:build !duckdb

// Package duckdb 提供分析 / 榜单库（DuckDB）访问能力。
//
// 本文件是「未启用 DuckDB 构建」时的占位实现：DuckDB 绑定为 CGO 依赖，
// 为避免在无 C 工具链的环境拉垮整个模块编译，真正的 CGO 实现放在
// duckdb_cgo.go（仅 //go:build duckdb 时参与编译）。
//
// 为保证调用方在两种构建下都能编译，本占位实现刻意与 duckdb_cgo.go 暴露
// 完全一致的方法集（Open/Close/Conn/Path）；默认构建下这些方法返回零值或
// ErrNotCompiled。榜单数据以 DuckDB 为唯一来源，因此 cli 会在 Open 失败时
// 直接终止启动，而不是带着空数据继续跑。
package duckdb

import (
	"database/sql"
	"errors"
)

// ErrNotCompiled 表示当前构建未包含 DuckDB 支持（未用 -tags duckdb 编译）。
var ErrNotCompiled = errors.New("DuckDB 支持未编译进本构建，请用 -tags duckdb 重新构建")

// DB 是 DuckDB 连接的占位类型（未启用 DuckDB 构建时为空实现）。
type DB struct{}

// Open 在未启用 DuckDB 的构建中始终返回 ErrNotCompiled；返回非 nil 的 *DB 以便
// 调用方在忽略错误时仍可安全调用 Conn() 而不会空指针。
func Open(path string) (*DB, error) {
	return &DB{}, ErrNotCompiled
}

// Close 空实现，未启用 DuckDB 时无需关闭任何连接。
func (db *DB) Close() error {
	return nil
}

// Conn 默认构建下返回 nil（未启用 DuckDB）。
func (db *DB) Conn() *sql.DB {
	return nil
}

// Path 默认构建下返回空字符串。
func (db *DB) Path() string {
	return ""
}
