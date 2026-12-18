package selfupdate

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

const downloadBufferSize = 64 * 1024

// Download 流式下载资产到 destDir，校验长度后原子改名为资产原文件名。
// onProgress 可为 nil；非 nil 时按读取块回调，前端负责节流渲染。
func Download(ctx context.Context, client *http.Client, asset UpdateAsset, destDir string, onProgress func(Progress)) (string, error) {
	if asset.Name == "" || asset.URL == "" {
		return "", fmt.Errorf("更新资产缺少下载地址")
	}
	if err := os.MkdirAll(destDir, 0o755); err != nil {
		return "", fmt.Errorf("创建更新目录失败: %w", err)
	}
	if client == nil {
		client = &http.Client{Timeout: 5 * time.Minute}
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, asset.URL, nil)
	if err != nil {
		return "", fmt.Errorf("构造下载请求失败: %w", err)
	}
	req.Header.Set("User-Agent", "bailiwork-updater")
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("下载更新包失败: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("下载更新包返回 HTTP %d", resp.StatusCode)
	}

	total := asset.Size
	if total <= 0 && resp.ContentLength > 0 {
		total = resp.ContentLength
	}
	if total > 0 && resp.ContentLength > 0 && resp.ContentLength != total {
		return "", fmt.Errorf("更新包长度不符：Release 声明 %d 字节，实际 %d 字节", total, resp.ContentLength)
	}

	tmp, err := os.CreateTemp(destDir, "."+filepath.Base(asset.Name)+".*.part")
	if err != nil {
		return "", fmt.Errorf("创建临时更新文件失败: %w", err)
	}
	tmpPath := tmp.Name()
	committed := false
	defer func() {
		_ = tmp.Close()
		if !committed {
			_ = os.Remove(tmpPath)
		}
	}()

	buf := make([]byte, downloadBufferSize)
	downloaded := int64(0)
	for {
		n, readErr := resp.Body.Read(buf)
		if n > 0 {
			written, writeErr := tmp.Write(buf[:n])
			if writeErr != nil {
				return "", fmt.Errorf("写入更新包失败: %w", writeErr)
			}
			downloaded += int64(written)
			if onProgress != nil {
				pct := float64(0)
				if total > 0 {
					pct = float64(downloaded) / float64(total) * 100
					if pct > 100 {
						pct = 100
					}
				}
				onProgress(Progress{DownloadedBytes: downloaded, TotalBytes: total, Percent: pct})
			}
		}
		if readErr == io.EOF {
			break
		}
		if readErr != nil {
			return "", fmt.Errorf("读取更新包失败: %w", readErr)
		}
	}
	if total > 0 && downloaded != total {
		return "", fmt.Errorf("更新包下载不完整：期望 %d 字节，实际 %d 字节", total, downloaded)
	}
	if err := tmp.Sync(); err != nil {
		return "", fmt.Errorf("刷新更新包失败: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return "", fmt.Errorf("关闭更新包失败: %w", err)
	}

	finalPath := filepath.Join(destDir, filepath.Base(asset.Name))
	if err := os.Remove(finalPath); err != nil && !os.IsNotExist(err) {
		return "", fmt.Errorf("清理旧更新包失败: %w", err)
	}
	if err := os.Rename(tmpPath, finalPath); err != nil {
		return "", fmt.Errorf("保存更新包失败: %w", err)
	}
	committed = true
	return finalPath, nil
}

// FetchChecksums 下载并原样返回 Release 的 SHA256SUMS.txt。
func FetchChecksums(ctx context.Context, client *http.Client, asset UpdateAsset) ([]byte, error) {
	if asset.URL == "" {
		return nil, fmt.Errorf("校验清单缺少下载地址")
	}
	if client == nil {
		client = &http.Client{Timeout: 30 * time.Second}
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, asset.URL, nil)
	if err != nil {
		return nil, fmt.Errorf("构造校验清单请求失败: %w", err)
	}
	req.Header.Set("User-Agent", "bailiwork-updater")
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("下载校验清单失败: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("下载校验清单返回 HTTP %d", resp.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, 1024*1024))
	if err != nil {
		return nil, fmt.Errorf("读取校验清单失败: %w", err)
	}
	return data, nil
}
