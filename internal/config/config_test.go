package config

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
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
	// 用当前平台的绝对路径：Windows 盘符路径在 Linux 上会被 filepath.IsAbs
	// 判为相对路径，导致期望值与 ResolveSQLitePath 的跨平台契约相冲突。
	dbPath := filepath.Join(dir, "baili-work.db")

	c := &Config{
		ConfigFilePath: p,
		DB:             DB{SQLitePath: dbPath},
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
		dbPath,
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
	if got := reloaded.ResolveSQLitePath(); got != dbPath {
		t.Errorf("重新加载后 SQLite 路径期望 %q，实际 %q", dbPath, got)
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

// withTempHome 把 HOME / USERPROFILE 指向临时目录，隔离真实的 ~/.bailiwork。
func withTempHome(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	if runtime.GOOS == "windows" {
		t.Setenv("USERPROFILE", dir)
	}
	return dir
}

// TestLoadCreatesUserConfigFromEmbed 验证首次运行时用户目录配置由内嵌模板生成。
func TestLoadCreatesUserConfigFromEmbed(t *testing.T) {
	withTempHome(t)
	wantPath := userdir.ConfigPath()
	if _, err := os.Stat(wantPath); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("前置条件：用户配置应不存在，实际 err=%v", err)
	}

	cfg, err := Load("")
	if err != nil {
		t.Fatalf("Load 失败: %v", err)
	}
	raw, err := os.ReadFile(wantPath)
	if err != nil {
		t.Fatalf("读取自动生成的用户配置失败: %v", err)
	}
	if string(raw) != configExample {
		t.Fatalf("生成的配置应与内嵌模板完全一致，实际 %d 字节，模板 %d 字节", len(raw), len(configExample))
	}
	if cfg.ConfigFilePath != wantPath {
		t.Errorf("生效配置路径期望 %q，实际 %q", wantPath, cfg.ConfigFilePath)
	}
	if !cfg.ConfigAutoCreated {
		t.Errorf("首次由内嵌模板生成配置时 ConfigAutoCreated 应为 true")
	}
	if cfg.ConfigInitErr != "" {
		t.Errorf("正常生成时 ConfigInitErr 应为空，实际 %q", cfg.ConfigInitErr)
	}
	if cfg.App.Name != "baili-work" || cfg.App.Width != 1360 {
		t.Errorf("内嵌模板值未生效：name=%q width=%d", cfg.App.Name, cfg.App.Width)
	}

	// 二次加载已有配置：不再标记为首次生成
	cfg2, err := Load("")
	if err != nil {
		t.Fatalf("二次 Load 失败: %v", err)
	}
	if cfg2.ConfigAutoCreated {
		t.Errorf("已有非空配置时 ConfigAutoCreated 应为 false")
	}
}

// TestLoadFillsEmptyUserConfig 验证 0 字节配置也被视为「无配置」。
func TestLoadFillsEmptyUserConfig(t *testing.T) {
	withTempHome(t)
	p := userdir.ConfigPath()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatalf("创建用户目录失败: %v", err)
	}
	if err := os.WriteFile(p, nil, 0o644); err != nil {
		t.Fatalf("写入空配置失败: %v", err)
	}

	if _, err := Load(""); err != nil {
		t.Fatalf("Load 失败: %v", err)
	}
	raw, err := os.ReadFile(p)
	if err != nil {
		t.Fatalf("读取用户配置失败: %v", err)
	}
	if string(raw) != configExample {
		t.Fatalf("空配置应被模板填充，实际 %d 字节，模板 %d 字节", len(raw), len(configExample))
	}
}

// TestLoadKeepsExistingUserConfig 验证已有非空配置绝不被模板覆盖。
func TestLoadKeepsExistingUserConfig(t *testing.T) {
	withTempHome(t)
	p := userdir.ConfigPath()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatalf("创建用户目录失败: %v", err)
	}
	content := "app:\n  width: 1700\n"
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatalf("写入既有配置失败: %v", err)
	}

	cfg, err := Load("")
	if err != nil {
		t.Fatalf("Load 失败: %v", err)
	}
	raw, err := os.ReadFile(p)
	if err != nil {
		t.Fatalf("读取用户配置失败: %v", err)
	}
	if string(raw) != content {
		t.Fatalf("既有配置不应被覆盖，实际内容:\n%s", raw)
	}
	if cfg.App.Width != 1700 {
		t.Errorf("既有配置值应生效，width 期望 1700，实际 %d", cfg.App.Width)
	}
}

// TestLoadExplicitPathDoesNotCreateUserConfig 验证显式 --config 时不生成用户目录配置。
func TestLoadExplicitPathDoesNotCreateUserConfig(t *testing.T) {
	withTempHome(t)
	p := filepath.Join(t.TempDir(), "explicit.yaml")
	if err := os.WriteFile(p, []byte("app:\n  width: 1500\n"), 0o644); err != nil {
		t.Fatalf("写显式配置失败: %v", err)
	}

	cfg, err := Load(p)
	if err != nil {
		t.Fatalf("Load 失败: %v", err)
	}
	if cfg.App.Width != 1500 {
		t.Errorf("显式配置值应生效，width 期望 1500，实际 %d", cfg.App.Width)
	}
	if _, err := os.Stat(userdir.ConfigPath()); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("显式指定配置时不应生成用户目录配置，实际 err=%v", err)
	}
}
