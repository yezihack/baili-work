package selfupdate

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestParseChecksumsAndVerifyDownload(t *testing.T) {
	content := []byte("release asset content")
	sum := sha256.Sum256(content)
	checksums := []byte(fmt.Sprintf("%s  bailiwork-test-asset.bin\n", hex.EncodeToString(sum[:])))

	path := filepath.Join(t.TempDir(), "bailiwork-test-asset.bin")
	if err := os.WriteFile(path, content, 0o600); err != nil {
		t.Fatalf("写入测试文件失败: %v", err)
	}
	if err := VerifyDownload(path, checksums, "bailiwork-test-asset.bin"); err != nil {
		t.Fatalf("校验应通过: %v", err)
	}

	bad := []byte(fmt.Sprintf("%064x  bailiwork-test-asset.bin\n", 0))
	if err := VerifyDownload(path, bad, "bailiwork-test-asset.bin"); err == nil {
		t.Fatal("错误哈希应被拒绝")
	}
	if err := VerifyDownload(path, checksums, "other.bin"); err == nil {
		t.Fatal("清单缺少目标文件时应被拒绝")
	}
}

func TestParseChecksumsRejectsMalformedLines(t *testing.T) {
	if _, err := ParseChecksums([]byte("not-a-hash  asset.bin\n")); err == nil {
		t.Fatal("非法哈希应返回错误")
	}
	if _, err := ParseChecksums([]byte("# comment\n\n")); err != nil {
		t.Fatalf("注释与空行应被忽略: %v", err)
	}
}
