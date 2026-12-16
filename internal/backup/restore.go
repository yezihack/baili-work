package backup

import (
	"archive/zip"
	"bytes"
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
	"strings"
	"time"
)

// InspectResult 是导入备份包前的预检摘要。
type InspectResult struct {
	ZipPath         string   `json:"zipPath"`
	Manifest        Manifest `json:"manifest"`
	FileCount       int      `json:"fileCount"`
	TotalBytes      int64    `json:"totalBytes"`
	NotesAssetCount int      `json:"notesAssetCount"`
}

// PendingInfo 记录已校验并暂存、等待下次启动生效的恢复任务。
type PendingInfo struct {
	SourceZip        string   `json:"sourceZip"`
	PreRestoreBackup string   `json:"preRestoreBackup"`
	StagedAt         string   `json:"stagedAt"`
	Manifest         Manifest `json:"manifest"`
}

// StageOptions 描述一次恢复暂存的参数。
type StageOptions struct {
	UserDir          string
	StagingDir       string
	BackupsDir       string
	DB               *sql.DB
	DBPath           string
	ConfigPath       string
	ProcessNamesPath string
	NotesAssetsDir   string
	AppVersion       string
}

// ApplyReport 记录启动期自动应用恢复的结果。
type ApplyReport struct {
	Applied      bool
	RestoredFile []string
	SourceZip    string
}

var sqliteMagicHeader = []byte("SQLite format 3\x00")

// Inspect 校验备份 ZIP 的清单、路径安全性与全量 SHA-256 哈希。
func Inspect(zipPath string) (*InspectResult, error) {
	zr, err := zip.OpenReader(zipPath)
	if err != nil {
		return nil, fmt.Errorf("无法打开备份压缩包: %w", err)
	}
	defer func() { _ = zr.Close() }()

	byPath := make(map[string]*zip.File, len(zr.File))
	for _, f := range zr.File {
		if err := validateZipEntry(f); err != nil {
			return nil, err
		}
		clean := path.Clean(strings.ReplaceAll(f.Name, "\\", "/"))
		byPath[clean] = f
	}

	mf, ok := byPath[manifestFileName]
	if !ok {
		return nil, errors.New("备份包缺少 manifest.json，不是有效的百里觅码备份文件")
	}
	manifestRaw, err := readZipFileLimited(mf, 4<<20)
	if err != nil {
		return nil, fmt.Errorf("读取备份清单失败: %w", err)
	}
	var manifest Manifest
	if err := json.Unmarshal(manifestRaw, &manifest); err != nil {
		return nil, fmt.Errorf("解析备份清单失败: %w", err)
	}
	if manifest.SchemaVersion != SchemaVersion {
		return nil, fmt.Errorf("不支持的备份格式版本: %d", manifest.SchemaVersion)
	}
	if len(manifest.Files) == 0 {
		return nil, errors.New("备份清单为空，无法恢复")
	}

	hasDB := false
	notesAssetCount := 0
	var totalBytes int64

	for _, fe := range manifest.Files {
		if err := validateAllowedArchivePath(fe.Path); err != nil {
			return nil, err
		}
		zf, exists := byPath[fe.Path]
		if !exists {
			return nil, fmt.Errorf("备份包缺少清单记录的文件: %s", fe.Path)
		}
		sum, size, header, err := hashZipFile(zf)
		if err != nil {
			return nil, fmt.Errorf("校验备份文件 %s 失败: %w", fe.Path, err)
		}
		if size != fe.Size || !strings.EqualFold(sum, fe.SHA256) {
			return nil, fmt.Errorf("备份文件 %s 校验和不匹配，文件可能已损坏或被篡改", fe.Path)
		}
		if fe.Path == dbEntryName {
			if len(header) < len(sqliteMagicHeader) || !bytes.Equal(header[:len(sqliteMagicHeader)], sqliteMagicHeader) {
				return nil, errors.New("备份包中的 baili-work.db 不是合法的 SQLite 数据库文件")
			}
			hasDB = true
		}
		if strings.HasPrefix(fe.Path, assetsPrefix) {
			notesAssetCount++
		}
		totalBytes += size
	}

	if !hasDB {
		return nil, errors.New("备份包缺少核心工作台库 baili-work.db")
	}

	return &InspectResult{
		ZipPath:         zipPath,
		Manifest:        manifest,
		FileCount:       len(manifest.Files),
		TotalBytes:      totalBytes,
		NotesAssetCount: notesAssetCount,
	}, nil
}

