package app

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/rs/zerolog"

	"workbench/internal/store"
)

// 当天记忆落在工作台库 KV，必须跨进程保留；只有「今天」的日期会抑制采集，
// 昨天/明天都不应影响（改系统时间或跨天启动都能正常再采一次）。
func TestTrendUpdatedTodayMemory(t *testing.T) {
	dir := t.TempDir()
	st, err := store.Open(filepath.Join(dir, "test.db"), nil)
	if err != nil {
		t.Fatalf("打开测试库失败: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })
	a := &App{store: st, log: zerolog.Nop()}

	if a.trendUpdatedToday() {
		t.Fatal("首次运行、无记录时应视为今天未更新")
	}

	a.markTrendUpdatedToday()
	if !a.trendUpdatedToday() {
		t.Fatal("写入今天日期后应视为今天已更新")
	}

	for _, offset := range []int{-1, 1, -400} {
		day := time.Now().AddDate(0, 0, offset).Format("2006-01-02")
		if err := st.PutSetting(store.SettingTrendLastUpdate, day); err != nil {
			t.Fatalf("写入日期 %s 失败: %v", day, err)
		}
		if a.trendUpdatedToday() {
			t.Fatalf("记录为 %s 时不应视为今天已更新", day)
		}
	}
}

// store 不可用时（如库打开失败）不得 panic，且按「未更新」处理，
// 让采集逻辑照常尝试，而不是因为记忆读不到就永久停更。
func TestTrendMemoryWithoutStore(t *testing.T) {
	a := &App{log: zerolog.Nop()}
	if a.trendUpdatedToday() {
		t.Fatal("无 store 时应视为今天未更新")
	}
	a.markTrendUpdatedToday() // 不应 panic
}
