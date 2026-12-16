package app

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	wailsruntime "github.com/wailsapp/wails/v2/pkg/runtime"

	"github.com/yezihack/baili-work/internal/backup"
	"github.com/yezihack/baili-work/internal/userdir"
	"github.com/yezihack/baili-work/internal/version"
)

// BackupLocalRecord 描述本地 ~/.bailiwork/backups 中保留的自动安全快照。
type BackupLocalRecord struct {
	Name       string `json:"name"`
	Path       string `json:"path"`
	Bytes      int64  `json:"bytes"`
	ModifiedAt string `json:"modifiedAt"`
}

// BackupOverviewInfo 汇总当前工作台可备份数据规模与待生效的恢复任务。
type BackupOverviewInfo struct {
	UserDir          string              `json:"userDir"`
	DatabaseBytes    int64               `json:"databaseBytes"`
	NotesAssetCount  int                 `json:"notesAssetCount"`
	NotesAssetBytes  int64               `json:"notesAssetBytes"`
	HasConfigFile    bool                `json:"hasConfigFile"`
	Pending          *backup.PendingInfo `json:"pending,omitempty"`
	AutoBackups      []BackupLocalRecord `json:"autoBackups"`
}

// BackupOverview 返回当前数据目录体积、笔记图片统计、本地自动快照及待恢复状态。
func (a *App) BackupOverview() BackupOverviewInfo {
	out := BackupOverviewInfo{
		UserDir:     userdir.Dir(),
		AutoBackups: []BackupLocalRecord{},
	}

	if st, err := os.Stat(a.cfg.ResolveSQLitePath()); err == nil && !st.IsDir() {
		out.DatabaseBytes = st.Size()
	}
	if st, err := os.Stat(userdir.ConfigPath()); err == nil && !st.IsDir() {
		out.HasConfigFile = true
	}
	if entries, err := os.ReadDir(userdir.NotesAssetsDir()); err == nil {
		for _, ent := range entries {
			if ent.IsDir() {
				continue
			}
			if info, err := ent.Info(); err == nil {
				out.NotesAssetCount++
				out.NotesAssetBytes += info.Size()
			}
		}
	}
	if pending, ok := backup.PendingRestore(userdir.RestoreStagingDir()); ok {
		out.Pending = pending
	}
	if entries, err := os.ReadDir(userdir.BackupsDir()); err == nil {
		for _, ent := range entries {
			if ent.IsDir() || !strings.HasSuffix(strings.ToLower(ent.Name()), ".zip") {
				continue
			}
			if info, err := ent.Info(); err == nil {
				out.AutoBackups = append(out.AutoBackups, BackupLocalRecord{
					Name:       ent.Name(),
					Path:       filepath.Join(userdir.BackupsDir(), ent.Name()),
					Bytes:      info.Size(),
					ModifiedAt: info.ModTime().Format(time.RFC3339),
				})
			}
		}
		sort.Slice(out.AutoBackups, func(i, j int) bool {
			return out.AutoBackups[i].ModifiedAt > out.AutoBackups[j].ModifiedAt
		})
	}
	return out
}

