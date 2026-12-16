// Package liked 提供音乐曲目的本地「红心 / 喜欢」持久化能力。
//
// 设计要点（与 internal/favorites 同构，共用工作台库）：
//   - 身份 = track_id（曲库服务侧曲目标识），与来源无关（同一曲目只存一条）；
//   - 纯快照语义：红心时抓拍一份展示字段（标题 / 歌手 / 专辑 / 封面 / 时长），
//     即使日后曲库下架或无网络，「我喜欢的音乐」页仍可完整渲染，不回查曲库；
//   - 本地为准：红心状态先落本地库，云端同步是「尽力而为」，失败不影响本地结果。
//
// 术语说明（见 GLOSSARY.md）：本项目的「收藏」专指仓库收藏；音乐侧账号下曲目的
// 红心状态称「喜欢」，与云端「我喜欢的音乐」歌单语义一致，故本包命名为 liked。
//
// 工作台库模式下由 cli 通过 NewWithDB 传入 store 的共享 *sql.DB，
// 本包只建 music_liked_tracks 表，不接管连接生命周期。
package liked

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

// schemaSQL 建表语句。时间戳为 unix 秒；track_id 唯一保证幂等。
const schemaSQL = `
CREATE TABLE IF NOT EXISTS music_liked_tracks (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    track_id    TEXT    NOT NULL UNIQUE,
    title       TEXT    NOT NULL DEFAULT '',
    artist      TEXT    NOT NULL DEFAULT '',
    album       TEXT    NOT NULL DEFAULT '',
    cover_url   TEXT    NOT NULL DEFAULT '',
    duration_ms INTEGER NOT NULL DEFAULT 0,
    created_at  INTEGER NOT NULL
);
`

// Track 一条本地红心曲目快照（与前端 types/music.ts 的 MusicLikedTrack 对应）。
type Track struct {
	TrackID   string `json:"track_id"`
	Title     string `json:"title"`
	Artist    string `json:"artist"`
	Album     string `json:"album"`
	CoverURL  string `json:"cover_url"`
	Duration  int    `json:"duration_ms"`
	CreatedAt int64  `json:"created_at"`
}

// Service 封装本地红心的 SQLite 存储与全部读写逻辑。
// 共享连接（NewWithDB）由 store 统一关闭，本服务不负责关闭。
type Service struct {
	db     *sql.DB
	ownsDB bool
}

// New 打开（必要时创建）位于 path 的 SQLite 库并初始化表结构。
// 仅用于单测或独立运行；应用装配请用 NewWithDB 复用工作台库连接。
func New(path string) (*Service, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, fmt.Errorf("打开红心库 %s 失败: %w", path, err)
	}
	s, err := newWithDB(db, true)
	if err != nil {
		_ = db.Close()
		return nil, err
	}
	return s, nil
}

// NewWithDB 复用已有的共享连接（工作台库 ~/.bailiwork/baili-work.db），只初始化红心表结构，
// 不接管连接生命周期；关闭由 store.Store.Close 统一负责。
func NewWithDB(db *sql.DB) (*Service, error) {
	if db == nil {
		return nil, errors.New("共享数据库连接不能为空")
	}
	return newWithDB(db, false)
}

func newWithDB(db *sql.DB, owns bool) (*Service, error) {
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("连接红心库失败: %w", err)
	}
	if _, err := db.Exec(schemaSQL); err != nil {
		return nil, fmt.Errorf("初始化红心表失败: %w", err)
	}
	return &Service{db: db, ownsDB: owns}, nil
}

// Close 关闭数据库连接。共享连接（NewWithDB）由 store 统一关闭，这里是空操作。
func (s *Service) Close() error {
	if s.db == nil || !s.ownsDB {
		return nil
	}
	return s.db.Close()
}

// Add 红心一首曲目（幂等）。已红心时只更新展示快照，保留首次红心时间 created_at，
// 因此「重加」不会改变它在「我喜欢的音乐」列表里的默认排序位置。
func (s *Service) Add(t Track) error {
	t.TrackID = strings.TrimSpace(t.TrackID)
	if t.TrackID == "" {
		return errors.New("曲目标识不能为空")
	}
	now := time.Now().Unix()
	_, err := s.db.Exec(`
		INSERT INTO music_liked_tracks(
			track_id, title, artist, album, cover_url, duration_ms, created_at
		) VALUES(?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(track_id) DO UPDATE SET
			title=excluded.title,
			artist=excluded.artist,
			album=excluded.album,
			cover_url=excluded.cover_url,
			duration_ms=excluded.duration_ms,
			created_at=music_liked_tracks.created_at`,
		t.TrackID, t.Title, t.Artist, t.Album, t.CoverURL, t.Duration, now,
	)
	if err != nil {
		return fmt.Errorf("写入红心曲目失败: %w", err)
	}
	return nil
}

// Remove 取消红心；曲目不存在时视为成功（幂等）。
func (s *Service) Remove(trackID string) error {
	trackID = strings.TrimSpace(trackID)
	if trackID == "" {
		return errors.New("曲目标识不能为空")
	}
	if _, err := s.db.Exec("DELETE FROM music_liked_tracks WHERE track_id = ?", trackID); err != nil {
		return fmt.Errorf("取消红心失败: %w", err)
	}
	return nil
}

// List 返回全部红心曲目，按红心时间倒序（最近红心的在最前）。
func (s *Service) List() ([]Track, error) {
	rows, err := s.db.Query(`
		SELECT track_id, title, artist, album, cover_url, duration_ms, created_at
		FROM music_liked_tracks ORDER BY created_at DESC, id DESC`)
	if err != nil {
		return nil, fmt.Errorf("查询红心列表失败: %w", err)
	}
	defer rows.Close()

	out := make([]Track, 0, 16)
	for rows.Next() {
		var t Track
		if err := rows.Scan(
			&t.TrackID, &t.Title, &t.Artist, &t.Album, &t.CoverURL, &t.Duration, &t.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("读取红心行失败: %w", err)
		}
		out = append(out, t)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("遍历红心列表失败: %w", err)
	}
	return out, nil
}

// Exists 判断某曲目是否已红心。
func (s *Service) Exists(trackID string) (bool, error) {
	trackID = strings.TrimSpace(trackID)
	if trackID == "" {
		return false, nil
	}
	var n int
	if err := s.db.QueryRow("SELECT COUNT(*) FROM music_liked_tracks WHERE track_id = ?", trackID).Scan(&n); err != nil {
		return false, fmt.Errorf("查询红心状态失败: %w", err)
	}
	return n > 0, nil
}
