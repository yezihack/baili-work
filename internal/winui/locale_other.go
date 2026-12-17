//go:build !windows

package winui

import (
	"context"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"time"
)

// SystemLocaleTags 返回当前非 Windows 系统用户的语言偏好列表（如 ["ja_JP.UTF-8", "en_US.UTF-8"]）。
//
// 按标准 POSIX 优先级检查 LANGUAGE / LC_ALL / LC_MESSAGES / LANG；
// macOS 上环境变量缺失时再尝试读取系统默认偏好 AppleLanguages。
func SystemLocaleTags() []string {
	var tags []string
	appendTag := func(raw string) {
		raw = strings.TrimSpace(raw)
		if raw == "" {
			return
		}
		upper := strings.ToUpper(raw)
		if upper == "C" || upper == "POSIX" || strings.HasPrefix(upper, "C.") || strings.HasPrefix(upper, "POSIX.") {
			return
		}
		tags = append(tags, raw)
	}

	if langList := os.Getenv("LANGUAGE"); langList != "" {
		for _, part := range strings.Split(langList, ":") {
			appendTag(part)
		}
	}
	for _, key := range []string{"LC_ALL", "LC_MESSAGES", "LANG"} {
		appendTag(os.Getenv(key))
	}
	if len(tags) > 0 {
		return tags
	}

	if runtime.GOOS == "darwin" {
		ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
		defer cancel()
		out, err := exec.CommandContext(ctx, "defaults", "read", "-g", "AppleLanguages").Output()
		if err == nil {
			for _, line := range strings.Split(string(out), "\n") {
				s := strings.TrimSpace(line)
				s = strings.Trim(s, `()," `)
				appendTag(s)
			}
		}
	}
	return tags
}
