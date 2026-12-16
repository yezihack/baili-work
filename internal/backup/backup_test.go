package backup

import (
	"archive/zip"
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/yezihack/baili-work/internal/store"
)

func TestExportInspectStageAndApplyRoundTrip(t *testing.T) {
	ctx := context.Background()
	userDir := t.TempDir()
	dbPath := filepath.Join(userDir, "baili-work.db")
	cfgPath := filepath.Join(userDir, "config.yaml")
	procPath := filepath.Join(userDir, "process-names.zh.json")
	assetsDir := filepath.Join(userDir, "notes", "assets")
	stagingDir := filepath.Join(userDir, ".restore-staging")
	backupsDir := filepath.Join(userDir, "backups")

	// 准备源工作台数据
	st, err := store.Open(dbPath, store.DefaultKeyProvider)
	if err != nil {
		t.Fatalf("打开测试库失败: %v", err)
	}
	if err := st.PutSetting("theme", "dark"); err != nil {
		t.Fatalf("写入 setting 失败: %v", err)
	}
	if err := st.PutSecret("ai.apiKeys", `["secret-key-123"]`); err != nil {
		t.Fatalf("写入 secret 失败: %v", err)
	}
	if err := os.WriteFile(cfgPath, []byte("app:\n  name: test\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(procPath, []byte(`{"code.exe":"VS Code"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(assetsDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(assetsDir, "img1.png"), []byte("png-bytes"), 0o600); err != nil {
		t.Fatal(err)
	}

	// 1. 导出不含密钥的备份包
	noSecretZip := filepath.Join(t.TempDir(), "backup-no-secrets.zip")
	expRes, err := Export(ctx, ExportOptions{
		DB:               st.DB(),
		DBPath:           dbPath,
		ConfigPath:       cfgPath,
		ProcessNamesPath: procPath,
		NotesAssetsDir:   assetsDir,
		DestZipPath:      noSecretZip,
		AppVersion:       "test-1.0",
		IncludeSecrets:   false,
	})
	if err != nil {
		t.Fatalf("Export(IncludeSecrets=false) 失败: %v", err)
	}
	if expRes.IncludesSecrets || expRes.NotesAssetCount != 1 || expRes.FileCount != 4 {
		t.Fatalf("导出结果不符: %+v", expRes)
	}

	// 2. 修改当前数据，再执行 StageRestore + 关闭库 + ApplyPendingRestore
	if err := st.PutSetting("theme", "light"); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(assetsDir, "img1.png")); err != nil {
		t.Fatal(err)
	}

	pending, err := StageRestore(ctx, noSecretZip, StageOptions{
		UserDir:          userDir,
		StagingDir:       stagingDir,
		BackupsDir:       backupsDir,
		DB:               st.DB(),
		DBPath:           dbPath,
		ConfigPath:       cfgPath,
		ProcessNamesPath: procPath,
		NotesAssetsDir:   assetsDir,
		AppVersion:       "test-1.0",
	})
	if err != nil {
		t.Fatalf("StageRestore 失败: %v", err)
	}
	if pending.PreRestoreBackup == "" || !fileExists(pending.PreRestoreBackup) {
		t.Fatalf("应自动生成恢复前安全快照: %+v", pending)
	}

	// 模拟应用退出释放 SQLite 锁，再在下次启动时应用恢复
	if err := st.Close(); err != nil {
		t.Fatal(err)
	}

	rep, err := ApplyPendingRestore(stagingDir, dbPath, cfgPath, procPath, assetsDir)
	if err != nil {
		t.Fatalf("ApplyPendingRestore 失败: %v", err)
	}
	if !rep.Applied {
		t.Fatal("期望 Applied=true")
	}
	if _, ok := PendingRestore(stagingDir); ok {
		t.Fatal("恢复后暂存目录应已清理")
	}

	// 3. 重新打开库验证：theme 回到 dark、secrets 已剔除、图片已恢复
	st2, err := store.Open(dbPath, store.DefaultKeyProvider)
	if err != nil {
		t.Fatalf("重开工作台库失败: %v", err)
	}
	defer func() { _ = st2.Close() }()

	if v, ok, _ := st2.GetSetting("theme"); !ok || v != "dark" {
		t.Fatalf("theme 应恢复为 dark，实际 ok=%v v=%q", ok, v)
	}
	if _, ok, _ := st2.GetSecret("ai.apiKeys"); ok {
		t.Fatal("IncludeSecrets=false 的备份恢复后不应包含原密钥")
	}
	imgBytes, err := os.ReadFile(filepath.Join(assetsDir, "img1.png"))
	if err != nil || string(imgBytes) != "png-bytes" {
		t.Fatalf("笔记图片未正确恢复: err=%v data=%q", err, string(imgBytes))
	}
}

func TestInspectRejectsTamperedAndZipSlip(t *testing.T) {
	// 1. Zip Slip 路径穿越测试
	slipZip := filepath.Join(t.TempDir(), "slip.zip")
	f, err := os.Create(slipZip)
	if err != nil {
		t.Fatal(err)
	}
	zw := zip.NewWriter(f)
	w, _ := zw.Create("../evil.txt")
	_, _ = w.Write([]byte("pwn"))
	_ = zw.Close()
	_ = f.Close()

	if _, err := Inspect(slipZip); err == nil {
		t.Fatal("含 ../ 越界路径的压缩包应被拒绝")
	}

	// 2. SHA-256 篡改检测
	tamperZip := filepath.Join(t.TempDir(), "tamper.zip")
	f2, err := os.Create(tamperZip)
	if err != nil {
		t.Fatal(err)
	}
	zw2 := zip.NewWriter(f2)
	mw, _ := zw2.Create(manifestFileName)
	_, _ = mw.Write([]byte(`{"schemaVersion":1,"createdAt":"2026-12-16T00:00:00Z","files":[{"path":"baili-work.db","size":16,"sha256":"0000000000000000000000000000000000000000000000000000000000000000"}]}`))
	dw, _ := zw2.Create(dbEntryName)
	_, _ = dw.Write(sqliteMagicHeader)
	_ = zw2.Close()
	_ = f2.Close()

	if _, err := Inspect(tamperZip); err == nil {
		t.Fatal("SHA-256 校验不匹配的备份包应被拒绝")
	}
}
