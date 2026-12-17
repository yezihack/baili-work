// Package autostart 提供跨平台的「开机自动启动」注册能力（纯 Go，无需管理员权限）。
//
// 各平台落点：
//   - Windows：注册表 HKCU\Software\Microsoft\Windows\CurrentVersion\Run（值名 BailiWork），
//     同时在显式开启/关闭时清理 StartupApproved\Run 的覆盖标记；
//   - macOS  ：~/Library/LaunchAgents/com.yezihack.bailiwork.plist；
//   - Linux  ：$XDG_CONFIG_HOME/autostart/bailiwork.desktop（回退 ~/.config/autostart/）。
//
// 安全护栏：开发态临时构建（go test / go run / bailiwork-dev）不会向系统启动项写入临时路径，
// 避免开发调试意外覆盖或污染已安装正式版的开机启动配置。
package autostart

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const (
	// ValueName 是 Windows 注册表启动项名称。
	ValueName = "BailiWork"
	// MacLabel 是 macOS LaunchAgent 的反向域名标识。
	MacLabel = "com.yezihack.bailiwork"
	// LinuxDesktopName 是 Linux XDG autostart 桌面项文件名。
	LinuxDesktopName = "bailiwork.desktop"
	// DisplayName 是系统启动项展示名称。
	DisplayName = "百里觅码工作台"
)

var (
	// ErrEphemeralBinary 表示当前进程来自测试/临时/开发构建，跳过写入系统启动项。
	ErrEphemeralBinary = errors.New("当前为开发或临时构建程序，已跳过系统开机启动项注册")
	// ErrUnsupported 表示当前平台不支持自动注册开机启动。
	ErrUnsupported = errors.New("当前系统不支持开机启动设置")
)

// Manager 定义开机启动管理边界，便于业务层注入替身做单元测试而不触碰宿主系统。
type Manager interface {
	// Supported 返回当前操作系统是否支持开机启动配置。
	Supported() bool
	// IsEnabled 返回系统层当前是否已登记开机启动项。
	IsEnabled() (bool, error)
	// Set 显式开启或关闭系统开机启动项（用户主动切换开关时调用）。
	Set(enabled bool) error
	// SyncOnStartup 在应用启动时按用户偏好对齐系统启动项。
	// 若已存在且路径一致则不重复写入；仅在未登记或程序路径变更时补齐。
	SyncOnStartup(enabled bool) error
}

// Default 返回当前平台默认的开机启动管理器。
func Default() Manager {
	return newPlatformManager()
}

// Supported 返回当前平台是否支持开机启动。
func Supported() bool {
	return Default().Supported()
}

// IsTestOrGoRunBinary 判断 exePath 是否为 `go test` / `go run` 产生的临时二进制。
// 这类进程绝不能读写宿主机的真实开机启动项（包括删除操作）。
func IsTestOrGoRunBinary(exePath string) bool {
	p := strings.TrimSpace(exePath)
	if p == "" {
		return true
	}
	base := strings.ToLower(filepath.Base(p))
	stem := strings.TrimSuffix(base, ".exe")
	if strings.HasSuffix(stem, ".test") {
		return true
	}
	clean := filepath.Clean(p)
	lower := strings.ToLower(clean)
	if strings.Contains(lower, "go-build") {
		tmp := strings.ToLower(filepath.Clean(os.TempDir()))
		if tmp != "" && strings.HasPrefix(lower, tmp) {
			return true
		}
	}
	return false
}

// IsEphemeralExecutable 判断 exePath 是否属于开发/临时构建（含 wails dev 的 bailiwork-dev）。
// 开启开机启动时跳过这类二进制，以免把需要 dev server 或临时路径的程序写进系统启动项。
func IsEphemeralExecutable(exePath string) bool {
	if IsTestOrGoRunBinary(exePath) {
		return true
	}
	base := strings.ToLower(filepath.Base(strings.TrimSpace(exePath)))
	stem := strings.TrimSuffix(base, ".exe")
	return stem == "bailiwork-dev" || strings.HasSuffix(stem, "-dev")
}

// resolveExecutable 解析当前可执行文件的规范绝对路径。
func resolveExecutable(exeFn func() (string, error)) (string, error) {
	if exeFn == nil {
		exeFn = os.Executable
	}
	exe, err := exeFn()
	if err != nil {
		return "", fmt.Errorf("定位当前可执行文件失败: %w", err)
	}
	exe = strings.TrimSpace(exe)
	if exe == "" {
		return "", fmt.Errorf("当前可执行文件路径为空")
	}
	if abs, err := filepath.Abs(exe); err == nil {
		exe = abs
	}
	return filepath.Clean(exe), nil
}

// FormatWindowsCommand 生成 Windows Run 注册表值（用双引号包裹路径以兼容空格目录）。
func FormatWindowsCommand(exePath string) string {
	return fmt.Sprintf(`"%s"`, filepath.Clean(strings.TrimSpace(exePath)))
}

// ParseWindowsCommand 从 Windows Run 注册表命令行中提取可执行文件路径。
func ParseWindowsCommand(cmd string) string {
	s := strings.TrimSpace(cmd)
	if s == "" {
		return ""
	}
	if strings.HasPrefix(s, `"`) {
		if end := strings.Index(s[1:], `"`); end >= 0 {
			return filepath.Clean(strings.TrimSpace(s[1 : 1+end]))
		}
	}
	if idx := strings.IndexAny(s, " \t"); idx >= 0 {
		s = s[:idx]
	}
	return filepath.Clean(strings.TrimSpace(s))
}

// RenderLaunchAgentPlist 渲染 macOS LaunchAgent plist 内容。
func RenderLaunchAgentPlist(label, exePath string) string {
	return fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
	<key>Label</key>
	<string>%s</string>
	<key>ProgramArguments</key>
	<array>
		<string>%s</string>
	</array>
	<key>RunAtLoad</key>
	<true/>
	<key>KeepAlive</key>
	<false/>
</dict>
</plist>
`, xmlEscape(label), xmlEscape(filepath.Clean(exePath)))
}

// RenderLinuxDesktopEntry 渲染 Linux XDG autostart .desktop 内容。
func RenderLinuxDesktopEntry(name, exePath string) string {
	escaped := strings.ReplaceAll(filepath.Clean(exePath), `\`, `\\`)
	escaped = strings.ReplaceAll(escaped, `"`, `\"`)
	return fmt.Sprintf(`[Desktop Entry]
Type=Application
Version=1.0
Name=%s
Comment=百里觅码工作台桌面应用
Exec="%s"
Terminal=false
X-GNOME-Autostart-enabled=true
`, name, escaped)
}

func xmlEscape(s string) string {
	r := strings.NewReplacer(
		"&", "&amp;",
		"<", "&lt;",
		">", "&gt;",
		`"`, "&quot;",
		"'", "&apos;",
	)
	return r.Replace(s)
}
