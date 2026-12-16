//go:build !windows

package winui

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

// RevealInExplorer 在 macOS Finder 或 Linux 系统文件管理器中定位 path。
//
// macOS 对已存在的文件调用 `open -R <file>` 直接高亮选中（与 Windows explorer /select 一致），
// 对目录直接 `open <dir>`；目标缺失时退回打开其父目录。Linux 通过 xdg-open 打开所在目录。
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

	st, statErr := os.Stat(path)
	target := path
	selectFile := false
	if statErr != nil {
		parent := filepath.Dir(path)
		if _, perr := os.Stat(parent); perr != nil {
			return fmt.Errorf("路径不存在: %s", path)
		}
		target = parent
	} else if !st.IsDir() {
		if runtime.GOOS == "darwin" {
			selectFile = true
		} else {
			target = filepath.Dir(path)
		}
	}

	var cmd *exec.Cmd
	if runtime.GOOS == "darwin" {
		if selectFile {
			cmd = exec.Command("open", "-R", target)
		} else {
			cmd = exec.Command("open", target)
		}
	} else {
		cmd = exec.Command("xdg-open", target)
	}
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("无法打开文件管理器: %w", err)
	}
	_ = cmd.Process.Release()
	return nil
}
