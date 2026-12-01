package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yezihack/baili-work/internal/userdir"
)

// TestSavePreservesDBSection 验证 Save() 不会抹掉 db 段。
//
// 这是个真 bug：桌面应用双击启动时库文件默认落在 exe 旁边，用户必须显式配置
// 绝对路径；若 Save() 只写 trendshift 段，用户在设置页保存一次配置就会把
// SQLite 路径配置抹掉，App 随即读不到榜单与业务数据。
func TestSavePreservesDBSection(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "config.yaml")

	c := &Config{
		ConfigFilePath: p,
		DB:             DB{SQLitePath: `G:\db\baili-work.db`},
	}
	if err := c.Save(); err != nil {
		t.Fatalf("Save 失败: %v", err)
	}

	raw, err := os.ReadFile(p)
	if err != nil {
		t.Fatalf("读取保存后的配置失败: %v", err)
	}
	got := string(raw)
	for _, want := range []string{
		"sqlitePath",
		`G:\db\baili-work.db`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("保存后的配置缺少 %q：\n%s", want, got)
		}
	}

	// 关键：保存后再 Load 一次，路径必须还在（不能被默认值覆盖掉）
	reloaded, err := Load(p)
	if err != nil {
		t.Fatalf("重新加载配置失败: %v", err)
	}
	if got := reloaded.ResolveSQLitePath(); got != `G:\db\baili-work.db` {
		t.Errorf("重新加载后 SQLite 路径期望 %q，实际 %q", `G:\db\baili-work.db`, got)
	}
}

// TestLoadIgnoresRemovedPythonKeys 验证旧配置文件里的 pythonBin / runScript
// 不会导致加载失败。
//
// P3 起采集由内置 Go 采集器完成，这两个键已从结构体移除；
// 但用户的既有 config.yaml 里仍有它们，加载必须照常成功
// （viper 未启用 ErrorUnused，未知键被静默忽略）。
func TestLoadIgnoresRemovedPythonKeys(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "config.yaml")
	content := "trendshift:\n" +
		"  pythonBin: 'G:\\venv\\Scripts\\python.exe'\n" +
		"  runScript: 'G:\\scripts\\run_sync.py'\n" +
		"  autoRefreshMinutes: 30\n"
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatalf("写配置文件失败: %v", err)
	}
	c, err := Load(p)
	if err != nil {
		t.Fatalf("含已废弃键的配置不应加载失败: %v", err)
	}
	if c.TrendShift.AutoRefreshMinutes != 30 {
		t.Errorf("autoRefreshMinutes 期望 30，实际 %d", c.TrendShift.AutoRefreshMinutes)
	}
}

// TestDefaultDBPathUnderUserDir 锁定「默认库落在用户数据目录」的约定，
// 防止以后改回 cwd 相对路径，导致安装包运行时把数据写进只读的安装目录。
func TestDefaultDBPathUnderUserDir(t *testing.T) {
	want := userdir.DBPath()
	if got := DefaultSQLiteDBPath(); got != want {
		t.Errorf("默认库路径期望 %q，实际 %q", want, got)
	}
	if !filepath.IsAbs(DefaultSQLiteDBPath()) {
		t.Errorf("默认库路径必须是绝对路径，实际 %q", DefaultSQLiteDBPath())
	}
	c := Default()
	if got := c.ResolveSQLitePath(); got != want {
		t.Errorf("留空时 SQLite 路径应回退到 %q，实际 %q", want, got)
	}
}

// TestRelativeDBPathIsIgnored 锁定「相对路径一律忽略」的约定。
//
// 回归背景：迁移逻辑把旧 config.yaml 里的 `./data/baili-work.db` 原样搬到用户
// 目录，若照单全收，双击 exe 时 cwd 是安装/下载目录，相对路径会解析到那里并
// 凭空建出 data/ 空库，真正的台账数据却留在 ~/.bailiwork/baili-work.db 未被使用。
func TestRelativeDBPathIsIgnored(t *testing.T) {
	want := userdir.DBPath()
	for _, rel := range []string{"./data/baili-work.db", "data/baili-work.db", `data\baili-work.db`, "baili-work.db"} {
		c := &Config{DB: DB{SQLitePath: rel}}
		if got := c.ResolveSQLitePath(); got != want {
			t.Errorf("相对路径 %q 应回退到默认 %q，实际 %q", rel, want, got)
		}
	}

	// 绝对路径必须原样保留（用户显式自定义的合法场景）
	abs := filepath.Join(os.TempDir(), "custom-baili-work.db")
	c := &Config{DB: DB{SQLitePath: abs}}
	if got := c.ResolveSQLitePath(); got != abs {
		t.Errorf("绝对路径应原样保留 %q，实际 %q", abs, got)
	}
}

// TestAutoInterpretOnFetchLoadSave 锁定自动补全开关的两个约定：
// 能从配置读入、Save 不被抹掉。
func TestAutoInterpretOnFetchLoadSave(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "config.yaml")
	if err := os.WriteFile(p, []byte("trendshift:\n  autoRefreshMinutes: 5\n  autoInterpretOnFetch: true\n"), 0o644); err != nil {
		t.Fatalf("写配置文件失败: %v", err)
	}
	c, err := Load(p)
	if err != nil {
		t.Fatalf("加载配置失败: %v", err)
	}
	if !c.TrendShift.AutoInterpretOnFetch {
		t.Fatal("autoInterpretOnFetch 期望 true")
	}
	if err := c.Save(); err != nil {
		t.Fatalf("保存配置失败: %v", err)
	}
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatalf("读回配置失败: %v", err)
	}
	if !strings.Contains(string(b), "autoInterpretOnFetch: true") {
		t.Errorf("Save 后应保留 autoInterpretOnFetch，实际内容:\n%s", b)
	}
}

// TestAutoInterpretLegacyLimitMigration 旧配置的 autoInterpretLimit > 0 应平滑迁移为「开启一次补全」。
func TestAutoInterpretLegacyLimitMigration(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "config.yaml")
	if err := os.WriteFile(p, []byte("trendshift:\n  autoInterpretLimit: 10\n"), 0o644); err != nil {
		t.Fatalf("写配置文件失败: %v", err)
	}
	c, err := Load(p)
	if err != nil {
		t.Fatalf("加载配置失败: %v", err)
	}
	if !c.TrendShift.AutoInterpretOnFetch {
		t.Fatal("旧 autoInterpretLimit > 0 应迁移为开启抓取后一次补全")
	}
}