// StageRestore 校验备份包、验证 SQLite 完整性、生成恢复前安全快照，并写入暂存目录待下次启动应用。
func StageRestore(ctx context.Context, zipPath string, opts StageOptions) (*PendingInfo, error) {
	if strings.TrimSpace(opts.StagingDir) == "" {
		return nil, errors.New("恢复暂存目录不能为空")
	}
	inspected, err := Inspect(zipPath)
	if err != nil {
		return nil, err
	}

	// 1. 先解包到独立临时目录并跑 SQLite integrity_check，避免脏数据污染正式暂存区。
	tmpStage, err := os.MkdirTemp("", "bailiwork-restore-check-*")
	if err != nil {
		return nil, fmt.Errorf("创建恢复校验目录失败: %w", err)
	}
	defer func() { _ = os.RemoveAll(tmpStage) }()

	if err := extractVerifiedFiles(zipPath, inspected.Manifest.Files, tmpStage); err != nil {
		return nil, err
	}
	if err := verifySQLiteIntegrity(ctx, filepath.Join(tmpStage, dbEntryName)); err != nil {
		return nil, err
	}

	// 2. 自动留一份恢复前安全快照（含密钥，确保用户随时可回滚到恢复前完整状态）。
	preBackupPath := ""
	if opts.BackupsDir != "" && (opts.DB != nil || fileExists(opts.DBPath)) {
		stamp := time.Now().Format("20060102-150405")
		preBackupPath = filepath.Join(opts.BackupsDir, fmt.Sprintf("pre-restore-%s.zip", stamp))
		if _, err := Export(ctx, ExportOptions{
			DB:               opts.DB,
			DBPath:           opts.DBPath,
			ConfigPath:       opts.ConfigPath,
			ProcessNamesPath: opts.ProcessNamesPath,
			NotesAssetsDir:   opts.NotesAssetsDir,
			DestZipPath:      preBackupPath,
			AppVersion:       opts.AppVersion,
			IncludeSecrets:   true,
		}); err != nil {
			return nil, fmt.Errorf("生成恢复前自动安全快照失败: %w", err)
		}
	}

	// 3. 将校验通过的文件落入正式暂存目录
	if err := os.RemoveAll(opts.StagingDir); err != nil {
		return nil, fmt.Errorf("清理旧恢复暂存目录失败: %w", err)
	}
	if err := copyDirRecursive(tmpStage, opts.StagingDir); err != nil {
		_ = os.RemoveAll(opts.StagingDir)
		return nil, fmt.Errorf("写入恢复暂存目录失败: %w", err)
	}

	pending := PendingInfo{
		SourceZip:        zipPath,
		PreRestoreBackup: preBackupPath,
		StagedAt:         time.Now().UTC().Format(time.RFC3339),
		Manifest:         inspected.Manifest,
	}
	raw, err := json.MarshalIndent(pending, "", "  ")
	if err != nil {
		return nil, err
	}
	if err := os.WriteFile(filepath.Join(opts.StagingDir, pendingFileName), raw, 0o600); err != nil {
		return nil, fmt.Errorf("写入待恢复标记失败: %w", err)
	}

	return &pending, nil
}

// PendingRestore 读取尚未生效的待恢复任务（若存在）。
func PendingRestore(stagingDir string) (*PendingInfo, bool) {
	raw, err := os.ReadFile(filepath.Join(stagingDir, pendingFileName))
	if err != nil {
		return nil, false
	}
	var info PendingInfo
	if err := json.Unmarshal(raw, &info); err != nil {
		return nil, false
	}
	return &info, true
}

// CancelPendingRestore 取消尚未重启生效的恢复暂存。
func CancelPendingRestore(stagingDir string) error {
	if strings.TrimSpace(stagingDir) == "" {
		return nil
	}
	return os.RemoveAll(stagingDir)
}

