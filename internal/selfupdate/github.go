package selfupdate

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"runtime"
	"strings"
	"time"
)

const (
	// defaultAPIURL 固定指向本项目仓库，不接受外部传入的仓库地址，
	// 避免渲染层借更新入口探测任意 GitHub 仓库。
	defaultAPIURL = "https://api.github.com/repos/yezihack/baili-work/releases/latest"
	// checksumAssetName 与 .github/workflows/build.yml 生成的清单文件名一致。
	checksumAssetName = "SHA256SUMS.txt"
)

// Client 查询 GitHub Release。APIURL 可被单测替换为 httptest 服务。
type Client struct {
	APIURL string
	HTTP   *http.Client
}

// NewClient 返回带超时的默认客户端。
func NewClient() *Client {
	return &Client{
		APIURL: defaultAPIURL,
		HTTP:   &http.Client{Timeout: 15 * time.Second},
	}
}

// AssetNameFor 按运行平台/架构返回 CI 发布的安装包文件名。
// 未覆盖的平台返回 false，由调用方给出明确提示，不猜测资产名。
func AssetNameFor(goos, goarch string) (string, bool) {
	key := strings.ToLower(goos) + "/" + strings.ToLower(goarch)
	switch key {
	case "windows/amd64":
		return "bailiwork-windows-amd64-Setup.exe", true
	case "windows/arm64":
		return "bailiwork-windows-arm64-Setup.exe", true
	case "darwin/amd64":
		return "bailiwork-macos-amd64.dmg", true
	case "darwin/arm64":
		return "bailiwork-macos-arm64.dmg", true
	case "linux/amd64":
		return "bailiwork-linux-amd64.tar.gz", true
	case "linux/arm64":
		return "bailiwork-linux-arm64.tar.gz", true
	default:
		return "", false
	}
}

type githubRelease struct {
	TagName     string `json:"tag_name"`
	Name        string `json:"name"`
	Body        string `json:"body"`
	HTMLURL     string `json:"html_url"`
	PublishedAt string `json:"published_at"`
	Draft       bool   `json:"draft"`
	Prerelease  bool   `json:"prerelease"`
	Assets      []struct {
		Name               string `json:"name"`
		Size               int64  `json:"size"`
		BrowserDownloadURL string `json:"browser_download_url"`
	} `json:"assets"`
}

// Check 查询最新稳定版，并在版本更新时返回匹配当前平台的资产。
// available=false 表示当前已是最新（或开发版本无需检查），不视为错误。
func (c *Client) Check(ctx context.Context, currentVersion string) (*Release, bool, error) {
	if c == nil {
		return nil, false, fmt.Errorf("更新客户端未初始化")
	}
	apiURL := strings.TrimSpace(c.APIURL)
	if apiURL == "" {
		apiURL = defaultAPIURL
	}
	client := c.HTTP
	if client == nil {
		client = &http.Client{Timeout: 15 * time.Second}
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, apiURL, nil)
	if err != nil {
		return nil, false, fmt.Errorf("构造更新检查请求失败: %w", err)
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	req.Header.Set("User-Agent", "bailiwork/"+currentVersion)

	resp, err := client.Do(req)
	if err != nil {
		return nil, false, fmt.Errorf("检查 GitHub Release 失败: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, false, fmt.Errorf("检查 GitHub Release 返回 HTTP %d", resp.StatusCode)
	}

	var raw githubRelease
	if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
		return nil, false, fmt.Errorf("解析 GitHub Release 失败: %w", err)
	}
	if raw.Draft || raw.Prerelease || !IsStable(raw.TagName) {
		return nil, false, nil
	}
	newer, err := IsNewer(raw.TagName, currentVersion)
	if err != nil || !newer {
		return nil, false, nil
	}

	assetName, ok := AssetNameFor(runtime.GOOS, runtime.GOARCH)
	if !ok {
		return nil, false, fmt.Errorf("当前平台 %s/%s 暂无可自动安装的发布包", runtime.GOOS, runtime.GOARCH)
	}
	var asset, checksum UpdateAsset
	foundAsset, foundChecksum := false, false
	for _, item := range raw.Assets {
		if item.Name == assetName {
			asset = UpdateAsset{Name: item.Name, URL: item.BrowserDownloadURL, Size: item.Size}
			foundAsset = true
		}
		if item.Name == checksumAssetName {
			checksum = UpdateAsset{Name: item.Name, URL: item.BrowserDownloadURL, Size: item.Size}
			foundChecksum = true
		}
	}
	if !foundAsset || asset.URL == "" {
		return nil, false, fmt.Errorf("最新 Release 缺少当前平台安装包 %s", assetName)
	}
	if !foundChecksum || checksum.URL == "" {
		return nil, false, fmt.Errorf("最新 Release 缺少校验清单 %s", checksumAssetName)
	}

	return &Release{
		Tag:         strings.TrimPrefix(strings.TrimSpace(raw.TagName), "v"),
		Name:        strings.TrimSpace(raw.Name),
		Body:        raw.Body,
		URL:         raw.HTMLURL,
		PublishedAt: raw.PublishedAt,
		Asset:       asset,
		Checksum:    checksum,
	}, true, nil
}
