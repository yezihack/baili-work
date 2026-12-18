package app

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	wailsruntime "github.com/wailsapp/wails/v2/pkg/runtime"

	"github.com/yezihack/baili-work/internal/selfupdate"
	"github.com/yezihack/baili-work/internal/store"
	"github.com/yezihack/baili-work/internal/userdir"
	"github.com/yezihack/baili-work/internal/version"
	"github.com/yezihack/baili-work/internal/winui"
)

const (
	updateCheckStartupDelay = 10 * time.Second
	updateCheckInterval     = 6 * time.Hour
	updateCheckTimeout      = 20 * time.Second
)

// AutoUpdateSettings 是设置页里的自动检查开关。
type AutoUpdateSettings struct {
	Enabled bool `json:"enabled"`
}

// UpdateStatus 是自更新状态的绑定层 DTO，也是 app:update:status 事件载荷。
// Notify 用于区分「值得弹通知的新版本」与常规进度刷新，避免每 6 小时重复打扰。
type UpdateStatus struct {
	State           string  `json:"state"`
	Message         string  `json:"message"`
	CurrentVersion  string  `json:"currentVersion"`
	LatestVersion   string  `json:"latestVersion"`
	ReleaseName     string  `json:"releaseName"`
	ReleaseNotes    string  `json:"releaseNotes"`
	ReleaseURL      string  `json:"releaseURL"`
	PublishedAt     string  `json:"publishedAt"`
	AssetName       string  `json:"assetName"`
	AssetURL        string  `json:"assetURL"`
	AssetSize       int64   `json:"assetSize"`
	DownloadedBytes int64   `json:"downloadedBytes"`
	Percent         float64 `json:"percent"`
	DownloadPath    string  `json:"downloadPath"`
	ManualInstall   bool    `json:"manualInstall"`
	Notify          bool    `json:"notify"`
	UpdatedAt       string  `json:"updatedAt"`
}

// UpdateInstallResult 是安装操作的绑定层 DTO。
type UpdateInstallResult struct {
	Started       bool   `json:"started"`
	Restarting    bool   `json:"restarting"`
	ManualInstall bool   `json:"manualInstall"`
	Path          string `json:"path"`
	Message       string `json:"message"`
}

// autoUpdateEnabled 读取持久化开关；键缺失或存储不可用时按需求默认开启。
func (a *App) autoUpdateEnabled() bool {
	if a.store == nil {
		return true
	}
	raw, ok, err := a.store.GetSetting(store.SettingAutoUpdate)
	if err != nil {
		a.log.Warn().Err(err).Msg("读取自动更新开关失败，按默认开启处理")
		return true
	}
	if !ok {
		return true
	}
	return strings.EqualFold(strings.TrimSpace(raw), "true")
}

func (a *App) saveAutoUpdateEnabled(enabled bool) error {
	if a.store == nil {
		return nil
	}
	return a.store.PutSetting(store.SettingAutoUpdate, strconv.FormatBool(enabled))
}

// startUpdateCheck 安排启动后首检；关闭开关或开发构建时不安排。
// 每次调用先取消旧安排，保证保存设置后即时生效。
func (a *App) startUpdateCheck() {
	a.stopUpdateCheck()
	a.updateStateMu.Lock()
	a.updateStopping = false
	a.updateStateMu.Unlock()

	if !a.autoUpdateEnabled() {
		a.setUpdateState(UpdateStatus{State: selfupdate.StateIdle, Message: "自动检查已关闭"}, false)
		return
	}
	if !selfupdate.IsStable(version.Version) {
		a.setUpdateState(UpdateStatus{
			State:          selfupdate.StateIdle,
			Message:        "开发版本不参与更新检查",
			CurrentVersion: version.Version,
		}, false)
		return
	}
	a.scheduleUpdateCheck(updateCheckStartupDelay)
}

// stopUpdateCheck 取消定时器并阻止在途回调继续重排。
func (a *App) stopUpdateCheck() {
	a.updateStateMu.Lock()
	a.updateStopping = true
	a.updateStateMu.Unlock()
	if a.updateTimer != nil {
		a.updateTimer.Stop()
		a.updateTimer = nil
	}
}

