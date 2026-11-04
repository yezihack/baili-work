package trendshift

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/bytedance/sonic"
)

// ExportJSONSnapshot 把当前内存模型导出为 JSON 快照文件。
//
// 为什么需要这一步：App 有两种构建——
//   - 含 DuckDB（-tags duckdb）：读层直查 DuckDB，JSON 快照只是备份；
//   - 默认构建（无 CGO）：读层只能读 JSON 快照。
//
// 采集写入的是 DuckDB，若不导出 JSON，默认构建的用户就永远看不到新数据。
// 这里复用「内存模型 → JSON」的序列化，保证两条读路径看到的内容一致。
//
// 导出失败只返回错误，不影响已入库的数据（DuckDB 里已有新数据）。
func (s *Service) ExportJSONSnapshot() error {
	s.mu.RLock()
	snap := s.snap
	s.mu.RUnlock()

	if snap == nil {
		return fmt.Errorf("内存模型为空，无法导出快照")
	}

	data, err := sonic.MarshalIndent(snap, "", "  ")
	if err != nil {
		return fmt.Errorf("序列化快照失败: %w", err)
	}

	dir := filepath.Dir(s.jsonPath)
	if dir != "" {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return fmt.Errorf("创建快照目录失败: %w", err)
		}
	}
	if err := os.WriteFile(s.jsonPath, data, 0o644); err != nil {
		return fmt.Errorf("写入快照文件失败: %w", err)
	}
	return nil
}
