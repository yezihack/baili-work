package store

import (
	"database/sql"
	"os"
	"path/filepath"
	"testing"

	"github.com/yezihack/baili-work/internal/favorites"
	"github.com/yezihack/baili-work/internal/todo"
)

// TestMigrateLegacyMergesAllDatabases 是「工作台库」改造的回归测试：
// 旧版三个分散库（主库 / -todo / -favorites）的数据必须完整合并进同一个
// data/baili-work.db，且密钥密文跨文件复制后仍可解密，重复执行保持幂等。
func TestMigrateLegacyMergesAllDatabases(t *testing.T) {
	dir := t.TempDir()
	oldMain := filepath.Join(dir, "baili-work.db")
	oldTodo := filepath.Join(dir, "baili-work-todo.db")
	oldFav := filepath.Join(dir, "baili-work-favorites.db")

	// 旧主库：settings + secrets（密文）
	legacyMain, err := Open(oldMain, DefaultKeyProvider)
	if err != nil {
		t.Fatalf("创建旧主库失败: %v", err)
	}
	defer legacyMain.Close()
	if err := legacyMain.PutSetting(SettingAI, `{"enabled":true,"model":"legacy-model"}`); err != nil {
		t.Fatalf("写入旧 AI 设置失败: %v", err)
	}
	if err := legacyMain.PutSecret(SecretAIKey, "legacy-secret-key"); err != nil {
		t.Fatalf("写入旧密钥失败: %v", err)
	}

	// 旧 TODO 库：两条任务（含父子关系，验证 id 被原样保留）
	legacyTodo, err := todo.New(oldTodo)
	if err != nil {
		t.Fatalf("创建旧 TODO 库失败: %v", err)
	}
	defer legacyTodo.Close()
	root, err := legacyTodo.Add("根任务", 0)
	if err != nil {
		t.Fatalf("新增根任务失败: %v", err)
	}
	if _, err := legacyTodo.Add("子任务", root.ID); err != nil {
		t.Fatalf("新增子任务失败: %v", err)
	}

	// 旧收藏库：一条收藏
	legacyFav, err := favorites.New(oldFav)
	if err != nil {
		t.Fatalf("创建旧收藏库失败: %v", err)
	}
	defer legacyFav.Close()
	if err := legacyFav.Add(favorites.Input{Repo: "owner/alpha", Stars: 42}); err != nil {
		t.Fatalf("新增收藏失败: %v", err)
	}

	// 工作台库：模拟 cli 的装配顺序，三套表都由同一个 *sql.DB 建立
	dataDir := filepath.Join(dir, "data")
	if err := os.MkdirAll(dataDir, 0o755); err != nil {
		t.Fatalf("创建 data 目录失败: %v", err)
	}
	target := filepath.Join(dataDir, "baili-work.db")
	st, err := Open(target, DefaultKeyProvider)
	if err != nil {
		t.Fatalf("打开工作台库失败: %v", err)
	}
	defer st.Close()
	shared := st.DB()
	todoSvc, err := todo.NewWithDB(shared)
	if err != nil {
		t.Fatalf("复用共享连接建 TODO 表失败: %v", err)
	}
	favSvc, err := favorites.NewWithDB(shared)
	if err != nil {
		t.Fatalf("复用共享连接建收藏表失败: %v", err)
	}
	// 共享连接的 Close 必须是空操作，不能把底层连接关掉
	if err := todoSvc.Close(); err != nil {
		t.Fatalf("共享 TODO 服务 Close 应为空操作: %v", err)
	}
	if err := favSvc.Close(); err != nil {
		t.Fatalf("共享收藏服务 Close 应为空操作: %v", err)
	}

	legacy := []LegacyDB{{Path: oldMain}, {Path: oldTodo}, {Path: oldFav}}
	rep, err := st.MigrateLegacy(legacy)
	if err != nil {
		t.Fatalf("迁移失败: %v", err)
	}
	if len(rep.Migrated) != 3 {
		t.Fatalf("应迁移 3 个旧库，实际 %d（warnings=%v）", len(rep.Migrated), rep.Warnings)
	}
	if rep.Copied < 4 {
		t.Fatalf("导入行数过少: %d（warnings=%v）", rep.Copied, rep.Warnings)
	}

	// settings / secrets：密文跨文件复制后仍可解密
	if v, ok, err := st.GetSetting(SettingAI); err != nil || !ok || v != `{"enabled":true,"model":"legacy-model"}` {
		t.Fatalf("AI 设置未迁移: v=%q ok=%v err=%v", v, ok, err)
	}
	if v, ok, err := st.GetSecret(SecretAIKey); err != nil || !ok || v != "legacy-secret-key" {
		t.Fatalf("密钥未迁移或解密失败: v=%q ok=%v err=%v", v, ok, err)
	}

	// todos / favorites 行数
	if n := countRows(t, shared, "todos"); n != 2 {
		t.Fatalf("工作台库 todos 期望 2 行，实际 %d", n)
	}
	if n := countRows(t, shared, "favorites"); n != 1 {
		t.Fatalf("工作台库 favorites 期望 1 行，实际 %d", n)
	}
	// 父子关系（id 原样保留）不能错位
	var childParent int64
	if err := shared.QueryRow(`SELECT parent_id FROM todos WHERE title = '子任务'`).Scan(&childParent); err != nil {
		t.Fatalf("查询子任务失败: %v", err)
	}
	if childParent != root.ID {
		t.Fatalf("父子关系错位: parent_id=%d, root.ID=%d", childParent, root.ID)
	}

	// 幂等：再跑一次不应重复导入
	rep2, err := st.MigrateLegacy(legacy)
	if err != nil {
		t.Fatalf("二次迁移失败: %v", err)
	}
	if len(rep2.Migrated) != 0 || rep2.Copied != 0 {
		t.Fatalf("二次迁移应全部跳过: migrated=%v copied=%d", rep2.Migrated, rep2.Copied)
	}
	if n := countRows(t, shared, "todos"); n != 2 {
		t.Fatalf("二次迁移后 todos 行数应保持 2，实际 %d", n)
	}
	if _, ok, err := st.GetSetting(migrationMarkerKey); err != nil || !ok {
		t.Fatalf("迁移标记应已写入 settings: ok=%v err=%v", ok, err)
	}
}

func TestLegacyPathsExcludesCurrent(t *testing.T) {
	paths := LegacyPaths("./data/baili-work.db")
	seen := map[string]bool{}
	for _, l := range paths {
		c := filepath.Clean(l.Path)
		if seen[c] {
			t.Fatalf("LegacyPaths 出现重复路径: %s", l.Path)
		}
		seen[c] = true
		if c == filepath.Clean("./data/baili-work.db") {
			t.Fatalf("LegacyPaths 不应包含当前工作台库路径: %s", l.Path)
		}
	}
	for _, want := range []string{
		filepath.Clean("./baili-work.db"),
		filepath.Clean("./baili-work-todo.db"),
		filepath.Clean("./baili-work-favorites.db"),
		filepath.Clean("./data/baili-work-todo.db"),
		filepath.Clean("./data/baili-work-favorites.db"),
	} {
		if !seen[want] {
			t.Errorf("LegacyPaths 缺少 %s（实际 %v）", want, paths)
		}
	}
}

func countRows(t *testing.T, db *sql.DB, table string) int {
	t.Helper()
	var n int
	if err := db.QueryRow(`SELECT COUNT(*) FROM ` + quoteIdent(table)).Scan(&n); err != nil {
		t.Fatalf("统计表 %s 行数失败: %v", table, err)
	}
	return n
}

func quoteIdent(s string) string {
	return `"` + s + `"`
}
