package app

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/yezihack/baili-work/internal/logging"
	"github.com/yezihack/baili-work/internal/version"
	"github.com/yezihack/baili-work/internal/winui"
)

// AppInfo 是「关于」页展示的完整应用信息。
//
// 与 RuntimeInfo 的分工：RuntimeInfo 服务状态栏等高频场景，只放应用名、版本、
// 平台这类短字段；本结构面向版本核对与问题反馈，额外给出构建时间与二进制、
// 工作台库、日志、配置文件的落点，让用户能把这些路径直接复制给技术支持。
type AppInfo struct {
	AppName   string `json:"appName"`
	AppTitle  string `json:"appTitle"`
	Version   string `json:"version"`
	Commit    string `json:"commit"`
	BuildTime string `json:"buildTime"`
	GoVersion string `json:"goVersion"`
	// OSVersion 面向用户展示的系统版本，如 "Windows 11 专业版 24H2 (26100.2314)"。
	// 比 runtime.GOOS 的 "windows" 有用：排障时先看系统版本再判断兼容性。
	OSVersion string `json:"osVersion"`
	Arch      string `json:"arch"`
	Debug     bool   `json:"debug"`

	// ExecutablePath 当前运行的二进制绝对路径。
	// 便携版可以并存多个副本，反馈问题时先确认跑的是哪一个。
	ExecutablePath string `json:"executablePath"`
	// DatabasePath 工作台库（业务数据 + 榜单数据同一文件）。
	DatabasePath string `json:"databasePath"`
	// LogPath 运行日志文件；启动阶段的致命错误另见同目录 crash.log。
	LogPath string `json:"logPath"`
	// ConfigPath 实际加载的配置文件；为空表示全程使用内置默认值。
	ConfigPath string `json:"configPath"`
}

// GetAppInfo 返回「关于」页所需的应用信息。
//
// 路径一律转成绝对路径：相对路径对用户没有意义，粘进资源管理器也打不开。
// 任一字段取不到时留空，由前端降级显示，不让整个页面因单个字段失败而空白。
func (a *App) GetAppInfo() AppInfo {
	info := version.Get()

	out := AppInfo{
		AppName:   a.cfg.App.Name,
		AppTitle:  a.cfg.App.Title,
		Version:   info.Version,
		Commit:    info.Commit,
		BuildTime: info.BuildTime,
		GoVersion: info.GoVersion,
		OSVersion: winui.OSVersion(),
		Arch:      runtime.GOARCH,
		Debug:     a.cfg.App.Debug,
	}

	if exe, err := os.Executable(); err == nil {
		out.ExecutablePath = absolutePath(exe)
	}
	out.DatabasePath = absolutePath(a.cfg.ResolveSQLitePath())
	if custom := strings.TrimSpace(a.cfg.Log.File); custom != "" {
		out.LogPath = absolutePath(custom)
	} else {
		// 与 internal/logging 的行为保持一致：未配置时写默认用户目录。
		out.LogPath = absolutePath(logging.DefaultLogFile())
	}
	out.ConfigPath = absolutePath(a.cfg.ConfigFilePath)

	return out
}

// 关于页允许定位的路径类型。用固定白名单而非让前端传任意路径：
// 渲染层即使被注入，也无法借此让应用打开磁盘上任意位置。
const (
	AppPathDatabase   = "database"
	AppPathLog        = "log"
	AppPathConfig     = "config"
	AppPathExecutable = "executable"
)

// OpenAppPath 在系统文件管理器中定位「关于」页展示的某个路径。
//
// key 只接受 database / log / config / executable；路径由后端按 key 重新解析，
// 不接受前端回传的路径字符串。目标尚未生成（如首次启动还没有日志、未使用自定义
// 配置文件）时返回错误，由前端提示，而不是静默打开一个空目录。
func (a *App) OpenAppPath(key string) error {
	info := a.GetAppInfo()

	var target string
	switch key {
	case AppPathDatabase:
		target = info.DatabasePath
	case AppPathLog:
		target = info.LogPath
	case AppPathConfig:
		target = info.ConfigPath
	case AppPathExecutable:
		target = info.ExecutablePath
	default:
		return fmt.Errorf("未知的路径类型: %s", key)
	}

	if target == "" {
		return fmt.Errorf("该项没有可定位的路径")
	}
	return winui.RevealInExplorer(target)
}

// absolutePath 把路径规范成绝对路径；空字符串原样返回。
func absolutePath(p string) string {
	p = strings.TrimSpace(p)
	if p == "" {
		return ""
	}
	if abs, err := filepath.Abs(p); err == nil {
		return filepath.Clean(abs)
	}
	return filepath.Clean(p)
}
