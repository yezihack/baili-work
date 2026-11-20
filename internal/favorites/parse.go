package favorites

// 仓库地址解析：把用户粘贴的各种 GitHub 地址形态统一成 owner/name。
//
// 支持：
//   - 完整 URL：https://github.com/owner/name/（可带 www、http、末尾 /、.git、查询串）
//   - 裸 owner/name：owner/name
//   - 仅提取 github.com 域名后的前两段路径（忽略 /tree/... 等后续路径）
//
// 安全：解析结果严格匹配仓库名正则后才放行，杜绝把任意字符串拼进 GitHub API URL（SSRF）。
// 非 GitHub 域名一律拒绝，避免用户以为在收藏别的平台的仓库却生成错误链接。

import (
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strings"
)

// repoRefRE 只放行 owner/name 形式，与 app 层 zread 的校验口径保持一致。
// 允许 GitHub 仓库名常见的字母数字、点、下划线、连字符；单段长度 1~100。
var repoRefRE = regexp.MustCompile(`^[A-Za-z0-9_.-]{1,100}/[A-Za-z0-9_.-]{1,100}$`)

// ParseRepoRef 从用户输入的仓库地址中解析出规范的 owner/name。
//
// 返回值保证是 owner/name 形式，可直接用于拼 GitHub API / 网页 URL。
// 任何不合法输入（空串、非 GitHub 域名、路径段不足、含非法字符）都返回明确错误。
func ParseRepoRef(raw string) (string, error) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return "", errors.New("请输入仓库地址，例如 owner/name 或 https://github.com/owner/name")
	}

	// 1) 去掉 URL 协议头（只认 http/https；其它协议直接拒绝）。
	if i := strings.Index(s, "://"); i >= 0 {
		scheme := strings.ToLower(s[:i])
		if scheme != "http" && scheme != "https" {
			return "", fmt.Errorf("不支持的地址协议 %q，请使用 http/https 或 owner/name", scheme)
		}
		s = s[i+3:]
	}

	// 2) 若带 host，必须是 github.com / www.github.com，否则拒绝。
	//    没有 host 时按裸 owner/name 处理。
	if slash := strings.IndexByte(s, '/'); slash >= 0 {
		host := strings.ToLower(strings.TrimSpace(s[:slash]))
		switch host {
		case "github.com", "www.github.com":
			s = s[slash+1:]
		default:
			// 裸 owner/name 的第一个路径段不含点；含点的第一段视为未知域名。
			if strings.Contains(host, ".") || strings.Contains(host, ":") {
				return "", fmt.Errorf("只支持 GitHub 仓库：%q", raw)
			}
			// 否则保留整串，交给裸格式解析（如 owner/name）。
		}
	}

	// 3) 去掉查询串 / 片段，按 / 切段，只取前两段（忽略 /tree/... 等后续路径）。
	if i := strings.IndexAny(s, "?#"); i >= 0 {
		s = s[:i]
	}
	parts := strings.Split(s, "/")
	if len(parts) < 2 {
		return "", fmt.Errorf("仓库地址不完整：%q，应为 owner/name", raw)
	}
	owner := strings.TrimSpace(parts[0])
	name := strings.TrimSpace(parts[1])
	// 去掉 .git 后缀与末尾多余空白（粘贴 git 地址时常见）。
	name = strings.TrimSuffix(name, ".git")

	repo := owner + "/" + name
	if !repoRefRE.MatchString(repo) {
		return "", fmt.Errorf("仓库地址不合法：%q，应为 owner/name 形式", raw)
	}
	return repo, nil
}

// RepoWebURL 由规范的 owner/name 生成 GitHub 网页地址。
// 入参应先经过 ParseRepoRef；这里仍做一次转义，确保拼接安全。
func RepoWebURL(repo string) string {
	parts := strings.Split(repo, "/")
	if len(parts) != 2 {
		return "https://github.com/" + repo
	}
	return "https://github.com/" + url.PathEscape(parts[0]) + "/" + url.PathEscape(parts[1])
}
