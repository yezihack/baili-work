// Package store 提供纯 Go（无 CGO）的统一本地 SQLite 存储。
//
// 自工作台库改造起，配置 / 密钥 / 笔记 / TODO / 收藏全部业务表共用同一个
// ~/.bailiwork/baili-work.db 文件与同一个 *sql.DB 连接：本包负责打开连接并建
// settings / secrets / journal 表，todo 与 favorites 包通过 DB() 复用该连接
// 各自建表，由本包在应用退出时统一关闭连接。
//
// 驱动：modernc.org/sqlite（纯 Go 实现，不需 C 工具链，保住 Wails 跨平台构建）。
//
// 加密：敏感字段（如 apiKey）经应用层 AES-GCM 加密后落库，明文不落盘。
// 加密实现位于 crypto.go；secrets 表按密文/nonce 两列设计。
package store

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	_ "modernc.org/sqlite"
)

// schemaSQL 建表语句（settings / secrets / journal）。
//
//   - settings：通用 KV，存放 AI 设置（非密部分）等 JSON 串。
//   - secrets ：加密密钥存储；ciphertext/nonce 为 AES-GCM 产物，明文不落盘。
//   - journal ：笔记正文表（由 internal/note 读写）。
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
	kp   KeyProvider
}

// 配置/密钥在 settings / secrets 表中的主键。
const (
	// SettingAI 存放 AI 设置（非密字段）的 KV 键。
	SettingAI = "ai"
	// SettingResourceBar 存放状态栏 / 任务栏资源显示偏好（JSON）。
	SettingResourceBar = "resourceBar"
	// SettingAutoStart 存放「开机启动」开关（"true" / "false"；未设置时默认开启）。
	SettingAutoStart = "autoStart"
	// SettingTheme 存放界面主题模式（"dark" / "light" / "auto"；旧值 "system" 读取时映射为 auto）。
	SettingTheme = "theme"
	// SettingLocale 存放界面语言模式（"auto" / "zh-CN" / "en" / "ja"）。
	SettingLocale = "locale"
	// SettingGeoLocation 缓存「自动」主题的经纬度定位结果（JSON：latitude/longitude/source）。
	SettingGeoLocation = "theme.autoLocation"
	// SettingTrendLastUpdate 记录最近一次「成功采集榜单」的自然日（YYYY-MM-DD，本地时区）。
	// 自动更新与手动「更新数据」共用：同一自然日成功一次后不再重复采集。
	SettingTrendLastUpdate = "trend.lastUpdateDate"
	// SettingModules 存放可插拔模块开关（JSON：modules.Config）。
	// 设置页即时读写；后端服务的真正启停由装配层在启动时读取本键决定。
	SettingModules = "modules"
	// SettingAutoUpdate 存放「自动检查 GitHub 新版本」开关（"true" / "false"；未设置时默认开启）。
	SettingAutoUpdate = "update.autoCheckEnabled"
	// SettingAINewsNotify 存放 AI 新闻额度重置桌面通知配置（JSON）。
	SettingAINewsNotify = "ainews.notify"
	// SettingAINewsSeenResets 存放已提醒过的 AI 额度重置事件基线与状态（JSON），跨重启去重。
	SettingAINewsSeenResets = "ainews.seenResets"
	// SettingHealth 存放健康管理模块的任务列表与全局设置（JSON：health.Config）。
	SettingHealth = "health"
	// SecretAIKey 存放旧版「单档」AI API Key（加密）的 secrets 主键。
	// 多候选配置改用 SecretAIKeys；此键仅作为升级后读取旧数据的兼容来源。
	SecretAIKey = "ai.apiKey"
	// SecretAIKeys 存放多候选 AI 配置的所有 API Key。
	// 值是一个 JSON 字符串数组（顺序与候选列表一致），作为整体加密后落库，
	// 因此每个候选的密钥都不会以明文出现在 settings 表或配置文件里。
	SecretAIKeys = "ai.apiKeys"
	// SecretMusicCredential 存放音乐凭证（扫码登录所得）的 secrets 主键。
	// 与 AI 密钥使用不同键位，互不通用：任一凭证失效或清除都不牵连另一方。
	SecretMusicCredential = "music.credential"
	// SecretMusicSessionJar 存放曲库客户端已登录会话的 Cookie 罐快照（AES-GCM 密文），
	// 取代第三方库默认的明文 cookie.json 落盘，未登录或登出时不保留。
	SecretMusicSessionJar = "music.session_jar"
)

