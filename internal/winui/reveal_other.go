//go:build !windows

// 非 Windows 平台的「打开所在位置」实现：保证 internal/app 的编排层无需
// //go:build 分支，同时让交叉编译与 go vet 通过。项目实际只在 Windows 发布。
package winui

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

// RevealInExplorer 在系统文件管理器中打开 path 所在目录。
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

	dir := path
	if st, err := os.Stat(path); err == nil && !st.IsDir() {
		dir = filepath.Dir(path)
	}

	name, args := "xdg-open", []string{dir}
	if runtime.GOOS == "darwin" {
		name, args = "open", []string{dir}
	}
	if err := exec.Command(name, args...).Start(); err != nil {
		return fmt.Errorf("无法打开文件管理器: %w", err)
	}
	return nil
}
