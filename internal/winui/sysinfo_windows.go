//go:build windows

package winui

import (
	"fmt"
	"strconv"
	"strings"

	"golang.org/x/sys/windows/registry"
)

// OSVersion 返回面向用户展示的 Windows 版本，例如
// "Windows 11 专业版 24H2 (26100.2314)"。
//
// 两个细节：
//   - 注册表里的 ProductName 在 Windows 11 上仍然写着 "Windows 10"，这是微软
//     的历史包袱；因此按 CurrentBuildNumber ≥ 22000 把 10 改判成 11，否则关于页
//     会把用户的系统版本报错。
//   - 任一键读不到都退化成较短的描述，不返回错误——关于页缺一行信息，
//     比整页打不开好得多。
func OSVersion() string {
	k, err := registry.OpenKey(registry.LOCAL_MACHINE,
		`SOFTWARE\Microsoft\Windows NT\CurrentVersion`, registry.QUERY_VALUE)
	if err != nil {
		return "Windows"
	}
	defer func() { _ = k.Close() }()

	name, _, _ := k.GetStringValue("ProductName")
	name = strings.TrimSpace(name)

	build, _, _ := k.GetStringValue("CurrentBuildNumber")
	if n, convErr := strconv.Atoi(build); convErr == nil && n >= 22000 {
		name = strings.Replace(name, "Windows 10", "Windows 11", 1)
	}
	if name == "" {
		name = "Windows"
	}

	parts := []string{name}
	if dv, _, dvErr := k.GetStringValue("DisplayVersion"); dvErr == nil && dv != "" {
		parts = append(parts, dv)
	}
	// 完整版本号 = 内部版本号 + 更新号（UBR），排障时用来对齐已知问题。
	ver := build
	if ubr, _, ubrErr := k.GetIntegerValue("UBR"); ubrErr == nil && build != "" {
		ver = fmt.Sprintf("%s.%d", build, ubr)
	}
	if ver != "" {
		parts = append(parts, "("+ver+")")
	}

	return strings.Join(parts, " ")
}
