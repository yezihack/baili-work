//go:build windows

package selfupdate

import (
	"context"
	"fmt"
	"os/exec"
	"strings"
	"syscall"
)

// install Windows：调用 Inno Setup 生成的静默安装包。
// 安装包脚本已配置 CloseApplications/ForceCloseApplications，并在安装完成后
// 以当前用户身份拉起新程序；调用方只需在 Start 成功后退出当前进程。
func install(_ context.Context, req InstallRequest) (InstallResult, error) {
	if !strings.HasSuffix(strings.ToLower(req.DownloadPath), "-setup.exe") {
		return InstallResult{}, fmt.Errorf("Windows 更新包必须是 -Setup.exe 安装包")
	}
	cmd := exec.Command(req.DownloadPath,
		"/VERYSILENT",
		"/NORESTART",
		"/CLOSEAPPLICATIONS",
		"/FORCECLOSEAPPLICATIONS",
	)
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: syscall.CREATE_NEW_PROCESS_GROUP}
	if err := cmd.Start(); err != nil {
		return InstallResult{}, fmt.Errorf("启动 Windows 更新安装程序失败: %w", err)
	}
	_ = cmd.Process.Release()
	return InstallResult{
		Started:    true,
		Restarting: true,
		Message:    "安装程序已启动，完成后将自动重新打开应用。",
	}, nil
}
