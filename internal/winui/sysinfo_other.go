//go:build !windows

package winui

import (
	"os"
	"os/exec"
	"runtime"
	"strings"
)

// OSVersion 返回 macOS / Linux 可读系统版本；探测失败时回退到 runtime.GOOS。
func OSVersion() string {
	switch runtime.GOOS {
	case "darwin":
		if v := readDarwinVersion(); v != "" {
			return v
		}
		return "macOS"
	case "linux":
		if data, err := os.ReadFile("/etc/os-release"); err == nil {
			if v := parseOSRelease(string(data)); v != "" {
				return v
			}
		}
		return "Linux"
	default:
		return runtime.GOOS
	}
}

func readDarwinVersion() string {
	name := runSwVers("-productName")
	ver := runSwVers("-productVersion")
	build := runSwVers("-buildVersion")
	return formatDarwinVersion(name, ver, build)
}

func runSwVers(flag string) string {
	out, err := exec.Command("sw_vers", flag).Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}
