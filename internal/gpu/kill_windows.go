//go:build windows

package gpu

import (
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
)

// KillResult 结束进程的结果，供前端直接展示。
type KillResult struct {
	// PID 被操作的进程 ID。
	PID int `json:"pid"`
	// Killed 是否成功结束。进程不存在时也为 false，但语义上等同于「已关闭」。
	Killed bool `json:"killed"`
	// Message 可读的结果文案：成功、被拒绝或失败原因。
	Message string `json:"message"`
}

// killProcess 强制结束指定 PID 的进程（Windows）。
//
// 通过 taskkill /PID <pid> /F 终止目标进程。进程不存在视为「已关闭」语义，
// 不报错；拒绝结束系统关键进程（PID <= 4）与工作台自身，避免误操作系统或自毁。
func killProcess(pid int) (KillResult, error) {
	res := KillResult{PID: pid}

	if pid <= 4 {
		res.Message = "PID 过小，可能是系统关键进程，已拒绝结束"
		return res, nil
	}
	if pid == os.Getpid() {
		res.Message = "不能结束工作台自身进程"
		return res, nil
	}

	out, err := exec.Command("taskkill", "/PID", strconv.Itoa(pid), "/F").CombinedOutput()
	if err != nil {
		msg := strings.TrimSpace(string(out))
		// taskkill 在进程不存在时退出码非 0，归为「已关闭」而非报错
		if isProcessGone(msg) {
			res.Message = "进程已不存在"
			return res, nil
		}
		res.Message = fmt.Sprintf("结束进程失败：%s", msg)
		return res, nil
	}

	res.Killed = true
	res.Message = "进程已结束"
	return res, nil
}

// isProcessGone 判断 taskkill 的输出是否表示「目标进程不存在」。
func isProcessGone(msg string) bool {
	lower := strings.ToLower(msg)
	return strings.Contains(lower, "not found") ||
		strings.Contains(lower, "no running instance") ||
		strings.Contains(msg, "找不到") ||
		strings.Contains(msg, "没有运行的实例")
}
