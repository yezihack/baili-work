package game

import (
	"testing"
)

// countStarterRows 直接数起步笔的条数（通过 SQL 观察持久化事实，非领域接口，
// 这里刻意如此：接缝要验证的是「时机」——建服务后是否已落库，而非再读一次 Profile）。
func countStarterRows(t *testing.T, svc *Service) int {
	t.Helper()
	var n int
	if err := svc.db.QueryRow(
		`SELECT COUNT(*) FROM game_ledger WHERE idem_key = ?`, starterIDKey,
	).Scan(&n); err != nil {
		t.Fatalf("count starter rows: %v", err)
	}
	return n
}

// TestStarterCreditSeededAtStartup 验证起步笔在 NewWithDB（启动阶段）即落库，
// 而不是等首次 Profile/Redeem 才懒发放。
func TestStarterCreditSeededAtStartup(t *testing.T) {
	db := newTestDB(t)
	svc, err := NewWithDB(db)
	if err != nil {
		t.Fatalf("NewWithDB: %v", err)
	}
	if got := countStarterRows(t, svc); got != 1 {
		t.Fatalf("建服务后起步笔应有 1 条，实际 %d：未在建表阶段播种", got)
	}
}

// TestStarterCreditSeededOnceAcrossRestarts 模拟应用重启：多次 NewWithDB 不重复发。
func TestStarterCreditSeededOnceAcrossRestarts(t *testing.T) {
	db := newTestDB(t)
	for i := 0; i < 3; i++ {
		if _, err := NewWithDB(db); err != nil {
			t.Fatalf("NewWithDB #%d: %v", i, err)
		}
	}
	svc, err := NewWithDB(db)
	if err != nil {
		t.Fatalf("NewWithDB final: %v", err)
	}
	if got := countStarterRows(t, svc); got != 1 {
		t.Fatalf("重启 3 次后起步笔仍应只有 1 条，实际 %d", got)
	}
}

// TestStarterCreditBackfilledForOldDB 验证老库升级：表已存在但缺起步笔时，NewWithDB 补发。
// 不删除任何流水（ADR-0002 流水不可变）——用一个只建了表、从未播种的干净库模拟老库。
func TestStarterCreditBackfilledForOldDB(t *testing.T) {
	db := newTestDB(t)
	// 模拟「旧版已建表但未播种」：只执行建表 SQL，不写入任何流水。
	if _, err := db.Exec(schemaSQL); err != nil {
		t.Fatalf("create legacy schema: %v", err)
	}
	probe := &Service{db: db}
	if got := countStarterRows(t, probe); got != 0 {
		t.Fatalf("准备阶段起步笔应不存在，实际 %d", got)
	}

	// NewWithDB（模拟升级后启动）应补发。
	svc, err := NewWithDB(db)
	if err != nil {
		t.Fatalf("NewWithDB: %v", err)
	}
	if got := countStarterRows(t, svc); got != 1 {
		t.Fatalf("老库升级后应补发 1 条起步笔，实际 %d", got)
	}
}
