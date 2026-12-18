package selfupdate

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"strings"
)

// ParseChecksums 解析 sha256sum 风格的清单。
// 兼容 `<hash>  <name>` 与 `<hash> *<name>` 两种标记，忽略空行与 # 注释。
func ParseChecksums(data []byte) (map[string]string, error) {
	out := make(map[string]string)
	scanner := bufio.NewScanner(bytes.NewReader(data))
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 2 {
			return nil, fmt.Errorf("校验清单格式错误: %q", line)
		}
		sum := strings.ToLower(strings.TrimSpace(fields[0]))
		if len(sum) != sha256.Size*2 {
			return nil, fmt.Errorf("校验清单中的哈希长度错误: %q", fields[0])
		}
		if _, err := hex.DecodeString(sum); err != nil {
			return nil, fmt.Errorf("校验清单中的哈希不是十六进制: %q", fields[0])
		}
		name := strings.TrimPrefix(strings.TrimSpace(fields[1]), "*")
		out[name] = sum
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("读取校验清单失败: %w", err)
	}
	return out, nil
}

// VerifyFile 用流式 SHA256 校验 path 是否与 expected 一致。
func VerifyFile(path, expected string) error {
	return VerifyFileWithHash(path, expected)
}

// VerifyFileWithHash 校验文件 SHA256（十六进制，大小写不敏感）。
func VerifyFileWithHash(path, expectedHex string) error {
	expectedHex = strings.ToLower(strings.TrimSpace(expectedHex))
	want, err := hex.DecodeString(expectedHex)
	if err != nil || len(want) != sha256.Size {
		return fmt.Errorf("校验清单中的哈希无效")
	}
	f, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("打开待校验文件失败: %w", err)
	}
	defer f.Close()

	hasher := sha256.New()
	if _, err := io.Copy(hasher, f); err != nil {
		return fmt.Errorf("计算文件哈希失败: %w", err)
	}
	got := hasher.Sum(nil)
	if subtle.ConstantTimeCompare(got, want) != 1 {
		return fmt.Errorf("SHA256 校验失败：下载文件与 Release 校验清单不一致")
	}
	return nil
}

// VerifyDownload 从清单中取出 assetName 对应的哈希并校验本地文件。
func VerifyDownload(path string, checksumData []byte, assetName string) error {
	sums, err := ParseChecksums(checksumData)
	if err != nil {
		return err
	}
	expected, ok := sums[filepathBase(assetName)]
	if !ok || expected == "" {
		return fmt.Errorf("校验清单中没有 %s 的哈希", assetName)
	}
	return VerifyFileWithHash(path, expected)
}

func filepathBase(name string) string {
	if i := strings.LastIndexAny(name, `/\\`); i >= 0 {
		return name[i+1:]
	}
	return name
}
