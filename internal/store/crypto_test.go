package store

import (
	"bytes"
	"testing"
)

func TestSealOpenRoundTrip(t *testing.T) {
	key, err := StaticKeyProvider{}.DeriveKey()
	if err != nil {
		t.Fatalf("派生密钥失败: %v", err)
	}
	if len(key) != 32 {
		t.Fatalf("期望 32 字节密钥，实际 %d", len(key))
	}

	plaintext := []byte("sk-or-v1-d3adbeefcafe1234567890supersecretkey")
	ct, nonce, err := Seal(key, plaintext)
	if err != nil {
		t.Fatalf("加密失败: %v", err)
	}

	// nonce 必须 12 字节，且密文长度应大于明文（含 GCM tag）
	if len(nonce) != 12 {
		t.Fatalf("nonce 长度应为 12，实际 %d", len(nonce))
	}
	if len(ct) <= len(plaintext) {
		t.Fatalf("密文长度应大于明文（含 GCM 标签）")
	}

	got, err := decrypt(key, ct, nonce)
	if err != nil {
		t.Fatalf("解密失败: %v", err)
	}
	if !bytes.Equal(got, plaintext) {
		t.Fatalf("解密结果不一致：期望 %q，实际 %q", plaintext, got)
	}
}

func TestOpenWrongKeyFails(t *testing.T) {
	key, _ := StaticKeyProvider{}.DeriveKey()
	other, _ := StaticKeyProvider{Secret: "a-different-secret-material"}.DeriveKey()

	ct, nonce, err := Seal(key, []byte("hello"))
	if err != nil {
		t.Fatalf("加密失败: %v", err)
	}
	if _, err := decrypt(other, ct, nonce); err == nil {
		t.Fatal("使用错误密钥应能解密失败，但未报错")
	}
}

func TestOpenTamperedCiphertextFails(t *testing.T) {
	key, _ := StaticKeyProvider{}.DeriveKey()
	ct, nonce, err := Seal(key, []byte("hello world"))
	if err != nil {
		t.Fatalf("加密失败: %v", err)
	}
	// 篡改最后一个字节
	ct[len(ct)-1] ^= 0xFF
	if _, err := decrypt(key, ct, nonce); err == nil {
		t.Fatal("篡改密文后应解密失败，但未报错")
	}
}

func TestStaticKeyDeterministic(t *testing.T) {
	k1, _ := StaticKeyProvider{}.DeriveKey()
	k2, _ := StaticKeyProvider{}.DeriveKey()
	if !bytes.Equal(k1, k2) {
		t.Fatal("静态密钥派生必须可重复，否则旧密文无法解密")
	}
}