func (a *App) scheduleUpdateCheck(delay time.Duration) {
	a.updateStateMu.Lock()
	if a.updateStopping {
		a.updateStateMu.Unlock()
		return
	}
	if a.updateTimer != nil {
		a.updateTimer.Stop()
	}
	a.updateStateMu.Unlock()

	timer := time.AfterFunc(delay, func() {
		a.updateStateMu.Lock()
		a.updateTimer = nil
		stopping := a.updateStopping
		a.updateStateMu.Unlock()
		if stopping {
			return
		}
		a.CheckForUpdate()
		a.scheduleUpdateCheck(updateCheckInterval)
	})
	a.updateStateMu.Lock()
	if a.updateStopping {
		a.updateStateMu.Unlock()
		timer.Stop()
		return
	}
	a.updateTimer = timer
	a.updateStateMu.Unlock()
}

// GetUpdateStatus 返回最近一次检查/下载/安装状态。
func (a *App) GetUpdateStatus() UpdateStatus {
	a.updateStateMu.RLock()
	defer a.updateStateMu.RUnlock()
	if a.updateState.UpdatedAt == "" {
		return UpdateStatus{State: selfupdate.StateIdle, CurrentVersion: version.Version}
	}
	return a.updateState
}

// CheckForUpdate 手动或后台触发一次版本检查。
func (a *App) CheckForUpdate() UpdateStatus {
	if !a.updateOpMu.TryLock() {
		return a.GetUpdateStatus()
	}
	defer a.updateOpMu.Unlock()

	base := UpdateStatus{State: selfupdate.StateChecking, CurrentVersion: version.Version}
	a.setUpdateState(base, false)

	if !selfupdate.IsStable(version.Version) {
		base.State = selfupdate.StateError
		base.Message = "开发版本不参与更新检查"
		a.setUpdateState(base, false)
		return base
	}
	ctx, cancel := context.WithTimeout(a.backgroundContext(), updateCheckTimeout)
	defer cancel()
	release, available, err := selfupdate.NewClient().Check(ctx, version.Version)
	if err != nil {
		base.State = selfupdate.StateError
		base.Message = err.Error()
		a.setUpdateState(base, false)
		return base
	}
	if !available || release == nil {
		base.State = selfupdate.StateLatest
		base.Message = "当前已是最新版本"
		a.setUpdateState(base, false)
		return base
	}

	status := UpdateStatus{
		State:          selfupdate.StateAvailable,
		Message:        fmt.Sprintf("发现新版本 v%s", release.Tag),
		CurrentVersion: version.Version,
		LatestVersion:  release.Tag,
		ReleaseName:    release.Name,
		ReleaseNotes:   release.Body,
		ReleaseURL:     release.URL,
		PublishedAt:    release.PublishedAt,
		AssetName:      release.Asset.Name,
		AssetURL:       release.Asset.URL,
		AssetSize:      release.Asset.Size,
	}
	a.updateStateMu.Lock()
	a.updateRelease = release
	a.updateStateMu.Unlock()

	notify := false
	a.updateStateMu.Lock()
	if a.updateNotifiedVersion != release.Tag {
		a.updateNotifiedVersion = release.Tag
		notify = true
	}
	a.updateStateMu.Unlock()
	a.setUpdateState(status, notify)
	return status
}

// DownloadUpdate 下载已发现的更新包并校验 SHA256，校验通过才允许安装。
func (a *App) DownloadUpdate() UpdateStatus {
	if !a.updateOpMu.TryLock() {
		return a.GetUpdateStatus()
	}
	defer a.updateOpMu.Unlock()

	a.updateStateMu.RLock()
	release := a.updateRelease
	a.updateStateMu.RUnlock()
	if release == nil || release.Asset.URL == "" {
		status := UpdateStatus{State: selfupdate.StateError, Message: "请先检查新版本", CurrentVersion: version.Version}
		a.setUpdateState(status, false)
		return status
	}

	base := UpdateStatus{
		State:          selfupdate.StateDownloading,
		Message:        "正在下载更新包",
		CurrentVersion: version.Version,
		LatestVersion:  release.Tag,
		ReleaseName:    release.Name,
		ReleaseNotes:   release.Body,
		ReleaseURL:     release.URL,
		PublishedAt:    release.PublishedAt,
		AssetName:      release.Asset.Name,
		AssetURL:       release.Asset.URL,
		AssetSize:      release.Asset.Size,
	}
	a.setUpdateState(base, false)

	ctx, cancel := context.WithTimeout(a.backgroundContext(), 10*time.Minute)
	defer cancel()
	client := selfupdate.NewClient().HTTP
	checksumData, err := selfupdate.FetchChecksums(ctx, client, release.Checksum)
	if err != nil {
		return a.updateErrorStatus(base, err)
	}
	path, err := selfupdate.Download(ctx, client, release.Asset, userdir.UpdatesDir(), func(p selfupdate.Progress) {
		status := base
		status.State = selfupdate.StateDownloading
		status.Message = "正在下载更新包"
		status.DownloadedBytes = p.DownloadedBytes
		status.Percent = p.Percent
		a.setUpdateState(status, false)
	})
	if err != nil {
		return a.updateErrorStatus(base, err)
	}
	if err := selfupdate.VerifyDownload(path, checksumData, release.Asset.Name); err != nil {
		return a.updateErrorStatus(base, fmt.Errorf("更新包校验失败，已停止安装：%w", err))
	}

	base.State = selfupdate.StateDownloaded
	base.Message = "更新包已下载并通过校验"
	base.DownloadedBytes = release.Asset.Size
	base.Percent = 100
	base.DownloadPath = path
	a.setUpdateState(base, false)
	return base
}

