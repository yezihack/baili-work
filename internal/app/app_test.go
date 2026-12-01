package app

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/rs/zerolog"

	"github.com/yezihack/baili-work/internal/config"
	"github.com/yezihack/baili-work/internal/store"
)

// 回归：AI 配置以 SQLite 为真相源。
// 旧实现只在启动时把配置载入 a.cfg.AI，用户在设置页改了地址后，
// 其它已打开的窗口 / 多开的 dev 实例仍会请求旧地址（8080 已停 → 全部连接被拒）。
func TestCurrentAIConfigReadsLatestStoreValue(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "test.db"), nil)
	if err != nil {
		t.Fatalf("打开测试库失败: %v", err)
	}
	defer func() { _ = st.Close() }()

	if err := st.PutSetting(store.SettingAI,
		`{"enabled":true,"protocol":"openai","baseURL":"http://127.0.0.1:8008/v1","model":"local-ai","timeoutSec":180}`); err != nil {
		t.Fatalf("写入 AI 设置失败: %v", err)
	}
	if err := st.PutSecret(store.SecretAIKey, "unit-test-key"); err != nil {
		t.Fatalf("写入测试密钥失败: %v", err)
	}

	// 模拟「另一个窗口」：内存里还是启动时的旧快照
	cfg := config.Default()
	cfg.AI = config.AI{
		Enabled:    true,
		Protocol:   "openai",
		BaseURL:    "http://127.0.0.1:8080/v1",
		APIKey:     "old-key",
		Model:      "old-model",
		TimeoutSec: 60,
	}
	a := &App{cfg: cfg, store: st, log: zerolog.Nop()}

	got := a.currentAIConfig()
	if got.BaseURL != "http://127.0.0.1:8008/v1" {
		t.Fatalf("应读取库中的最新地址，实际: %q", got.BaseURL)
	}
	if got.APIKey != "unit-test-key" {
		t.Fatalf("应读取库中解密后的密钥，实际: %q", got.APIKey)
	}
	if got.TimeoutSec != 180 {
		t.Fatalf("应读取库中的最新超时，实际: %d", got.TimeoutSec)
	}
	if d := a.aiTimeout(); d != 180*time.Second {
		t.Fatalf("请求超时应与库中配置一致，实际: %v", d)
	}
}

// 回归：超时为 0 时不能让 context 立即 deadline exceeded。
func TestAITimeoutFallsBackWhenZero(t *testing.T) {
	a := &App{cfg: config.Default(), log: zerolog.Nop()}
	a.cfg.AI.TimeoutSec = 0
	if d := a.aiTimeout(); d != 60*time.Second {
		t.Fatalf("未配置超时应回退 60s，实际: %v", d)
	}
}
