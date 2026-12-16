package netease

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/yezihack/baili-work/internal/music"
	"github.com/yezihack/baili-work/internal/store"
)

func openTestStore(t *testing.T) *store.Store {
	t.Helper()
	st, err := store.Open(filepath.Join(t.TempDir(), "baili-work.db"), store.DefaultKeyProvider)
	if err != nil {
		t.Fatalf("store.Open 失败: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })
	return st
}

func assertNoCookieJSON(t *testing.T, dirs ...string) {
	t.Helper()
	for _, d := range dirs {
		if d == "" {
			continue
		}
		for _, candidate := range []string{
			filepath.Join(d, "cookie.json"),
			filepath.Join(d, ".ncmctl", "cookie.json"),
		} {
			if _, err := os.Stat(candidate); !os.IsNotExist(err) {
				t.Fatalf("磁盘上不应存在明文 %s，实际 err=%v", candidate, err)
			}
		}
	}
}

// TestUnauthenticatedNeverWritesCookieJSONOrSession 验证未登录音乐时：
// 既不在工作目录/用户目录/临时目录留下明文 cookie.json，也不向 secrets 写入会话快照。
func TestUnauthenticatedNeverWritesCookieJSONOrSession(t *testing.T) {
	cwd := t.TempDir()
	homeDir := t.TempDir()
	st := openTestStore(t)

	origWD, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	if err := os.Chdir(cwd); err != nil {
		t.Fatalf("chdir: %v", err)
	}
	t.Cleanup(func() { _ = os.Chdir(origWD) })

	adapter, err := New(homeDir, st)
	if err != nil {
		t.Fatalf("New 失败: %v", err)
	}
	tempDir := adapter.tempDir
	assertNoCookieJSON(t, cwd, homeDir, tempDir)

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := adapter.Close(ctx); err != nil {
		t.Fatalf("Close 失败: %v", err)
	}

	assertNoCookieJSON(t, cwd, homeDir, tempDir)
	if _, ok, err := st.GetSecret(store.SecretMusicSessionJar); err != nil || ok {
		t.Fatalf("未登录时不应写入 SecretMusicSessionJar，实际 ok=%v err=%v", ok, err)
	}
}

// TestLoggedInSessionEncryptedIntoStoreAndRestored 验证已登录音乐时：
// 1. 运行期间与退出后，磁盘上绝不残留明文 cookie.json；
// 2. 退出时会话 Cookie 经 AES-GCM 加密落入工作台库 secrets 表；
// 3. 下次启动能从加密库无损恢复内存 Cookie，确保音乐功能持续可用；
// 4. 清除登录态后退出，加密会话一并清除。
func TestLoggedInSessionEncryptedIntoStoreAndRestored(t *testing.T) {
	cwd := t.TempDir()
	homeDir := t.TempDir()
	st := openTestStore(t)

	origWD, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	if err := os.Chdir(cwd); err != nil {
		t.Fatalf("chdir: %v", err)
	}
	t.Cleanup(func() { _ = os.Chdir(origWD) })

	// 模拟已登录音乐账号（凭证已加密存在 secrets 表中）
	const secretToken = "test-music-u-token-987654"
	if err := st.PutSecret(store.SecretMusicCredential, `{"cookie":"MUSIC_U=`+secretToken+`","user_id":"42","nickname":"tester"}`); err != nil {
		t.Fatalf("PutSecret credential 失败: %v", err)
	}

	a1, err := New(homeDir, st)
	if err != nil {
		t.Fatalf("第一次 New 失败: %v", err)
	}
	if err := a1.applyCredential(&music.Credential{Cookie: "MUSIC_U=" + secretToken}); err != nil {
		t.Fatalf("applyCredential 失败: %v", err)
	}
	// 运行期绝不在磁盘生成明文 cookie.json
	assertNoCookieJSON(t, cwd, homeDir, a1.tempDir)

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := a1.Close(ctx); err != nil {
		t.Fatalf("第一次 Close 失败: %v", err)
	}
	// 退出后临时目录已删除，磁盘无任何明文 cookie.json
	assertNoCookieJSON(t, cwd, homeDir, a1.tempDir)

	// 验证工作台库 secrets 已加密写入，且解密后包含 MUSIC_U
	jarJSON, ok, err := st.GetSecret(store.SecretMusicSessionJar)
	if err != nil || !ok {
		t.Fatalf("退出后应加密写入 SecretMusicSessionJar，实际 ok=%v err=%v", ok, err)
	}
	if !strings.Contains(jarJSON, secretToken) {
		t.Fatalf("加密会话快照中缺少 MUSIC_U 凭据")
	}

	// 验证原始 SQLite 表内不含明文 token
	var cipherBlob []byte
	if err := st.DB().QueryRow(`SELECT ciphertext FROM secrets WHERE name = ?`, store.SecretMusicSessionJar).Scan(&cipherBlob); err != nil {
		t.Fatalf("查询 secrets 密文失败: %v", err)
	}
	if strings.Contains(string(cipherBlob), secretToken) {
		t.Fatalf("secrets 表密文中不应出现明文 MUSIC_U")
	}

	// 重启恢复：新 Adapter 应自动从加密库恢复内存 Cookie，且磁盘仍无明文 cookie.json
	a2, err := New(homeDir, st)
	if err != nil {
		t.Fatalf("第二次 New 失败: %v", err)
	}
	assertNoCookieJSON(t, cwd, homeDir, a2.tempDir)
	if got := a2.client.GetCookieValue("MUSIC_U"); got != secretToken {
		t.Fatalf("重启后内存 MUSIC_U 期望 %q，实际 %q", secretToken, got)
	}

	// 退出登录：清除内存会话与登录凭证，Close 后加密会话也应清空
	a2.ClearSession()
	if got := a2.client.GetCookieValue("MUSIC_U"); got != "" {
		t.Fatalf("ClearSession 后内存 MUSIC_U 应为空，实际 %q", got)
	}
	if err := st.DeleteSecret(store.SecretMusicCredential); err != nil {
		t.Fatalf("DeleteSecret credential 失败: %v", err)
	}
	if err := a2.Close(ctx); err != nil {
		t.Fatalf("第二次 Close 失败: %v", err)
	}
	assertNoCookieJSON(t, cwd, homeDir, a2.tempDir)
	if _, ok, err := st.GetSecret(store.SecretMusicSessionJar); err != nil || ok {
		t.Fatalf("登出后 Close 应清空 SecretMusicSessionJar，实际 ok=%v err=%v", ok, err)
	}
}

// TestLegacyPlaintextCookieCleanedUp 验证启动时自动清理历史遗留的 ~/.bailiwork/.ncmctl/cookie.json。
func TestLegacyPlaintextCookieCleanedUp(t *testing.T) {
	homeDir := t.TempDir()
	legacy := filepath.Join(homeDir, ".ncmctl", "cookie.json")
	if err := os.MkdirAll(filepath.Dir(legacy), 0o700); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(legacy, []byte(`{"163.com":{}}`), 0o600); err != nil {
		t.Fatalf("write legacy: %v", err)
	}

	a, err := New(homeDir, nil)
	if err != nil {
		t.Fatalf("New 失败: %v", err)
	}
	t.Cleanup(func() { _ = a.Close(context.Background()) })

	if _, err := os.Stat(legacy); !os.IsNotExist(err) {
		t.Fatalf("历史遗留明文 %s 应在启动时被清理，实际 err=%v", legacy, err)
	}
}
