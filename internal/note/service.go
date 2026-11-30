// Package note 提供工作台内的笔记服务：Markdown 正文、标签与本地图片资源。
//
// 笔记正文复用工作台库已预留的 journal 表，图片则以独立文件落在用户目录下，
// 正文只保存 assets/<uuid>.<ext> 相对引用。服务复用装配层注入的共享 *sql.DB，
// 不接管连接生命周期；图片目录由调用方给出绝对路径。
package note

import (
	"bytes"
	"crypto/rand"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	// MaxAssetBytes 单张图片上限：20 MB。
	MaxAssetBytes = 20 << 20
	// AssetRefPrefix 是正文中图片引用的固定前缀。
	AssetRefPrefix = "assets/"
	// AssetURLPrefix 是 WebView 内访问笔记图片的本地路由前缀。
	// 由 AssetMiddleware 拦截并从用户目录读取，避免 WebView 以应用 cwd 解析相对路径。
	AssetURLPrefix = "/__notes_assets/"
	// maxExcerptRunes 列表摘要长度（按 rune 计，避免截断中文字符）。
	maxExcerptRunes = 120
)

var (
	// ErrNotFound 笔记不存在（或已被软删除）。
	ErrNotFound = errors.New("笔记不存在")
	// ErrAssetTooLarge 图片超过 20 MB 上限。
	ErrAssetTooLarge = errors.New("图片超过 20 MB 上限")
	// ErrAssetType 图片格式不在白名单内。
	ErrAssetType = errors.New("不支持的图片格式，仅支持 png/jpg/jpeg/gif/webp/bmp")
	// ErrAssetName 图片引用不合法（防路径穿越）。
	ErrAssetName = errors.New("非法的图片引用")
)

// assetTypes 图片扩展名 → Content-Type 白名单。
var assetTypes = map[string]string{
	"png":  "image/png",
	"jpg":  "image/jpeg",
	"jpeg": "image/jpeg",
	"gif":  "image/gif",
	"webp": "image/webp",
	"bmp":  "image/bmp",
}

// Note 一篇笔记的完整内容。
type Note struct {
	ID        int64    `json:"id"`
	Title     string   `json:"title"`
	Body      string   `json:"body"`
	Tags      []string `json:"tags"`
	CreatedAt int64    `json:"createdAt"` // unix 秒
	UpdatedAt int64    `json:"updatedAt"` // unix 秒
	DeletedAt int64    `json:"deletedAt"` // unix 秒；0 表示未删除
}

// Summary 笔记列表项：只带摘要，不返回整篇正文。
type Summary struct {
	ID        int64    `json:"id"`
	Title     string   `json:"title"`
	Tags      []string `json:"tags"`
	Excerpt   string   `json:"excerpt"`
	CreatedAt int64    `json:"createdAt"`
	UpdatedAt int64    `json:"updatedAt"`
	DeletedAt int64    `json:"deletedAt"`
}

// Service 封装笔记的 SQLite 读写与图片资源管理。
type Service struct {
	db        *sql.DB
	assetsDir string
}

// NewWithDB 在共享连接上初始化笔记表结构，返回笔记服务。
//
// journal 表由 store 包预留，这里再次 CREATE IF NOT EXISTS 以保证服务可独立测试；
// 旧库缺少 deleted_at 列时幂等补齐，已有则忽略 duplicate column 错误。
// assetsDir 必须是绝对路径，由调用方从 userdir 解析。
func NewWithDB(db *sql.DB, assetsDir string) (*Service, error) {
	if db == nil {
		return nil, errors.New("共享数据库连接不能为空")
	}
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("连接工作台库失败: %w", err)
	}
	const schema = `
CREATE TABLE IF NOT EXISTS journal (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    title       TEXT,
    body        TEXT,
    tags        TEXT,
    created_at  TIMESTAMP NOT NULL,
    updated_at  TIMESTAMP NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_journal_updated ON journal(updated_at);
`
	if _, err := db.Exec(schema); err != nil {
		return nil, fmt.Errorf("初始化笔记表失败: %w", err)
	}
	if _, err := db.Exec("ALTER TABLE journal ADD COLUMN deleted_at TIMESTAMP"); err != nil {
		if !strings.Contains(err.Error(), "duplicate column") {
			return nil, fmt.Errorf("迁移笔记软删除列失败: %w", err)
		}
	}
	if assetsDir == "" || !filepath.IsAbs(assetsDir) {
		return nil, fmt.Errorf("图片资源目录必须是绝对路径，收到 %q", assetsDir)
	}
	if err := os.MkdirAll(assetsDir, 0o755); err != nil {
		return nil, fmt.Errorf("创建图片资源目录失败: %w", err)
	}
	return &Service{db: db, assetsDir: assetsDir}, nil
}