// ApplyPendingRestore 在应用启动早期（打开 SQLite 与加载配置之前）应用待生效的恢复。
func ApplyPendingRestore(stagingDir, dbPath, configPath, processNamesPath, notesAssetsDir string) (*ApplyReport, error) {
	pending, ok := PendingRestore(stagingDir)
	if !ok {
		return &ApplyReport{Applied: false}, nil
	}

	stagedDB := filepath.Join(stagingDir, dbEntryName)
	if !fileExists(stagedDB) {
		_ = os.RemoveAll(stagingDir)
		return nil, errors.New("恢复暂存区缺少工作台库文件，已自动中止恢复")
	}

	report := &ApplyReport{
		Applied:   true,
		SourceZip: pending.SourceZip,
	}

	// 1. 替换工作台库（必须先删旧 WAL/SHM，避免 SQLite 拿旧日志重放到新库上）
	if err := os.MkdirAll(filepath.Dir(dbPath), 0o755); err != nil {
		return nil, fmt.Errorf("创建工作台库目录失败: %w", err)
	}
	_ = os.Remove(dbPath + "-wal")
	_ = os.Remove(dbPath + "-shm")
	if err := replaceFile(stagedDB, dbPath); err != nil {
		return nil, fmt.Errorf("恢复工作台库失败: %w", err)
	}
	report.RestoredFile = append(report.RestoredFile, dbEntryName)

	// 2. 替换配置文件（仅当备份包含时）
	stagedCfg := filepath.Join(stagingDir, configEntryName)
	if fileExists(stagedCfg) && strings.TrimSpace(configPath) != "" {
		if err := os.MkdirAll(filepath.Dir(configPath), 0o755); err == nil {
			if err := replaceFile(stagedCfg, configPath); err != nil {
				return nil, fmt.Errorf("恢复配置文件失败: %w", err)
			}
			report.RestoredFile = append(report.RestoredFile, configEntryName)
		}
	}

	// 3. 替换进程中文名缓存（仅当备份包含时）
	stagedProc := filepath.Join(stagingDir, procEntryName)
	if fileExists(stagedProc) && strings.TrimSpace(processNamesPath) != "" {
		if err := os.MkdirAll(filepath.Dir(processNamesPath), 0o755); err == nil {
			if err := replaceFile(stagedProc, processNamesPath); err != nil {
				return nil, fmt.Errorf("恢复进程名缓存失败: %w", err)
			}
			report.RestoredFile = append(report.RestoredFile, procEntryName)
		}
	}

	// 4. 恢复笔记图片资源目录（合并恢复，不删用户额外保留的本地图片）
	stagedAssets := filepath.Join(stagingDir, "notes", "assets")
	if info, err := os.Stat(stagedAssets); err == nil && info.IsDir() && strings.TrimSpace(notesAssetsDir) != "" {
		if err := copyDirRecursive(stagedAssets, notesAssetsDir); err != nil {
			return nil, fmt.Errorf("恢复笔记图片资源失败: %w", err)
		}
		report.RestoredFile = append(report.RestoredFile, "notes/assets")
	}

	// 5. 全部成功后移除暂存区
	_ = os.RemoveAll(stagingDir)
	return report, nil
}

// ---------------------------------------------------------------------------
// 内部安全校验与文件操作
// ---------------------------------------------------------------------------

func validateZipEntry(f *zip.File) error {
	if f.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("备份包包含不支持的符号链接: %s", f.Name)
	}
	norm := strings.ReplaceAll(f.Name, "\\", "/")
	if strings.HasPrefix(norm, "/") || strings.Contains(norm, ":") {
		return fmt.Errorf("备份包包含非法绝对路径: %s", f.Name)
	}
	clean := path.Clean(norm)
	if clean == ".." || strings.HasPrefix(clean, "../") {
		return fmt.Errorf("备份包包含越界路径: %s", f.Name)
	}
	return nil
}

func validateAllowedArchivePath(p string) error {
	if strings.Contains(p, "\\") || strings.HasPrefix(p, "/") || strings.Contains(p, ":") {
		return fmt.Errorf("清单包含非法路径: %s", p)
	}
	clean := path.Clean(p)
	if clean != p || clean == ".." || strings.HasPrefix(clean, "../") {
		return fmt.Errorf("清单包含不规范路径: %s", p)
	}
	if p == dbEntryName || p == configEntryName || p == procEntryName {
		return nil
	}
	if strings.HasPrefix(p, assetsPrefix) {
		rest := strings.TrimPrefix(p, assetsPrefix)
		if rest != "" && !strings.Contains(rest, "/") {
			return nil
		}
	}
	return fmt.Errorf("备份包包含白名单之外的路径: %s", p)
}

