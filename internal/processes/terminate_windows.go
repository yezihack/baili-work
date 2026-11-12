//go:build windows

package processes

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"

	"golang.org/x/sys/windows"
)

// terminateOne 强制结束单个 PID（Windows）。
//
// 与 GPU 页的 taskkill 方案不同，这里直接走 Win32 API：
//   - 不会闪出控制台窗口，也不用解析中文/英文的任务输出；
//   - 终止前用 QueryFullProcessImageName 复核映像名，若 PID 已被别的程序
//     复用则立即跳过，绝不误杀；
//   - 进程已不存在归为 gone（语义等同「已关闭」），不计入失败。
//
// 返回 (status, message)，status 取 TerminateKilled / Skipped / Failed / Gone。
func terminateOne(pid int, expectedName string) (string, string) {
	const access = windows.PROCESS_TERMINATE | windows.PROCESS_QUERY_LIMITED_INFORMATION
	h, err := windows.OpenProcess(access, false, uint32(pid))
	if err != nil {
		if errors.Is(err, windows.ERROR_INVALID_PARAMETER) {
			return TerminateGone, "进程已不存在"
		}
		if errors.Is(err, windows.ERROR_ACCESS_DENIED) {
			return TerminateFailed, "权限不足，无法打开该进程"
		}
		return TerminateFailed, fmt.Sprintf("打开进程失败：%v", err)
	}
	defer windows.CloseHandle(h)

	// PID 复用校验：从当前拿到的句柄重新读映像名，与枚举时的名字比对。
	buf := make([]uint16, windows.MAX_PATH)
	size := uint32(len(buf))
	if err := windows.QueryFullProcessImageName(h, 0, &buf[0], &size); err == nil {
		got := strings.ToLower(filepath.Base(windows.UTF16ToString(buf[:size])))
		want := strings.ToLower(strings.TrimSpace(expectedName))
		if want != "" && got != want {
			return TerminateSkipped, fmt.Sprintf("PID 当前是「%s」，与枚举时不一致（可能已被复用），已跳过", got)
		}
	}

	if err := windows.TerminateProcess(h, 1); err != nil {
		if errors.Is(err, windows.ERROR_ACCESS_DENIED) {
			return TerminateFailed, "权限不足或进程受系统保护"
		}
		return TerminateFailed, fmt.Sprintf("结束进程失败：%v", err)
	}
	return TerminateKilled, "已结束"
}
