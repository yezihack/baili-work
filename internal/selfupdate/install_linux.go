//go:build linux

package selfupdate

import (
	"archive/tar"
	"compress/gzip"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
)

// install Linux：安全解压 tar.gz，替换当前二进制并拉起新进程。
// 当前安装位置不可写时不提权，保留解压目录供用户手动替换。
func install(_ context.Context, req InstallRequest) (InstallResult, error) {
	if !strings.HasSuffix(strings.ToLower(req.DownloadPath), ".tar.gz") {
		return InstallResult{}, fmt.Errorf("Linux 更新包必须是 .tar.gz 归档")
	}
	rootName := strings.TrimSuffix(filepath.Base(req.DownloadPath), ".tar.gz")
	extractDir := filepath.Join(req.UpdatesDir, rootName)
	if err := extractArchive(req.DownloadPath, extractDir); err != nil {
		return InstallResult{}, err
	}
	newBinary := filepath.Join(extractDir, rootName, "bailiwork")
	if st, err := os.Stat(newBinary); err != nil || st.IsDir() {
		return InstallResult{}, fmt.Errorf("归档中缺少可执行文件 %s", rootName+"/bailiwork")
	}

	target, err := filepath.Abs(req.ExecutablePath)
	if err != nil || target == "" {
		return InstallResult{}, fmt.Errorf("无法确定当前可执行文件路径")
	}
	if !dirWritable(filepath.Dir(target)) {
		return InstallResult{
			ManualInstall: true,
			Path:          extractDir,
			Message:       "当前安装目录不可写，新版本已解压到更新目录，请手动替换可执行文件。",
		}, nil
	}

	backup := target + ".old"
	_ = os.Remove(backup)
	if err := os.Rename(target, backup); err != nil {
		return InstallResult{}, fmt.Errorf("备份当前程序失败: %w", err)
	}
	if err := copyExecutable(newBinary, target); err != nil {
		_ = os.Remove(target)
		_ = os.Rename(backup, target)
		return InstallResult{}, err
	}
	_ = os.Remove(backup)

	cmd := exec.Command(target)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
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

// extractArchive 把归档安全解压到 destDir：拒绝绝对路径、上级目录跳转与非普通文件。
func extractArchive(archive, destDir string) error {
	f, err := os.Open(archive)
	if err != nil {
		return fmt.Errorf("打开更新归档失败: %w", err)
	}
	defer f.Close()
	gz, err := gzip.NewReader(f)
	if err != nil {
		return fmt.Errorf("解压更新归档失败: %w", err)
	}
	defer gz.Close()

	tr := tar.NewReader(gz)
	for {
		header, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return fmt.Errorf("读取更新归档失败: %w", err)
		}
		name := filepath.Clean(header.Name)
		if filepath.IsAbs(name) || name == "." || strings.HasPrefix(name, ".."+string(filepath.Separator)) || name == ".." {
			return fmt.Errorf("更新归档包含非法路径: %s", header.Name)
		}
		target := filepath.Join(destDir, name)
		rel, err := filepath.Rel(destDir, target)
		if err != nil || strings.HasPrefix(rel, "..") {
			return fmt.Errorf("更新归档路径越界: %s", header.Name)
		}
		switch header.Typeflag {
		case tar.TypeDir:
			if err := os.MkdirAll(target, 0o755); err != nil {
				return fmt.Errorf("创建归档目录失败: %w", err)
			}
		case tar.TypeReg:
			if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
				return fmt.Errorf("创建归档文件目录失败: %w", err)
			}
			if err := writeArchiveFile(target, tr, header.FileInfo().Mode()); err != nil {
				return err
			}
		default:
			// 链接、设备节点等在发布包中不需要，直接拒绝以缩小攻击面。
			return fmt.Errorf("更新归档包含不支持的文件类型: %s", header.Name)
		}
	}
	return nil
}

func writeArchiveFile(path string, src io.Reader, mode os.FileMode) error {
	out, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, mode.Perm())
	if err != nil {
		return fmt.Errorf("写入归档文件失败: %w", err)
	}
	if _, err := io.Copy(out, src); err != nil {
		_ = out.Close()
		return fmt.Errorf("解压归档文件失败: %w", err)
	}
	return out.Close()
}

func copyExecutable(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return fmt.Errorf("打开新版本程序失败: %w", err)
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o755)
	if err != nil {
		return fmt.Errorf("写入新版本程序失败: %w", err)
	}
	if _, err := io.Copy(out, in); err != nil {
		_ = out.Close()
		return fmt.Errorf("复制新版本程序失败: %w", err)
	}
	if err := out.Close(); err != nil {
		return fmt.Errorf("关闭新版本程序失败: %w", err)
	}
	return os.Chmod(dst, 0o755)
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
