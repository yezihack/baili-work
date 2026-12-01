package app

import (
	"encoding/json"
	"path/filepath"
	"testing"
	"time"

	"github.com/rs/zerolog"

	"github.com/yezihack/baili-work/internal/config"
	"github.com/yezihack/baili-work/internal/store"
	"github.com/yezihack/baili-work/internal/trendshift"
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

// 自动补全必须全程 best-effort：开关关闭时不调用 AI；依赖缺失时返回 nil 而不是错误，
// 以免影响已成功的采集判定。
func TestAutoFillInterpretationsSkipsQuietly(t *testing.T) {
	a := &App{log: zerolog.Nop(), cfg: config.Default()}
	if got := a.autoFillInterpretations(); got != nil {
		t.Fatalf("开关关闭时不应执行补全，实际 %+v", got)
	}
	// 开启但无 ts / 无 store 时 FillLatestSnapshotInterpretations 会报错，这里应被吞掉只记日志
	a.cfg.TrendShift.AutoInterpretOnFetch = true
	if got := a.autoFillInterpretations(); got != nil {
		t.Fatalf("依赖缺失时应静默跳过，实际 %+v", got)
	}
}

// 事件载荷必须保持向后兼容：Meta 的字段仍平铺在顶层，autoInterpret 只是附加字段。
func TestTrendUpdatedEventPayloadShape(t *testing.T) {
	e := TrendUpdatedEvent{
		Meta:          trendshift.Meta{TotalRepos: 7, RefreshAt: "now"},
		AutoInterpret: &AutoInterpretSummary{Succeeded: 3},
	}
	b, err := json.Marshal(e)
	if err != nil {
		t.Fatalf("序列化事件失败: %v", err)
	}
	var got map[string]any
	if err := json.Unmarshal(b, &got); err != nil {
		t.Fatalf("解析事件失败: %v", err)
	}
	if got["total_repos"] != float64(7) {
		t.Errorf("Meta 字段应平铺在顶层，实际载荷: %s", b)
	}
	if _, ok := got["autoInterpret"]; !ok {
		t.Errorf("自动补全摘要应作为附加字段出现，实际载荷: %s", b)
	}

	// 未启用自动补全时不应出现该字段，老前端拿到的是与从前一致的结构
	b, err = json.Marshal(TrendUpdatedEvent{Meta: trendshift.Meta{}})
	if err != nil {
		t.Fatalf("序列化空事件失败: %v", err)
	}
	got = map[string]any{} // 复用同一个 map 会保留上一条的键，必须重置
	if err := json.Unmarshal(b, &got); err != nil {
		t.Fatalf("解析空事件失败: %v", err)
	}
	if _, ok := got["autoInterpret"]; ok {
		t.Errorf("未执行自动补全时不应携带 autoInterpret，实际载荷: %s", b)
	}
}
