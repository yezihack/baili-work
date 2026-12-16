//go:build !windows

// 非 Windows 平台的空实现：当前单实例保护只解决 Windows 上「点 X 隐藏到托盘
// 后反复双击 exe」导致的多开问题。macOS 的 .app 双击由 LaunchServices 管理、
// Linux 由桌面环境管理，行为与 Windows 不同，暂不引入互斥。
//
// 保留同签名让 cli.run 无需 #build 分支，同时保证 go vet / 交叉编译通过。
package singleinstance

// Guard 在非 Windows 平台是空壳。
type Guard struct{}

// Acquire 永远认为本进程是唯一实例。
func Acquire() (*Guard, Result, error) { return &Guard{}, Result{IsFirst: true}, nil }

// Close 空实现。
func (g *Guard) Close() {}

// IsRunning 恒为 false。
func IsRunning() bool { return false }
