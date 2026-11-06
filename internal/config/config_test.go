package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestResolveDuckDBPathPriority 验证 DuckDB 路径的取值优先级：
// db.duckdbPath > trendshift.duckdbPath（spec D4 别名）> 内置默认。
func TestResolveDuckDBPathPriority(t *testing.T) {
	cases := []struct {
		name string
		cfg  Config
		want string
	}{
		{
			name: "两者皆空回落默认",
			cfg:  Config{},
			want: DefaultDuckDBPath,
		},
		{
			name: "仅 trendshift.duckdbPath（spec D4 写法）",
			cfg: Config{
				TrendShift: TrendShift{DuckDBPath: `G:\db\a.duckdb`},
			},
			want: `G:\db\a.duckdb`,
		},
		{
			name: "仅 db.duckdbPath",
			cfg: Config{
				DB: DB{DuckDBPath: `G:\db\b.duckdb`},
			},
			want: `G:\db\b.duckdb`,
		},
		{
			name: "两者都配时 db 段优先",
			cfg: Config{
				TrendShift: TrendShift{DuckDBPath: `G:\db\a.duckdb`},
				DB:         DB{DuckDBPath: `G:\db\b.duckdb`},
			},
			want: `G:\db\b.duckdb`,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.cfg.ResolveDuckDBPath(); got != tc.want {
				t.Errorf("期望 %q，实际 %q", tc.want, got)
			}
		})
	}
}

// TestSavePreservesDBSection 验证 Save() 不会抹掉 db 段。
//
// 这是个真 bug：桌面应用双击启动时库文件默认落在 exe 旁边，用户必须显式配置
// 绝对路径；若 Save() 只写 trendshift 段，用户在设置页保存一次配置就会把
// DuckDB / SQLite 路径配置抹掉，App 随即读不到榜单。
func TestSavePreservesDBSection(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "config.yaml")

	c := &Config{
		ConfigFilePath: p,
		TrendShift:     TrendShift{DuckDBPath: `G:\db\from-trendshift.duckdb`},
		DB:             DB{SQLitePath: `G:\db\workbench.db`, DuckDBPath: `G:\db\from-db.duckdb`},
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
		"duckdbPath", "sqlitePath",
		`G:\db\workbench.db`, `G:\db\from-db.duckdb`, `G:\db\from-trendshift.duckdb`,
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
	if got := reloaded.ResolveDuckDBPath(); got != `G:\db\from-db.duckdb` {
		t.Errorf("重新加载后 DuckDB 路径期望 %q，实际 %q", `G:\db\from-db.duckdb`, got)
	}
	if got := reloaded.ResolveSQLitePath(); got != `G:\db\workbench.db` {
		t.Errorf("重新加载后 SQLite 路径期望 %q，实际 %q", `G:\db\workbench.db`, got)
	}
}

// TestLoadReadsTrendShiftDuckDBPath 验证配置文件里的 trendshift.duckdbPath
// 能被 Load 读到（spec D4 的配置键此前会被静默忽略）。
func TestLoadReadsTrendShiftDuckDBPath(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "config.yaml")
	content := "trendshift:\n  duckdbPath: 'G:\\db\\spec-style.duckdb'\n"
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatalf("写配置文件失败: %v", err)
	}
	c, err := Load(p)
	if err != nil {
		t.Fatalf("Load 失败: %v", err)
	}
	if got := c.ResolveDuckDBPath(); got != `G:\db\spec-style.duckdb` {
		t.Errorf("期望读到 spec D4 约定的路径，实际 %q", got)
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

// TestDefaultDBPathsUnderDataDir 锁定「所有数据库文件统一放在 ./data」的约定，
// 防止以后改默认路径时又把库文件散回项目根目录。
func TestDefaultDBPathsUnderDataDir(t *testing.T) {
	for _, p := range []string{DefaultSQLiteDBPath, DefaultDuckDBPath} {
		if !strings.HasPrefix(filepath.ToSlash(p), "./data/") {
			t.Errorf("默认库路径应落在 ./data/ 下，实际 %q", p)
		}
	}
	c := Default()
	if got := c.ResolveSQLitePath(); got != DefaultSQLiteDBPath {
		t.Errorf("留空时 SQLite 路径应回退到 %q，实际 %q", DefaultSQLiteDBPath, got)
	}
	if got := c.ResolveDuckDBPath(); got != DefaultDuckDBPath {
		t.Errorf("留空时 DuckDB 路径应回退到 %q，实际 %q", DefaultDuckDBPath, got)
	}
}
