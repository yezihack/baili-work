package app

import (
	"sync"
	"testing"

	"github.com/yezihack/baili-work/internal/game"
)

// TestConcurrentGameProfileNoBusy 复现用户报的 "写入起步灵石失败: database is locked"：
// 前端同时订阅 game:updated 与 todo:updated，一个任务完成会并发触发多次 GameProfile。
// 修复前，多个连接同时执行 ensureStarter 的 INSERT 会撞写锁；修复后（DSN 带
// busy_timeout + WAL，且起步笔在启动播种）并发读档案应全部成功且余额一致。
func TestConcurrentGameProfileNoBusy(t *testing.T) {
	a, _ := newGameTestApp(t)

	const n = 16
	var wg sync.WaitGroup
	errs := make(chan error, n)
	results := make(chan game.Profile, n)
	start := make(chan struct{})
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			p, err := a.GameProfile()
			if err != nil {
				errs <- err
				return
			}
			results <- p
		}()
	}
	close(start)
	wg.Wait()
	close(errs)
	close(results)

	errCount := 0
	for err := range errs {
		errCount++
		t.Errorf("并发 GameProfile 出现错误（database is locked?）: %v", err)
	}
	count := 0
	for p := range results {
		count++
		if p.Stone != game.StarterStone {
			t.Errorf("并发读档案余额不一致: stone=%d, want %d", p.Stone, game.StarterStone)
		}
	}
	if errCount == 0 && count != n {
		t.Fatalf("无错误时应收到 %d 份档案，实际 %d", n, count)
	}
}
