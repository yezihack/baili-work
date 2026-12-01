package userdir

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// withTempDir 把 HOME / USERPROFILE 指向临时目录，隔离真实的 ~/.bailiwork。
// MigrateLegacy 还需要 cwd 可控，测试里按需 chdir（串行执行，不用 t.Parallel）。
func withTempDir(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	if runtime.GOOS == "windows" {
		t.Setenv("USERPROFILE", dir)
	}
	return dir
}

func TestPathsUnderUserDirAndAbsolute(t *testing.T) {
	home := withTempDir(t)

	wantDir := filepath.Join(home, DirName)
	if got := Dir(); got != wantDir {
		t.Errorf("Dir() = %q, want %q", got, wantDir)
	}
	for name, got := range map[string]string{
		"DB":      DBPath(),
		"Config":  ConfigPath(),
		"Cache":   ProcessNamesPath(),
		"LogDir":  LogDir(),
		"LogFile": LogFile(),
		"Crash":   CrashLogFile(),
	} {
		if !filepath.IsAbs(got) {
			t.Errorf("%s 路径应为绝对路径，实际 %q", name, got)
		}
		if !strings.HasPrefix(filepath.ToSlash(got), filepath.ToSlash(wantDir)+"/") &&
			!strings.EqualFold(filepath.ToSlash(got), filepath.ToSlash(wantDir)) {
			t.Errorf("%s 路径应位于用户数据目录下，实际 %q（wantDir %q）", name, got, wantDir)
		}
	}
}

func TestEnsureCreatesDirs(t *testing.T) {
	withTempDir(t)
	if err := Ensure(); err != nil {
		t.Fatalf("Ensure() 失败: %v", err)
	}
	for _, dir := range []string{Dir(), LogDir()} {
		info, err := os.Stat(dir)
		if err != nil || !info.IsDir() {
			t.Errorf("目录 %q 应已创建: err=%v", dir, err)
		}
	}
	// 幂等：重复调用不报错
	if err := Ensure(); err != nil {
		t.Errorf("重复 Ensure() 失败: %v", err)
	}
}

// TestMigrateLegacyCopiesAndIsIdempotent 验证：旧数据被复制到用户目录、
// 旧文件保留、重复执行不会覆盖用户目录里已有的较新内容。
func TestMigrateLegacyCopiesAndIsIdempotent(t *testing.T) {
	home := withTempDir(t)

	// 构造旧 cwd 布局并切换过去
	oldCwd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(oldCwd) })

	legacyCwd := filepath.Join(home, "legacy-cwd")
	if err := os.MkdirAll(filepath.Join(legacyCwd, "data"), 0o755); err != nil {
		t.Fatal(err)
	}
	oldDB := filepath.Join(legacyCwd, "data", "baili-work.db")
	oldContent := []byte("legacy-db-payload")
	if err := os.WriteFile(oldDB, oldContent, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(legacyCwd); err != nil {
		t.Fatal(err)
	}

	rep := MigrateLegacy()
	if len(rep.Copied) == 0 {
		t.Fatalf("期望复制至少一个文件，报告: %+v", rep)
	}
	got, err := os.ReadFile(DBPath())
	if err != nil {
		t.Fatalf("读取迁移后的库失败: %v", err)
	}
	if string(got) != string(oldContent) {
		t.Errorf("迁移内容不符: got %q want %q", got, oldContent)
	}
	// 旧文件必须保留
	if _, err := os.Stat(oldDB); err != nil {
		t.Errorf("旧库应原地保留: %v", err)
	}
	// marker 已写入
	if _, err := os.Stat(migrationMarkerPath()); err != nil {
		t.Errorf("迁移标记应写入: %v", err)
	}

	// 篡改用户目录中的库，再跑一次迁移：marker 存在 ⇒ 不覆盖
	modified := []byte("user-modified-payload")
	if err := os.WriteFile(DBPath(), modified, 0o644); err != nil {
		t.Fatal(err)
	}
	rep2 := MigrateLegacy()
	got2, err := os.ReadFile(DBPath())
	if err != nil {
		t.Fatal(err)
	}
	if string(got2) != string(modified) {
		t.Errorf("重复迁移覆盖了用户数据: got %q", got2)
	}
	if len(rep2.Copied) != 0 {
		t.Errorf("重复迁移不应再复制文件，报告: %+v", rep2)
	}
}

// TestMigrateLegacySkipsWhenTargetExists 验证目标已存在时绝不覆盖（即使无 marker）。
func TestMigrateLegacySkipsWhenTargetExists(t *testing.T) {
	home := withTempDir(t)
	oldCwd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(oldCwd) })

	legacyCwd := filepath.Join(home, "legacy-cwd2")
	if err := os.MkdirAll(filepath.Join(legacyCwd, "data"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(legacyCwd, "data", "baili-work.db"), []byte("old"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := Ensure(); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(DBPath(), []byte("new"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(legacyCwd); err != nil {
		t.Fatal(err)
	}

	_ = MigrateLegacy()
	got, err := os.ReadFile(DBPath())
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "new" {
		t.Errorf("目标已存在时不应被覆盖，实际内容 %q", got)
	}
}
