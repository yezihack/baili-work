//go:build !windows

// 非 Windows 平台的 no-op 实现：让 internal/app 的编排层无需 //go:build 分支，
// 同时保证 go vet / 交叉编译能通过。项目实际只在 Windows 上启用这些能力。
package winui

import "errors"

var ErrUnsupported = errors.New("当前系统不支持该原生 UI 能力")

type Taskbar struct{}

func NewTaskbar() (*Taskbar, error) { return nil, ErrUnsupported }
func (t *Taskbar) Set(float64)      {}
func (t *Taskbar) Clear()           {}
func (t *Taskbar) SetBadge(string)  {}
func (t *Taskbar) ClearBadge()      {}

func FindMainWindow() (uintptr, error) { return 0, ErrUnsupported }

// ActivateExistingWindow 在非 Windows 平台无意义（单实例保护仅 Windows 启用）。
func ActivateExistingWindow() bool { return false }

// BringMainWindowToFront 在非 Windows 平台为空操作。
func BringMainWindowToFront() bool { return false }

// MainWindowSnapshot 在非 Windows 平台始终无效，宿主据此跳过窗口状态恢复。
type MainWindowSnapshot struct {
	Valid   bool
	Visible bool
	Iconic  bool
	Zoomed  bool
}

// CaptureMainWindowState 在非 Windows 平台返回无效快照。
func CaptureMainWindowState() MainWindowSnapshot { return MainWindowSnapshot{} }

// ShowWarningBox 在非 Windows 平台为空操作。
func ShowWarningBox(_, _ string) {}

// InstallTrayClickHandler 在非 Windows 平台无意义（托盘点击唤醒仅 Windows 启用）。
func InstallTrayClickHandler(_ func()) bool { return false }

// 非 Windows 平台的 no-op：保持与 windows 实现一致的签名。
func SetWindowThemeMode(dark bool) error { return nil }
func SystemPrefersDark() bool            { return false }
