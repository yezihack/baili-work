package store

import (
	"strings"
	"testing"
)

func openTestStore(t *testing.T) *Store {
	t.Helper()
	path := t.TempDir() + "/test.db"
	st, err := Open(path, DefaultKeyProvider)
	if err != nil {
		t.Fatalf("打开测试库失败: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })
	return st
}

func TestOpenTwiceIdempotent(t *testing.T) {
	path := t.TempDir() + "/repeat.db"
	st1, err := Open(path, DefaultKeyProvider)
	if err != nil {
		t.Fatalf("首次打开失败: %v", err)
	}
	defer st1.Close()
	st2, err := Open(path, DefaultKeyProvider)
	if err != nil {
		t.Fatalf("重复打开失败: %v", err)
	}
	defer st2.Close()
}

func TestSettingsRoundTrip(t *testing.T) {
	st := openTestStore(t)
	want := `{"enabled":true,"protocol":"openai"}`
	if err := st.PutSetting(SettingAI, want); err != nil {
		t.Fatalf("写入设置失败: %v", err)
	}
	got, ok, err := st.GetSetting(SettingAI)
	if err != nil {
		t.Fatalf("读取设置失败: %v", err)
	}
	if !ok {
		t.Fatal("刚写入的设置应存在")
	}
	if got != want {
		t.Fatalf("设置值不一致：期望 %q，实际 %q", want, got)
	}
}

func TestSecretEncryptedAtRest(t *testing.T) {
	st := openTestStore(t)
	plain := "sk-or-v1-supersecret-plaintext-must-not-leak"
	if err := st.PutSecret(SecretAIKey, plain); err != nil {
		t.Fatalf("写入密钥失败: %v", err)
	}

	// 直接从底层库读取 secrets 表，确认明文未以可识别形式落盘。
	var ct, nonce []byte
	if err := st.db.QueryRow(
		"SELECT ciphertext, nonce FROM secrets WHERE name = ?", SecretAIKey,
	).Scan(&ct, &nonce); err != nil {
		t.Fatalf("读取密文失败: %v", err)
	}
	blob := string(ct) + string(nonce)
	if strings.Contains(blob, plain) {
		t.Fatal("API Key 明文泄漏到了 secrets 表，加密未生效")
	}
	// nonce 是随机的，密文不应等于明文，且长度含 GCM 标签
	if len(ct) <= len(plain) {
		t.Fatal("密文长度异常（应大于明文并含 GCM 标签）")
	}

	// 经 GetSecret 解密应还原明文
	got, ok, err := st.GetSecret(SecretAIKey)
	if err != nil {
		t.Fatalf("解密读取密钥失败: %v", err)
	}
	if !ok {
		t.Fatal("刚写入的密钥应存在")
	}
	if got != plain {
		t.Fatalf("密钥还原不一致：期望 %q，实际 %q", plain, got)
	}
}

func TestSecretDelete(t *testing.T) {
	st := openTestStore(t)
	if err := st.PutSecret(SecretAIKey, "temp-key"); err != nil {
		t.Fatalf("写入密钥失败: %v", err)
	}
	if err := st.DeleteSecret(SecretAIKey); err != nil {
		t.Fatalf("删除密钥失败: %v", err)
	}
	_, ok, err := st.GetSecret(SecretAIKey)
	if err != nil {
		t.Fatalf("读取删除后的密钥失败: %v", err)
	}
	if ok {
		t.Fatal("删除后密钥应不存在")
	}
}

func TestSecretMissingReturnsNotOK(t *testing.T) {
	st := openTestStore(t)
	_, ok, err := st.GetSecret("nonexistent")
	if err != nil {
		t.Fatalf("读取不存在密钥应不报错，实际: %v", err)
	}
	if ok {
		t.Fatal("不存在的密钥应返回 ok=false")
	}
}
