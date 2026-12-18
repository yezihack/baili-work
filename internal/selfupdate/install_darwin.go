//go:build darwin

package selfupdate

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// install macOS：挂载 DMG，替换当前运行的 .app，然后拉起新版本。
// 目标目录不可写时不请求管理员权限，改为把新 app 放到更新目录供用户拖动。
func install(ctx context.Context, req InstallRequest) (InstallResult, error) {
	if !strings.HasSuffix(strings.ToLower(req.DownloadPath), ".dmg") {
		return InstallResult{}, fmt.Errorf("macOS 更新包必须是 .dmg 镜像")
	}
	mount, err := attachDMG(ctx, req.DownloadPath)
	if err != nil {
		return InstallResult{}, err
	}
	defer detachDMG(mount)

	src := filepath.Join(mount, "bailiwork.app")
	st, err := os.Stat(src)
	if err != nil || !st.IsDir() {
		return InstallResult{}, fmt.Errorf("DMG 中缺少 bailiwork.app")
	}

	target := currentAppBundle(req.ExecutablePath)
	if target == "" || !dirWritable(filepath.Dir(target)) {
		manual := filepath.Join(req.UpdatesDir, "bailiwork.app")
		if err := copyBundle(ctx, src, manual); err != nil {
			return InstallResult{}, err
		}
		return InstallResult{
			ManualInstall: true,
			Path:          manual,
			Message:       "当前应用目录不可写，新版本已放到更新目录，请手动拖到「应用程序」。",
		}, nil
	}

	backup := target + ".old"
	_ = os.RemoveAll(backup)
	if err := os.Rename(target, backup); err != nil {
		return InstallResult{}, fmt.Errorf("备份当前应用失败: %w", err)
	}
	if err := copyBundle(ctx, src, target); err != nil {
		_ = os.RemoveAll(target)
		_ = os.Rename(backup, target)
		return InstallResult{}, err
	}
	_ = os.RemoveAll(backup)

	// DMG 中的应用已是 ad-hoc 签名；仅清理隔离属性，保持与手动安装指引一致。
	_, _ = runCommand(ctx, "xattr", "-cr", target)

	cmd := exec.Command("open", "-n", target)
	if err := cmd.Start(); err != nil {
		return InstallResult{}, fmt.Errorf("启动新版本失败: %w", err)
	}
	_ = cmd.Process.Release()
	return InstallResult{
		Started:    true,
		Restarting: true,
		Message:    "新版本已安装，正在重新打开应用。",
	}, nil
}

func attachDMG(ctx context.Context, path string) (string, error) {
	out, err := runCommand(ctx, "hdiutil", "attach", "-nobrowse", "-noautoopen", path)
	if err != nil {
		return "", fmt.Errorf("挂载 DMG 失败: %w", err)
	}
	for _, line := range strings.Split(out, "\n") {
		if idx := strings.Index(line, "/Volumes/"); idx >= 0 {
			return strings.TrimSpace(line[idx:]), nil
		}
	}
	return "", fmt.Errorf("无法从 hdiutil 输出中确定挂载点")
}

func detachDMG(mount string) {
	if mount == "" {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_, _ = runCommand(ctx, "hdiutil", "detach", mount)
}

func currentAppBundle(executable string) string {
	path, err := filepath.Abs(executable)
	if err != nil || path == "" {
		return filepath.Join("/Applications", "bailiwork.app")
	}
	for {
		if strings.EqualFold(filepath.Ext(path), ".app") {
			return path
		}
		parent := filepath.Dir(path)
		if parent == path {
			break
		}
		path = parent
	}
	return filepath.Join("/Applications", "bailiwork.app")
}

func dirWritable(dir string) bool {
	f, err := os.CreateTemp(dir, ".bailiwork-write-test-")
	if err != nil {
		return false
	}
	name := f.Name()
	_ = f.Close()
	_ = os.Remove(name)
	return true
}

func copyBundle(ctx context.Context, src, dst string) error {
	if err := os.RemoveAll(dst); err != nil {
		return fmt.Errorf("清理旧应用副本失败: %w", err)
	}
	if out, err := runCommand(ctx, "ditto", src, dst); err != nil {
		return fmt.Errorf("复制应用失败: %s: %w", strings.TrimSpace(out), err)
	}
	return nil
}

func runCommand(ctx context.Context, name string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, name, args...)
	out, err := cmd.CombinedOutput()
	return string(out), err
}
