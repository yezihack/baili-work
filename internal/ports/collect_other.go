//go:build !windows

package ports

import "time"

// collect 在非 Windows 平台不做采集。
//
// 本功能的实现依赖 Windows 的 iphlpapi，其他平台只保留接口形态，
// 让上层代码与前端页面在跨平台构建时依然能够编译通过。
func collect() ([]Entry, Summary, error) {
	return nil, Summary{
		ScannedAt: time.Now().Format(time.RFC3339),
		Message:   "端口采集目前仅支持 Windows 平台",
	}, nil
}
