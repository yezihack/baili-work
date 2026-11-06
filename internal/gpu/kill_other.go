//go:build !windows

package gpu

import "errors"

// KillResult 结束进程的结果。
type KillResult struct {
	// PID 被操作的进程 ID。
	PID int `json:"pid"`
	// Killed 是否成功结束。
	Killed bool `json:"killed"`
	// Message 可读的结果文案。
	Message string `json:"message"`
}

// killProcess 非 Windows 平台的占位实现，直接说明不支持。
func killProcess(pid int) (KillResult, error) {
	return KillResult{PID: pid, Message: "结束进程目前仅支持 Windows"},
		errors.New("结束进程目前仅支持 Windows")
}
