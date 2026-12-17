//go:build !windows

package traffic

import "errors"

func newCollector() (collector, error) {
	return nil, errors.New("实时流量采集目前仅支持 Windows 平台")
}
