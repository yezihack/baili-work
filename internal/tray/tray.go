// Package tray 提供「关闭窗口隐藏到系统托盘」所需的极小状态与跨平台入口。
//
// Wails v2 没有原生托盘，Windows 实现放在 tray_windows.go（用 getlantern/systray），
// 其它平台为空操作。窗口关闭拦截由 cli 层读取 IsForceQuit 决定是否放行。
package tray

import "sync/atomic"

// forceQuit 表示用户从托盘菜单主动点了「退出」。
// 此时 OnBeforeClose 必须放行，否则窗口永远关不掉、进程无法退出。
var forceQuit atomic.Bool

// MarkQuit 标记一次「托盘主动退出」。
func MarkQuit() {
	forceQuit.Store(true)
}

// IsForceQuit 返回是否应放行本次窗口关闭。
func IsForceQuit() bool {
	return forceQuit.Load()
}
