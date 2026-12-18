//go:build !windows && !darwin && !linux

package selfupdate

import (
	"context"
	"fmt"
	"runtime"
)

func install(_ context.Context, _ InstallRequest) (InstallResult, error) {
	return InstallResult{}, fmt.Errorf("平台 %s 暂不支持自动安装更新", runtime.GOOS)
}
