package selfupdate

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestDownloadAndVerify(t *testing.T) {
	payload := []byte("bailiwork-update-test-payload")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Length", "29")
		_, _ = w.Write(payload)
	}))
	defer server.Close()

	dest := t.TempDir()
	asset := UpdateAsset{Name: "bailiwork-test-asset.bin", URL: server.URL, Size: int64(len(payload))}
	progressCalls := 0
	path, err := Download(t.Context(), server.Client(), asset, dest, func(Progress) { progressCalls++ })
	if err != nil {
		t.Fatalf("Download 失败: %v", err)
	}
	if filepath.Base(path) != asset.Name {
		t.Fatalf("下载文件名错误: %s", path)
	}
	got, err := os.ReadFile(path)
	if err != nil || string(got) != string(payload) {
		t.Fatalf("下载内容错误: %q, err=%v", got, err)
	}
	if progressCalls == 0 {
		t.Fatal("期望收到下载进度回调")
	}
}

func TestDownloadRejectsSizeMismatch(t *testing.T) {
	payload := []byte("short")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write(payload)
	}))
	defer server.Close()

	asset := UpdateAsset{Name: "mismatch.bin", URL: server.URL, Size: int64(len(payload) + 1)}
	if _, err := Download(t.Context(), server.Client(), asset, t.TempDir(), nil); err == nil {
		t.Fatal("长度不符应返回错误")
	}
}