// InstallUpdate 安装已校验的更新包。成功时由平台实现拉起新版本，随后退出当前进程。
func (a *App) InstallUpdate() UpdateInstallResult {
	if !a.updateOpMu.TryLock() {
		return UpdateInstallResult{Message: "另一个更新操作正在进行"}
	}
	defer a.updateOpMu.Unlock()

	a.updateStateMu.RLock()
	status := a.updateState
	a.updateStateMu.RUnlock()
	if status.State != selfupdate.StateDownloaded || status.DownloadPath == "" {
		return UpdateInstallResult{Message: "请先下载并校验更新包"}
	}

	status.State = selfupdate.StateInstalling
	status.Message = "正在安装更新"
	a.setUpdateState(status, false)

	executable, err := currentExecutablePath()
	if err != nil {
		return UpdateInstallResult{Message: err.Error()}
	}
	result, err := selfupdate.Install(a.backgroundContext(), selfupdate.InstallRequest{
		AssetName:      status.AssetName,
		DownloadPath:   status.DownloadPath,
		ExecutablePath: executable,
		UpdatesDir:     userdir.UpdatesDir(),
	})
	if err != nil {
		return UpdateInstallResult{Message: err.Error()}
	}

	status.State = selfupdate.StateInstalling
	status.Message = result.Message
	status.ManualInstall = result.ManualInstall
	if result.ManualInstall {
		status.DownloadPath = result.Path
		status.State = selfupdate.StateDownloaded
		a.setUpdateState(status, false)
		return UpdateInstallResult{
			ManualInstall: true,
			Path:          result.Path,
			Message:       result.Message,
		}
	}
	a.setUpdateState(status, false)
	if result.Restarting {
		// 留出事件送达前端的时间，再退出由安装器/新进程接管。
		time.AfterFunc(300*time.Millisecond, func() {
			if a.ctx != nil {
				wailsruntime.Quit(a.ctx)
			}
		})
	}
	return UpdateInstallResult{
		Started:    result.Started,
		Restarting: result.Restarting,
		Message:    result.Message,
	}
}

// OpenUpdateAsset 在系统文件管理器中定位已下载的更新包或手动安装目录。
// 路径来自后端状态，不接受前端传入，避免任意路径打开。
func (a *App) OpenUpdateAsset() error {
	status := a.GetUpdateStatus()
	if status.DownloadPath == "" {
		return fmt.Errorf("还没有可定位的更新文件")
	}
	return winui.RevealInExplorer(status.DownloadPath)
}

func (a *App) updateErrorStatus(base UpdateStatus, err error) UpdateStatus {
	a.log.Warn().Err(err).Msg("应用更新失败")
	base.State = selfupdate.StateError
	base.Message = err.Error()
	a.setUpdateState(base, false)
	return base
}

func (a *App) setUpdateState(status UpdateStatus, notify bool) {
	status.Notify = notify
	status.UpdatedAt = time.Now().Format(time.RFC3339)
	a.updateStateMu.Lock()
	a.updateState = status
	a.updateStateMu.Unlock()
	if a.ctx != nil {
		wailsruntime.EventsEmit(a.ctx, "app:update:status", status)
	}
}

func (a *App) backgroundContext() context.Context {
	if a.ctx != nil {
		return a.ctx
	}
	return context.Background()
}

func currentExecutablePath() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", fmt.Errorf("获取当前程序路径失败: %w", err)
	}
	abs, err := filepath.Abs(exe)
	if err != nil {
		return "", fmt.Errorf("解析当前程序路径失败: %w", err)
	}
	return filepath.Clean(abs), nil
}