// AssetsDir 返回图片资源目录（绝对路径）。
func (s *Service) AssetsDir() string { return s.assetsDir }

// Create 新建一篇空笔记，默认标题「无标题笔记」。
func (s *Service) Create(title string) (*Note, error) {
	title = strings.TrimSpace(title)
	if title == "" {
		title = "无标题笔记"
	}
	now := time.Now().Unix()
	res, err := s.db.Exec(
		"INSERT INTO journal(title, body, tags, created_at, updated_at) VALUES(?, ?, ?, ?, ?)",
		title, "", "[]", now, now,
	)
	if err != nil {
		return nil, fmt.Errorf("新建笔记失败: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return nil, fmt.Errorf("读取新笔记 ID 失败: %w", err)
	}
	return &Note{ID: id, Title: title, Body: "", Tags: []string{}, CreatedAt: now, UpdatedAt: now}, nil
}

// Get 按 ID 读取一篇未删除笔记（含完整正文）。
func (s *Service) Get(id int64) (*Note, error) {
	const q = `SELECT id, COALESCE(title,''), COALESCE(body,''), COALESCE(tags,'[]'),
		COALESCE(CAST(created_at AS INTEGER), 0),
		COALESCE(CAST(updated_at AS INTEGER), 0),
		COALESCE(CAST(deleted_at AS INTEGER), 0)
		FROM journal WHERE id = ? AND deleted_at IS NULL`
	n := &Note{Tags: []string{}}
	var tagsRaw string
	err := s.db.QueryRow(q, id).Scan(
		&n.ID, &n.Title, &n.Body, &tagsRaw,
		&n.CreatedAt, &n.UpdatedAt, &n.DeletedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("读取笔记失败: %w", err)
	}
	if err := jsonTags(tagsRaw, &n.Tags); err != nil {
		n.Tags = []string{}
	}
	return n, nil
}

// ListOptions 笔记列表筛选条件。
type ListOptions struct {
	Query         string // 匹配标题或正文
	Tag           string // 只保留含该标签的笔记
	IncludeDeleted bool  // true = 回收站；false = 正常笔记
}

// List 按更新时间倒序返回笔记摘要。
func (s *Service) List(opt ListOptions) ([]Summary, error) {
	where := "deleted_at IS NULL"
	if opt.IncludeDeleted {
		where = "deleted_at IS NOT NULL"
	}
	args := []any{}
	if q := strings.TrimSpace(opt.Query); q != "" {
		like := "%" + escapeLike(q) + "%"
		where += " AND (title LIKE ? ESCAPE '\\' OR body LIKE ? ESCAPE '\\')"
		args = append(args, like, like)
	}
	q := `SELECT id, COALESCE(title,''), COALESCE(tags,'[]'), COALESCE(body,''),
		COALESCE(CAST(created_at AS INTEGER), 0),
		COALESCE(CAST(updated_at AS INTEGER), 0),
		COALESCE(CAST(deleted_at AS INTEGER), 0)
		FROM journal WHERE ` + where + ` ORDER BY updated_at DESC`
	rows, err := s.db.Query(q, args...)
	if err != nil {
		return nil, fmt.Errorf("查询笔记列表失败: %w", err)
	}
	defer rows.Close()

	tag := strings.TrimSpace(opt.Tag)
	out := make([]Summary, 0)
	for rows.Next() {
		var item Summary
		var body, tagsRaw string
		item.Tags = []string{}
		if err := rows.Scan(
			&item.ID, &item.Title, &tagsRaw, &body,
			&item.CreatedAt, &item.UpdatedAt, &item.DeletedAt,
		); err != nil {
			return nil, fmt.Errorf("读取笔记列表行失败: %w", err)
		}
		if err := jsonTags(tagsRaw, &item.Tags); err != nil {
			// 旧数据的 tags 可能不是 JSON，按空标签处理，不让单条脏数据拖垮列表。
			item.Tags = []string{}
		}
		if tag != "" && !containsTag(item.Tags, tag) {
			continue
		}
		item.Excerpt = excerpt(body)
		out = append(out, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("遍历笔记列表失败: %w", err)
	}
	return out, nil
}

// Update 更新标题、正文与标签；tagsJSON 为 JSON 字符串数组。
func (s *Service) Update(id int64, title, body, tagsJSON string) error {
	title = strings.TrimSpace(title)
	if title == "" {
		title = "无标题笔记"
	}
	tags, err := parseTags(tagsJSON)
	if err != nil {
		return err
	}
	res, err := s.db.Exec(
		"UPDATE journal SET title = ?, body = ?, tags = ?, updated_at = ? WHERE id = ? AND deleted_at IS NULL",
		title, body, string(mustJSONTags(tags)), time.Now().Unix(), id,
	)
	if err != nil {
		return fmt.Errorf("保存笔记失败: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

// SoftDelete 把笔记移入回收站（幂等：已删除视为成功）。
func (s *Service) SoftDelete(id int64) error {
	now := time.Now().Unix()
	res, err := s.db.Exec("UPDATE journal SET deleted_at = ?, updated_at = ? WHERE id = ? AND deleted_at IS NULL", now, now, id)
	if err != nil {
		return fmt.Errorf("删除笔记失败: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		// 已删除或不存在：都按幂等成功处理，前端刷新列表即可。
		return nil
	}
	return nil
}

// Restore 从回收站恢复笔记。
func (s *Service) Restore(id int64) error {
	res, err := s.db.Exec("UPDATE journal SET deleted_at = NULL, updated_at = ? WHERE id = ? AND deleted_at IS NOT NULL", time.Now().Unix(), id)
	if err != nil {
		return fmt.Errorf("恢复笔记失败: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

// Purge 彻底删除笔记行。图片资源不清理（见 ADR-0007）。
func (s *Service) Purge(id int64) error {
	res, err := s.db.Exec("DELETE FROM journal WHERE id = ?", id)
	if err != nil {
		return fmt.Errorf("彻底删除笔记失败: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

// SaveAsset 保存一张图片，返回正文可用的相对引用 assets/<uuid>.<ext>。
//
// dataBase64 为不含 data URL 前缀的纯 base64 字符串；ext 为扩展名（可带前导点）。
func (s *Service) SaveAsset(dataBase64, ext string) (string, error) {
	ext = strings.ToLower(strings.TrimPrefix(strings.TrimSpace(ext), "."))
	if _, ok := assetTypes[ext]; !ok {
		return "", ErrAssetType
	}
	data, err := base64.StdEncoding.DecodeString(strings.TrimSpace(dataBase64))
	if err != nil {
		return "", fmt.Errorf("图片数据格式错误: %w", err)
	}
	if len(data) == 0 {
		return "", errors.New("图片数据为空")
	}
	if len(data) > MaxAssetBytes {
		return "", ErrAssetTooLarge
	}
	if !looksLikeImage(data, ext) {
		return "", ErrAssetType
	}
	var id [16]byte
	if _, err := rand.Read(id[:]); err != nil {
		return "", fmt.Errorf("生成图片文件名失败: %w", err)
	}
	name := hex.EncodeToString(id[:]) + "." + ext
	if err := os.WriteFile(filepath.Join(s.assetsDir, name), data, 0o644); err != nil {
		return "", fmt.Errorf("写入图片失败: %w", err)
	}
	return AssetRefPrefix + name, nil
}

// AssetMiddleware 为 Wails 资产服务器提供笔记图片路由。
//
// 只拦截 GET /__notes_assets/<文件名>，其余请求原样交给下一个 handler。
// 文件名必须是 32 位十六进制 + 白名单扩展名，杜绝路径穿越。
func (s *Service) AssetMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || !strings.HasPrefix(r.URL.Path, AssetURLPrefix) {
			next.ServeHTTP(w, r)
			return
		}
		name := strings.TrimPrefix(r.URL.Path, AssetURLPrefix)
		if !validAssetName(name) {
			http.NotFound(w, r)
			return
		}
		f, err := os.Open(filepath.Join(s.assetsDir, name))
		if err != nil {
			http.NotFound(w, r)
			return
		}
		defer f.Close()
		w.Header().Set("Content-Type", assetTypes[strings.ToLower(filepath.Ext(name)[1:])])
		w.Header().Set("Cache-Control", "public, max-age=86400")
		http.ServeContent(w, r, name, time.Time{}, f)
	})
}

// validAssetName 校验文件名形如 <32 hex>.<白名单扩展名>。
func validAssetName(name string) bool {
	i := strings.LastIndexByte(name, '.')
	if i != 32 || i < 0 {
		return false
	}
	for _, c := range name[:i] {
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f')) {
			return false
		}
	}
	_, ok := assetTypes[strings.ToLower(name[i+1:])]
	return ok
}

// looksLikeImage 按文件头做最小格式校验，避免把任意文件改扩展名后当图片写入。
func looksLikeImage(data []byte, ext string) bool {
	switch ext {
	case "png":
		return len(data) >= 8 && bytes.Equal(data[:8], []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n'})
	case "jpg", "jpeg":
		return len(data) >= 3 && data[0] == 0xFF && data[1] == 0xD8 && data[2] == 0xFF
	case "gif":
		return len(data) >= 6 && (string(data[:6]) == "GIF87a" || string(data[:6]) == "GIF89a")
	case "webp":
		return len(data) >= 12 && string(data[:4]) == "RIFF" && string(data[8:12]) == "WEBP"
	case "bmp":
		return len(data) >= 2 && data[0] == 'B' && data[1] == 'M'
	}
	return false
}

// escapeLike 转义 LIKE 通配符，让搜索词按字面匹配。
func escapeLike(s string) string {
	s = strings.ReplaceAll(s, `\`, `\\`)
	s = strings.ReplaceAll(s, `%`, `\%`)
	s = strings.ReplaceAll(s, `_`, `\_`)
	return s
}

// excerpt 把 Markdown 正文压成一行纯文本摘要。
func excerpt(body string) string {
	body = strings.ReplaceAll(body, "\r", "")
	lines := strings.Split(body, "\n")
	var b strings.Builder
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "```") || strings.HasPrefix(line, "![](") {
			continue
		}
		line = strings.TrimLeft(line, "#>*-+ ")
		line = strings.ReplaceAll(line, "```", "")
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if b.Len() > 0 {
			b.WriteByte(' ')
		}
		b.WriteString(line)
		if utf8.RuneCountInString(b.String()) >= maxExcerptRunes {
			break
		}
	}
	r := []rune(b.String())
	if len(r) > maxExcerptRunes {
		return string(r[:maxExcerptRunes]) + "…"
	}
	return string(r)
}

// containsTag 大小写敏感地判断标签是否存在。
func containsTag(tags []string, want string) bool {
	for _, t := range tags {
		if t == want {
			return true
		}
	}
	return false
}
