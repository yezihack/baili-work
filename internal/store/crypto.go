// crypto.go 提供应用层密钥加密能力（AES-GCM）。
//
// 设计（见 spec ADR D2）：
//   - 密钥为「内置静态密钥」，派生方式用 HMAC-SHA256 实现 RFC 5869 风格 HKDF，
//     从内置密钥材料扩展出 32 字节 AES-256 密钥。
//   - 这是「混淆级、非真安全」方案：能挡住「直接看配置文件」，但本机管理员
//     仍可能提取进程内存里的明文。代码通过 KeyProvider 接口预留切换点
//     （Future：DPAPI / 启动主密码），上层无需改动即可替换派生策略。
package store

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"fmt"
	"io"
)

// builtinSecret 内置于二进制的静态密钥材料（混淆级，D2）。
//
// 任何能读到本进程内存或二进制的本机用户都可能提取明文，仅用于「挡住直接看
// 配置文件」。切勿把它当作真安全方案，也不要提交携带真实密钥的变体到版本库。
const builtinSecret = "workbench::static-aes-key::v1::obfuscation-only-do-not-trust"

// keySalt / keyInfo 用于密钥派生，固定值以保证对历史密文可重复解密。
const (
	keySalt = "workbench-aes-gcm-salt-v1"
	keyInfo = "workbench-aes-gcm-info-v1"
)

// KeyProvider 密钥提供方接口，预留 DPAPI / 启动主密码等更安全的派生方式（D2）。
//
// 上层（Store 的 secrets 方法）只依赖此接口，因此替换派生策略无需改动调用方。
type KeyProvider interface {
	// DeriveKey 返回 32 字节 AES-256 密钥。
	DeriveKey() ([]byte, error)
}

// StaticKeyProvider 内置静态密钥提供方（默认实现）。
type StaticKeyProvider struct {
	// Secret 可选的自定义密钥材料；为空时使用内置 builtinSecret。
	Secret string
}

// DeriveKey 用 HMAC-SHA256 做 HKDF 风格扩展，从静态密钥材料派生 32 字节密钥。
func (p StaticKeyProvider) DeriveKey() ([]byte, error) {
	secret := p.Secret
	if secret == "" {
		secret = builtinSecret
	}
	return deriveKeyHKDF(secret)
}

// DefaultKeyProvider 默认提供方：内置静态密钥。
var DefaultKeyProvider KeyProvider = StaticKeyProvider{}

// deriveKeyHKDF 以 HMAC-SHA256 实现 RFC 5869 HKDF，从 secret 派生 length 字节密钥。
func deriveKeyHKDF(secret string) ([]byte, error) {
	prk := hmacSum([]byte(keySalt), []byte(secret)) // HKDF-Extract
	return hkdfExpand(prk, []byte(keyInfo), 32)
}

func hmacSum(key, data []byte) []byte {
	mac := hmac.New(sha256.New, key)
	mac.Write(data)
	return mac.Sum(nil)
}

// hkdfExpand 按 RFC 5869 扩展 PRK 为指定长度的输出密钥材料。
func hkdfExpand(prk, info []byte, length int) ([]byte, error) {
	if length <= 0 || length > 255*sha256.Size {
		return nil, fmt.Errorf("HKDF 请求长度非法: %d", length)
	}
	out := make([]byte, 0, length)
	var t []byte
	for i := byte(1); len(out) < length; i++ {
		mac := hmac.New(sha256.New, prk)
		mac.Write(t)
		mac.Write(info)
		mac.Write([]byte{i})
		t = mac.Sum(nil)
		out = append(out, t...)
	}
	return out[:length], nil
}

// Seal 用 key 对 plaintext 做 AES-GCM 加密，返回 ciphertext 与 nonce（各 12 字节）。
//
// nonce 与 ciphertext 分开返回，便于调用方存入 secrets 表的两列。
func Seal(key, plaintext []byte) (ciphertext, nonce []byte, err error) {
	if len(key) != 32 {
		return nil, nil, fmt.Errorf("AES-GCM 需要 32 字节密钥，实际 %d", len(key))
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, nil, fmt.Errorf("创建 AES 密码失败: %w", err)
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, nil, fmt.Errorf("创建 GCM 失败: %w", err)
	}
	nonce = make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, nil, fmt.Errorf("生成随机数失败: %w", err)
	}
	ct := gcm.Seal(nil, nonce, plaintext, nil)
	return ct, nonce, nil
}

// decrypt 用 key 对 ciphertext（配合 nonce）做 AES-GCM 解密；校验失败返回错误。
func decrypt(key, ciphertext, nonce []byte) ([]byte, error) {
	if len(key) != 32 {
		return nil, fmt.Errorf("AES-GCM 需要 32 字节密钥，实际 %d", len(key))
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("创建 AES 密码失败: %w", err)
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("创建 GCM 失败: %w", err)
	}
	if len(nonce) != gcm.NonceSize() {
		return nil, fmt.Errorf("nonce 长度不符：期望 %d，实际 %d", gcm.NonceSize(), len(nonce))
	}
	pt, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return nil, fmt.Errorf("解密失败（密文或密钥不匹配）: %w", err)
	}
	return pt, nil
}
