package winui

import (
	"fmt"
	"strings"
)

// parseOSRelease 从 Linux /etc/os-release 文本中提取可读发行版名称。
// 优先返回 PRETTY_NAME；缺失时拼接 NAME 与 VERSION_ID。
func parseOSRelease(content string) string {
	var prettyName, name, versionID string
	for _, raw := range strings.Split(content, "\n") {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		v = strings.TrimSpace(v)
		v = strings.Trim(v, `"'`)
		switch strings.TrimSpace(k) {
		case "PRETTY_NAME":
			prettyName = v
		case "NAME":
			name = v
		case "VERSION_ID":
			versionID = v
		}
	}
	if prettyName != "" {
		return prettyName
	}
	if name != "" && versionID != "" {
		return name + " " + versionID
	}
	return name
}

// formatDarwinVersion 将 sw_vers 的输出拼接为可读 macOS 版本字符串。
func formatDarwinVersion(productName, productVersion, buildVersion string) string {
	productName = strings.TrimSpace(productName)
	productVersion = strings.TrimSpace(productVersion)
	buildVersion = strings.TrimSpace(buildVersion)
	if productName == "" && productVersion == "" {
		return ""
	}
	if productName == "" {
		productName = "macOS"
	}
	base := productName
	if productVersion != "" {
		base = productName + " " + productVersion
	}
	if buildVersion != "" {
		return fmt.Sprintf("%s (%s)", base, buildVersion)
	}
	return base
}
