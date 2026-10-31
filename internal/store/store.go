// Package store 提供纯 Go（无 CGO）的本地 SQLite 存储，
// 承载配置（非密）/ 加密密钥 / 日记本 三类数据。
//
// 驱动：modernc.org/sqlite（纯 Go 实现，不需 C 工具链，保住 Wails 跨平台构建）。
//
// 加密：敏感字段（如 apiKey）经应用层 AES-GCM 加密后落库，明文不落盘。
// 加密实现位于 crypto.go，由 P1 落地；本文件先把表结构建好（secrets 表已按
// 密文/nonce 两列设计），后续业务方法直接复用。
package store

import (
	"database/sql"
	"fmt"

	_ "modernc.org/sqlite"
)

// schemaSQL 建表语句（settings / secrets / journal）。
//
//  - settings：通用 KV，存放 AI 设置（非密部分）等 JSON 串。
//  - secrets ：加密密钥存储；ciphertext/nonce 为 AES-GCM 产物，明文不落盘。
//  - journal ：后续日记本（P4 落地），此处先建表预留 schema。
const schemaSQL = `
CREATE TABLE IF NOT EXISTS settings (
    k           TEXT PRIMARY KEY,
    v           TEXT NOT NULL,
    updated_at  TIMESTAMP NOT NULL
);

CREATE TABLE IF NOT EXISTS secrets (
    name        TEXT PRIMARY KEY,
    ciphertext  BLOB NOT NULL,
    nonce       BLOB NOT NULL,
    updated_at  TIMESTAMP NOT NULL
);

CREATE TABLE IF NOT EXISTS journal (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    title       TEXT,
    body        TEXT,
    tags        TEXT,
    created_at  TIMESTAMP NOT NULL,
    updated_at  TIMESTAMP NOT NULL
);
`

// Store 封装一个 SQLite 数据库连接与若干高层操作。
type Store struct {
	db   *sql.DB
	path string
}

// Open 打开（必要时创建）位于 path 的 SQLite 库，并初始化表结构。
//
// path 为驱动名 "sqlite"（modernc.org/sqlite 注册）对应的数据源名；
// 传相对或绝对文件路径均可，库文件不存在时自动创建。
func Open(path string) (*Store, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, fmt.Errorf("打开 SQLite 库 %s 失败: %w", path, err)
	}
	if err := db.Ping(); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("连接 SQLite 库 %s 失败: %w", path, err)
	}
	if _, err := db.Exec(schemaSQL); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("初始化 SQLite 表结构失败: %w", err)
	}
	return &Store{db: db, path: path}, nil
}

// Close 关闭数据库连接。
func (s *Store) Close() error {
	if s.db == nil {
		return nil
	}
	return s.db.Close()
}

// DB 暴露底层 *sql.DB，供 P1 业务方法（settings/secrets/journal CRUD）直接使用。
func (s *Store) DB() *sql.DB {
	return s.db
}

// Path 返回当前库文件路径。
func (s *Store) Path() string {
	return s.path
}