func readZipFileLimited(f *zip.File, limit int64) ([]byte, error) {
	rc, err := f.Open()
	if err != nil {
		return nil, err
	}
	defer func() { _ = rc.Close() }()
	data, err := io.ReadAll(io.LimitReader(rc, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > limit {
		return nil, fmt.Errorf("文件 %s 超出大小上限", f.Name)
	}
	return data, nil
}

func hashZipFile(f *zip.File) (string, int64, []byte, error) {
	rc, err := f.Open()
	if err != nil {
		return "", 0, nil, err
	}
	defer func() { _ = rc.Close() }()

	h := sha256.New()
	var header []byte
	buf := make([]byte, 32*1024)
	var total int64
	for {
		n, rerr := rc.Read(buf)
		if n > 0 {
			total += int64(n)
			if total > maxZipFileBytes {
				return "", 0, nil, fmt.Errorf("文件 %s 超出单文件上限", f.Name)
			}
			if len(header) < len(sqliteMagicHeader) {
				need := len(sqliteMagicHeader) - len(header)
				if need > n {
					need = n
				}
				header = append(header, buf[:need]...)
			}
			_, _ = h.Write(buf[:n])
		}
		if rerr == io.EOF {
			break
		}
		if rerr != nil {
			return "", 0, nil, rerr
		}
	}
	return hex.EncodeToString(h.Sum(nil)), total, header, nil
}

func extractVerifiedFiles(zipPath string, entries []FileEntry, destDir string) error {
	zr, err := zip.OpenReader(zipPath)
	if err != nil {
		return err
	}
	defer func() { _ = zr.Close() }()

	byPath := make(map[string]*zip.File, len(zr.File))
	for _, f := range zr.File {
		byPath[path.Clean(strings.ReplaceAll(f.Name, "\\", "/"))] = f
	}

	absRoot, err := filepath.Abs(destDir)
	if err != nil {
		return err
	}
	for _, fe := range entries {
		zf, ok := byPath[fe.Path]
		if !ok {
			return fmt.Errorf("缺少文件 %s", fe.Path)
		}
		target := filepath.Join(absRoot, filepath.FromSlash(fe.Path))
		if !strings.HasPrefix(target, absRoot+string(os.PathSeparator)) {
			return fmt.Errorf("目标路径越界: %s", fe.Path)
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		rc, err := zf.Open()
		if err != nil {
			return err
		}
		out, err := os.OpenFile(target, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o600)
		if err != nil {
			_ = rc.Close()
			return err
		}
		_, copyErr := io.Copy(out, io.LimitReader(rc, maxZipFileBytes))
		closeErr := out.Close()
		_ = rc.Close()
		if copyErr != nil {
			return copyErr
		}
		if closeErr != nil {
			return closeErr
		}
	}
	return nil
}

func verifySQLiteIntegrity(ctx context.Context, dbPath string) error {
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return fmt.Errorf("打开待恢复数据库失败: %w", err)
	}
	defer func() { _ = db.Close() }()

	var result string
	if err := db.QueryRowContext(ctx, `PRAGMA integrity_check`).Scan(&result); err != nil {
		return fmt.Errorf("校验待恢复数据库完整性失败: %w", err)
	}
	if !strings.EqualFold(strings.TrimSpace(result), "ok") {
		return fmt.Errorf("待恢复数据库完整性校验未通过: %s", result)
	}
	return nil
}

func copyDirRecursive(src, dst string) error {
	return filepath.WalkDir(src, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, p)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		return copyFile(p, target)
	})
}

func copyFile(src, dst string) error {
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer func() { _ = in.Close() }()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	_, copyErr := io.Copy(out, in)
	closeErr := out.Close()
	if copyErr != nil {
		return copyErr
	}
	return closeErr
}

func replaceFile(src, dst string) error {
	if err := copyFile(src, dst+".restore.tmp"); err != nil {
		return err
	}
	if err := os.Rename(dst+".restore.tmp", dst); err != nil {
		_ = os.Remove(dst)
		if err2 := os.Rename(dst+".restore.tmp", dst); err2 != nil {
			_ = os.Remove(dst + ".restore.tmp")
			return err2
		}
	}
	return nil
}
