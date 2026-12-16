// Package backup 提供工作台数据的一致性热备份与重启期安全恢复能力。
//
// 备份内容覆盖 ~/.bailiwork 下的核心持久化数据：
//   - baili-work.db（通过 SQLite VACUUM INTO 在运行期生成事务一致快照）；
//   - config.yaml（若存在）；
//   - process-names.zh.json（若存在）；
//   - notes/assets/*（笔记图片资源）；
//   - manifest.json（版本、时间、是否含密钥及全量 SHA-256 清单）。
//
// 为规避 Windows 下覆盖已打开 SQLite 文件导致的锁冲突与 WAL 残留，
// 恢复采用「校验 + 自动保留恢复前快照 + 写入暂存目录 + 下次启动前原子替换」的两段式流程。
package backup

import (
	"archive/zip"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

const (
	// SchemaVersion 备份包 manifest 格式版本。
	SchemaVersion = 1

	manifestFileName = "manifest.json"
	dbEntryName      = "baili-work.db"
	configEntryName  = "config.yaml"
	procEntryName    = "process-names.zh.json"
	assetsPrefix     = "notes/assets/"
	pendingFileName  = "pending-restore.json"

	// maxZipFileBytes 单文件解压上限（128 MiB），防止恶意压缩炸弹。
	maxZipFileBytes = 128 << 20
)

// FileEntry 记录备份包内单个文件的校验信息。
type FileEntry struct {
	Path   string `json:"path"`
	Size   int64  `json:"size"`
	SHA256 string `json:"sha256"`
}

// Manifest 是备份包根目录下的自描述校验清单。
type Manifest struct {
	SchemaVersion   int         `json:"schemaVersion"`
	AppVersion      string      `json:"appVersion"`
	CreatedAt       string      `json:"createdAt"`
	IncludesSecrets bool        `json:"includesSecrets"`
	Files           []FileEntry `json:"files"`
}

// ExportOptions 描述一次导出备份的来源与目标参数。
type ExportOptions struct {
	DB               *sql.DB
	DBPath           string
	ConfigPath       string
	ProcessNamesPath string
	NotesAssetsDir   string
	DestZipPath      string
	AppVersion       string
	IncludeSecrets   bool
}

// ExportResult 返回导出备份后的汇总信息。
type ExportResult struct {
	ZipPath         string `json:"zipPath"`
	FileCount       int    `json:"fileCount"`
	TotalBytes      int64  `json:"totalBytes"`
	ZipBytes        int64  `json:"zipBytes"`
	NotesAssetCount int    `json:"notesAssetCount"`
	IncludesSecrets bool   `json:"includesSecrets"`
	CreatedAt       string `json:"createdAt"`
}

// Export 生成工作台数据的完整 ZIP 备份包。
//
// 数据库优先使用 SQLite 原生 VACUUM INTO 在运行期导出事务一致的紧凑单文件副本，
// 避免直接拷贝 WAL 模式库文件丢失未 checkpoint 的事务。
func Export(ctx context.Context, opts ExportOptions) (*ExportResult, error) {
	if strings.TrimSpace(opts.DestZipPath) == "" {
		return nil, errors.New("备份输出路径不能为空")
	}
	if opts.DB == nil && strings.TrimSpace(opts.DBPath) == "" {
		return nil, errors.New("工作台库未就绪，无法导出备份")
	}

	tmpDir, err := os.MkdirTemp("", "bailiwork-backup-*")
	if err != nil {
		return nil, fmt.Errorf("创建临时备份目录失败: %w", err)
	}
	defer func() { _ = os.RemoveAll(tmpDir) }()

	// 1. 生成工作台库一致性快照
	dbSnapshot := filepath.Join(tmpDir, dbEntryName)
	if err := snapshotSQLite(ctx, opts.DB, opts.DBPath, dbSnapshot); err != nil {
		return nil, err
	}

	// 默认剔除 secrets 表，避免把可解密的 AI Key / 音乐凭证带入云盘或共享备份。
	if !opts.IncludeSecrets {
		if err := stripSecretsFromSnapshot(ctx, dbSnapshot); err != nil {
			return nil, err
		}
	}

	// 2. 组装待打包文件列表（相对 ZIP 路径 -> 本机源路径）
	type packItem struct {
		zipPath string
		srcPath string
	}
	items := []packItem{{zipPath: dbEntryName, srcPath: dbSnapshot}}

	if p := strings.TrimSpace(opts.ConfigPath); p != "" && fileExists(p) {
		items = append(items, packItem{zipPath: configEntryName, srcPath: p})
	}
	if p := strings.TrimSpace(opts.ProcessNamesPath); p != "" && fileExists(p) {
		items = append(items, packItem{zipPath: procEntryName, srcPath: p})
	}

	notesAssetCount := 0
	if dir := strings.TrimSpace(opts.NotesAssetsDir); dir != "" {
		if entries, err := os.ReadDir(dir); err == nil {
			for _, ent := range entries {
				if ent.IsDir() || !ent.Type().IsRegular() {
					continue
				}
				name := ent.Name()
				if name == "" || strings.ContainsAny(name, `/\`) {
					continue
				}
				items = append(items, packItem{
					zipPath: assetsPrefix + name,
					srcPath: filepath.Join(dir, name),
				})
				notesAssetCount++
			}
		}
	}
	sort.Slice(items, func(i, j int) bool { return items[i].zipPath < items[j].zipPath })

	// 3. 写入临时 ZIP 并同步计算每个文件的 SHA-256
	if err := os.MkdirAll(filepath.Dir(opts.DestZipPath), 0o755); err != nil {
		return nil, fmt.Errorf("创建备份目标目录失败: %w", err)
	}
	tmpZipPath := opts.DestZipPath + ".tmp"
	zf, err := os.OpenFile(tmpZipPath, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o600)
	if err != nil {
		return nil, fmt.Errorf("创建备份压缩包失败: %w", err)
	}
	cleanupTmpZip := true
	defer func() {
		if cleanupTmpZip {
			_ = os.Remove(tmpZipPath)
		}
	}()

	zw := zip.NewWriter(zf)
	manifest := Manifest{
		SchemaVersion:   SchemaVersion,
		AppVersion:      strings.TrimSpace(opts.AppVersion),
		CreatedAt:       time.Now().UTC().Format(time.RFC3339),
		IncludesSecrets: opts.IncludeSecrets,
		Files:           make([]FileEntry, 0, len(items)),
	}

	var totalBytes int64
	for _, it := range items {
		entry, err := writeFileToZip(zw, it.zipPath, it.srcPath)
		if err != nil {
			_ = zw.Close()
			_ = zf.Close()
			return nil, fmt.Errorf("写入备份条目 %s 失败: %w", it.zipPath, err)
		}
		manifest.Files = append(manifest.Files, entry)
		totalBytes += entry.Size
	}

	manifestBytes, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		_ = zw.Close()
		_ = zf.Close()
		return nil, fmt.Errorf("序列化备份清单失败: %w", err)
	}
	mw, err := zw.Create(manifestFileName)
	if err != nil {
		_ = zw.Close()
		_ = zf.Close()
		return nil, fmt.Errorf("写入备份清单失败: %w", err)
	}
	if _, err := mw.Write(manifestBytes); err != nil {
		_ = zw.Close()
		_ = zf.Close()
		return nil, fmt.Errorf("写入备份清单内容失败: %w", err)
	}

	if err := zw.Close(); err != nil {
		_ = zf.Close()
		return nil, fmt.Errorf("完成压缩包写入失败: %w", err)
	}
	if err := zf.Close(); err != nil {
		return nil, fmt.Errorf("关闭备份文件失败: %w", err)
	}

	if err := os.Rename(tmpZipPath, opts.DestZipPath); err != nil {
		// Windows 上目标文件已存在时 Rename 可能失败，先删旧再换。
		_ = os.Remove(opts.DestZipPath)
		if err2 := os.Rename(tmpZipPath, opts.DestZipPath); err2 != nil {
			return nil, fmt.Errorf("落盘备份文件失败: %w", err2)
		}
	}
	cleanupTmpZip = false

	var zipBytes int64
	if st, err := os.Stat(opts.DestZipPath); err == nil {
		zipBytes = st.Size()
	}

	return &ExportResult{
		ZipPath:         opts.DestZipPath,
		FileCount:       len(manifest.Files),
		TotalBytes:      totalBytes,
		ZipBytes:        zipBytes,
		NotesAssetCount: notesAssetCount,
		IncludesSecrets: opts.IncludeSecrets,
		CreatedAt:       manifest.CreatedAt,
	}, nil
}

func snapshotSQLite(ctx context.Context, db *sql.DB, dbPath, dest string) error {
	if db != nil {
		escaped := strings.ReplaceAll(filepath.ToSlash(dest), "'", "''")
		if _, err := db.ExecContext(ctx, fmt.Sprintf("VACUUM INTO '%s'", escaped)); err != nil {
			return fmt.Errorf("导出工作台库热快照失败: %w", err)
		}
		return nil
	}
	if !fileExists(dbPath) {
		return fmt.Errorf("工作台库文件不存在: %s", dbPath)
	}
	srcDB, err := sql.Open("sqlite", dbPath+"?_pragma=busy_timeout(5000)")
	if err != nil {
		return fmt.Errorf("打开工作台库失败: %w", err)
	}
	defer func() { _ = srcDB.Close() }()
	escaped := strings.ReplaceAll(filepath.ToSlash(dest), "'", "''")
	if _, err := srcDB.ExecContext(ctx, fmt.Sprintf("VACUUM INTO '%s'", escaped)); err != nil {
		return fmt.Errorf("导出工作台库快照失败: %w", err)
	}
	return nil
}

func stripSecretsFromSnapshot(ctx context.Context, snapshotPath string) error {
	db, err := sql.Open("sqlite", snapshotPath)
	if err != nil {
		return fmt.Errorf("打开快照库剔除密钥失败: %w", err)
	}
	defer func() { _ = db.Close() }()

	// secrets 表可能在某些测试库中不存在，先检查表名避免误报。
	var name string
	err = db.QueryRowContext(ctx, `SELECT name FROM sqlite_master WHERE type='table' AND name='secrets'`).Scan(&name)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("检查快照库表结构失败: %w", err)
	}
	if _, err := db.ExecContext(ctx, `DELETE FROM secrets`); err != nil {
		return fmt.Errorf("清空快照密钥表失败: %w", err)
	}
	if _, err := db.ExecContext(ctx, `VACUUM`); err != nil {
		return fmt.Errorf("压缩清理后的快照库失败: %w", err)
	}
	return nil
}

func writeFileToZip(zw *zip.Writer, zipPath, srcPath string) (FileEntry, error) {
	in, err := os.Open(srcPath)
	if err != nil {
		return FileEntry{}, err
	}
	defer func() { _ = in.Close() }()

	info, err := in.Stat()
	if err != nil {
		return FileEntry{}, err
	}
	hdr, err := zip.FileInfoHeader(info)
	if err != nil {
		return FileEntry{}, err
	}
	hdr.Name = path.Clean(zipPath)
	hdr.Method = zip.Deflate

	w, err := zw.CreateHeader(hdr)
	if err != nil {
		return FileEntry{}, err
	}
	h := sha256.New()
	n, err := io.Copy(io.MultiWriter(w, h), in)
	if err != nil {
		return FileEntry{}, err
	}
	return FileEntry{
		Path:   hdr.Name,
		Size:   n,
		SHA256: hex.EncodeToString(h.Sum(nil)),
	}, nil
}

func fileExists(p string) bool {
	info, err := os.Stat(p)
	return err == nil && !info.IsDir()
}
