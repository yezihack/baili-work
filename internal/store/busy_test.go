package store

import (
	"database/sql"
	"fmt"
	"path/filepath"
	"sync"
	"testing"

	_ "modernc.org/sqlite"
)

// 并发写探针：多个 goroutine 各自拿一个连接写同一张表。
// 无 busy_timeout 时，除第一个写者外其余立即 SQLITE_BUSY；
// 带 busy_timeout 时会排队等待，全部成功。
func concurrentWrites(t *testing.T, db *sql.DB, writers int) int {
	t.Helper()
	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS busy_probe(id INTEGER PRIMARY KEY, v TEXT)`); err != nil {
		t.Fatalf("create probe table: %v", err)
	}
	var mu sync.Mutex
	failed := 0
	var wg sync.WaitGroup
	start := make(chan struct{})
	for i := 0; i < writers; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			<-start
			tx, err := db.Begin()
			if err != nil {
				mu.Lock()
				failed++
				mu.Unlock()
				return
			}
			if _, err := tx.Exec(`INSERT INTO busy_probe(id, v) VALUES(?, ?)`, n, fmt.Sprintf("w%d", n)); err != nil {
				_ = tx.Rollback()
				mu.Lock()
				failed++
				mu.Unlock()
				return
			}
			if err := tx.Commit(); err != nil {
				mu.Lock()
				failed++
				mu.Unlock()
			}
		}(i)
	}
	close(start)
	wg.Wait()
	return failed
}

// TestStoreOpenDSNEnablesBusyTimeout 验证 store.Open 打开的连接在并发写下不出现
// database is locked：这是「写入起步灵石失败: database is locked」的连接层根因修复。
func TestStoreOpenDSNEnablesBusyTimeout(t *testing.T) {
	path := filepath.Join(t.TempDir(), "busy.db")
	st, err := Open(path, DefaultKeyProvider)
	if err != nil {
		t.Fatalf("store.Open: %v", err)
	}
	defer func() { _ = st.Close() }()

	if failed := concurrentWrites(t, st.DB(), 8); failed != 0 {
		t.Fatalf("并发写失败 %d/8 次：连接未配置 busy_timeout/WAL，仍会 SQLITE_BUSY", failed)
	}
}