// Open 打开（必要时创建）位于 path 的 SQLite 库，并初始化表结构。
//
// path 为驱动名 "sqlite"（modernc.org/sqlite 注册）对应的数据源名；
// 传相对或绝对文件路径均可，库文件不存在时自动创建。
// kp 为密钥提供方（nil 时使用内置静态密钥 DefaultKeyProvider）。
func Open(path string, kp KeyProvider) (*Store, error) {
	if kp == nil {
		kp = DefaultKeyProvider
	}
	// busy_timeout + WAL 必须作用于连接池中的每一个连接，因此放在 DSN 而非
	// 建连后 Exec：database/sql 会按需新建连接，只对首个连接下 PRAGMA 会漏掉其余连接。
	//  - busy_timeout=5000：写锁被占用时等待最多 5 秒再报 SQLITE_BUSY，消除并发写
	//    （如同时触发 GameProfile 起步笔与 TODO 状态变更）时的 "database is locked"。
	//  - journal_mode=WAL：读不阻塞写、写不阻塞读，进一步降低锁竞争面。
	// 不设 SetMaxOpenConns(1)：仓库内 Atlas/Profile 存在「rows 遍历后再发查询」的
	// 模式，单连接会导致自死锁；WAL + busy_timeout 已足够且无此风险。
	dsn := path + "?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)"
	db, err := sql.Open("sqlite", dsn)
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
	return &Store{db: db, path: path, kp: kp}, nil
}

// GetSetting 读取 KV 设置；不存在时 ok=false、返回空串。
func (s *Store) GetSetting(k string) (string, bool, error) {
	var v string
	err := s.db.QueryRow("SELECT v FROM settings WHERE k = ?", k).Scan(&v)
	if errors.Is(err, sql.ErrNoRows) {
		return "", false, nil
	}
	if err != nil {
		return "", false, fmt.Errorf("读取设置 %s 失败: %w", k, err)
	}
	return v, true, nil
}

// PutSetting 写入/覆盖 KV 设置（自动刷新 updated_at）。
func (s *Store) PutSetting(k, v string) error {
	if _, err := s.db.Exec(
		"INSERT INTO settings(k, v, updated_at) VALUES(?, ?, ?) "+
			"ON CONFLICT(k) DO UPDATE SET v = excluded.v, updated_at = excluded.updated_at",
		k, v, time.Now().UTC()); err != nil {
		return fmt.Errorf("写入设置 %s 失败: %w", k, err)
	}
	return nil
}

// GetSecret 读取并解密命名密钥；不存在时 ok=false、返回空串。
func (s *Store) GetSecret(name string) (string, bool, error) {
	var ct, nonce []byte
	err := s.db.QueryRow(
		"SELECT ciphertext, nonce FROM secrets WHERE name = ?", name,
	).Scan(&ct, &nonce)
	if errors.Is(err, sql.ErrNoRows) {
		return "", false, nil
	}
	if err != nil {
		return "", false, fmt.Errorf("读取密钥 %s 失败: %w", name, err)
	}
	key, err := s.kp.DeriveKey()
	if err != nil {
		return "", false, fmt.Errorf("派生密钥失败: %w", err)
	}
	pt, err := decrypt(key, ct, nonce)
	if err != nil {
		return "", false, fmt.Errorf("解密密钥 %s 失败: %w", name, err)
	}
	return string(pt), true, nil
}

// PutSecret 加密并写入命名密钥（明文不落盘）。
func (s *Store) PutSecret(name, plaintext string) error {
	key, err := s.kp.DeriveKey()
	if err != nil {
		return fmt.Errorf("派生密钥失败: %w", err)
	}
	ct, nonce, err := Seal(key, []byte(plaintext))
	if err != nil {
		return fmt.Errorf("加密密钥 %s 失败: %w", name, err)
	}
	if _, err := s.db.Exec(
		"INSERT INTO secrets(name, ciphertext, nonce, updated_at) VALUES(?, ?, ?, ?) "+
			"ON CONFLICT(name) DO UPDATE SET ciphertext = excluded.ciphertext, "+
			"nonce = excluded.nonce, updated_at = excluded.updated_at",
		name, ct, nonce, time.Now().UTC()); err != nil {
		return fmt.Errorf("写入密钥 %s 失败: %w", name, err)
	}
	return nil
}

// DeleteSecret 删除命名密钥（如用户清空 API Key）。
func (s *Store) DeleteSecret(name string) error {
	if _, err := s.db.Exec("DELETE FROM secrets WHERE name = ?", name); err != nil {
		return fmt.Errorf("删除密钥 %s 失败: %w", name, err)
	}
	return nil
}

// Close 关闭数据库连接。共享连接的生命周期由 Store 拥有，todo / favorites
// 通过 DB() 复用连接时不负责关闭。
func (s *Store) Close() error {
	if s.db == nil {
		return nil
	}
	return s.db.Close()
}

// DB 返回底层共享连接，供装配层把同一个 *sql.DB 交给 todo / favorites 复用，
// 实现「所有 SQLite 数据落在同一个库文件、同一个连接」。
//
// 注意：连接的生命周期由 Store 拥有，调用方不得 Close；应用退出时由
// app.Shutdown 调用 Store.Close 统一关闭。
func (s *Store) DB() *sql.DB {
	return s.db
}