// BackupExport 弹出系统保存对话框并导出工作台完整备份压缩包（ZIP）。
// 用户取消对话框时返回 nil, nil。
func (a *App) BackupExport(includeSecrets bool) (*backup.ExportResult, error) {
	if a.ctx == nil {
		return nil, fmt.Errorf("应用上下文尚未就绪")
	}
	defaultName := fmt.Sprintf("bailiwork-backup-%s.zip", time.Now().Format("20060102-1504"))
	dest, err := wailsruntime.SaveFileDialog(a.ctx, wailsruntime.SaveDialogOptions{
		Title:           "导出工作台数据备份",
		DefaultFilename: defaultName,
		Filters: []wailsruntime.FileFilter{
			{DisplayName: "工作台备份包 (*.zip)", Pattern: "*.zip"},
		},
	})
	if err != nil {
		return nil, fmt.Errorf("打开保存对话框失败: %w", err)
	}
	if strings.TrimSpace(dest) == "" {
		return nil, nil // 用户取消
	}
	if !strings.HasSuffix(strings.ToLower(dest), ".zip") {
		dest += ".zip"
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	cfgPath := a.cfg.ConfigFilePath
	if strings.TrimSpace(cfgPath) == "" {
		cfgPath = userdir.ConfigPath()
	}

	res, err := backup.Export(ctx, backup.ExportOptions{
		DB:               a.storeDB(),
		DBPath:           a.cfg.ResolveSQLitePath(),
		ConfigPath:       cfgPath,
		ProcessNamesPath: userdir.ProcessNamesPath(),
		NotesAssetsDir:   userdir.NotesAssetsDir(),
		DestZipPath:      dest,
		AppVersion:       version.String(),
		IncludeSecrets:   includeSecrets,
	})
	if err != nil {
		a.log.Warn().Err(err).Msg("导出工作台备份失败")
		return nil, err
	}
	a.log.Info().
		Str("path", res.ZipPath).
		Int("files", res.FileCount).
		Bool("secrets", res.IncludesSecrets).
		Msg("已导出工作台备份")
	return res, nil
}

// BackupSelectAndInspect 弹出系统文件选择框并校验用户选中的备份 ZIP，返回清单摘要供确认。
// 用户取消选择时返回 nil, nil。
func (a *App) BackupSelectAndInspect() (*backup.InspectResult, error) {
	if a.ctx == nil {
		return nil, fmt.Errorf("应用上下文尚未就绪")
	}
	picked, err := wailsruntime.OpenFileDialog(a.ctx, wailsruntime.OpenDialogOptions{
		Title: "选择要恢复的工作台备份包",
		Filters: []wailsruntime.FileFilter{
			{DisplayName: "工作台备份包 (*.zip)", Pattern: "*.zip"},
		},
	})
	if err != nil {
		return nil, fmt.Errorf("打开文件选择框失败: %w", err)
	}
	if strings.TrimSpace(picked) == "" {
		return nil, nil
	}
	res, err := backup.Inspect(picked)
	if err != nil {
		a.log.Warn().Err(err).Str("zip", picked).Msg("备份包校验未通过")
		return nil, err
	}
	return res, nil
}

// BackupStageRestore 校验指定备份包、生成恢复前安全快照，并暂存待下次启动应用。
func (a *App) BackupStageRestore(zipPath string) (*backup.PendingInfo, error) {
	if strings.TrimSpace(zipPath) == "" {
		return nil, fmt.Errorf("未指定备份文件路径")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	cfgPath := a.cfg.ConfigFilePath
	if strings.TrimSpace(cfgPath) == "" {
		cfgPath = userdir.ConfigPath()
	}

	pending, err := backup.StageRestore(ctx, zipPath, backup.StageOptions{
		UserDir:          userdir.Dir(),
		StagingDir:       userdir.RestoreStagingDir(),
		BackupsDir:       userdir.BackupsDir(),
		DB:               a.storeDB(),
		DBPath:           a.cfg.ResolveSQLitePath(),
		ConfigPath:       cfgPath,
		ProcessNamesPath: userdir.ProcessNamesPath(),
		NotesAssetsDir:   userdir.NotesAssetsDir(),
		AppVersion:       version.String(),
	})
	if err != nil {
		a.log.Warn().Err(err).Str("zip", zipPath).Msg("暂存待恢复备份失败")
		return nil, err
	}
	a.log.Info().
		Str("source", pending.SourceZip).
		Str("preBackup", pending.PreRestoreBackup).
		Msg("备份恢复已暂存，等待重启应用生效")
	return pending, nil
}

// BackupCancelPending 取消尚未生效的待恢复任务。
func (a *App) BackupCancelPending() error {
	if err := backup.CancelPendingRestore(userdir.RestoreStagingDir()); err != nil {
		a.log.Warn().Err(err).Msg("取消待恢复任务失败")
		return err
	}
	a.log.Info().Msg("已取消待恢复的备份任务")
	return nil
}

func (a *App) storeDB() *sql.DB {
	if a.store == nil {
		return nil
	}
	return a.store.DB()
}
