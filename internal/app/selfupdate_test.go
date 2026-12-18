package app

import (
	"path/filepath"
	"testing"

	"github.com/rs/zerolog"

	"github.com/yezihack/baili-work/internal/store"
)

func TestAutoUpdateEnabledDefaultsTrueAndPersists(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "settings.db"), store.DefaultKeyProvider)
	if err != nil {
		t.Fatalf("打开测试库失败: %v", err)
	}
	defer st.Close()

	a := &App{store: st, log: zerolog.Nop()}
	if !a.autoUpdateEnabled() {
		t.Fatal("未设置时应默认开启自动检查")
	}
	if err := a.saveAutoUpdateEnabled(false); err != nil {
		t.Fatalf("保存关闭状态失败: %v", err)
	}
	if a.autoUpdateEnabled() {
		t.Fatal("已关闭状态不应被读取为开启")
	}
}
