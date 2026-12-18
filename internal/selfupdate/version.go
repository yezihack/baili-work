package selfupdate

import (
	"fmt"
	"strconv"
	"strings"
)

// semanticVersion 是只覆盖 MAJOR.MINOR.PATCH 的轻量版本表示。
// 项目 tag 形如 v0.1.0，前端 package.json 形如 0.1.0，这里统一处理。
type semanticVersion struct {
	major int
	minor int
	patch int
	pre   string
}

// ErrNotSemantic 表示版本不是可比较的稳定语义化版本。
// 开发构建的 dev / unknown 会走这里，避免误判为「有更新」。
var ErrNotSemantic = fmt.Errorf("版本号不是可比较的语义化版本")

// ParseVersion 解析 v?MAJOR.MINOR.PATCH[-PRERELEASE][+BUILD] 形式的版本号。
// 构建元数据被忽略；预发布部分被保留，供 IsStable 判断是否跳过。
func ParseVersion(raw string) (semanticVersion, error) {
	s := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(raw), "v"))
	if s == "" {
		return semanticVersion{}, ErrNotSemantic
	}
	pre := ""
	if i := strings.IndexAny(s, "-+"); i >= 0 {
		if s[i] == '-' {
			tail := s[i+1:]
			if j := strings.IndexByte(tail, '+'); j >= 0 {
				tail = tail[:j]
			}
			pre = tail
		}
		s = s[:i]
	}
	parts := strings.Split(s, ".")
	if len(parts) != 3 {
		return semanticVersion{}, ErrNotSemantic
	}
	nums := [3]int{}
	for i, part := range parts {
		if part == "" {
			return semanticVersion{}, ErrNotSemantic
		}
		n, err := strconv.Atoi(part)
		if err != nil || n < 0 {
			return semanticVersion{}, ErrNotSemantic
		}
		nums[i] = n
	}
	return semanticVersion{major: nums[0], minor: nums[1], patch: nums[2], pre: pre}, nil
}

// IsStable 判断 tag 是否为稳定版本（无预发布标识）。
func IsStable(raw string) bool {
	v, err := ParseVersion(raw)
	return err == nil && v.pre == ""
}

// IsNewer 判断 latest 是否严格大于 current。
// 任一方不是稳定语义化版本时返回错误，调用方应跳过自动检查并提示。
func IsNewer(latest, current string) (bool, error) {
	l, err := ParseVersion(latest)
	if err != nil || l.pre != "" {
		return false, ErrNotSemantic
	}
	c, err := ParseVersion(current)
	if err != nil || c.pre != "" {
		return false, ErrNotSemantic
	}
	if l.major != c.major {
		return l.major > c.major, nil
	}
	if l.minor != c.minor {
		return l.minor > c.minor, nil
	}
	return l.patch > c.patch, nil
}
