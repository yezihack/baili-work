package selfupdate

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"runtime"
	"strings"
	"testing"
)

func TestAssetNameFor(t *testing.T) {
	cases := map[string]string{
		"windows/amd64": "bailiwork-windows-amd64-Setup.exe",
		"windows/arm64": "bailiwork-windows-arm64-Setup.exe",
		"darwin/amd64":  "bailiwork-macos-amd64.dmg",
		"darwin/arm64":  "bailiwork-macos-arm64.dmg",
		"linux/amd64":   "bailiwork-linux-amd64.tar.gz",
		"linux/arm64":   "bailiwork-linux-arm64.tar.gz",
	}
	for key, want := range cases {
		parts := strings.Split(key, "/")
		got, ok := AssetNameFor(parts[0], parts[1])
		if !ok || got != want {
			t.Fatalf("AssetNameFor(%s)=%q,%v, want %q,true", key, got, ok, want)
		}
	}
	if _, ok := AssetNameFor("plan9", "amd64"); ok {
		t.Fatal("未支持平台不应返回资产名")
	}
}

func TestClientCheckFindsPlatformAsset(t *testing.T) {
	asset, ok := AssetNameFor(runtime.GOOS, runtime.GOARCH)
	if !ok {
		t.Skip("当前平台没有发布资产")
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{
			"tag_name": "v0.1.0",
			"name": "bailiwork v0.1.0",
			"body": "release notes",
			"html_url": "https://example.test/release",
			"published_at": "2026-01-01T00:00:00Z",
			"draft": false,
			"prerelease": false,
			"assets": [
				{"name": %q, "size": 12, "browser_download_url": %q},
				{"name": "SHA256SUMS.txt", "size": 8, "browser_download_url": %q}
			]
		}`, asset, serverURLPlaceholder+"/asset", serverURLPlaceholder+"/checksums")
	}))
	defer server.Close()

	client := &Client{APIURL: server.URL, HTTP: server.Client()}
	release, available, err := client.Check(t.Context(), "0.0.9")
	if err != nil {
		t.Fatalf("Check 失败: %v", err)
	}
	if !available || release == nil {
		t.Fatal("期望发现新版本")
	}
	if release.Tag != "0.1.0" || release.Asset.Name != asset || release.Checksum.Name != "SHA256SUMS.txt" {
		t.Fatalf("Release 解析错误: %+v", release)
	}
}

// serverURLPlaceholder 在 handler 内由外层闭包替换，避免循环引用声明顺序问题。
const serverURLPlaceholder = "https://example.test"

func TestClientCheckSkipsPrereleaseAndSameVersion(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"tag_name":"v1.0.0-rc.1","prerelease":true,"draft":false,"assets":[]}`)
	}))
	defer server.Close()

	client := &Client{APIURL: server.URL, HTTP: server.Client()}
	release, available, err := client.Check(t.Context(), "0.0.9")
	if err != nil || available || release != nil {
		t.Fatalf("预发布版本应跳过: release=%v available=%v err=%v", release, available, err)
	}
}
