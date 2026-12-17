//go:build windows

package winui

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
)

// RevealInExplorer 在资源管理器中定位 path：文件被选中，目录被直接打开。
//
// 两个实现细节值得注意：
//   - 目标不存在时退回打开父目录。用户点「打开所在位置」却毫无反应，比给出
//     一个明确落点更糟；路径和父目录都不存在才算失败。
//   - explorer.exe 复用已运行窗口时会立即退出且退出码非 0，因此只检查 Start
//     是否成功，不用 Run 的结果判断成败。
func RevealInExplorer(path string) error {
	path = strings.TrimSpace(path)
	if path == "" {
		return fmt.Errorf("路径为空")
	}
	if !filepath.IsAbs(path) {
		if abs, err := filepath.Abs(path); err == nil {
			path = abs
		}
	}
	path = filepath.Clean(path)

	// 手工拼命令行：Go 的参数转义会把整个 /select,C:\a b\c 包成一对引号，
	// explorer 对这种形式解析不稳；这里只在路径两侧加引号。
	// 目标是目录时直接打开目录，目标是文件时高亮选中，缺失时退回打开父目录。
	var line string
	if st, err := os.Stat(path); err != nil {
		dir := filepath.Dir(path)
		if _, derr := os.Stat(dir); derr != nil {
			return fmt.Errorf("路径不存在: %s", path)
		}
		line = fmt.Sprintf(`explorer.exe "%s"`, dir)
	} else if st.IsDir() {
		line = fmt.Sprintf(`explorer.exe "%s"`, path)
	} else {
		line = fmt.Sprintf(`explorer.exe /select,"%s"`, path)
	}

	cmd := exec.Command("explorer.exe")
	cmd.SysProcAttr = &syscall.SysProcAttr{CmdLine: line}
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("无法打开资源管理器: %w", err)
	}
	// explorer 是常驻进程，不等待退出，只释放句柄。
	_ = cmd.Process.Release()
	return nil
}
