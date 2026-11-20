package favorites

// GitHub REST API 抓取仓库元数据，供「按地址添加收藏」在榜单未命中时兜底。
//
// 设计要点：
//   - 只拼固定的 api.github.com/repos/{owner}/{name}，且 repo 必须先过 ParseRepoRef
//     的严格校验，杜绝 SSRF；
//   - 未认证请求限流 60 次/小时，遇到 403/429 且余量为 0 时返回 ErrRateLimited，
//     由上层提示用户稍后重试，不做无意义的空间轮询；
//   - 网络抖动重试 2 次（404 / 限流 / ctx 取消不重试）；
//   - 只取展示所需字段（描述 / 语言 / 星标 / Fork / topics），不落库，
//     由上层组装成 Input 交给 Service.Add。

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const githubAPIBase = "https://api.github.com"

var (
	// ErrRepoNotFound GitHub 返回 404（仓库不存在或私有）。
	ErrRepoNotFound = errors.New("GitHub 上找不到该仓库，或仓库为私有")
	// ErrRateLimited GitHub 未认证请求限流（403/429 且 X-RateLimit-Remaining 为 0）。
	ErrRateLimited = errors.New("GitHub API 请求过于频繁，请稍后再试或配置 Token")
)

// RepoMeta 从 GitHub API 抓到的仓库展示元数据。
type RepoMeta struct {
	FullName    string
	Description string
	Language    string
	Stars       int64
	Forks       int64
	Topics      []string
	HTMLURL     string
}

// githubRepoResponse GitHub /repos/{owner}/{repo} 响应中我们关心的字段。
// 指针类型用于区分「字段缺失 / null」与空字符串。
type githubRepoResponse struct {
	FullName        string   `json:"full_name"`
	Description     *string  `json:"description"`
	Language        *string  `json:"language"`
	StargazersCount int64    `json:"stargazers_count"`
	ForksCount      int64    `json:"forks_count"`
	Topics          []string `json:"topics"`
	HTMLURL         string   `json:"html_url"`
}

// FetchRepoMeta 抓取仓库元数据。repo 必须是 owner/name 规范形式。
// client 为 nil 时使用 http.DefaultClient；超时由传入的 ctx 控制。
func FetchRepoMeta(ctx context.Context, client *http.Client, repo string) (RepoMeta, error) {
	return fetchRepoMetaFrom(ctx, client, githubAPIBase, repo)
}

// fetchRepoMetaFrom 是带可注入 base URL 的实现，供单测覆盖；生产走 FetchRepoMeta。
func fetchRepoMetaFrom(ctx context.Context, client *http.Client, base, repo string) (RepoMeta, error) {
	if !repoRefRE.MatchString(strings.TrimSpace(repo)) {
		return RepoMeta{}, fmt.Errorf("仓库名不合法：%q", repo)
	}
	if client == nil {
		client = http.DefaultClient
	}
	parts := strings.Split(strings.TrimSpace(repo), "/")
	apiURL := strings.TrimRight(base, "/") + "/repos/" +
		url.PathEscape(parts[0]) + "/" + url.PathEscape(parts[1])

	const attempts = 3
	var lastErr error
	for attempt := 1; attempt <= attempts; attempt++ {
		meta, err := fetchRepoMetaOnce(ctx, client, apiURL)
		if err == nil {
			return meta, nil
		}
		lastErr = err
		// 确定性失败与取消不重试。
		if errors.Is(err, ErrRepoNotFound) || errors.Is(err, ErrRateLimited) ||
			errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
			return RepoMeta{}, err
		}
		if attempt < attempts {
			select {
			case <-ctx.Done():
				return RepoMeta{}, ctx.Err()
			case <-time.After(time.Duration(attempt) * 500 * time.Millisecond):
			}
		}
	}
	return RepoMeta{}, lastErr
}

func fetchRepoMetaOnce(ctx context.Context, client *http.Client, apiURL string) (RepoMeta, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, apiURL, nil)
	if err != nil {
		return RepoMeta{}, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "Mozilla/5.0 (compatible; bailiwork/1.0)")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")

	resp, err := client.Do(req)
	if err != nil {
		return RepoMeta{}, fmt.Errorf("请求 GitHub API 失败：%w", err)
	}
	defer resp.Body.Close()

	switch resp.StatusCode {
	case http.StatusOK:
		// 继续解析。
	case http.StatusNotFound:
		return RepoMeta{}, ErrRepoNotFound
	case http.StatusForbidden, http.StatusTooManyRequests:
		if resp.Header.Get("X-RateLimit-Remaining") == "0" {
			return RepoMeta{}, ErrRateLimited
		}
		return RepoMeta{}, fmt.Errorf("GitHub API 返回 %d", resp.StatusCode)
	default:
		return RepoMeta{}, fmt.Errorf("GitHub API 返回 %d", resp.StatusCode)
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if err != nil {
		return RepoMeta{}, fmt.Errorf("读取 GitHub API 响应失败：%w", err)
	}
	var raw githubRepoResponse
	if err := json.Unmarshal(body, &raw); err != nil {
		return RepoMeta{}, fmt.Errorf("解析 GitHub API 响应失败：%w", err)
	}
	meta := RepoMeta{
		FullName: raw.FullName,
		Stars:    raw.StargazersCount,
		Forks:    raw.ForksCount,
		Topics:   raw.Topics,
		HTMLURL:  raw.HTMLURL,
	}
	if raw.Description != nil {
		meta.Description = strings.TrimSpace(*raw.Description)
	}
	if raw.Language != nil {
		meta.Language = strings.TrimSpace(*raw.Language)
	}
	if meta.Topics == nil {
		meta.Topics = []string{}
	}
	return meta, nil
}
